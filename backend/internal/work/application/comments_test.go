package application

import (
	"context"
	"errors"
	"testing"

	"github.com/elyosemite/openboard/backend/internal/work/domain"
)

const comment1UUID = domain.CommentID("99999999-9999-9999-9999-999999999991")

type fakeComments struct {
	byID      map[domain.CommentID]domain.Comment
	deletedID domain.CommentID
	err       error
}

func (f *fakeComments) List(_ context.Context, _ domain.WorkItemID, _ PageRequest) ([]domain.Comment, int, error) {
	if f.err != nil {
		return nil, 0, f.err
	}
	out := make([]domain.Comment, 0, len(f.byID))
	for _, c := range f.byID {
		out = append(out, c)
	}
	return out, len(out), nil
}

func (f *fakeComments) Find(_ context.Context, _ domain.WorkItemID, id domain.CommentID) (domain.Comment, error) {
	if f.err != nil {
		return domain.Comment{}, f.err
	}
	if c, ok := f.byID[id]; ok {
		return c, nil
	}
	return domain.Comment{}, domain.ErrCommentNotFound
}

func (f *fakeComments) Create(_ context.Context, in NewComment) (domain.Comment, error) {
	if f.err != nil {
		return domain.Comment{}, f.err
	}
	c := domain.Comment{ID: comment1UUID, WorkItemID: in.WorkItemID, ProjectID: in.ProjectID, AuthorID: in.AuthorID, Body: in.Body}
	f.byID[c.ID] = c
	return c, nil
}

func (f *fakeComments) Update(_ context.Context, _ domain.WorkItemID, id domain.CommentID, body string) (domain.Comment, error) {
	if f.err != nil {
		return domain.Comment{}, f.err
	}
	c := f.byID[id]
	c.Body = body
	f.byID[id] = c
	return c, nil
}

func (f *fakeComments) Delete(_ context.Context, _ domain.WorkItemID, id domain.CommentID) error {
	f.deletedID = id
	return f.err
}

func TestCommentCreateListAndUpdate(t *testing.T) {
	ctx := context.Background()
	_, projects, items, workspaces, _ := newTestWorkItemHarness(domain.RoleContributor)
	repo := &fakeComments{byID: map[domain.CommentID]domain.Comment{}}
	svc := NewCommentService(projects, items, repo, workspaces)

	created, err := svc.CreateComment(ctx, contribActor, string(workItem1UUID), "  First note  ")
	if err != nil || created.Body != "First note" {
		t.Fatalf("CreateComment = %+v, %v", created, err)
	}
	list, total, err := svc.ListComments(ctx, contribActor, string(workItem1UUID), PageRequest{Limit: 20})
	if err != nil || total != 1 || len(list) != 1 {
		t.Fatalf("ListComments = %+v, %d, %v", list, total, err)
	}
	updated, err := svc.UpdateComment(ctx, contribActor, string(workItem1UUID), string(created.ID), "Edited")
	if err != nil || updated.Body != "Edited" {
		t.Fatalf("UpdateComment = %+v, %v", updated, err)
	}
}

func TestCommentModerationAndErrors(t *testing.T) {
	ctx := context.Background()
	_, projects, items, workspaces, _ := newTestWorkItemHarness(domain.RoleContributor)
	repo := &fakeComments{byID: map[domain.CommentID]domain.Comment{
		comment1UUID: {ID: comment1UUID, WorkItemID: workItem1UUID, ProjectID: projectUUID, AuthorID: contribActor.UserID, Body: "Hi"},
	}}
	svc := NewCommentService(projects, items, repo, workspaces)

	if _, err := svc.UpdateComment(ctx, domain.Actor{UserID: "u-other"}, string(workItem1UUID), string(comment1UUID), "Hack"); !errors.Is(err, domain.ErrForbidden) {
		t.Errorf("other contributor edit = %v; want ErrForbidden", err)
	}
	if err := svc.DeleteComment(ctx, domain.Actor{UserID: "u-other"}, string(workItem1UUID), string(comment1UUID)); !errors.Is(err, domain.ErrForbidden) {
		t.Errorf("other contributor delete = %v; want ErrForbidden", err)
	}
	workspaces.access.Role = domain.RoleOwner
	if err := svc.DeleteComment(ctx, ownerActor, string(workItem1UUID), string(comment1UUID)); err != nil || repo.deletedID != comment1UUID {
		t.Fatalf("owner DeleteComment = %v", err)
	}
	workspaces.access.Role = domain.RoleViewer
	if _, err := svc.CreateComment(ctx, contribActor, string(workItem1UUID), "No"); !errors.Is(err, domain.ErrForbidden) {
		t.Errorf("viewer create = %v; want ErrForbidden", err)
	}
	workspaces.access.Role = domain.RoleContributor
	workspaces.access.Archived = true
	if _, err := svc.CreateComment(ctx, contribActor, string(workItem1UUID), "No"); !errors.Is(err, domain.ErrProjectReadOnly) {
		t.Errorf("archived create = %v; want ErrProjectReadOnly", err)
	}
}
