package application

import (
	"context"
	"errors"
	"testing"

	"github.com/elyosemite/openboard/backend/internal/work/domain"
)

const module1UUID = domain.ModuleID("bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbb1")

type fakeModules struct {
	byID      map[domain.ModuleID]domain.Module
	deletedID domain.ModuleID
	err       error
}

func (f *fakeModules) List(_ context.Context, _ domain.ProjectID) ([]domain.Module, error) {
	if f.err != nil {
		return nil, f.err
	}
	out := make([]domain.Module, 0, len(f.byID))
	for _, m := range f.byID {
		out = append(out, m)
	}
	return out, nil
}

func (f *fakeModules) Find(_ context.Context, _ domain.ProjectID, id domain.ModuleID) (domain.Module, error) {
	if f.err != nil {
		return domain.Module{}, f.err
	}
	if m, ok := f.byID[id]; ok {
		return m, nil
	}
	return domain.Module{}, domain.ErrModuleNotFound
}

func (f *fakeModules) Create(_ context.Context, in NewModule) (domain.Module, error) {
	if f.err != nil {
		return domain.Module{}, f.err
	}
	m := domain.Module{
		ID: module1UUID, ProjectID: in.ProjectID, Name: in.Name, Description: in.Description,
		Status: in.Status, StartDate: in.StartDate, TargetDate: in.TargetDate,
	}
	f.byID[m.ID] = m
	return m, nil
}

func (f *fakeModules) Update(_ context.Context, in ModuleUpdate) (domain.Module, error) {
	if f.err != nil {
		return domain.Module{}, f.err
	}
	m := domain.Module{
		ID: in.ID, ProjectID: in.ProjectID, Name: in.Name, Description: in.Description,
		Status: in.Status, StartDate: in.StartDate, TargetDate: in.TargetDate,
	}
	f.byID[m.ID] = m
	return m, nil
}

func (f *fakeModules) Delete(_ context.Context, _ domain.ProjectID, id domain.ModuleID) error {
	f.deletedID = id
	return f.err
}

func TestModuleCreateAndRead(t *testing.T) {
	ctx := context.Background()
	_, projects, _, workspaces, _ := newTestWorkItemHarness(domain.RoleContributor)
	modRepo := &fakeModules{byID: map[domain.ModuleID]domain.Module{}}
	modSvc := NewModuleService(projects, modRepo, workspaces)

	start, target := "2026-11-01", "2026-12-01"
	created, err := modSvc.CreateModule(ctx, contribActor, CreateModuleInput{
		ProjectID: string(projectUUID), Name: "Billing", Description: "Invoices", StartDate: &start, TargetDate: &target,
	})
	if err != nil || created.Status != domain.ModuleStatusPlanned {
		t.Fatalf("CreateModule = %+v, %v", created, err)
	}
	if list, err := modSvc.ListModules(ctx, contribActor, string(projectUUID)); err != nil || len(list) != 1 {
		t.Fatalf("ListModules = %+v, %v", list, err)
	}
	if got, err := modSvc.GetModule(ctx, contribActor, string(projectUUID), string(created.ID)); err != nil || got.Name != "Billing" {
		t.Fatalf("GetModule = %+v, %v", got, err)
	}
}

func TestModuleUpdateAndDelete(t *testing.T) {
	ctx := context.Background()
	_, projects, _, workspaces, _ := newTestWorkItemHarness(domain.RoleContributor)
	modRepo := &fakeModules{byID: map[domain.ModuleID]domain.Module{
		module1UUID: {ID: module1UUID, ProjectID: projectUUID, Name: "Billing", Status: domain.ModuleStatusPlanned},
	}}
	modSvc := NewModuleService(projects, modRepo, workspaces)

	nextStatus, nextName, nextDesc := "in_progress", "Payments", "Cards"
	start := "2026-11-02"
	updated, err := modSvc.UpdateModule(ctx, contribActor, UpdateModuleInput{
		ProjectID: string(projectUUID), ModuleID: string(module1UUID),
		Name: &nextName, Description: &nextDesc, Status: &nextStatus,
		StartDate:  Optional[string]{Set: true, Value: &start},
		TargetDate: Optional[string]{Set: true, Value: nil},
	})
	if err != nil || updated.Status != domain.ModuleStatusInProgress || updated.TargetDate != nil {
		t.Fatalf("UpdateModule = %+v, %v", updated, err)
	}
	if err := modSvc.DeleteModule(ctx, contribActor, string(projectUUID), string(module1UUID)); err != nil || modRepo.deletedID != module1UUID {
		t.Fatalf("DeleteModule = %v", err)
	}
}

func TestModuleWorkItemAssignmentAndErrors(t *testing.T) {
	ctx := context.Background()
	wiSvc, projects, items, workspaces, _ := newTestWorkItemHarness(domain.RoleContributor)
	modRepo := &fakeModules{byID: map[domain.ModuleID]domain.Module{
		module1UUID: {ID: module1UUID, ProjectID: projectUUID, Name: "Billing", Status: domain.ModuleStatusPlanned},
	}}
	modSvc := NewModuleService(projects, modRepo, workspaces)
	wiSvc.WithModules(modRepo)

	modID := string(module1UUID)
	if _, err := wiSvc.CreateWorkItem(ctx, contribActor, CreateWorkItemInput{
		ProjectID: string(projectUUID), WorkItemTypeID: string(typeStoryUUID), Title: "Stripe", ModuleID: &modID,
	}); err != nil || items.created.ModuleID == nil || *items.created.ModuleID != module1UUID {
		t.Fatalf("CreateWorkItem with module = %+v, %v", items.created, err)
	}
	missing := "bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbb9"
	if _, err := wiSvc.CreateWorkItem(ctx, contribActor, CreateWorkItemInput{
		ProjectID: string(projectUUID), WorkItemTypeID: string(typeStoryUUID), Title: "Bad", ModuleID: &missing,
	}); !errors.Is(err, domain.ErrInvalidModuleRef) {
		t.Errorf("unknown module = %v; want ErrInvalidModuleRef", err)
	}
	workspaces.access.Role = domain.RoleViewer
	if _, err := modSvc.CreateModule(ctx, contribActor, CreateModuleInput{ProjectID: string(projectUUID), Name: "No"}); !errors.Is(err, domain.ErrForbidden) {
		t.Errorf("viewer create = %v; want ErrForbidden", err)
	}
	workspaces.access.Role = domain.RoleContributor
	workspaces.access.Archived = true
	if _, err := modSvc.CreateModule(ctx, contribActor, CreateModuleInput{ProjectID: string(projectUUID), Name: "No"}); !errors.Is(err, domain.ErrProjectReadOnly) {
		t.Errorf("archived create = %v; want ErrProjectReadOnly", err)
	}
}

func TestModulePatchWorkItemAndFilter(t *testing.T) {
	ctx := context.Background()
	wiSvc, _, items, _, _ := newTestWorkItemHarness(domain.RoleContributor)
	modRepo := &fakeModules{byID: map[domain.ModuleID]domain.Module{
		module1UUID: {ID: module1UUID, ProjectID: projectUUID, Name: "Billing", Status: domain.ModuleStatusPlanned},
	}}
	wiSvc.WithModules(modRepo)

	modID := string(module1UUID)
	if _, err := wiSvc.UpdateWorkItem(ctx, contribActor, UpdateWorkItemInput{
		ID:       string(workItem1UUID),
		ModuleID: Optional[string]{Set: true, Value: &modID},
	}); err != nil || items.updated.ModuleID == nil || *items.updated.ModuleID != module1UUID {
		t.Fatalf("UpdateWorkItem module = %+v, %v", items.updated, err)
	}
	if _, _, err := wiSvc.ListWorkItems(ctx, contribActor, string(projectUUID), ListWorkItemsFilter{
		ModuleID: modID,
		LabelID:  string(label1UUID),
	}, PageRequest{Limit: 10}); err != nil || items.lastFilter.ModuleID == nil || items.lastFilter.LabelID == nil {
		t.Fatalf("ListWorkItems module+label = %+v, %v", items.lastFilter, err)
	}
}
