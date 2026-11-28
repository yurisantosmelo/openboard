package application

import (
	"context"
	"errors"
	"testing"

	"github.com/elyosemite/openboard/backend/internal/work/domain"
)

func TestWorkItemDatesCreateAndUpdate(t *testing.T) {
	ctx := context.Background()
	svc, _, items, _, _ := newTestWorkItemHarness(domain.RoleContributor)

	start := "2026-11-01"
	due := "2026-11-20"
	if _, err := svc.CreateWorkItem(ctx, contribActor, CreateWorkItemInput{
		ProjectID: string(projectUUID), WorkItemTypeID: string(typeStoryUUID),
		Title: "Scheduled", StartDate: &start, DueDate: &due,
	}); err != nil {
		t.Fatalf("CreateWorkItem with dates: %v", err)
	}
	if items.created.StartDate == nil || items.created.DueDate == nil {
		t.Fatalf("created dates not persisted: %+v", items.created)
	}

	// Inverted dates rejected on create.
	if _, err := svc.CreateWorkItem(ctx, contribActor, CreateWorkItemInput{
		ProjectID: string(projectUUID), WorkItemTypeID: string(typeStoryUUID),
		Title: "Bad dates", StartDate: &due, DueDate: &start,
	}); !errors.Is(err, domain.ErrInvalidWorkItemDates) {
		t.Errorf("inverted dates = %v; want ErrInvalidWorkItemDates", err)
	}

	// Update sets and then clears dates.
	if _, err := svc.UpdateWorkItem(ctx, contribActor, UpdateWorkItemInput{
		ID:        string(workItem1UUID),
		StartDate: Optional[string]{Set: true, Value: &start},
		DueDate:   Optional[string]{Set: true, Value: &due},
	}); err != nil || items.updated.DueDate == nil {
		t.Fatalf("UpdateWorkItem set dates = %v, %+v", err, items.updated)
	}
	if _, err := svc.UpdateWorkItem(ctx, contribActor, UpdateWorkItemInput{
		ID:      string(workItem1UUID),
		DueDate: Optional[string]{Set: true, Value: nil},
	}); err != nil || items.updated.DueDate != nil {
		t.Fatalf("UpdateWorkItem clear due_date = %v, %+v", err, items.updated)
	}
}

func TestWorkItemListSearchSortAndDateRange(t *testing.T) {
	ctx := context.Background()
	svc, _, items, _, _ := newTestWorkItemHarness(domain.RoleViewer)

	_, _, err := svc.ListWorkItems(ctx, contribActor, string(projectUUID), ListWorkItemsFilter{
		Search:    "  oauth  ",
		DueAfter:  "2026-11-01",
		DueBefore: "2026-11-30",
		SortBy:    "priority",
		SortOrder: "asc",
	}, PageRequest{Limit: 20})
	if err != nil {
		t.Fatalf("ListWorkItems: %v", err)
	}
	if items.lastFilter.Search != "oauth" || items.lastFilter.SortBy != domain.SortByPriority || items.lastFilter.SortOrder != domain.SortOrderAsc {
		t.Fatalf("lastFilter = %+v", items.lastFilter)
	}
	if items.lastFilter.DueAfter == nil || items.lastFilter.DueBefore == nil {
		t.Fatalf("date filters missing: %+v", items.lastFilter)
	}

	// Reject invalid sort_by and inverted date range.
	if _, _, err := svc.ListWorkItems(ctx, contribActor, string(projectUUID), ListWorkItemsFilter{
		SortBy: "invalid",
	}, PageRequest{Limit: 20}); !errors.Is(err, domain.ErrInvalidSortBy) {
		t.Errorf("invalid sort_by = %v; want ErrInvalidSortBy", err)
	}
	if _, _, err := svc.ListWorkItems(ctx, contribActor, string(projectUUID), ListWorkItemsFilter{
		DueAfter: "2026-12-01", DueBefore: "2026-11-01",
	}, PageRequest{Limit: 20}); !errors.Is(err, domain.ErrInvalidWorkItemDates) {
		t.Errorf("inverted due range = %v; want ErrInvalidWorkItemDates", err)
	}
}
