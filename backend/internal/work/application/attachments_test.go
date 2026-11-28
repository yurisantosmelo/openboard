package application

import (
	"bytes"
	"context"
	"errors"
	"io"
	"testing"

	"github.com/elyosemite/openboard/backend/internal/work/domain"
)

const attachment1UUID = domain.AttachmentID("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaa1")

type fakeAttachments struct {
	byID map[domain.AttachmentID]domain.Attachment
	err  error
}

func (f *fakeAttachments) List(_ context.Context, _ domain.WorkItemID) ([]domain.Attachment, error) {
	if f.err != nil {
		return nil, f.err
	}
	out := make([]domain.Attachment, 0, len(f.byID))
	for _, a := range f.byID {
		out = append(out, a)
	}
	return out, nil
}

func (f *fakeAttachments) Find(_ context.Context, _ domain.WorkItemID, id domain.AttachmentID) (domain.Attachment, error) {
	if f.err != nil {
		return domain.Attachment{}, f.err
	}
	if a, ok := f.byID[id]; ok {
		return a, nil
	}
	return domain.Attachment{}, domain.ErrAttachmentNotFound
}

func (f *fakeAttachments) Create(_ context.Context, in NewAttachment) (domain.Attachment, error) {
	if f.err != nil {
		return domain.Attachment{}, f.err
	}
	a := domain.Attachment{
		ID: attachment1UUID, OrganizationID: in.OrganizationID, ProjectID: in.ProjectID,
		WorkItemID: in.WorkItemID, UploadedBy: in.UploadedBy, Filename: in.Filename,
		ContentType: in.ContentType, SizeBytes: in.SizeBytes, StorageKey: in.StorageKey,
	}
	f.byID[a.ID] = a
	return a, nil
}

func (f *fakeAttachments) Delete(_ context.Context, _ domain.WorkItemID, id domain.AttachmentID) error {
	if f.err != nil {
		return f.err
	}
	delete(f.byID, id)
	return nil
}

type fakeAttachmentStore struct {
	blobs map[string][]byte
	err   error
}

func (s *fakeAttachmentStore) Put(_ context.Context, key string, r io.Reader, maxBytes int64) (int64, error) {
	if s.err != nil {
		return 0, s.err
	}
	data, err := io.ReadAll(io.LimitReader(r, maxBytes+1))
	if err != nil {
		return 0, err
	}
	if int64(len(data)) > maxBytes {
		return 0, domain.ErrAttachmentTooLarge
	}
	s.blobs[key] = data
	return int64(len(data)), nil
}

func (s *fakeAttachmentStore) Open(_ context.Context, key string) (io.ReadCloser, error) {
	data, ok := s.blobs[key]
	if !ok {
		return nil, domain.ErrAttachmentNotFound
	}
	return io.NopCloser(bytes.NewReader(data)), nil
}

func (s *fakeAttachmentStore) Delete(_ context.Context, key string) error {
	delete(s.blobs, key)
	return nil
}

func TestAttachmentUploadDownloadAndDelete(t *testing.T) {
	ctx := context.Background()
	_, projects, items, workspaces, _ := newTestWorkItemHarness(domain.RoleContributor)
	repo := &fakeAttachments{byID: map[domain.AttachmentID]domain.Attachment{}}
	store := &fakeAttachmentStore{blobs: map[string][]byte{}}
	svc := NewAttachmentService(projects, items, repo, store, workspaces)

	att, err := svc.UploadAttachment(ctx, contribActor, UploadAttachmentInput{
		WorkItemID: string(workItem1UUID), Filename: "spec.txt", ContentType: "text/plain", Content: bytes.NewReader([]byte("spec")),
	})
	if err != nil || att.SizeBytes != 4 || att.Filename != "spec.txt" {
		t.Fatalf("UploadAttachment = %+v, %v", att, err)
	}
	meta, rc, err := svc.OpenAttachment(ctx, contribActor, string(workItem1UUID), string(att.ID))
	if err != nil || meta.ID != att.ID {
		t.Fatalf("OpenAttachment = %+v, %v", meta, err)
	}
	body, _ := io.ReadAll(rc)
	_ = rc.Close()
	if string(body) != "spec" {
		t.Fatalf("downloaded = %q", body)
	}
	if err := svc.DeleteAttachment(ctx, domain.Actor{UserID: "u-other"}, string(workItem1UUID), string(att.ID)); !errors.Is(err, domain.ErrForbidden) {
		t.Errorf("other contributor delete = %v; want ErrForbidden", err)
	}
	if err := svc.DeleteAttachment(ctx, contribActor, string(workItem1UUID), string(att.ID)); err != nil {
		t.Fatalf("DeleteAttachment: %v", err)
	}
}

func TestAttachmentEmptyAndRollbackOnRepoError(t *testing.T) {
	ctx := context.Background()
	_, projects, items, workspaces, _ := newTestWorkItemHarness(domain.RoleContributor)
	repo := &fakeAttachments{byID: map[domain.AttachmentID]domain.Attachment{}}
	store := &fakeAttachmentStore{blobs: map[string][]byte{}}
	svc := NewAttachmentService(projects, items, repo, store, workspaces)

	if _, err := svc.UploadAttachment(ctx, contribActor, UploadAttachmentInput{
		WorkItemID: string(workItem1UUID), Filename: "empty.txt", Content: bytes.NewReader(nil),
	}); !errors.Is(err, domain.ErrAttachmentEmpty) {
		t.Errorf("empty upload = %v; want ErrAttachmentEmpty", err)
	}
	repo.err = errBoom
	if _, err := svc.UploadAttachment(ctx, contribActor, UploadAttachmentInput{
		WorkItemID: string(workItem1UUID), Filename: "a.txt", Content: bytes.NewReader([]byte("ok")),
	}); !errors.Is(err, errBoom) {
		t.Errorf("repo error = %v; want errBoom", err)
	}
	if len(store.blobs) != 0 {
		t.Errorf("orphaned blob left in store: %+v", store.blobs)
	}
}

func TestAttachmentListAndAccessErrors(t *testing.T) {
	ctx := context.Background()
	_, projects, items, workspaces, _ := newTestWorkItemHarness(domain.RoleViewer)
	repo := &fakeAttachments{byID: map[domain.AttachmentID]domain.Attachment{
		attachment1UUID: {ID: attachment1UUID, WorkItemID: workItem1UUID, UploadedBy: contribActor.UserID, StorageKey: "k1"},
	}}
	store := &fakeAttachmentStore{blobs: map[string][]byte{"k1": []byte("hi")}}
	svc := NewAttachmentService(projects, items, repo, store, workspaces)

	if list, err := svc.ListAttachments(ctx, contribActor, string(workItem1UUID)); err != nil || len(list) != 1 {
		t.Fatalf("ListAttachments = %+v, %v", list, err)
	}
	if _, err := svc.UploadAttachment(ctx, contribActor, UploadAttachmentInput{
		WorkItemID: string(workItem1UUID), Filename: "x.txt", Content: bytes.NewReader([]byte("x")),
	}); !errors.Is(err, domain.ErrForbidden) {
		t.Errorf("viewer upload = %v; want ErrForbidden", err)
	}
	workspaces.access.Role = domain.RoleContributor
	workspaces.access.Archived = true
	if err := svc.DeleteAttachment(ctx, contribActor, string(workItem1UUID), string(attachment1UUID)); !errors.Is(err, domain.ErrProjectReadOnly) {
		t.Errorf("archived delete = %v; want ErrProjectReadOnly", err)
	}
	workspaces.access.Archived = false
	workspaces.err = domain.ErrWorkspaceNotFound
	if _, err := svc.ListAttachments(ctx, contribActor, string(workItem1UUID)); !errors.Is(err, domain.ErrWorkItemNotFound) {
		t.Errorf("hidden list = %v; want ErrWorkItemNotFound", err)
	}
}
