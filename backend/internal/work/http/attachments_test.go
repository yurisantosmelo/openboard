package workhttp

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/elyosemite/openboard/backend/internal/work/application"
	"github.com/elyosemite/openboard/backend/internal/work/domain"
)

type fakeAttachmentService struct {
	err  error
	att  domain.Attachment
	atts []domain.Attachment
	data []byte
}

func (f *fakeAttachmentService) ListAttachments(_ context.Context, _ domain.Actor, _ string) ([]domain.Attachment, error) {
	return f.atts, f.err
}
func (f *fakeAttachmentService) UploadAttachment(_ context.Context, _ domain.Actor, _ application.UploadAttachmentInput) (domain.Attachment, error) {
	return f.att, f.err
}
func (f *fakeAttachmentService) OpenAttachment(_ context.Context, _ domain.Actor, _, _ string) (domain.Attachment, io.ReadCloser, error) {
	if f.err != nil {
		return domain.Attachment{}, nil, f.err
	}
	return f.att, io.NopCloser(bytes.NewReader(f.data)), nil
}
func (f *fakeAttachmentService) DeleteAttachment(_ context.Context, _ domain.Actor, _, _ string) error {
	return f.err
}

func TestAttachmentHandlers(t *testing.T) {
	att := domain.Attachment{
		ID: "a1", WorkItemID: "wi1", ProjectID: "p1", UploadedBy: "u1",
		UploaderUsername: "alice", UploaderName: "Alice", Filename: "doc.txt",
		ContentType: "text/plain", SizeBytes: 4, CreatedAt: t0,
	}
	svc := &fakeAttachmentService{att: att, atts: []domain.Attachment{att}, data: []byte("body")}
	mux := http.NewServeMux()
	NewAttachmentHandler(svc, fakeAuth(false), slog.New(slog.NewTextHandler(io.Discard, nil))).Register(mux)

	// List
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/work-items/wi1/attachments", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("list = %d", rec.Code)
	}

	// Upload multipart
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, _ := mw.CreateFormFile("file", "doc.txt")
	_, _ = fw.Write([]byte("body"))
	_ = mw.Close()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/work-items/wi1/attachments", &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("upload = %d", rec.Code)
	}

	// Download
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/work-items/wi1/attachments/a1/content", nil))
	if rec.Code != http.StatusOK || rec.Body.String() != "body" || rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("download = %d body=%q", rec.Code, rec.Body.String())
	}

	// Delete
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/api/v1/work-items/wi1/attachments/a1", nil))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("delete = %d", rec.Code)
	}
}
