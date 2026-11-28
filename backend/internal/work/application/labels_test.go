package application

import (
	"context"
	"errors"
	"testing"

	"github.com/elyosemite/openboard/backend/internal/work/domain"
)

const label1UUID = domain.LabelID("88888888-8888-8888-8888-888888888881")

type fakeLabels struct {
	byID       map[domain.LabelID]domain.Label
	itemLabels map[domain.WorkItemID][]domain.Label
	created    NewLabel
	updated    LabelUpdate
	deletedID  domain.LabelID
	detachedID domain.LabelID
	err        error
}

func (f *fakeLabels) List(_ context.Context, _ domain.ProjectID) ([]domain.Label, error) {
	if f.err != nil {
		return nil, f.err
	}
	out := make([]domain.Label, 0, len(f.byID))
	for _, l := range f.byID {
		out = append(out, l)
	}
	return out, nil
}

func (f *fakeLabels) Find(_ context.Context, _ domain.ProjectID, id domain.LabelID) (domain.Label, error) {
	if f.err != nil {
		return domain.Label{}, f.err
	}
	if l, ok := f.byID[id]; ok {
		return l, nil
	}
	return domain.Label{}, domain.ErrLabelNotFound
}

func (f *fakeLabels) Create(_ context.Context, in NewLabel) (domain.Label, error) {
	f.created = in
	if f.err != nil {
		return domain.Label{}, f.err
	}
	l := domain.Label{ID: label1UUID, ProjectID: in.ProjectID, Name: in.Name, Color: in.Color}
	f.byID[l.ID] = l
	return l, nil
}

func (f *fakeLabels) Update(_ context.Context, in LabelUpdate) (domain.Label, error) {
	f.updated = in
	if f.err != nil {
		return domain.Label{}, f.err
	}
	l := domain.Label{ID: in.ID, ProjectID: in.ProjectID, Name: in.Name, Color: in.Color}
	f.byID[l.ID] = l
	return l, nil
}

func (f *fakeLabels) Delete(_ context.Context, _ domain.ProjectID, id domain.LabelID) error {
	f.deletedID = id
	return f.err
}

func (f *fakeLabels) ListForWorkItem(_ context.Context, workItemID domain.WorkItemID) ([]domain.Label, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.itemLabels[workItemID], nil
}

func (f *fakeLabels) Attach(_ context.Context, _ domain.ProjectID, workItemID domain.WorkItemID, labelID domain.LabelID) (domain.Label, error) {
	if f.err != nil {
		return domain.Label{}, f.err
	}
	l := f.byID[labelID]
	f.itemLabels[workItemID] = append(f.itemLabels[workItemID], l)
	return l, nil
}

func (f *fakeLabels) Detach(_ context.Context, _ domain.WorkItemID, labelID domain.LabelID) error {
	f.detachedID = labelID
	return f.err
}

func TestLabelCRUDAndTagging(t *testing.T) {
	ctx := context.Background()
	_, projects, items, workspaces, _ := newTestWorkItemHarness(domain.RoleContributor)
	repo := &fakeLabels{
		byID:       map[domain.LabelID]domain.Label{},
		itemLabels: map[domain.WorkItemID][]domain.Label{},
	}
	svc := NewLabelService(projects, items, repo, workspaces)

	created, err := svc.CreateLabel(ctx, contribActor, CreateLabelInput{ProjectID: string(projectUUID), Name: "Backend", Color: "#2563EB"})
	if err != nil || created.Color != "#2563eb" {
		t.Fatalf("CreateLabel = %+v, %v", created, err)
	}
	newName := "API"
	updated, err := svc.UpdateLabel(ctx, contribActor, UpdateLabelInput{ProjectID: string(projectUUID), LabelID: string(created.ID), Name: &newName})
	if err != nil || updated.Name != "API" {
		t.Fatalf("UpdateLabel = %+v, %v", updated, err)
	}
	if _, err := svc.AddWorkItemLabel(ctx, contribActor, string(workItem1UUID), string(created.ID)); err != nil {
		t.Fatalf("AddWorkItemLabel: %v", err)
	}
	attached, err := svc.ListWorkItemLabels(ctx, contribActor, string(workItem1UUID))
	if err != nil || len(attached) != 1 {
		t.Fatalf("ListWorkItemLabels = %+v, %v", attached, err)
	}
	if err := svc.RemoveWorkItemLabel(ctx, contribActor, string(workItem1UUID), string(created.ID)); err != nil {
		t.Fatalf("RemoveWorkItemLabel: %v", err)
	}
	if err := svc.DeleteLabel(ctx, contribActor, string(projectUUID), string(created.ID)); err != nil {
		t.Fatalf("DeleteLabel: %v", err)
	}
}

func TestLabelPermissionsAndValidation(t *testing.T) {
	ctx := context.Background()
	_, projects, items, workspaces, _ := newTestWorkItemHarness(domain.RoleViewer)
	repo := &fakeLabels{byID: map[domain.LabelID]domain.Label{}, itemLabels: map[domain.WorkItemID][]domain.Label{}}
	svc := NewLabelService(projects, items, repo, workspaces)

	if _, err := svc.CreateLabel(ctx, contribActor, CreateLabelInput{ProjectID: string(projectUUID), Name: "Bug"}); !errors.Is(err, domain.ErrForbidden) {
		t.Errorf("viewer CreateLabel = %v; want ErrForbidden", err)
	}
	workspaces.access.Role = domain.RoleContributor
	if _, err := svc.AddWorkItemLabel(ctx, contribActor, string(workItem1UUID), string(label1UUID)); !errors.Is(err, domain.ErrInvalidLabelRef) {
		t.Errorf("missing label attach = %v; want ErrInvalidLabelRef", err)
	}
}

func TestLabelListAndReadOnlyErrors(t *testing.T) {
	ctx := context.Background()
	_, projects, items, workspaces, _ := newTestWorkItemHarness(domain.RoleContributor)
	repo := &fakeLabels{
		byID:       map[domain.LabelID]domain.Label{label1UUID: {ID: label1UUID, ProjectID: projectUUID, Name: "API", Color: "#2563eb"}},
		itemLabels: map[domain.WorkItemID][]domain.Label{},
	}
	svc := NewLabelService(projects, items, repo, workspaces)

	if list, err := svc.ListLabels(ctx, contribActor, string(projectUUID)); err != nil || len(list) != 1 {
		t.Fatalf("ListLabels = %+v, %v", list, err)
	}
	workspaces.access.Archived = true
	if _, err := svc.CreateLabel(ctx, contribActor, CreateLabelInput{ProjectID: string(projectUUID), Name: "X"}); !errors.Is(err, domain.ErrProjectReadOnly) {
		t.Errorf("archived create = %v; want ErrProjectReadOnly", err)
	}
	if _, err := svc.AddWorkItemLabel(ctx, contribActor, string(workItem1UUID), string(label1UUID)); !errors.Is(err, domain.ErrProjectReadOnly) {
		t.Errorf("archived attach = %v; want ErrProjectReadOnly", err)
	}
	workspaces.access.Archived = false
	workspaces.err = domain.ErrWorkspaceNotFound
	if _, err := svc.ListLabels(ctx, contribActor, string(projectUUID)); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("hidden project = %v; want ErrNotFound", err)
	}
	if _, err := svc.ListWorkItemLabels(ctx, contribActor, string(workItem1UUID)); !errors.Is(err, domain.ErrWorkItemNotFound) {
		t.Errorf("hidden work item = %v; want ErrWorkItemNotFound", err)
	}
}
