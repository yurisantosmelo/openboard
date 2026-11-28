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

// ModuleService is the Project Modules portion of Work Management.
type ModuleService interface {
	ListModules(ctx context.Context, actor domain.Actor, rawProjectID string) ([]domain.Module, error)
	GetModule(ctx context.Context, actor domain.Actor, rawProjectID, rawModuleID string) (domain.Module, error)
	CreateModule(ctx context.Context, actor domain.Actor, in application.CreateModuleInput) (domain.Module, error)
	UpdateModule(ctx context.Context, actor domain.Actor, in application.UpdateModuleInput) (domain.Module, error)
	DeleteModule(ctx context.Context, actor domain.Actor, rawProjectID, rawModuleID string) error
}

// ModuleHandler serves Project Module HTTP endpoints.
type ModuleHandler struct {
	svc    ModuleService
	auth   Auth
	logger *slog.Logger
}

// NewModuleHandler builds a ModuleHandler.
func NewModuleHandler(svc ModuleService, auth Auth, logger *slog.Logger) *ModuleHandler {
	return &ModuleHandler{svc: svc, auth: auth, logger: logger}
}

// Register adds Project Module routes to mux.
func (h *ModuleHandler) Register(mux *http.ServeMux) {
	httpx.RouteMethods(mux, h.logger, "/api/v1/projects/{project_id}/modules", map[string]httpx.HandlerFunc{
		http.MethodGet:  h.auth.Authenticated(h.list),
		http.MethodPost: h.auth.Authenticated(h.create),
	})
	httpx.RouteMethods(mux, h.logger, "/api/v1/projects/{project_id}/modules/{module_id}", map[string]httpx.HandlerFunc{
		http.MethodGet:    h.auth.Authenticated(h.get),
		http.MethodPatch:  h.auth.Authenticated(h.update),
		http.MethodDelete: h.auth.Authenticated(h.delete),
	})
}

type moduleResponse struct {
	ID          domain.ModuleID     `json:"id"`
	ProjectID   domain.ProjectID    `json:"project_id"`
	Name        string              `json:"name"`
	Description string              `json:"description"`
	Status      domain.ModuleStatus `json:"status"`
	StartDate   *string             `json:"start_date"`
	TargetDate  *string             `json:"target_date"`
	CreatedAt   time.Time           `json:"created_at"`
	UpdatedAt   time.Time           `json:"updated_at"`
}

func toModuleResponse(m domain.Module) moduleResponse {
	return moduleResponse{
		ID:          m.ID,
		ProjectID:   m.ProjectID,
		Name:        m.Name,
		Description: m.Description,
		Status:      m.Status,
		StartDate:   domain.FormatOptionalDate(m.StartDate),
		TargetDate:  domain.FormatOptionalDate(m.TargetDate),
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
	}
}

func (h *ModuleHandler) list(w http.ResponseWriter, r *http.Request) error {
	modules, err := h.svc.ListModules(r.Context(), h.auth.Actor(r.Context()), r.PathValue("project_id"))
	if err != nil {
		return mapError(err)
	}
	out := make([]moduleResponse, 0, len(modules))
	for _, m := range modules {
		out = append(out, toModuleResponse(m))
	}
	return httpx.WriteJSON(w, http.StatusOK, listResponse[moduleResponse]{Items: out})
}

func (h *ModuleHandler) get(w http.ResponseWriter, r *http.Request) error {
	m, err := h.svc.GetModule(r.Context(), h.auth.Actor(r.Context()), r.PathValue("project_id"), r.PathValue("module_id"))
	if err != nil {
		return mapError(err)
	}
	return httpx.WriteJSON(w, http.StatusOK, toModuleResponse(m))
}

type createModuleRequest struct {
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Status      string  `json:"status"`
	StartDate   *string `json:"start_date"`
	TargetDate  *string `json:"target_date"`
}

func (h *ModuleHandler) create(w http.ResponseWriter, r *http.Request) error {
	var req createModuleRequest
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		return err
	}
	m, err := h.svc.CreateModule(r.Context(), h.auth.Actor(r.Context()), application.CreateModuleInput{
		ProjectID:   r.PathValue("project_id"),
		Name:        req.Name,
		Description: req.Description,
		Status:      req.Status,
		StartDate:   req.StartDate,
		TargetDate:  req.TargetDate,
	})
	if err != nil {
		return mapError(err)
	}
	return httpx.WriteJSON(w, http.StatusCreated, toModuleResponse(m))
}

type updateModuleRequest struct {
	Name        *string               `json:"name"`
	Description *string               `json:"description"`
	Status      *string               `json:"status"`
	StartDate   nullableField[string] `json:"start_date"`
	TargetDate  nullableField[string] `json:"target_date"`
}

func (h *ModuleHandler) update(w http.ResponseWriter, r *http.Request) error {
	var req updateModuleRequest
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		return err
	}
	m, err := h.svc.UpdateModule(r.Context(), h.auth.Actor(r.Context()), application.UpdateModuleInput{
		ProjectID:   r.PathValue("project_id"),
		ModuleID:    r.PathValue("module_id"),
		Name:        req.Name,
		Description: req.Description,
		Status:      req.Status,
		StartDate:   req.StartDate.optional(),
		TargetDate:  req.TargetDate.optional(),
	})
	if err != nil {
		return mapError(err)
	}
	return httpx.WriteJSON(w, http.StatusOK, toModuleResponse(m))
}

func (h *ModuleHandler) delete(w http.ResponseWriter, r *http.Request) error {
	if err := h.svc.DeleteModule(r.Context(), h.auth.Actor(r.Context()), r.PathValue("project_id"), r.PathValue("module_id")); err != nil {
		return mapError(err)
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}
