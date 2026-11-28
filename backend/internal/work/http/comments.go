package workhttp

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/elyosemite/openboard/backend/internal/platform/httpx"
	"github.com/elyosemite/openboard/backend/internal/work/application"
	"github.com/elyosemite/openboard/backend/internal/work/domain"
)

// CommentService is the Work Item Comments portion of Work Management.
type CommentService interface {
	ListComments(ctx context.Context, actor domain.Actor, rawWorkItemID string, page application.PageRequest) ([]domain.Comment, int, error)
	CreateComment(ctx context.Context, actor domain.Actor, rawWorkItemID, rawBody string) (domain.Comment, error)
	UpdateComment(ctx context.Context, actor domain.Actor, rawWorkItemID, rawCommentID, rawBody string) (domain.Comment, error)
	DeleteComment(ctx context.Context, actor domain.Actor, rawWorkItemID, rawCommentID string) error
}

// CommentHandler serves Work Item Comment endpoints.
type CommentHandler struct {
	svc    CommentService
	auth   Auth
	logger *slog.Logger
}

// NewCommentHandler builds a CommentHandler.
func NewCommentHandler(svc CommentService, auth Auth, logger *slog.Logger) *CommentHandler {
	return &CommentHandler{svc: svc, auth: auth, logger: logger}
}

// Register adds Work Item Comment routes to mux.
func (h *CommentHandler) Register(mux *http.ServeMux) {
	httpx.RouteMethods(mux, h.logger, "/api/v1/work-items/{work_item_id}/comments", map[string]httpx.HandlerFunc{
		http.MethodGet:  h.auth.Authenticated(h.list),
		http.MethodPost: h.auth.Authenticated(h.create),
	})
	httpx.RouteMethods(mux, h.logger, "/api/v1/work-items/{work_item_id}/comments/{comment_id}", map[string]httpx.HandlerFunc{
		http.MethodPatch:  h.auth.Authenticated(h.update),
		http.MethodDelete: h.auth.Authenticated(h.delete),
	})
}

type commentResponse struct {
	ID             domain.CommentID  `json:"id"`
	WorkItemID     domain.WorkItemID `json:"work_item_id"`
	ProjectID      domain.ProjectID  `json:"project_id"`
	AuthorID       domain.UserID     `json:"author_id"`
	AuthorUsername string            `json:"author_username"`
	AuthorName     string            `json:"author_name"`
	Body           string            `json:"body"`
	CreatedAt      time.Time         `json:"created_at"`
	UpdatedAt      time.Time         `json:"updated_at"`
}

func toCommentResponse(c domain.Comment) commentResponse {
	return commentResponse{
		ID: c.ID, WorkItemID: c.WorkItemID, ProjectID: c.ProjectID,
		AuthorID: c.AuthorID, AuthorUsername: c.AuthorUsername, AuthorName: c.AuthorName,
		Body: c.Body, CreatedAt: c.CreatedAt, UpdatedAt: c.UpdatedAt,
	}
}

func (h *CommentHandler) list(w http.ResponseWriter, r *http.Request) error {
	q, err := httpx.ParsePageQuery(r)
	if err != nil {
		return err
	}
	comments, total, err := h.svc.ListComments(r.Context(), h.auth.Actor(r.Context()),
		r.PathValue("work_item_id"), application.PageRequest{Limit: q.PageSize, Offset: q.Offset()})
	if err != nil {
		return mapError(err)
	}
	out := make([]commentResponse, 0, len(comments))
	for _, c := range comments {
		out = append(out, toCommentResponse(c))
	}
	return httpx.WriteJSON(w, http.StatusOK, httpx.NewPageResponse(out, q, total))
}

type commentBodyRequest struct {
	Body string `json:"body"`
}

func (h *CommentHandler) create(w http.ResponseWriter, r *http.Request) error {
	var req commentBodyRequest
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		return err
	}
	c, err := h.svc.CreateComment(r.Context(), h.auth.Actor(r.Context()), r.PathValue("work_item_id"), req.Body)
	if err != nil {
		return mapError(err)
	}
	return httpx.WriteJSON(w, http.StatusCreated, toCommentResponse(c))
}

func (h *CommentHandler) update(w http.ResponseWriter, r *http.Request) error {
	var req commentBodyRequest
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		return err
	}
	c, err := h.svc.UpdateComment(r.Context(), h.auth.Actor(r.Context()),
		r.PathValue("work_item_id"), r.PathValue("comment_id"), req.Body)
	if err != nil {
		return mapError(err)
	}
	return httpx.WriteJSON(w, http.StatusOK, toCommentResponse(c))
}

func (h *CommentHandler) delete(w http.ResponseWriter, r *http.Request) error {
	if err := h.svc.DeleteComment(r.Context(), h.auth.Actor(r.Context()),
		r.PathValue("work_item_id"), r.PathValue("comment_id")); err != nil {
		return mapError(err)
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}
