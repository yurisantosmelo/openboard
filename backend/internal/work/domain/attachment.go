package domain

import (
	"errors"
	"mime"
	"path"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// MaxAttachmentBytes caps each uploaded Work Item Attachment at 10 MiB.
	MaxAttachmentBytes = 10 << 20
	maxFilenameLength  = 255
	maxContentTypeLen  = 127
)

var (
	// ErrAttachmentNotFound reports an Attachment that does not exist on the Work Item.
	ErrAttachmentNotFound = errors.New("attachment not found")
	// ErrInvalidAttachmentFilename reports a missing or invalid filename.
	ErrInvalidAttachmentFilename = errors.New("filename must be 1-255 characters and not blank")
	// ErrAttachmentEmpty reports an empty file upload.
	ErrAttachmentEmpty = errors.New("attachment file must not be empty")
	// ErrAttachmentTooLarge reports a file larger than MaxAttachmentBytes.
	ErrAttachmentTooLarge = errors.New("attachment exceeds the 10 MiB size limit")
)

// AttachmentID identifies a file attached to a Work Item.
type AttachmentID string

// Attachment holds metadata for a file uploaded to a Work Item.
type Attachment struct {
	ID               AttachmentID
	OrganizationID   OrganizationID
	ProjectID        ProjectID
	WorkItemID       WorkItemID
	UploadedBy       UserID
	UploaderUsername string
	UploaderName     string
	Filename         string
	ContentType      string
	SizeBytes        int64
	StorageKey       string
	CreatedAt        time.Time
}

// ParseAttachmentID normalizes an Attachment path ID; non-UUID values name no Attachment.
func ParseAttachmentID(raw string) (AttachmentID, error) {
	id, ok := parseUUID(raw)
	if !ok {
		return "", ErrAttachmentNotFound
	}
	return AttachmentID(id), nil
}

// SanitizeFilename strips directory paths and control characters from a client filename.
func SanitizeFilename(raw string) (string, error) {
	normalized := strings.ReplaceAll(raw, `\`, "/")
	base := path.Base(strings.TrimSpace(normalized))
	if base == "." || base == "/" || base == ".." {
		return "", ErrInvalidAttachmentFilename
	}
	clean := strings.Map(func(r rune) rune {
		if r < 32 || r == 127 || r == '"' {
			return -1
		}
		return r
	}, base)
	clean = strings.TrimSpace(clean)
	if clean == "" || utf8.RuneCountInString(clean) > maxFilenameLength {
		return "", ErrInvalidAttachmentFilename
	}
	return clean, nil
}

// NormalizeContentType returns the bare media type or application/octet-stream when invalid.
func NormalizeContentType(raw string) string {
	mediaType, _, err := mime.ParseMediaType(strings.TrimSpace(raw))
	if err != nil || mediaType == "" || len(mediaType) > maxContentTypeLen {
		return "application/octet-stream"
	}
	return strings.ToLower(mediaType)
}

// CanDeleteAttachment reports whether actor with role may remove attachment a.
func CanDeleteAttachment(a Attachment, actor Actor, role Role) bool {
	if !role.CanWriteWorkItems() {
		return false
	}
	return a.UploadedBy == actor.UserID || role.CanManageProject()
}
