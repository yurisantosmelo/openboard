package application

import (
	"context"
	"errors"
	"strings"

	"github.com/elyosemite/openboard/backend/internal/work/domain"
)

// WorkItemPositionRepository is optionally implemented by WorkItemRepository to
// persist persistent board ordering and column rebalancing.
type WorkItemPositionRepository interface {
	ListColumnPositions(ctx context.Context, projectID domain.ProjectID, statusID domain.StatusID) ([]domain.PositionedWorkItem, error)
	RebalancePositions(ctx context.Context, projectID domain.ProjectID, statusID domain.StatusID, positions map[domain.WorkItemID]float64) error
	UpdateStatusPosition(ctx context.Context, id domain.WorkItemID, statusID domain.StatusID, position float64) (domain.WorkItem, error)
}

// PlacementInput carries optional explicit or relative ordering inside a Status column.
type PlacementInput struct {
	Position         *float64
	BeforeWorkItemID *string
	AfterWorkItemID  *string
}

// HasPlacement reports whether the caller requested a position change.
func (p PlacementInput) HasPlacement() bool {
	return p.Position != nil || hasNonEmpty(p.BeforeWorkItemID) || hasNonEmpty(p.AfterWorkItemID)
}

// TransitionWorkItemInput is the raw request to move a Work Item to a Status,
// optionally placing it at a specific board position inside the target column.
type TransitionWorkItemInput struct {
	ID        string
	StatusID  string
	Placement PlacementInput
}

type parsedPlacement struct {
	position *float64
	beforeID *domain.WorkItemID
	afterID  *domain.WorkItemID
}

func parsePlacement(in PlacementInput) (parsedPlacement, error) {
	var (
		out      parsedPlacement
		posErr   error
		beforeEr error
		afterErr error
	)
	if in.Position != nil {
		if err := domain.ValidateWorkItemPosition(*in.Position); err != nil {
			posErr = err
		} else {
			v := *in.Position
			out.position = &v
		}
	}
	if hasNonEmpty(in.BeforeWorkItemID) {
		id, err := domain.ParsePlacementRef(*in.BeforeWorkItemID)
		beforeEr = err
		out.beforeID = &id
	}
	if hasNonEmpty(in.AfterWorkItemID) {
		id, err := domain.ParsePlacementRef(*in.AfterWorkItemID)
		afterErr = err
		out.afterID = &id
	}
	if out.position != nil && (out.beforeID != nil || out.afterID != nil) {
		return parsedPlacement{}, domain.ErrInvalidPlacement
	}
	return out, errors.Join(posErr, beforeEr, afterErr)
}

// TransitionWorkItemWithPlacement moves a Work Item to another Status inside its
// Project, optionally updating its board position in the destination column.
func (s *WorkItemService) TransitionWorkItemWithPlacement(
	ctx context.Context,
	actor domain.Actor,
	in TransitionWorkItemInput,
) (domain.WorkItem, error) {
	statusID, err := domain.ParseStatusRef(in.StatusID)
	if err != nil {
		return domain.WorkItem{}, err
	}
	placement, err := parsePlacement(in.Placement)
	if err != nil {
		return domain.WorkItem{}, err
	}
	current, project, err := s.writableWorkItem(ctx, actor, in.ID)
	if err != nil {
		return domain.WorkItem{}, err
	}
	if err := s.validateTargetStatus(ctx, project.ID, current.StatusID, statusID); err != nil {
		return domain.WorkItem{}, err
	}
	posRepo, hasPos := s.items.(WorkItemPositionRepository)
	if !hasPos {
		return s.transitionSimple(ctx, current.ID, statusID, project.ViewerRole)
	}
	pos, err := s.resolveTransitionPosition(ctx, posRepo, project.ID, current, statusID, placement)
	if err != nil {
		return domain.WorkItem{}, err
	}
	updated, err := posRepo.UpdateStatusPosition(ctx, current.ID, statusID, pos)
	if err != nil {
		return domain.WorkItem{}, err
	}
	updated.ViewerRole = project.ViewerRole
	return updated, nil
}

func (s *WorkItemService) validateTargetStatus(ctx context.Context, projectID domain.ProjectID, from, to domain.StatusID) error {
	statuses, err := s.projects.ListStatuses(ctx, projectID)
	if err != nil {
		return err
	}
	if !hasStatus(statuses, to) {
		return domain.ErrInvalidStatus
	}
	return s.checkTransitionAllowed(ctx, projectID, from, to)
}

func (s *WorkItemService) transitionSimple(ctx context.Context, id domain.WorkItemID, statusID domain.StatusID, role domain.Role) (domain.WorkItem, error) {
	updated, err := s.items.UpdateStatus(ctx, id, statusID)
	if err != nil {
		return domain.WorkItem{}, err
	}
	updated.ViewerRole = role
	return updated, nil
}

func (s *WorkItemService) resolveCreatePosition(ctx context.Context, projectID domain.ProjectID, statusID domain.StatusID, explicit *float64) (float64, error) {
	if explicit != nil {
		if err := domain.ValidateWorkItemPosition(*explicit); err != nil {
			return 0, err
		}
		return *explicit, nil
	}
	posRepo, ok := s.items.(WorkItemPositionRepository)
	if !ok {
		return domain.WorkItemPositionStep, nil
	}
	ordered, err := posRepo.ListColumnPositions(ctx, projectID, statusID)
	if err != nil {
		return 0, err
	}
	return domain.NextColumnPosition(ordered), nil
}

func (s *WorkItemService) resolveUpdatePosition(ctx context.Context, current domain.WorkItem, in PlacementInput) (float64, error) {
	if !in.HasPlacement() {
		return current.Position, nil
	}
	placement, err := parsePlacement(in)
	if err != nil {
		return 0, err
	}
	if placement.position != nil {
		return *placement.position, nil
	}
	posRepo, ok := s.items.(WorkItemPositionRepository)
	if !ok {
		return current.Position, nil
	}
	return computeAndRebalance(ctx, posRepo, current.ProjectID, current.StatusID, current.ID, placement)
}

func (s *WorkItemService) resolveTransitionPosition(
	ctx context.Context,
	posRepo WorkItemPositionRepository,
	projectID domain.ProjectID,
	current domain.WorkItem,
	targetStatus domain.StatusID,
	placement parsedPlacement,
) (float64, error) {
	if placement.position != nil {
		return *placement.position, nil
	}
	if placement.beforeID != nil || placement.afterID != nil {
		return computeAndRebalance(ctx, posRepo, projectID, targetStatus, current.ID, placement)
	}
	if targetStatus == current.StatusID {
		return current.Position, nil
	}
	ordered, err := posRepo.ListColumnPositions(ctx, projectID, targetStatus)
	if err != nil {
		return 0, err
	}
	return domain.NextColumnPosition(ordered), nil
}

func computeAndRebalance(
	ctx context.Context,
	posRepo WorkItemPositionRepository,
	projectID domain.ProjectID,
	statusID domain.StatusID,
	movingID domain.WorkItemID,
	placement parsedPlacement,
) (float64, error) {
	ordered, err := posRepo.ListColumnPositions(ctx, projectID, statusID)
	if err != nil {
		return 0, err
	}
	pos, rebalanced, err := domain.ComputePlacementPosition(ordered, movingID, placement.beforeID, placement.afterID)
	if err != nil {
		return 0, err
	}
	if len(rebalanced) > 0 {
		delete(rebalanced, movingID)
		if err := posRepo.RebalancePositions(ctx, projectID, statusID, rebalanced); err != nil {
			return 0, err
		}
	}
	return pos, nil
}

func hasNonEmpty(raw *string) bool {
	return raw != nil && strings.TrimSpace(*raw) != ""
}
