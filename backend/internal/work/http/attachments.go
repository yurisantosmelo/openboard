package workhttp

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"strconv"
	"time"

	"github.com/elyosemite/openboard/backend/internal/platform/httpx"
	"github.com/elyosemite/openboard/backend/internal/work/application"
	"github.com/elyosemite/openboard/backend/internal/work/domain"
)

const (
	multipartMemoryLimit = 2 << 20
	multipartOverhead    = 1 << 20
)

// AttachmentService is the Work Item Attachments portion of Work Management.
type AttachmentService interface {
	ListAttachments(ctx context.Context, actor domain.Actor, rawWorkItemID string) ([]domain.Attachment, error)
	UploadAttachment(ctx context.Context, actor domain.Actor, in application.UploadAttachmentInput) (domain.Attachment, error)
	OpenAttachment(ctx context.Context, actor domain.Actor, rawWorkItemID, rawAttachmentID string) (domain.Attachment, io.ReadCloser, error)
	DeleteAttachment(ctx context.Context, actor domain.Actor, rawWorkItemID, rawAttachmentID string) error
}

// AttachmentHandler serves Work Item Attachment HTTP endpoints.
type AttachmentHandler struct {
	svc    AttachmentService
	auth   Auth
	logger *slog.Logger
}

// NewAttachmentHandler builds an AttachmentHandler.
func NewAttachmentHandler(svc AttachmentService, auth Auth, logger *slog.Logger) *AttachmentHandler {
	return &AttachmentHandler{svc: svc, auth: auth, logger: logger}
}

// Register adds Work Item Attachment routes to mux.
func (h *AttachmentHandler) Register(mux *http.ServeMux) {
	httpx.RouteMethods(mux, h.logger, "/api/v1/work-items/{work_item_id}/attachments", map[string]httpx.HandlerFunc{
		http.MethodGet:  h.auth.Authenticated(h.list),
		http.MethodPost: h.auth.Authenticated(h.upload),
	})
	httpx.Route(mux, h.logger, http.MethodGet, "/api/v1/work-items/{work_item_id}/attachments/{attachment_id}/content",
		h.auth.Authenticated(h.download))
	httpx.Route(mux, h.logger, http.MethodDelete, "/api/v1/work-items/{work_item_id}/attachments/{attachment_id}",
		h.auth.Authenticated(h.delete))
}

type attachmentResponse struct {
	ID               domain.AttachmentID `json:"id"`
	WorkItemID       domain.WorkItemID   `json:"work_item_id"`
	ProjectID        domain.ProjectID    `json:"project_id"`
	UploadedBy       domain.UserID       `json:"uploaded_by"`
	UploaderUsername string              `json:"uploader_username"`
	UploaderName     string              `json:"uploader_name"`
	Filename         string              `json:"filename"`
	ContentType      string              `json:"content_type"`
	SizeBytes        int64               `json:"size_bytes"`
	CreatedAt        time.Time           `json:"created_at"`
}

func toAttachmentResponse(a domain.Attachment) attachmentResponse {
	return attachmentResponse{
		ID: a.ID, WorkItemID: a.WorkItemID, ProjectID: a.ProjectID,
		UploadedBy: a.UploadedBy, UploaderUsername: a.UploaderUsername, UploaderName: a.UploaderName,
		Filename: a.Filename, ContentType: a.ContentType, SizeBytes: a.SizeBytes, CreatedAt: a.CreatedAt,
	}
}

func (h *AttachmentHandler) list(w http.ResponseWriter, r *http.Request) error {
	atts, err := h.svc.ListAttachments(r.Context(), h.auth.Actor(r.Context()), r.PathValue("work_item_id"))
	if err != nil {
		return mapError(err)
	}
	out := make([]attachmentResponse, 0, len(atts))
	for _, a := range atts {
		out = append(out, toAttachmentResponse(a))
	}
	return httpx.WriteJSON(w, http.StatusOK, listResponse[attachmentResponse]{Items: out})
}

func (h *AttachmentHandler) upload(w http.ResponseWriter, r *http.Request) error {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "multipart/form-data" {
		return httpx.ErrUnsupportedMediaType()
	}
	r.Body = http.MaxBytesReader(w, r.Body, domain.MaxAttachmentBytes+multipartOverhead)
	if err := r.ParseMultipartForm(multipartMemoryLimit); err != nil {
		return &httpx.Error{Status: http.StatusRequestEntityTooLarge, Slug: "attachment-too-large", Title: "Attachment exceeds size limit"}
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		return httpx.ErrValidation(httpx.FieldError{Field: "file", Code: "required", Message: "file field is required"})
	}
	defer func() { _ = file.Close() }()

	att, err := h.svc.UploadAttachment(r.Context(), h.auth.Actor(r.Context()), application.UploadAttachmentInput{
		WorkItemID:  r.PathValue("work_item_id"),
		Filename:    header.Filename,
		ContentType: header.Header.Get("Content-Type"),
		Content:     file,
	})
	if err != nil {
		return mapError(err)
	}
	return httpx.WriteJSON(w, http.StatusCreated, toAttachmentResponse(att))
}

func (h *AttachmentHandler) download(w http.ResponseWriter, r *http.Request) error {
	att, rc, err := h.svc.OpenAttachment(r.Context(), h.auth.Actor(r.Context()),
		r.PathValue("work_item_id"), r.PathValue("attachment_id"))
	if err != nil {
		return mapError(err)
	}
	defer func() { _ = rc.Close() }()

	w.Header().Set("Content-Type", att.ContentType)
	w.Header().Set("Content-Length", strconv.FormatInt(att.SizeBytes, 10))
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename=%q`, att.Filename))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	_, err = io.Copy(w, rc)
	return err
}

func (h *AttachmentHandler) delete(w http.ResponseWriter, r *http.Request) error {
	if err := h.svc.DeleteAttachment(r.Context(), h.auth.Actor(r.Context()),
		r.PathValue("work_item_id"), r.PathValue("attachment_id")); err != nil {
		return mapError(err)
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}
