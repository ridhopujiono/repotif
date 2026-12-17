package storage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"

	"repotif/internal/domain"
)

var (
	validResourceType = regexp.MustCompile(`^[a-z0-9_-]+$`)
	validExtension    = regexp.MustCompile(`^\.[a-z0-9]+$`)
)

// LocalStorage persists uploaded files under a local base directory.
type LocalStorage struct {
	baseAbs string
	now     func() time.Time
}

// NewLocalStorage creates a LocalStorage rooted at baseDir and ensures it exists.
func NewLocalStorage(baseDir string) (*LocalStorage, error) {
	if strings.TrimSpace(baseDir) == "" {
		return nil, errors.New("new local storage: baseDir must not be empty")
	}

	abs, err := filepath.Abs(filepath.Clean(baseDir))
	if err != nil {
		return nil, fmt.Errorf("resolve baseDir: %w", err)
	}

	if err := os.MkdirAll(abs, 0o750); err != nil {
		return nil, fmt.Errorf("create baseDir: %w", err)
	}

	return &LocalStorage{
		baseAbs: abs,
		now:     time.Now,
	}, nil
}

// Put writes a stream into <resourceType>/<YYYY>/<MM>/<uuid>.<ext>.
func (s *LocalStorage) Put(ctx context.Context, resourceType, ext string, r io.Reader) (StoredFile, error) {
	if err := ctx.Err(); err != nil {
		return StoredFile{}, fmt.Errorf("storage put context: %w", err)
	}
	if r == nil {
		return StoredFile{}, errors.New("storage put: reader must not be nil")
	}

	cleanType := strings.ToLower(strings.TrimSpace(resourceType))
	if !validResourceType.MatchString(cleanType) {
		return StoredFile{}, fmt.Errorf("%w: invalid resource type %q", ErrInvalidPath, resourceType)
	}

	cleanExt := strings.ToLower(strings.TrimSpace(ext))
	if !strings.HasPrefix(cleanExt, ".") {
		cleanExt = "." + cleanExt
	}
	if !validExtension.MatchString(cleanExt) {
		return StoredFile{}, fmt.Errorf("%w: invalid extension %q", ErrInvalidPath, ext)
	}

	ts := s.now().UTC()
	relPath := filepath.ToSlash(filepath.Join(
		cleanType,
		fmt.Sprintf("%04d", ts.Year()),
		fmt.Sprintf("%02d", ts.Month()),
		uuid.NewString()+cleanExt,
	))

	fullPath, err := s.resolveSafePath(relPath)
	if err != nil {
		return StoredFile{}, err
	}

	if err := os.MkdirAll(filepath.Dir(fullPath), 0o750); err != nil {
		return StoredFile{}, fmt.Errorf("create target directory: %w", err)
	}

	tmpFile, err := os.CreateTemp(filepath.Dir(fullPath), ".tmp-*")
	if err != nil {
		return StoredFile{}, fmt.Errorf("create temp file: %w", err)
	}
	tmpPath := tmpFile.Name()
	cleanupTemp := true
	defer func() {
		if cleanupTemp {
			if closeErr := tmpFile.Close(); closeErr != nil && !errors.Is(closeErr, os.ErrClosed) {
				slog.WarnContext(ctx, "close_temp_upload_file", "error", closeErr, "path", tmpPath)
			}
			if removeErr := os.Remove(tmpPath); removeErr != nil && !errors.Is(removeErr, os.ErrNotExist) {
				slog.WarnContext(ctx, "remove_temp_upload_file", "error", removeErr, "path", tmpPath)
			}
		}
	}()

	written, err := io.Copy(tmpFile, r)
	if err != nil {
		return StoredFile{}, fmt.Errorf("write file contents: %w", err)
	}
	if err := tmpFile.Chmod(0o640); err != nil {
		return StoredFile{}, fmt.Errorf("chmod temp file: %w", err)
	}
	if err := tmpFile.Close(); err != nil {
		return StoredFile{}, fmt.Errorf("close temp file: %w", err)
	}

	if err := os.Rename(tmpPath, fullPath); err != nil {
		return StoredFile{}, fmt.Errorf("commit file: %w", err)
	}
	cleanupTemp = false

	return StoredFile{
		RelativePath: relPath,
		Size:         written,
	}, nil
}

// Open opens a stored file for reading and seeking, rejecting path traversal attempts.
func (s *LocalStorage) Open(ctx context.Context, relPath string) (ReadSeekCloser, os.FileInfo, error) {
	if err := ctx.Err(); err != nil {
		return nil, nil, fmt.Errorf("storage open context: %w", err)
	}

	fullPath, err := s.resolveSafePath(relPath)
	if err != nil {
		return nil, nil, err
	}

	f, err := os.Open(fullPath) // #nosec G304 -- fullPath is validated by resolveSafePath
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil, fmt.Errorf("%w: %v", domain.ErrNotFound, err)
		}
		return nil, nil, fmt.Errorf("open stored file: %w", err)
	}

	info, err := f.Stat()
	if err != nil {
		if closeErr := f.Close(); closeErr != nil {
			return nil, nil, fmt.Errorf("stat stored file: %w (close: %v)", err, closeErr)
		}
		return nil, nil, fmt.Errorf("stat stored file: %w", err)
	}
	if info.IsDir() {
		if closeErr := f.Close(); closeErr != nil {
			return nil, nil, fmt.Errorf("%w: close dir: %v", ErrInvalidPath, closeErr)
		}
		return nil, nil, fmt.Errorf("%w: target is a directory", ErrInvalidPath)
	}

	return f, info, nil
}

// Delete removes a stored file if it exists, rejecting path traversal attempts.
func (s *LocalStorage) Delete(ctx context.Context, relPath string) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("storage delete context: %w", err)
	}

	fullPath, err := s.resolveSafePath(relPath)
	if err != nil {
		return err
	}

	if err := os.Remove(fullPath); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("%w: %v", domain.ErrNotFound, err)
		}
		return fmt.Errorf("delete stored file: %w", err)
	}

	return nil
}

// Stat returns file metadata for a stored relative path.
func (s *LocalStorage) Stat(ctx context.Context, relPath string) (os.FileInfo, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("storage stat context: %w", err)
	}

	fullPath, err := s.resolveSafePath(relPath)
	if err != nil {
		return nil, err
	}

	info, err := os.Stat(fullPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("%w: %v", domain.ErrNotFound, err)
		}
		return nil, fmt.Errorf("stat stored file: %w", err)
	}
	if info.IsDir() {
		return nil, fmt.Errorf("%w: target is a directory", ErrInvalidPath)
	}

	return info, nil
}

func (s *LocalStorage) resolveSafePath(relPath string) (string, error) {
	trimmed := strings.TrimSpace(relPath)
	if trimmed == "" {
		return "", fmt.Errorf("%w: empty path", ErrInvalidPath)
	}
	if strings.ContainsRune(trimmed, '\x00') || strings.ContainsRune(trimmed, '\\') {
		return "", fmt.Errorf("%w: invalid character in path", ErrInvalidPath)
	}
	if filepath.IsAbs(trimmed) || strings.HasPrefix(trimmed, "/") {
		return "", fmt.Errorf("%w: absolute path not allowed", ErrInvalidPath)
	}

	normalized := filepath.FromSlash(trimmed)
	for _, seg := range strings.Split(normalized, string(filepath.Separator)) {
		if seg == ".." {
			return "", fmt.Errorf("%w: path traversal segment detected", ErrInvalidPath)
		}
	}

	joined := filepath.Clean(filepath.Join(s.baseAbs, normalized))
	prefix := s.baseAbs + string(filepath.Separator)
	if !strings.HasPrefix(joined, prefix) {
		return "", fmt.Errorf("%w: resolved path escapes base directory", ErrInvalidPath)
	}

	return joined, nil
}
