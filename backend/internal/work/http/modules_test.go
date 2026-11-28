package workhttp

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/elyosemite/openboard/backend/internal/work/application"
	"github.com/elyosemite/openboard/backend/internal/work/domain"
)

type fakeModuleService struct {
	err     error
	mod     domain.Module
	modules []domain.Module
}

func (f *fakeModuleService) ListModules(_ context.Context, _ domain.Actor, _ string) ([]domain.Module, error) {
	return f.modules, f.err
}
func (f *fakeModuleService) GetModule(_ context.Context, _ domain.Actor, _, _ string) (domain.Module, error) {
	return f.mod, f.err
}
func (f *fakeModuleService) CreateModule(_ context.Context, _ domain.Actor, _ application.CreateModuleInput) (domain.Module, error) {
	return f.mod, f.err
}
func (f *fakeModuleService) UpdateModule(_ context.Context, _ domain.Actor, _ application.UpdateModuleInput) (domain.Module, error) {
	return f.mod, f.err
}
func (f *fakeModuleService) DeleteModule(_ context.Context, _ domain.Actor, _, _ string) error {
	return f.err
}

func TestModuleHandlers(t *testing.T) {
	m := domain.Module{
		ID: "m1", ProjectID: "p1", Name: "Billing", Status: domain.ModuleStatusPlanned,
		CreatedAt: t0, UpdatedAt: t0,
	}
	svc := &fakeModuleService{mod: m, modules: []domain.Module{m}}
	mux := http.NewServeMux()
	NewModuleHandler(svc, fakeAuth(false), slog.New(slog.NewTextHandler(io.Discard, nil))).Register(mux)

	cases := []struct {
		method, path, body string
		want               int
	}{
		{http.MethodGet, "/api/v1/projects/p1/modules", "", http.StatusOK},
		{http.MethodPost, "/api/v1/projects/p1/modules", `{"name":"Billing"}`, http.StatusCreated},
		{http.MethodGet, "/api/v1/projects/p1/modules/m1", "", http.StatusOK},
		{http.MethodPatch, "/api/v1/projects/p1/modules/m1", `{"status":"in_progress"}`, http.StatusOK},
		{http.MethodDelete, "/api/v1/projects/p1/modules/m1", "", http.StatusNoContent},
	}
	for _, tc := range cases {
		r := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
		if tc.body != "" {
			r.Header.Set("Content-Type", "application/json")
		}
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, r)
		if rec.Code != tc.want {
			t.Errorf("%s %s = %d; want %d", tc.method, tc.path, rec.Code, tc.want)
		}
	}
}
