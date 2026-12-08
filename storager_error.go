package gsr

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"strings"
	"time"
)

var (
	// ErrFileNotFound indicates the target file or directory does not exist.
	// Wraps fs.ErrNotExist so both errors.Is(err, gsr.ErrFileNotFound) and errors.Is(err, fs.ErrNotExist) succeed.
	ErrFileNotFound = fmt.Errorf("gsr: file not found: %w", fs.ErrNotExist)

	// ErrFileExists indicates the target file already exists (e.g., when WithOverwrite(false) is used).
	// Wraps fs.ErrExist so both errors.Is(err, gsr.ErrFileExists) and errors.Is(err, fs.ErrExist) succeed.
	ErrFileExists = fmt.Errorf("gsr: file already exists: %w", fs.ErrExist)

	// ErrPermission indicates insufficient permissions or rejected credentials/ACL.
	// Wraps fs.ErrPermission so both errors.Is(err, gsr.ErrPermission) and errors.Is(err, fs.ErrPermission) succeed.
	ErrPermission = fmt.Errorf("gsr: permission denied: %w", fs.ErrPermission)

	// ErrInvalidPath indicates an illegal or traversal path (e.g., escaping root via "..").
	// Wraps fs.ErrInvalid so both errors.Is(err, gsr.ErrInvalidPath) and errors.Is(err, fs.ErrInvalid) succeed.
	ErrInvalidPath = fmt.Errorf("gsr: invalid path: %w", fs.ErrInvalid)

	// ErrUnsupported indicates the current storage driver does not support the requested capability.
	// Wraps errors.ErrUnsupported so both errors.Is(err, gsr.ErrUnsupported) and errors.Is(err, errors.ErrUnsupported) succeed.
	ErrUnsupported = fmt.Errorf("gsr: operation unsupported: %w", errors.ErrUnsupported)

	// ErrDiskNotFound indicates the requested disk name is not registered in StorageManager.
	ErrDiskNotFound = errors.New("gsr: storage disk not found")
)

// StorageError records a failed storage operation together with the disk name, path, and underlying cause.
type StorageError struct {
	Op   string
	Disk string
	Path string
	Err  error
}

// Error formats the storage error with its disk, operation, path, and underlying error message.
func (e *StorageError) Error() string {
	if e == nil {
		return "<nil>"
	}
	var b strings.Builder
	b.WriteString("gsr storage")
	if e.Disk != "" {
		b.WriteString(" [")
		b.WriteString(e.Disk)
		b.WriteByte(']')
	}
	if e.Op != "" {
		b.WriteByte(' ')
		b.WriteString(e.Op)
	}
	if e.Path != "" {
		b.WriteByte(' ')
		b.WriteString(e.Path)
	}
	if e.Err != nil {
		b.WriteString(": ")
		b.WriteString(e.Err.Error())
	}
	return b.String()
}

// Unwrap returns the underlying error so errors.Is and errors.As work transparently.
func (e *StorageError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

// NewStorageError wraps err in a *StorageError (returns nil when err is nil).
func NewStorageError(op, disk, path string, err error) error {
	if err == nil {
		return nil
	}
	return &StorageError{
		Op:   op,
		Disk: disk,
		Path: path,
		Err:  err,
	}
}

// NewErrorStorager returns a Storager whose operations always fail with a *StorageError wrapping err
// (defaults to ErrDiskNotFound when err is nil). Useful for StorageManager.Disk() when a disk is unregistered.
func NewErrorStorager(disk string, err error) Storager {
	if err == nil {
		err = ErrDiskNotFound
	}
	return &errorStorager{
		disk: disk,
		err:  err,
	}
}

type errorStorager struct {
	disk string
	err  error
}

var _ Storager = (*errorStorager)(nil)

func (s *errorStorager) fail(op, path string) error {
	return NewStorageError(op, s.disk, path, s.err)
}

func (s *errorStorager) Exists(_ context.Context, path string) (bool, error) {
	return false, s.fail("exists", path)
}

func (s *errorStorager) Get(_ context.Context, path string) ([]byte, error) {
	return nil, s.fail("get", path)
}

func (s *errorStorager) GetStream(_ context.Context, path string) (io.ReadCloser, error) {
	return nil, s.fail("get_stream", path)
}

func (s *errorStorager) Stat(_ context.Context, path string) (FileInfo, error) {
	return FileInfo{}, s.fail("stat", path)
}

func (s *errorStorager) List(_ context.Context, path string, _ bool) ([]FileInfo, error) {
	return nil, s.fail("list", path)
}

func (s *errorStorager) Put(_ context.Context, path string, _ []byte, _ ...PutOption) error {
	return s.fail("put", path)
}

func (s *errorStorager) PutStream(_ context.Context, path string, _ io.Reader, _ ...PutOption) error {
	return s.fail("put_stream", path)
}

func (s *errorStorager) Delete(_ context.Context, paths ...string) error {
	return s.fail("delete", strings.Join(paths, ","))
}

func (s *errorStorager) Copy(_ context.Context, src, dst string) error {
	return s.fail("copy", src+" -> "+dst)
}

func (s *errorStorager) Move(_ context.Context, src, dst string) error {
	return s.fail("move", src+" -> "+dst)
}

func (s *errorStorager) MakeDir(_ context.Context, path string) error {
	return s.fail("make_dir", path)
}

func (s *errorStorager) DeleteDir(_ context.Context, path string) error {
	return s.fail("delete_dir", path)
}

func (s *errorStorager) SetVisibility(_ context.Context, path string, _ Visibility) error {
	return s.fail("set_visibility", path)
}

func (s *errorStorager) URL(_ context.Context, path string) (string, error) {
	return "", s.fail("url", path)
}

func (s *errorStorager) TemporaryURL(_ context.Context, path string, _ time.Duration, _ ...URLOption) (string, error) {
	return "", s.fail("temporary_url", path)
}

func (s *errorStorager) TemporaryUploadURL(_ context.Context, path string, _ time.Duration, _ ...URLOption) (PresignedUpload, error) {
	return PresignedUpload{}, s.fail("temporary_upload_url", path)
}
