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

// LabelService is the Project Labels and Work Item tagging portion of Work Management.
type LabelService interface {
	ListLabels(ctx context.Context, actor domain.Actor, rawProjectID string) ([]domain.Label, error)
	CreateLabel(ctx context.Context, actor domain.Actor, in application.CreateLabelInput) (domain.Label, error)
	UpdateLabel(ctx context.Context, actor domain.Actor, in application.UpdateLabelInput) (domain.Label, error)
	DeleteLabel(ctx context.Context, actor domain.Actor, rawProjectID, rawLabelID string) error
	ListWorkItemLabels(ctx context.Context, actor domain.Actor, rawWorkItemID string) ([]domain.Label, error)
	AddWorkItemLabel(ctx context.Context, actor domain.Actor, rawWorkItemID, rawLabelID string) (domain.Label, error)
	RemoveWorkItemLabel(ctx context.Context, actor domain.Actor, rawWorkItemID, rawLabelID string) error
}

// LabelHandler serves Project Label and Work Item tagging HTTP endpoints.
type LabelHandler struct {
	svc    LabelService
	auth   Auth
	logger *slog.Logger
}

// NewLabelHandler builds a LabelHandler.
func NewLabelHandler(svc LabelService, auth Auth, logger *slog.Logger) *LabelHandler {
	return &LabelHandler{svc: svc, auth: auth, logger: logger}
}

// Register adds Project Label and Work Item tagging routes to mux.
func (h *LabelHandler) Register(mux *http.ServeMux) {
	httpx.RouteMethods(mux, h.logger, "/api/v1/projects/{project_id}/labels", map[string]httpx.HandlerFunc{
		http.MethodGet:  h.auth.Authenticated(h.list),
		http.MethodPost: h.auth.Authenticated(h.create),
	})
	httpx.RouteMethods(mux, h.logger, "/api/v1/projects/{project_id}/labels/{label_id}", map[string]httpx.HandlerFunc{
		http.MethodPatch:  h.auth.Authenticated(h.update),
		http.MethodDelete: h.auth.Authenticated(h.delete),
	})
	httpx.RouteMethods(mux, h.logger, "/api/v1/work-items/{work_item_id}/labels", map[string]httpx.HandlerFunc{
		http.MethodGet:  h.auth.Authenticated(h.listForWorkItem),
		http.MethodPost: h.auth.Authenticated(h.attach),
	})
	httpx.Route(mux, h.logger, http.MethodDelete, "/api/v1/work-items/{work_item_id}/labels/{label_id}",
		h.auth.Authenticated(h.detach))
}

type labelResponse struct {
	ID        domain.LabelID   `json:"id"`
	ProjectID domain.ProjectID `json:"project_id"`
	Name      string           `json:"name"`
	Color     string           `json:"color"`
	CreatedAt time.Time        `json:"created_at"`
	UpdatedAt time.Time        `json:"updated_at"`
}

func toLabelResponse(l domain.Label) labelResponse {
	return labelResponse{
		ID: l.ID, ProjectID: l.ProjectID, Name: l.Name, Color: l.Color,
		CreatedAt: l.CreatedAt, UpdatedAt: l.UpdatedAt,
	}
}

func toLabelResponses(labels []domain.Label) []labelResponse {
	out := make([]labelResponse, 0, len(labels))
	for _, l := range labels {
		out = append(out, toLabelResponse(l))
	}
	return out
}

func (h *LabelHandler) list(w http.ResponseWriter, r *http.Request) error {
	labels, err := h.svc.ListLabels(r.Context(), h.auth.Actor(r.Context()), r.PathValue("project_id"))
	if err != nil {
		return mapError(err)
	}
	return httpx.WriteJSON(w, http.StatusOK, listResponse[labelResponse]{Items: toLabelResponses(labels)})
}

type createLabelRequest struct {
	Name  string `json:"name"`
	Color string `json:"color"`
}

func (h *LabelHandler) create(w http.ResponseWriter, r *http.Request) error {
	var req createLabelRequest
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		return err
	}
	lbl, err := h.svc.CreateLabel(r.Context(), h.auth.Actor(r.Context()), application.CreateLabelInput{
		ProjectID: r.PathValue("project_id"),
		Name:      req.Name,
		Color:     req.Color,
	})
	if err != nil {
		return mapError(err)
	}
	return httpx.WriteJSON(w, http.StatusCreated, toLabelResponse(lbl))
}

type updateLabelRequest struct {
	Name  *string `json:"name"`
	Color *string `json:"color"`
}

func (h *LabelHandler) update(w http.ResponseWriter, r *http.Request) error {
	var req updateLabelRequest
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		return err
	}
	lbl, err := h.svc.UpdateLabel(r.Context(), h.auth.Actor(r.Context()), application.UpdateLabelInput{
		ProjectID: r.PathValue("project_id"),
		LabelID:   r.PathValue("label_id"),
		Name:      req.Name,
		Color:     req.Color,
	})
	if err != nil {
		return mapError(err)
	}
	return httpx.WriteJSON(w, http.StatusOK, toLabelResponse(lbl))
}

func (h *LabelHandler) delete(w http.ResponseWriter, r *http.Request) error {
	if err := h.svc.DeleteLabel(r.Context(), h.auth.Actor(r.Context()), r.PathValue("project_id"), r.PathValue("label_id")); err != nil {
		return mapError(err)
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (h *LabelHandler) listForWorkItem(w http.ResponseWriter, r *http.Request) error {
	labels, err := h.svc.ListWorkItemLabels(r.Context(), h.auth.Actor(r.Context()), r.PathValue("work_item_id"))
	if err != nil {
		return mapError(err)
	}
	return httpx.WriteJSON(w, http.StatusOK, listResponse[labelResponse]{Items: toLabelResponses(labels)})
}

type attachLabelRequest struct {
	LabelID string `json:"label_id"`
}

func (h *LabelHandler) attach(w http.ResponseWriter, r *http.Request) error {
	var req attachLabelRequest
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		return err
	}
	lbl, err := h.svc.AddWorkItemLabel(r.Context(), h.auth.Actor(r.Context()), r.PathValue("work_item_id"), req.LabelID)
	if err != nil {
		return mapError(err)
	}
	return httpx.WriteJSON(w, http.StatusCreated, toLabelResponse(lbl))
}

func (h *LabelHandler) detach(w http.ResponseWriter, r *http.Request) error {
	if err := h.svc.RemoveWorkItemLabel(r.Context(), h.auth.Actor(r.Context()), r.PathValue("work_item_id"), r.PathValue("label_id")); err != nil {
		return mapError(err)
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}
