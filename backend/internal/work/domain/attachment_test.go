package domain

import (
	"errors"
	"strings"
	"testing"
)

func TestAttachmentSanitizeAndNormalize(t *testing.T) {
	if id, err := ParseAttachmentID("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaa1"); err != nil || id == "" {
		t.Fatalf("ParseAttachmentID valid = %q, %v", id, err)
	}
	if _, err := ParseAttachmentID("bad"); !errors.Is(err, ErrAttachmentNotFound) {
		t.Errorf("ParseAttachmentID invalid = %v", err)
	}
	if name, err := SanitizeFilename(`C:\evil\..\report "final".pdf`); err != nil || name != "report final.pdf" {
		t.Fatalf("SanitizeFilename = %q, %v", name, err)
	}
	for _, bad := range []string{"", "   ", "..", "/", strings.Repeat("a", 256)} {
		if _, err := SanitizeFilename(bad); !errors.Is(err, ErrInvalidAttachmentFilename) {
			t.Errorf("SanitizeFilename(%q) = %v; want ErrInvalidAttachmentFilename", bad, err)
		}
	}
	if ct := NormalizeContentType("IMAGE/PNG; charset=utf-8"); ct != "image/png" {
		t.Errorf("NormalizeContentType = %q", ct)
	}
	if ct := NormalizeContentType("not a / valid / type"); ct != "application/octet-stream" {
		t.Errorf("NormalizeContentType fallback = %q", ct)
	}
}

func TestCanDeleteAttachment(t *testing.T) {
	a := Attachment{UploadedBy: "u1"}
	if !CanDeleteAttachment(a, Actor{UserID: "u1"}, RoleContributor) {
		t.Error("uploader should delete own attachment")
	}
	if CanDeleteAttachment(a, Actor{UserID: "u2"}, RoleContributor) {
		t.Error("other contributor must not delete attachment")
	}
	if !CanDeleteAttachment(a, Actor{UserID: "u2"}, RoleOwner) {
		t.Error("owner should delete any attachment")
	}
	if CanDeleteAttachment(a, Actor{UserID: "u1"}, RoleViewer) {
		t.Error("viewer must not delete attachment")
	}
}
