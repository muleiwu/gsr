package gsr

import (
	"context"
	"io"
	"time"
)

// Visibility defines abstract access control for stored files across local and cloud drivers.
type Visibility string

const (
	VisibilityUnset   Visibility = ""
	VisibilityPublic  Visibility = "public"
	VisibilityPrivate Visibility = "private"
)

// FileInfo represents normalized metadata for a file or directory entry.
type FileInfo struct {
	// Path is the normalized logical path relative to the disk root (using '/' separators).
	Path string
	// Name is the base name of the file or directory.
	Name string
	// Size is the file length in bytes (0 for directories).
	Size int64
	// LastModified is the last modification timestamp.
	LastModified time.Time
	// IsDir indicates whether this entry represents a directory or object prefix.
	IsDir bool
	// MimeType is the detected or stored Content-Type (may be empty in directory listings).
	MimeType string
	// ETag is the entity tag or checksum reported by the storage backend, if available.
	ETag string
	// Visibility is the access level (public/private), if known.
	Visibility Visibility
	// Metadata holds user-defined key-value metadata attached to the file.
	Metadata map[string]string
}

// PresignedUpload contains request details required for direct client-side upload.
type PresignedUpload struct {
	// URL is the signed target endpoint to upload the file to.
	URL string
	// Method is the required HTTP verb (typically "PUT" or "POST").
	Method string
	// Headers contains HTTP headers the client must include when sending the upload request.
	Headers map[string]string
	// FormData contains optional form fields required for multipart POST policy uploads.
	FormData map[string]string
	// ExpiresAt is the timestamp when this signed upload credential expires.
	ExpiresAt time.Time
}

// StorageReader provides read-only file, stream, metadata, and directory listing operations.
type StorageReader interface {
	// Exists reports whether a file or directory exists at path.
	// Returns (false, nil) when the target does not exist, or (false, err) on I/O or auth failure.
	Exists(ctx context.Context, path string) (bool, error)

	// Get reads the entire file at path into memory.
	// Returns ErrFileNotFound if the file does not exist.
	Get(ctx context.Context, path string) ([]byte, error)

	// GetStream opens a readable stream for the file at path.
	// Callers must close the returned io.ReadCloser when err is nil.
	// Returns ErrFileNotFound if the file does not exist.
	GetStream(ctx context.Context, path string) (io.ReadCloser, error)

	// Stat retrieves aggregated metadata for the file or directory at path.
	// Returns ErrFileNotFound if the target does not exist.
	Stat(ctx context.Context, path string) (FileInfo, error)

	// List returns files and directories under path.
	// When recursive is false, only direct children are returned; when true, all descendants are returned.
	List(ctx context.Context, path string, recursive bool) ([]FileInfo, error)
}

// StorageWriter provides mutation operations for files, streams, directories, and visibility.
type StorageWriter interface {
	// Put writes byte contents to path.
	// Overwrites existing files by default unless WithOverwrite(false) is specified,
	// in which case ErrFileExists is returned if the target already exists.
	Put(ctx context.Context, path string, contents []byte, opts ...PutOption) error

	// PutStream writes data from stream to path.
	// Overwrites existing files by default unless WithOverwrite(false) is specified,
	// in which case ErrFileExists is returned if the target already exists.
	PutStream(ctx context.Context, path string, stream io.Reader, opts ...PutOption) error

	// Delete removes one or more files.
	// Deleting a non-existent path is idempotent and returns nil.
	Delete(ctx context.Context, paths ...string) error

	// Copy duplicates a file from src to dst within the same disk.
	Copy(ctx context.Context, src, dst string) error

	// Move relocates or renames a file from src to dst within the same disk.
	Move(ctx context.Context, src, dst string) error

	// MakeDir creates a directory (or prefix placeholder if applicable).
	// Creating an already-existing directory is idempotent and returns nil.
	MakeDir(ctx context.Context, path string) error

	// DeleteDir recursively removes a directory or all objects under the given prefix.
	// Deleting a non-existent directory is idempotent and returns nil.
	DeleteDir(ctx context.Context, path string) error

	// SetVisibility updates the access visibility (public/private) of an existing file.
	SetVisibility(ctx context.Context, path string, visibility Visibility) error
}

// StorageURLer provides public URL resolution and presigned download/upload URL generation.
type StorageURLer interface {
	// URL returns the public or configured base URL for accessing path.
	URL(ctx context.Context, path string) (string, error)

	// TemporaryURL generates a time-limited presigned URL for downloading or previewing path.
	TemporaryURL(ctx context.Context, path string, ttl time.Duration, opts ...URLOption) (string, error)

	// TemporaryUploadURL generates a time-limited presigned credential for direct client upload to path.
	TemporaryUploadURL(ctx context.Context, path string, ttl time.Duration, opts ...URLOption) (PresignedUpload, error)
}

// Storager represents a single storage disk driver (e.g., local filesystem, OSS, S3, COS, MinIO).
//
// Behavioral contracts expected of all Storager implementations:
//  1. Logical Paths: All path arguments are logical paths relative to the disk root/prefix using '/'
//     separators. Implementations should normalize leading '/' or '.' segments, and must reject '..'
//     traversal attempts escaping the root with ErrInvalidPath.
//  2. Default Overwrite: Put and PutStream overwrite existing targets by default (PutOptions.Overwrite
//     defaults to true). When WithOverwrite(false) is provided and the target exists, return ErrFileExists.
//  3. Idempotent Deletion: Delete and DeleteDir succeed with nil error when the target does not exist.
//  4. Stream Lifecycle: Callers must close the io.ReadCloser returned by GetStream when err == nil.
type Storager interface {
	StorageReader
	StorageWriter
	StorageURLer
}

// StorageManager manages multiple named storage disks and proxies Storager calls to the default disk.
type StorageManager interface {
	Storager

	// Disk returns the named storage disk, or the default disk when no name (or empty name) is given.
	// If the requested disk is not registered, implementations should return NewErrorStorager(name, ErrDiskNotFound)
	// rather than panicking or returning nil, preserving safe fluent chaining.
	Disk(name ...string) Storager

	// DefaultDisk returns the name of the currently configured default disk.
	DefaultDisk() string

	// HasDisk reports whether a disk with the given name is registered.
	HasDisk(name string) bool
}
