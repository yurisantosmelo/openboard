// Package filestore stores Work Item attachment bytes on the local filesystem
// using os.Root so storage keys can never escape the configured base directory.
package filestore

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/elyosemite/openboard/backend/internal/work/domain"
)

// Local stores attachment blobs under a root directory on local disk.
type Local struct {
	root string
}

// NewLocal returns a Local store rooted at dir.
func NewLocal(dir string) *Local {
	return &Local{root: filepath.Clean(dir)}
}

// Put streams up to maxBytes from r into a new file under key.
// If r exceeds maxBytes, no file is left behind and domain.ErrAttachmentTooLarge is returned.
func (s *Local) Put(_ context.Context, key string, r io.Reader, maxBytes int64) (int64, error) {
	rel, err := cleanKey(key)
	if err != nil {
		return 0, err
	}
	if err := os.MkdirAll(s.root, 0o750); err != nil {
		return 0, fmt.Errorf("create attachment root: %w", err)
	}
	root, err := os.OpenRoot(s.root)
	if err != nil {
		return 0, fmt.Errorf("open attachment root: %w", err)
	}
	defer func() { _ = root.Close() }()

	if dir := path.Dir(rel); dir != "." {
		if err := root.MkdirAll(dir, 0o750); err != nil {
			return 0, fmt.Errorf("create attachment dir: %w", err)
		}
	}
	return writeConfined(root, rel, r, maxBytes)
}

func writeConfined(root *os.Root, rel string, r io.Reader, maxBytes int64) (int64, error) {
	f, err := root.OpenFile(rel, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0o600)
	if err != nil {
		return 0, fmt.Errorf("create attachment: %w", err)
	}
	cleanup := func() {
		_ = f.Close()
		_ = root.Remove(rel)
	}
	written, err := io.Copy(f, io.LimitReader(r, maxBytes+1))
	if err != nil {
		cleanup()
		return 0, fmt.Errorf("write attachment: %w", err)
	}
	if written > maxBytes {
		cleanup()
		return 0, domain.ErrAttachmentTooLarge
	}
	if err := f.Close(); err != nil {
		_ = root.Remove(rel)
		return 0, fmt.Errorf("close attachment: %w", err)
	}
	return written, nil
}

// Open returns a ReadCloser for the file at key, or domain.ErrAttachmentNotFound if absent.
func (s *Local) Open(_ context.Context, key string) (io.ReadCloser, error) {
	rel, err := cleanKey(key)
	if err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(s.root)
	if errors.Is(err, os.ErrNotExist) {
		return nil, domain.ErrAttachmentNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("open attachment root: %w", err)
	}
	defer func() { _ = root.Close() }()

	f, err := root.Open(rel)
	if errors.Is(err, os.ErrNotExist) {
		return nil, domain.ErrAttachmentNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("open attachment: %w", err)
	}
	return f, nil
}

// Delete removes the file at key, succeeding if it is already absent.
func (s *Local) Delete(_ context.Context, key string) error {
	rel, err := cleanKey(key)
	if err != nil {
		return err
	}
	root, err := os.OpenRoot(s.root)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("open attachment root: %w", err)
	}
	defer func() { _ = root.Close() }()

	if err := root.Remove(rel); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("delete attachment: %w", err)
	}
	return nil
}

func cleanKey(key string) (string, error) {
	if key == "" || strings.HasPrefix(key, "/") || strings.Contains(key, `\`) || filepath.IsAbs(key) {
		return "", fmt.Errorf("invalid storage key")
	}
	cleaned := path.Clean(key)
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") {
		return "", fmt.Errorf("invalid storage key")
	}
	return cleaned, nil
}
