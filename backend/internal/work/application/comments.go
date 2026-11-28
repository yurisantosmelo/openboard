package application

import (
	"context"
	"errors"

	"github.com/elyosemite/openboard/backend/internal/work/domain"
)

// NewComment holds validated fields to insert a Work Item Comment.
type NewComment struct {
	WorkItemID domain.WorkItemID
	ProjectID  domain.ProjectID
	AuthorID   domain.UserID
	Body       string
}

// CommentRepository stores Work Item Comments.
type CommentRepository interface {
	List(ctx context.Context, workItemID domain.WorkItemID, page PageRequest) ([]domain.Comment, int, error)
	Find(ctx context.Context, workItemID domain.WorkItemID, id domain.CommentID) (domain.Comment, error)
	Create(ctx context.Context, in NewComment) (domain.Comment, error)
	Update(ctx context.Context, workItemID domain.WorkItemID, id domain.CommentID, body string) (domain.Comment, error)
	Delete(ctx context.Context, workItemID domain.WorkItemID, id domain.CommentID) error
}

// CommentService runs Work Item Comment use cases.
type CommentService struct {
	projects   ProjectRepository
	items      WorkItemRepository
	comments   CommentRepository
	workspaces WorkspaceAccessChecker
}

// NewCommentService builds a CommentService.
func NewCommentService(
	projects ProjectRepository,
	items WorkItemRepository,
	comments CommentRepository,
	workspaces WorkspaceAccessChecker,
) *CommentService {
	return &CommentService{projects: projects, items: items, comments: comments, workspaces: workspaces}
}

// ListComments returns one chronologically ordered page of Comments on a Work Item.
func (s *CommentService) ListComments(ctx context.Context, actor domain.Actor, rawWorkItemID string, page PageRequest) ([]domain.Comment, int, error) {
	item, _, err := s.workItemWithAccess(ctx, actor, rawWorkItemID)
	if err != nil {
		return nil, 0, err
	}
	return s.comments.List(ctx, item.ID, page)
}

// CreateComment posts a new Comment on a Work Item.
func (s *CommentService) CreateComment(ctx context.Context, actor domain.Actor, rawWorkItemID, rawBody string) (domain.Comment, error) {
	item, project, err := s.workItemWithAccess(ctx, actor, rawWorkItemID)
	if err != nil {
		return domain.Comment{}, err
	}
	if !project.ViewerRole.CanWriteWorkItems() {
		return domain.Comment{}, domain.ErrForbidden
	}
	if project.IsReadOnly() {
		return domain.Comment{}, domain.ErrProjectReadOnly
	}
	body, err := domain.ParseCommentBody(rawBody)
	if err != nil {
		return domain.Comment{}, err
	}
	return s.comments.Create(ctx, NewComment{
		WorkItemID: item.ID,
		ProjectID:  item.ProjectID,
		AuthorID:   actor.UserID,
		Body:       body,
	})
}

// UpdateComment edits a Comment's body; allowed for the author or a Workspace Owner.
func (s *CommentService) UpdateComment(ctx context.Context, actor domain.Actor, rawWorkItemID, rawCommentID, rawBody string) (domain.Comment, error) {
	item, project, err := s.workItemWithAccess(ctx, actor, rawWorkItemID)
	if err != nil {
		return domain.Comment{}, err
	}
	if project.IsReadOnly() {
		return domain.Comment{}, domain.ErrProjectReadOnly
	}
	commentID, err := domain.ParseCommentID(rawCommentID)
	if err != nil {
		return domain.Comment{}, err
	}
	current, err := s.comments.Find(ctx, item.ID, commentID)
	if err != nil {
		return domain.Comment{}, err
	}
	if !domain.CanManageComment(current, actor, project.ViewerRole) {
		return domain.Comment{}, domain.ErrForbidden
	}
	body, err := domain.ParseCommentBody(rawBody)
	if err != nil {
		return domain.Comment{}, err
	}
	return s.comments.Update(ctx, item.ID, commentID, body)
}

// DeleteComment removes a Comment; allowed for the author or a Workspace Owner.
func (s *CommentService) DeleteComment(ctx context.Context, actor domain.Actor, rawWorkItemID, rawCommentID string) error {
	item, project, err := s.workItemWithAccess(ctx, actor, rawWorkItemID)
	if err != nil {
		return err
	}
	if project.IsReadOnly() {
		return domain.ErrProjectReadOnly
	}
	commentID, err := domain.ParseCommentID(rawCommentID)
	if err != nil {
		return err
	}
	current, err := s.comments.Find(ctx, item.ID, commentID)
	if err != nil {
		return err
	}
	if !domain.CanManageComment(current, actor, project.ViewerRole) {
		return domain.ErrForbidden
	}
	return s.comments.Delete(ctx, item.ID, commentID)
}

func (s *CommentService) workItemWithAccess(ctx context.Context, actor domain.Actor, rawWorkItemID string) (domain.WorkItem, domain.Project, error) {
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
