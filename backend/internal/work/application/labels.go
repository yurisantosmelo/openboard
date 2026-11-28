package application

import (
	"context"
	"errors"

	"github.com/elyosemite/openboard/backend/internal/work/domain"
)

// NewLabel holds validated fields to create a Project Label.
type NewLabel struct {
	ProjectID domain.ProjectID
	Name      string
	Color     string
}

// LabelUpdate holds validated fields to update a Project Label.
type LabelUpdate struct {
	ProjectID domain.ProjectID
	ID        domain.LabelID
	Name      string
	Color     string
}

// LabelRepository stores Project Labels and Work Item Label associations.
type LabelRepository interface {
	List(ctx context.Context, projectID domain.ProjectID) ([]domain.Label, error)
	Find(ctx context.Context, projectID domain.ProjectID, id domain.LabelID) (domain.Label, error)
	Create(ctx context.Context, in NewLabel) (domain.Label, error)
	Update(ctx context.Context, in LabelUpdate) (domain.Label, error)
	Delete(ctx context.Context, projectID domain.ProjectID, id domain.LabelID) error
	ListForWorkItem(ctx context.Context, workItemID domain.WorkItemID) ([]domain.Label, error)
	Attach(ctx context.Context, projectID domain.ProjectID, workItemID domain.WorkItemID, labelID domain.LabelID) (domain.Label, error)
	Detach(ctx context.Context, workItemID domain.WorkItemID, labelID domain.LabelID) error
}

// CreateLabelInput is the raw request to create a Label inside a Project.
type CreateLabelInput struct {
	ProjectID string
	Name      string
	Color     string
}

// UpdateLabelInput is the raw request to update a Project Label.
type UpdateLabelInput struct {
	ProjectID string
	LabelID   string
	Name      *string
	Color     *string
}

// LabelService runs Project Label and Work Item tagging use cases.
type LabelService struct {
	projects   ProjectRepository
	items      WorkItemRepository
	labels     LabelRepository
	workspaces WorkspaceAccessChecker
}

// NewLabelService builds a LabelService.
func NewLabelService(
	projects ProjectRepository,
	items WorkItemRepository,
	labels LabelRepository,
	workspaces WorkspaceAccessChecker,
) *LabelService {
	return &LabelService{projects: projects, items: items, labels: labels, workspaces: workspaces}
}

// ListLabels returns all Labels defined in a Project the Actor can see.
func (s *LabelService) ListLabels(ctx context.Context, actor domain.Actor, rawProjectID string) ([]domain.Label, error) {
	project, err := s.projectForViewer(ctx, actor, rawProjectID)
	if err != nil {
		return nil, err
	}
	return s.labels.List(ctx, project.ID)
}

// CreateLabel adds a new Label to a Project.
func (s *LabelService) CreateLabel(ctx context.Context, actor domain.Actor, in CreateLabelInput) (domain.Label, error) {
	project, err := s.projectForWriter(ctx, actor, in.ProjectID)
	if err != nil {
		return domain.Label{}, err
	}
	name, nameErr := domain.ParseLabelName(in.Name)
	color, colorErr := domain.ParseOptionalLabelColor(in.Color)
	if err := errors.Join(nameErr, colorErr); err != nil {
		return domain.Label{}, err
	}
	return s.labels.Create(ctx, NewLabel{ProjectID: project.ID, Name: name, Color: color})
}

// UpdateLabel updates a Project Label's name and/or color.
func (s *LabelService) UpdateLabel(ctx context.Context, actor domain.Actor, in UpdateLabelInput) (domain.Label, error) {
	project, err := s.projectForWriter(ctx, actor, in.ProjectID)
	if err != nil {
		return domain.Label{}, err
	}
	labelID, err := domain.ParseLabelID(in.LabelID)
	if err != nil {
		return domain.Label{}, err
	}
	current, err := s.labels.Find(ctx, project.ID, labelID)
	if err != nil {
		return domain.Label{}, err
	}
	next, err := resolveLabelUpdate(current, in)
	if err != nil {
		return domain.Label{}, err
	}
	return s.labels.Update(ctx, next)
}

// DeleteLabel removes a Project Label and detaches it from every Work Item.
func (s *LabelService) DeleteLabel(ctx context.Context, actor domain.Actor, rawProjectID, rawLabelID string) error {
	project, err := s.projectForWriter(ctx, actor, rawProjectID)
	if err != nil {
		return err
	}
	labelID, err := domain.ParseLabelID(rawLabelID)
	if err != nil {
		return err
	}
	return s.labels.Delete(ctx, project.ID, labelID)
}

// ListWorkItemLabels returns all Labels currently attached to a Work Item.
func (s *LabelService) ListWorkItemLabels(ctx context.Context, actor domain.Actor, rawWorkItemID string) ([]domain.Label, error) {
	item, _, err := s.workItemForViewer(ctx, actor, rawWorkItemID)
	if err != nil {
		return nil, err
	}
	return s.labels.ListForWorkItem(ctx, item.ID)
}

// AddWorkItemLabel attaches a Project Label to a Work Item in the same Project.
func (s *LabelService) AddWorkItemLabel(ctx context.Context, actor domain.Actor, rawWorkItemID, rawLabelID string) (domain.Label, error) {
	item, err := s.workItemForWriter(ctx, actor, rawWorkItemID)
	if err != nil {
		return domain.Label{}, err
	}
	labelID, err := domain.ParseLabelRef(rawLabelID)
	if err != nil {
		return domain.Label{}, err
	}
	if _, err := s.labels.Find(ctx, item.ProjectID, labelID); err != nil {
		if errors.Is(err, domain.ErrLabelNotFound) {
			return domain.Label{}, domain.ErrInvalidLabelRef
		}
		return domain.Label{}, err
	}
	return s.labels.Attach(ctx, item.ProjectID, item.ID, labelID)
}

// RemoveWorkItemLabel detaches a Label from a Work Item.
func (s *LabelService) RemoveWorkItemLabel(ctx context.Context, actor domain.Actor, rawWorkItemID, rawLabelID string) error {
	item, err := s.workItemForWriter(ctx, actor, rawWorkItemID)
	if err != nil {
		return err
	}
	labelID, err := domain.ParseLabelID(rawLabelID)
	if err != nil {
		return err
	}
	return s.labels.Detach(ctx, item.ID, labelID)
}

func resolveLabelUpdate(current domain.Label, in UpdateLabelInput) (LabelUpdate, error) {
	next := LabelUpdate{ProjectID: current.ProjectID, ID: current.ID, Name: current.Name, Color: current.Color}
	var nameErr, colorErr error
	if in.Name != nil {
		n, err := domain.ParseLabelName(*in.Name)
		nameErr = err
		if err == nil {
			next.Name = n
		}
	}
	if in.Color != nil {
		c, err := domain.ParseLabelColor(*in.Color)
		colorErr = err
		if err == nil {
			next.Color = c
		}
	}
	return next, errors.Join(nameErr, colorErr)
}

func (s *LabelService) projectForViewer(ctx context.Context, actor domain.Actor, rawProjectID string) (domain.Project, error) {
	projectID, err := domain.ParseProjectID(rawProjectID)
	if err != nil {
		return domain.Project{}, err
	}
	project, err := s.projects.Find(ctx, projectID)
	if err != nil {
		return domain.Project{}, err
	}
	access, err := s.workspaces.Access(ctx, actor, project.WorkspaceID)
	if errors.Is(err, domain.ErrWorkspaceNotFound) {
		return domain.Project{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Project{}, err
	}
	project.ViewerRole = access.Role
	project.WorkspaceArchived = access.Archived
	return project, nil
}

func (s *LabelService) projectForWriter(ctx context.Context, actor domain.Actor, rawProjectID string) (domain.Project, error) {
	project, err := s.projectForViewer(ctx, actor, rawProjectID)
	if err != nil {
		return domain.Project{}, err
	}
	if !project.ViewerRole.CanWriteWorkItems() {
		return domain.Project{}, domain.ErrForbidden
	}
	if project.IsReadOnly() {
		return domain.Project{}, domain.ErrProjectReadOnly
	}
	return project, nil
}

func (s *LabelService) workItemForViewer(ctx context.Context, actor domain.Actor, rawWorkItemID string) (domain.WorkItem, domain.Project, error) {
	id, err := domain.ParseWorkItemID(rawWorkItemID)
	if err != nil {
		return domain.WorkItem{}, domain.Project{}, err
	}
	item, err := s.items.Find(ctx, id)
	if err != nil {
		return domain.WorkItem{}, domain.Project{}, err
	}
	project, err := s.projects.Find(ctx, item.ProjectID)
	if err != nil {
		return domain.WorkItem{}, domain.Project{}, err
	}
	access, err := s.workspaces.Access(ctx, actor, project.WorkspaceID)
	if errors.Is(err, domain.ErrWorkspaceNotFound) {
		return domain.WorkItem{}, domain.Project{}, domain.ErrWorkItemNotFound
	}
	if err != nil {
		return domain.WorkItem{}, domain.Project{}, err
	}
	project.ViewerRole = access.Role
	project.WorkspaceArchived = access.Archived
	return item, project, nil
}

func (s *LabelService) workItemForWriter(ctx context.Context, actor domain.Actor, rawWorkItemID string) (domain.WorkItem, error) {
	item, project, err := s.workItemForViewer(ctx, actor, rawWorkItemID)
	if err != nil {
		return domain.WorkItem{}, err
	}
	if !project.ViewerRole.CanWriteWorkItems() {
		return domain.WorkItem{}, domain.ErrForbidden
	}
	if project.IsReadOnly() {
		return domain.WorkItem{}, domain.ErrProjectReadOnly
	}
	return item, nil
}
