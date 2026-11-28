package postgres

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/elyosemite/openboard/backend/internal/work/application"
	"github.com/elyosemite/openboard/backend/internal/work/domain"
)

func TestWorkItemPositionAndRebalance(t *testing.T) {
	ctx := context.Background()
	s := seedWorkProject(t)
	repo := NewWorkItems(pool)

	a := mustCreateWorkItem(t, repo, application.NewWorkItem{
		OrganizationID: s.orgID, ProjectID: s.project.ID, WorkItemTypeID: s.types[2].ID,
		StatusID: s.statuses[0].ID, Title: "Beta", Priority: domain.PriorityLow,
		Position: 2048, CreatedBy: s.userID,
	})
	b := mustCreateWorkItem(t, repo, application.NewWorkItem{
		OrganizationID: s.orgID, ProjectID: s.project.ID, WorkItemTypeID: s.types[2].ID,
		StatusID: s.statuses[0].ID, Title: "Alpha", Priority: domain.PriorityUrgent,
		Position: 1024, CreatedBy: s.userID,
	})

	items, total, err := repo.List(ctx, s.project.ID, application.WorkItemFilter{}, application.PageRequest{Limit: 10})
	if err != nil || total != 2 || items[0].ID != b.ID {
		t.Fatalf("position list = %+v, %d, %v", items, total, err)
	}
	if err := repo.RebalancePositions(ctx, s.project.ID, s.statuses[0].ID, map[domain.WorkItemID]float64{a.ID: 1024, b.ID: 2048}); err != nil {
		t.Fatalf("RebalancePositions: %v", err)
	}
	moved, err := repo.UpdateStatusPosition(ctx, a.ID, s.statuses[1].ID, 512)
	if err != nil || moved.StatusID != s.statuses[1].ID || moved.Position != 512 {
		t.Fatalf("UpdateStatusPosition = %+v, %v", moved, err)
	}
}

func TestWorkItemSearchSortAndDates(t *testing.T) {
	ctx := context.Background()
	s := seedWorkProject(t)
	repo := NewWorkItems(pool)

	d1 := time.Date(2026, 11, 10, 0, 0, 0, 0, time.UTC)
	d2 := time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC)
	a := mustCreateWorkItem(t, repo, application.NewWorkItem{
		OrganizationID: s.orgID, ProjectID: s.project.ID, WorkItemTypeID: s.types[2].ID,
		StatusID: s.statuses[0].ID, Title: "Beta OAuth", Priority: domain.PriorityLow,
		Position: 2048, StartDate: &d1, DueDate: &d2, CreatedBy: s.userID,
	})
	filtered, total, err := repo.List(ctx, s.project.ID, application.WorkItemFilter{
		Search: "oauth", DueAfter: &d1, DueBefore: &d2, SortBy: domain.SortByPriority, SortOrder: domain.SortOrderAsc,
	}, application.PageRequest{Limit: 10})
	if err != nil || total != 1 || filtered[0].ID != a.ID {
		t.Fatalf("search/date list = %+v, %d, %v", filtered, total, err)
	}
}

func TestLabelsAndWorkItemLabelFilter(t *testing.T) {
	ctx := context.Background()
	s := seedWorkProject(t)
	labelsRepo := NewLabels(pool)
	itemsRepo := NewWorkItems(pool)

	lbl, err := labelsRepo.Create(ctx, application.NewLabel{ProjectID: s.project.ID, Name: "Backend", Color: "#2563eb"})
	if err != nil {
		t.Fatalf("Create label: %v", err)
	}
	if _, err := labelsRepo.Create(ctx, application.NewLabel{ProjectID: s.project.ID, Name: "backend", Color: "#000000"}); !errors.Is(err, domain.ErrLabelNameInUse) {
		t.Errorf("duplicate label = %v; want ErrLabelNameInUse", err)
	}
	wi := mustCreateWorkItem(t, itemsRepo, application.NewWorkItem{
		OrganizationID: s.orgID, ProjectID: s.project.ID, WorkItemTypeID: s.types[2].ID,
		StatusID: s.statuses[0].ID, Title: "Tagged", Priority: domain.PriorityNone, Position: 1024, CreatedBy: s.userID,
	})
	if _, err := labelsRepo.Attach(ctx, s.project.ID, wi.ID, lbl.ID); err != nil {
		t.Fatalf("Attach: %v", err)
	}
	filtered, total, err := itemsRepo.List(ctx, s.project.ID, application.WorkItemFilter{LabelID: &lbl.ID}, application.PageRequest{Limit: 10})
	if err != nil || total != 1 || filtered[0].ID != wi.ID {
		t.Fatalf("List by label = %+v, %d, %v", filtered, total, err)
	}
	if err := labelsRepo.Detach(ctx, wi.ID, lbl.ID); err != nil {
		t.Fatalf("Detach: %v", err)
	}
	if err := labelsRepo.Delete(ctx, s.project.ID, lbl.ID); err != nil {
		t.Fatalf("Delete label: %v", err)
	}
}

func TestCommentsAndAttachmentsPostgres(t *testing.T) {
	ctx := context.Background()
	s := seedWorkProject(t)
	itemsRepo := NewWorkItems(pool)
	commentsRepo := NewComments(pool)
	attRepo := NewAttachments(pool)

	wi := mustCreateWorkItem(t, itemsRepo, application.NewWorkItem{
		OrganizationID: s.orgID, ProjectID: s.project.ID, WorkItemTypeID: s.types[2].ID,
		StatusID: s.statuses[0].ID, Title: "Collab", Priority: domain.PriorityMedium, Position: 1024, CreatedBy: s.userID,
	})
	c, err := commentsRepo.Create(ctx, application.NewComment{WorkItemID: wi.ID, ProjectID: s.project.ID, AuthorID: s.userID, Body: "Note"})
	if err != nil || c.AuthorUsername != "alice" {
		t.Fatalf("Create comment = %+v, %v", c, err)
	}
	if _, err := commentsRepo.Update(ctx, wi.ID, c.ID, "Edited"); err != nil {
		t.Fatalf("Update comment: %v", err)
	}
	if err := commentsRepo.Delete(ctx, wi.ID, c.ID); err != nil {
		t.Fatalf("Delete comment: %v", err)
	}
	att, err := attRepo.Create(ctx, application.NewAttachment{
		OrganizationID: s.orgID, ProjectID: s.project.ID, WorkItemID: wi.ID, UploadedBy: s.userID,
		Filename: "spec.md", ContentType: "text/markdown", SizeBytes: 12, StorageKey: "org/key1",
	})
	if err != nil || att.UploaderUsername != "alice" {
		t.Fatalf("Create attachment = %+v, %v", att, err)
	}
	if err := attRepo.Delete(ctx, wi.ID, att.ID); err != nil {
		t.Fatalf("Delete attachment: %v", err)
	}
}

func TestModulesPostgresAndSafeDelete(t *testing.T) {
	ctx := context.Background()
	s := seedWorkProject(t)
	itemsRepo := NewWorkItems(pool)
	modRepo := NewModules(pool)

	mod, err := modRepo.Create(ctx, application.NewModule{ProjectID: s.project.ID, Name: "Core API", Status: domain.ModuleStatusInProgress})
	if err != nil {
		t.Fatalf("Create module: %v", err)
	}
	wi := mustCreateWorkItem(t, itemsRepo, application.NewWorkItem{
		OrganizationID: s.orgID, ProjectID: s.project.ID, WorkItemTypeID: s.types[2].ID,
		StatusID: s.statuses[0].ID, ModuleID: &mod.ID, Title: "Modular", Priority: domain.PriorityMedium, Position: 1024, CreatedBy: s.userID,
	})
	if wi.ModuleID == nil || *wi.ModuleID != mod.ID {
		t.Fatalf("work item module = %+v", wi)
	}
	if err := modRepo.Delete(ctx, s.project.ID, mod.ID); err != nil {
		t.Fatalf("Delete module: %v", err)
	}
	if after := mustFindWorkItem(t, itemsRepo, wi.ID); after.ModuleID != nil {
		t.Fatalf("expected module_id cleared after module delete, got %v", *after.ModuleID)
	}
}
