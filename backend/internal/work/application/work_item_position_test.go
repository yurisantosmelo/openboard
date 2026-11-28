package application

import (
	"context"
	"errors"
	"testing"

	"github.com/elyosemite/openboard/backend/internal/work/domain"
)

type positionedFakeWorkItems struct {
	*fakeWorkItems
	columns       map[domain.StatusID][]domain.PositionedWorkItem
	rebalanced    map[domain.WorkItemID]float64
	lastStatusPos float64
	listPosErr    error
	rebalanceErr  error
	statusPosErr  error
}

func (f *positionedFakeWorkItems) ListColumnPositions(_ context.Context, _ domain.ProjectID, statusID domain.StatusID) ([]domain.PositionedWorkItem, error) {
	if f.listPosErr != nil {
		return nil, f.listPosErr
	}
	return f.columns[statusID], nil
}

func (f *positionedFakeWorkItems) RebalancePositions(_ context.Context, _ domain.ProjectID, _ domain.StatusID, positions map[domain.WorkItemID]float64) error {
	f.rebalanced = positions
	return f.rebalanceErr
}

func (f *positionedFakeWorkItems) UpdateStatusPosition(_ context.Context, id domain.WorkItemID, statusID domain.StatusID, position float64) (domain.WorkItem, error) {
	f.transitioned = statusID
	f.lastStatusPos = position
	if f.statusPosErr != nil {
		return domain.WorkItem{}, f.statusPosErr
	}
	item := f.byID[id]
	item.StatusID = statusID
	item.Position = position
	return item, nil
}

func TestWorkItemPositionCreateUpdateAndTransition(t *testing.T) {
	ctx := context.Background()
	_, projects, base, workspaces, assignees := newTestWorkItemHarness(domain.RoleContributor)
	repo := &positionedFakeWorkItems{
		fakeWorkItems: base,
		columns: map[domain.StatusID][]domain.PositionedWorkItem{
			statusBacklogUUID: {
				{ID: workItem1UUID, Position: 1024},
				{ID: workItem2UUID, Position: 2048},
			},
			statusDoingUUID: {
				{ID: workItem2UUID, Position: 1024},
			},
		},
	}
	svc := NewWorkItemService(projects, repo, workspaces, assignees)

	// Create appends to end of Backlog (2048 + 1024 = 3072).
	if _, err := svc.CreateWorkItem(ctx, contribActor, CreateWorkItemInput{
		ProjectID: string(projectUUID), WorkItemTypeID: string(typeStoryUUID), Title: "New",
	}); err != nil || repo.created.Position != 3072 {
		t.Fatalf("create append pos = %v, err = %v", repo.created.Position, err)
	}

	// Update relative placement: move item2 before item1 -> 512.
	before := string(workItem1UUID)
	if _, err := svc.UpdateWorkItem(ctx, contribActor, UpdateWorkItemInput{
		ID: string(workItem2UUID), BeforeWorkItemID: &before,
	}); err != nil || repo.updated.Position != 512 {
		t.Fatalf("update before pos = %v, err = %v", repo.updated.Position, err)
	}

	// Transition to Doing without placement appends (1024 + 1024 = 2048).
	moved, err := svc.TransitionWorkItemWithPlacement(ctx, contribActor, TransitionWorkItemInput{
		ID: string(workItem1UUID), StatusID: string(statusDoingUUID),
	})
	if err != nil || moved.Position != 2048 || repo.lastStatusPos != 2048 {
		t.Fatalf("transition append = %+v, err = %v", moved, err)
	}

	// Transition with explicit before anchor triggers midpoint (512).
	beforeDoing := string(workItem2UUID)
	moved, err = svc.TransitionWorkItemWithPlacement(ctx, contribActor, TransitionWorkItemInput{
		ID: string(workItem1UUID), StatusID: string(statusDoingUUID),
		Placement: PlacementInput{BeforeWorkItemID: &beforeDoing},
	})
	if err != nil || moved.Position != 512 {
		t.Fatalf("transition before = %+v, err = %v", moved, err)
	}
}

func TestWorkItemPositionValidationAndRebalance(t *testing.T) {
	ctx := context.Background()
	_, projects, base, workspaces, assignees := newTestWorkItemHarness(domain.RoleContributor)
	repo := &positionedFakeWorkItems{
		fakeWorkItems: base,
		columns: map[domain.StatusID][]domain.PositionedWorkItem{
			statusBacklogUUID: {
				{ID: workItem1UUID, Position: 1.0},
				{ID: workItem2UUID, Position: 1.0 + 1e-7},
			},
		},
	}
	svc := NewWorkItemService(projects, repo, workspaces, assignees)

	// Negative explicit position rejected.
	neg := -5.0
	if _, err := svc.CreateWorkItem(ctx, contribActor, CreateWorkItemInput{
		ProjectID: string(projectUUID), WorkItemTypeID: string(typeStoryUUID), Title: "Bad", Position: &neg,
	}); !errors.Is(err, domain.ErrInvalidWorkItemPosition) {
		t.Errorf("negative position = %v; want ErrInvalidWorkItemPosition", err)
	}

	// Combining explicit position and relative anchor rejected.
	pos := 100.0
	before := string(workItem1UUID)
	if _, err := svc.UpdateWorkItem(ctx, contribActor, UpdateWorkItemInput{
		ID: string(workItem2UUID), Position: &pos, BeforeWorkItemID: &before,
	}); !errors.Is(err, domain.ErrInvalidPlacement) {
		t.Errorf("mixed placement = %v; want ErrInvalidPlacement", err)
	}

	// Tight gap triggers column rebalance.
	workItem3UUID := domain.WorkItemID("66666666-6666-6666-6666-666666666663")
	repo.byID[workItem3UUID] = domain.WorkItem{
		ID: workItem3UUID, OrganizationID: orgUUID, ProjectID: projectUUID,
		WorkItemTypeID: typeStoryUUID, StatusID: statusBacklogUUID, Title: "Tight",
		Priority: domain.PriorityNone, CreatedBy: contribActor.UserID,
	}
	after := string(workItem1UUID)
	before2 := string(workItem2UUID)
	if _, err := svc.UpdateWorkItem(ctx, contribActor, UpdateWorkItemInput{
		ID: string(workItem3UUID), AfterWorkItemID: &after, BeforeWorkItemID: &before2,
	}); err != nil || repo.updated.Position != 2048 || len(repo.rebalanced) != 2 {
		t.Fatalf("rebalance update = pos %v rebalanced=%+v err=%v", repo.updated.Position, repo.rebalanced, err)
	}
}
