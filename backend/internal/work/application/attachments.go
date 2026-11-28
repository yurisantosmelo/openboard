package application

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"

	"github.com/elyosemite/openboard/backend/internal/work/domain"
)

// NewAttachment holds validated metadata to store a Work Item Attachment row.
type NewAttachment struct {
	OrganizationID domain.OrganizationID
	ProjectID      domain.ProjectID
	WorkItemID     domain.WorkItemID
	UploadedBy     domain.UserID
	Filename       string
	ContentType    string
	SizeBytes      int64
	StorageKey     string
}

// AttachmentRepository stores Work Item Attachment metadata.
type AttachmentRepository interface {
	List(ctx context.Context, workItemID domain.WorkItemID) ([]domain.Attachment, error)
	Find(ctx context.Context, workItemID domain.WorkItemID, id domain.AttachmentID) (domain.Attachment, error)
	Create(ctx context.Context, in NewAttachment) (domain.Attachment, error)
	Delete(ctx context.Context, workItemID domain.WorkItemID, id domain.AttachmentID) error
}

// AttachmentStore stores raw attachment bytes outside the database.
type AttachmentStore interface {
	Put(ctx context.Context, key string, r io.Reader, maxBytes int64) (int64, error)
	Open(ctx context.Context, key string) (io.ReadCloser, error)
	Delete(ctx context.Context, key string) error
}

// UploadAttachmentInput is the raw request to attach a file to a Work Item.
type UploadAttachmentInput struct {
	WorkItemID  string
	Filename    string
	ContentType string
	Content     io.Reader
}

// AttachmentService runs Work Item Attachment use cases.
type AttachmentService struct {
	projects   ProjectRepository
	items      WorkItemRepository
	repo       AttachmentRepository
	store      AttachmentStore
	workspaces WorkspaceAccessChecker
}

// NewAttachmentService builds an AttachmentService.
func NewAttachmentService(
	projects ProjectRepository,
	items WorkItemRepository,
	repo AttachmentRepository,
	store AttachmentStore,
	workspaces WorkspaceAccessChecker,
) *AttachmentService {
	return &AttachmentService{
		projects: projects, items: items, repo: repo, store: store, workspaces: workspaces,
	}
}

// ListAttachments returns metadata for every Attachment on a Work Item.
func (s *AttachmentService) ListAttachments(ctx context.Context, actor domain.Actor, rawWorkItemID string) ([]domain.Attachment, error) {
	item, _, err := s.workItemWithAccess(ctx, actor, rawWorkItemID)
	if err != nil {
		return nil, err
	}
	return s.repo.List(ctx, item.ID)
}

// UploadAttachment stores a file on disk and records its metadata on the Work Item.
func (s *AttachmentService) UploadAttachment(ctx context.Context, actor domain.Actor, in UploadAttachmentInput) (domain.Attachment, error) {
	item, project, err := s.workItemWithAccess(ctx, actor, in.WorkItemID)
	if err != nil {
		return domain.Attachment{}, err
	}
	if !project.ViewerRole.CanWriteWorkItems() {
		return domain.Attachment{}, domain.ErrForbidden
	}
	if project.IsReadOnly() {
		return domain.Attachment{}, domain.ErrProjectReadOnly
	}
	filename, err := domain.SanitizeFilename(in.Filename)
	if err != nil {
		return domain.Attachment{}, err
	}
	key, err := newStorageKey(item.OrganizationID)
	if err != nil {
		return domain.Attachment{}, err
	}
	size, err := s.store.Put(ctx, key, in.Content, domain.MaxAttachmentBytes)
	if err != nil {
		return domain.Attachment{}, err
	}
	if size == 0 {
		_ = s.store.Delete(ctx, key)
		return domain.Attachment{}, domain.ErrAttachmentEmpty
	}
	created, err := s.repo.Create(ctx, NewAttachment{
		OrganizationID: item.OrganizationID,
		ProjectID:      item.ProjectID,
		WorkItemID:     item.ID,
		UploadedBy:     actor.UserID,
		Filename:       filename,
		ContentType:    domain.NormalizeContentType(in.ContentType),
		SizeBytes:      size,
		StorageKey:     key,
	})
	if err != nil {
		_ = s.store.Delete(ctx, key)
		return domain.Attachment{}, err
	}
	return created, nil
}

// OpenAttachment returns the metadata and readable content stream of an Attachment.
func (s *AttachmentService) OpenAttachment(ctx context.Context, actor domain.Actor, rawWorkItemID, rawAttachmentID string) (domain.Attachment, io.ReadCloser, error) {
	item, _, err := s.workItemWithAccess(ctx, actor, rawWorkItemID)
	if err != nil {
		return domain.Attachment{}, nil, err
	}
	attID, err := domain.ParseAttachmentID(rawAttachmentID)
	if err != nil {
		return domain.Attachment{}, nil, err
	}
	att, err := s.repo.Find(ctx, item.ID, attID)
	if err != nil {
		return domain.Attachment{}, nil, err
	}
	rc, err := s.store.Open(ctx, att.StorageKey)
	if err != nil {
		return domain.Attachment{}, nil, err
	}
	return att, rc, nil
}

// DeleteAttachment removes an Attachment's metadata and stored file.
func (s *AttachmentService) DeleteAttachment(ctx context.Context, actor domain.Actor, rawWorkItemID, rawAttachmentID string) error {
	item, project, err := s.workItemWithAccess(ctx, actor, rawWorkItemID)
	if err != nil {
		return err
	}
	if project.IsReadOnly() {
		return domain.ErrProjectReadOnly
	}
	attID, err := domain.ParseAttachmentID(rawAttachmentID)
	if err != nil {
		return err
	}
	att, err := s.repo.Find(ctx, item.ID, attID)
	if err != nil {
		return err
	}
	if !domain.CanDeleteAttachment(att, actor, project.ViewerRole) {
		return domain.ErrForbidden
	}
	if err := s.repo.Delete(ctx, item.ID, attID); err != nil {
		return err
	}
	return s.store.Delete(ctx, att.StorageKey)
}

func (s *AttachmentService) workItemWithAccess(ctx context.Context, actor domain.Actor, rawWorkItemID string) (domain.WorkItem, domain.Project, error) {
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

func newStorageKey(orgID domain.OrganizationID) (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("generate storage key: %w", err)
	}
	return string(orgID) + "/" + hex.EncodeToString(b[:]), nil
}
