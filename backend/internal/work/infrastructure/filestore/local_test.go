package filestore

import (
	"bytes"
	"context"
	"errors"
	"io"
	"path/filepath"
	"testing"

	"github.com/elyosemite/openboard/backend/internal/work/domain"
)

func TestLocalStorePutOpenDelete(t *testing.T) {
	ctx := context.Background()
	store := NewLocal(t.TempDir())

	n, err := store.Put(ctx, "org1/file1", bytes.NewReader([]byte("hello world")), 1024)
	if err != nil || n != 11 {
		t.Fatalf("Put = %d, %v", n, err)
	}
	rc, err := store.Open(ctx, "org1/file1")
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	data, _ := io.ReadAll(rc)
	_ = rc.Close()
	if string(data) != "hello world" {
		t.Fatalf("data = %q", data)
	}
	if err := store.Delete(ctx, "org1/file1"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := store.Open(ctx, "org1/file1"); !errors.Is(err, domain.ErrAttachmentNotFound) {
		t.Errorf("Open after delete = %v; want ErrAttachmentNotFound", err)
	}
}

func TestLocalStoreLimitsAndInvalidKeys(t *testing.T) {
	ctx := context.Background()
	store := NewLocal(t.TempDir())

	if _, err := store.Put(ctx, "org1/big", bytes.NewReader([]byte("123456")), 5); !errors.Is(err, domain.ErrAttachmentTooLarge) {
		t.Errorf("oversized Put = %v; want ErrAttachmentTooLarge", err)
	}
	for _, bad := range []string{"", "../escape", "/abs/path", `bad\sep`} {
		if _, err := store.Put(ctx, bad, bytes.NewReader([]byte("x")), 10); err == nil {
			t.Errorf("Put(%q) should fail", bad)
		}
		if _, err := store.Open(ctx, bad); err == nil {
			t.Errorf("Open(%q) should fail", bad)
		}
		if err := store.Delete(ctx, bad); err == nil {
			t.Errorf("Delete(%q) should fail", bad)
		}
	}
	if err := store.Delete(ctx, "org1/missing"); err != nil {
		t.Errorf("Delete missing = %v; want nil", err)
	}

	// Non-existent root behaves cleanly on Open and Delete.
	missingStore := NewLocal(filepath.Join(t.TempDir(), "does-not-exist"))
	if _, err := missingStore.Open(ctx, "org1/file1"); !errors.Is(err, domain.ErrAttachmentNotFound) {
		t.Errorf("Open on missing root = %v; want ErrAttachmentNotFound", err)
	}
	if err := missingStore.Delete(ctx, "org1/file1"); err != nil {
		t.Errorf("Delete on missing root = %v; want nil", err)
	}
}
