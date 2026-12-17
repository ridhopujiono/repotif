package storage

import (
	"context"
	"errors"
	"io"
	"os"
)

// ErrInvalidPath indicates a path traversal attempt or malformed storage path.
var ErrInvalidPath = errors.New("invalid storage path")

// ReadSeekCloser combines io.ReadSeeker and io.Closer for HTTP range streaming.
type ReadSeekCloser interface {
	io.ReadSeeker
	io.Closer
}

// StoredFile describes a file persisted in StorageProvider.
type StoredFile struct {
	RelativePath string
	Size         int64
}

// StorageProvider abstracts binary file persistence outside the public web root.
type StorageProvider interface {
	Put(ctx context.Context, resourceType, ext string, r io.Reader) (StoredFile, error)
	Open(ctx context.Context, relPath string) (ReadSeekCloser, os.FileInfo, error)
	Delete(ctx context.Context, relPath string) error
	Stat(ctx context.Context, relPath string) (os.FileInfo, error)
}
