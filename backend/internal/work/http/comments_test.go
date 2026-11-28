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

type fakeCommentService struct {
	err      error
	comment  domain.Comment
	comments []domain.Comment
	total    int
}

func (f *fakeCommentService) ListComments(_ context.Context, _ domain.Actor, _ string, _ application.PageRequest) ([]domain.Comment, int, error) {
	return f.comments, f.total, f.err
}
func (f *fakeCommentService) CreateComment(_ context.Context, _ domain.Actor, _, _ string) (domain.Comment, error) {
	return f.comment, f.err
}
func (f *fakeCommentService) UpdateComment(_ context.Context, _ domain.Actor, _, _, _ string) (domain.Comment, error) {
	return f.comment, f.err
}
func (f *fakeCommentService) DeleteComment(_ context.Context, _ domain.Actor, _, _ string) error {
	return f.err
}

func TestCommentHandlers(t *testing.T) {
	c := domain.Comment{
		ID: "c1", WorkItemID: "wi1", ProjectID: "p1", AuthorID: "u1",
		AuthorUsername: "alice", AuthorName: "Alice", Body: "Hello", CreatedAt: t0, UpdatedAt: t0,
	}
	svc := &fakeCommentService{comment: c, comments: []domain.Comment{c}, total: 1}
	mux := http.NewServeMux()
	NewCommentHandler(svc, fakeAuth(false), slog.New(slog.NewTextHandler(io.Discard, nil))).Register(mux)

	cases := []struct {
		method, path, body string
		want               int
	}{
		{http.MethodGet, "/api/v1/work-items/wi1/comments?page=1&page_size=20", "", http.StatusOK},
		{http.MethodPost, "/api/v1/work-items/wi1/comments", `{"body":"Hello"}`, http.StatusCreated},
		{http.MethodPatch, "/api/v1/work-items/wi1/comments/c1", `{"body":"Updated"}`, http.StatusOK},
		{http.MethodDelete, "/api/v1/work-items/wi1/comments/c1", "", http.StatusNoContent},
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
