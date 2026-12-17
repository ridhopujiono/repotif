package storage

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"repotif/internal/domain"
)

func TestLocalStorage_PutOpenStatDelete(t *testing.T) {
	t.Parallel()

	baseDir := t.TempDir()
	store, err := NewLocalStorage(baseDir)
	if err != nil {
		t.Fatalf("NewLocalStorage() error = %v", err)
	}
	store.now = func() time.Time {
		return time.Date(2026, time.December, 17, 10, 0, 0, 0, time.UTC)
	}

	ctx := context.Background()
	payload := []byte("%PDF-1.4\nhello repotif")
	stored, err := store.Put(ctx, "thesis", ".pdf", bytes.NewReader(payload))
	if err != nil {
		t.Fatalf("Put() error = %v", err)
	}

	if !strings.HasPrefix(stored.RelativePath, "thesis/2026/12/") || !strings.HasSuffix(stored.RelativePath, ".pdf") {
		t.Fatalf("unexpected RelativePath: %q", stored.RelativePath)
	}
	if stored.Size != int64(len(payload)) {
		t.Fatalf("Size = %d, want %d", stored.Size, len(payload))
	}

	info, err := store.Stat(ctx, stored.RelativePath)
	if err != nil {
		t.Fatalf("Stat() error = %v", err)
	}
	if info.Size() != int64(len(payload)) {
		t.Fatalf("Stat().Size() = %d, want %d", info.Size(), len(payload))
	}

	rc, openInfo, err := store.Open(ctx, stored.RelativePath)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	got, readErr := io.ReadAll(rc)
	closeErr := rc.Close()
	if readErr != nil {
		t.Fatalf("ReadAll() error = %v", readErr)
	}
	if closeErr != nil {
		t.Fatalf("Close() error = %v", closeErr)
	}
	if openInfo.Size() != int64(len(payload)) {
		t.Fatalf("openInfo.Size() = %d, want %d", openInfo.Size(), len(payload))
	}
	if !bytes.Equal(got, payload) {
		t.Fatalf("content mismatch: got %q, want %q", got, payload)
	}

	if err := store.Delete(ctx, stored.RelativePath); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}

	_, err = store.Stat(ctx, stored.RelativePath)
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Stat() after Delete error = %v, want domain.ErrNotFound", err)
	}
}

func TestLocalStorage_RejectsPathTraversal(t *testing.T) {
	t.Parallel()

	baseDir := t.TempDir()
	outsideFile := filepath.Join(filepath.Dir(baseDir), "secret.txt")
	if err := os.WriteFile(outsideFile, []byte("secret"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	t.Cleanup(func() {
		if err := os.Remove(outsideFile); err != nil && !errors.Is(err, os.ErrNotExist) {
			t.Logf("cleanup outsideFile: %v", err)
		}
	})

	store, err := NewLocalStorage(baseDir)
	if err != nil {
		t.Fatalf("NewLocalStorage() error = %v", err)
	}

	ctx := context.Background()
	maliciousPaths := []string{
		"",
		"../secret.txt",
		"thesis/../../secret.txt",
		"/etc/passwd",
		`..\secret.txt`,
		".",
		"thesis/2026/12/file.pdf\x00.txt",
	}

	for _, p := range maliciousPaths {
		if _, _, err := store.Open(ctx, p); !errors.Is(err, ErrInvalidPath) {
			t.Errorf("Open(%q) error = %v, want ErrInvalidPath", p, err)
		}
		if err := store.Delete(ctx, p); !errors.Is(err, ErrInvalidPath) {
			t.Errorf("Delete(%q) error = %v, want ErrInvalidPath", p, err)
		}
		if _, err := store.Stat(ctx, p); !errors.Is(err, ErrInvalidPath) {
			t.Errorf("Stat(%q) error = %v, want ErrInvalidPath", p, err)
		}
	}

	if _, err := store.Put(ctx, "../evil", ".pdf", bytes.NewReader([]byte("x"))); !errors.Is(err, ErrInvalidPath) {
		t.Errorf("Put() with traversal resourceType error = %v, want ErrInvalidPath", err)
	}
	if _, err := store.Put(ctx, "thesis", ".pdf/../../evil", bytes.NewReader([]byte("x"))); !errors.Is(err, ErrInvalidPath) {
		t.Errorf("Put() with traversal ext error = %v, want ErrInvalidPath", err)
	}
}
