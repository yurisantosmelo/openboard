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

type fakeLabelService struct {
	err    error
	label  domain.Label
	labels []domain.Label
}

func (f *fakeLabelService) ListLabels(_ context.Context, _ domain.Actor, _ string) ([]domain.Label, error) {
	return f.labels, f.err
}
func (f *fakeLabelService) CreateLabel(_ context.Context, _ domain.Actor, _ application.CreateLabelInput) (domain.Label, error) {
	return f.label, f.err
}
func (f *fakeLabelService) UpdateLabel(_ context.Context, _ domain.Actor, _ application.UpdateLabelInput) (domain.Label, error) {
	return f.label, f.err
}
func (f *fakeLabelService) DeleteLabel(_ context.Context, _ domain.Actor, _, _ string) error {
	return f.err
}
func (f *fakeLabelService) ListWorkItemLabels(_ context.Context, _ domain.Actor, _ string) ([]domain.Label, error) {
	return f.labels, f.err
}
func (f *fakeLabelService) AddWorkItemLabel(_ context.Context, _ domain.Actor, _, _ string) (domain.Label, error) {
	return f.label, f.err
}
func (f *fakeLabelService) RemoveWorkItemLabel(_ context.Context, _ domain.Actor, _, _ string) error {
	return f.err
}

func serveLabels(svc LabelService, method, path, body string) *httptest.ResponseRecorder {
	mux := http.NewServeMux()
	NewLabelHandler(svc, fakeAuth(false), slog.New(slog.NewTextHandler(io.Discard, nil))).Register(mux)
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		r.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, r)
	return rec
}

func TestLabelHandlers(t *testing.T) {
	lbl := domain.Label{ID: "l1", ProjectID: "p1", Name: "API", Color: "#2563eb", CreatedAt: t0, UpdatedAt: t0}
	svc := &fakeLabelService{label: lbl, labels: []domain.Label{lbl}}
	cases := []struct {
		method, path, body string
		want               int
	}{
		{http.MethodGet, "/api/v1/projects/p1/labels", "", http.StatusOK},
		{http.MethodPost, "/api/v1/projects/p1/labels", `{"name":"API","color":"#2563eb"}`, http.StatusCreated},
		{http.MethodPatch, "/api/v1/projects/p1/labels/l1", `{"name":"Core"}`, http.StatusOK},
		{http.MethodDelete, "/api/v1/projects/p1/labels/l1", "", http.StatusNoContent},
		{http.MethodGet, "/api/v1/work-items/wi1/labels", "", http.StatusOK},
		{http.MethodPost, "/api/v1/work-items/wi1/labels", `{"label_id":"l1"}`, http.StatusCreated},
		{http.MethodDelete, "/api/v1/work-items/wi1/labels/l1", "", http.StatusNoContent},
	}
	for _, tc := range cases {
		rec := serveLabels(svc, tc.method, tc.path, tc.body)
		if rec.Code != tc.want {
			t.Errorf("%s %s = %d; want %d", tc.method, tc.path, rec.Code, tc.want)
		}
	}
}
