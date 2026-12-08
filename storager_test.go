package gsr_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/muleiwu/gsr"
)

func TestResolvePutOptions(t *testing.T) {
	t.Run("defaults", func(t *testing.T) {
		cfg := gsr.ResolvePutOptions()
		if !cfg.Overwrite {
			t.Fatalf("expected Overwrite default true, got false")
		}
		if cfg.ContentLength != -1 {
			t.Fatalf("expected ContentLength default -1, got %d", cfg.ContentLength)
		}
		if cfg.Visibility != gsr.VisibilityUnset {
			t.Fatalf("expected Visibility default empty, got %q", cfg.Visibility)
		}
		if cfg.Metadata != nil || cfg.Extra != nil {
			t.Fatalf("expected nil maps by default")
		}
	})

	t.Run("all options and defensive copy", func(t *testing.T) {
		srcMeta := map[string]string{"author": "alice"}
		metaOpt := gsr.WithMetadata(srcMeta)
		// Mutating caller map after creating option must not leak into resolved options.
		srcMeta["author"] = "mutated"

		cfg1 := gsr.ResolvePutOptions(
			nil,
			gsr.WithOverwrite(false),
			gsr.WithVisibility(gsr.VisibilityPublic),
			gsr.WithContentType("image/png"),
			gsr.WithContentLength(2048),
			gsr.WithCacheControl("public, max-age=3600"),
			gsr.WithContentDisposition(`attachment; filename="a.png"`),
			metaOpt,
			gsr.WithPutExtra("storage_class", "IA"),
		)

		if cfg1.Overwrite {
			t.Fatalf("expected Overwrite false")
		}
		if cfg1.Visibility != gsr.VisibilityPublic {
			t.Fatalf("expected VisibilityPublic, got %q", cfg1.Visibility)
		}
		if cfg1.ContentType != "image/png" {
			t.Fatalf("unexpected ContentType: %q", cfg1.ContentType)
		}
		if cfg1.ContentLength != 2048 {
			t.Fatalf("unexpected ContentLength: %d", cfg1.ContentLength)
		}
		if cfg1.CacheControl != "public, max-age=3600" {
			t.Fatalf("unexpected CacheControl: %q", cfg1.CacheControl)
		}
		if cfg1.ContentDisposition != `attachment; filename="a.png"` {
			t.Fatalf("unexpected ContentDisposition: %q", cfg1.ContentDisposition)
		}
		if cfg1.Metadata["author"] != "alice" {
			t.Fatalf("expected metadata author=alice, got %q", cfg1.Metadata["author"])
		}
		if cfg1.Extra["storage_class"] != "IA" {
			t.Fatalf("expected extra storage_class=IA, got %v", cfg1.Extra["storage_class"])
		}

		// Mutating cfg1.Metadata must not pollute another resolution reusing metaOpt.
		cfg1.Metadata["author"] = "corrupted"
		cfg2 := gsr.ResolvePutOptions(metaOpt)
		if cfg2.Metadata["author"] != "alice" {
			t.Fatalf("reused option map was mutated across calls: got %q", cfg2.Metadata["author"])
		}
	})
}

func TestResolveURLOptions(t *testing.T) {
	t.Run("defaults", func(t *testing.T) {
		cfg := gsr.ResolveURLOptions()
		if cfg.ContentLength != -1 {
			t.Fatalf("expected ContentLength default -1, got %d", cfg.ContentLength)
		}
		if cfg.Headers != nil || cfg.QueryParams != nil || cfg.Metadata != nil || cfg.Extra != nil {
			t.Fatalf("expected nil maps by default")
		}
	})

	t.Run("all options and defensive copy", func(t *testing.T) {
		headers := map[string]string{"X-Trace": "1"}
		queries := map[string]string{"x-oss-process": "image/resize,w_200"}
		meta := map[string]string{"biz": "avatar"}

		headersOpt := gsr.WithURLHeaders(headers)
		queriesOpt := gsr.WithURLQueryParams(queries)
		metaOpt := gsr.WithURLMetadata(meta)

		headers["X-Trace"] = "changed"
		queries["x-oss-process"] = "changed"
		meta["biz"] = "changed"

		cfg := gsr.ResolveURLOptions(
			nil,
			gsr.WithURLMethod("PUT"),
			gsr.WithURLContentType("image/webp"),
			gsr.WithURLContentLength(1024),
			gsr.WithURLContentDisposition("inline"),
			gsr.WithURLVisibility(gsr.VisibilityPrivate),
			headersOpt,
			gsr.WithURLHeader("X-Custom", "2"),
			queriesOpt,
			gsr.WithURLQueryParam("versionId", "v1"),
			metaOpt,
			gsr.WithURLExtra("accelerate", true),
		)

		if cfg.Method != "PUT" || cfg.ContentType != "image/webp" || cfg.ContentLength != 1024 {
			t.Fatalf("unexpected basic URLOptions: %+v", cfg)
		}
		if cfg.ContentDisposition != "inline" || cfg.Visibility != gsr.VisibilityPrivate {
			t.Fatalf("unexpected disposition/visibility: %+v", cfg)
		}
		if cfg.Headers["X-Trace"] != "1" || cfg.Headers["X-Custom"] != "2" {
			t.Fatalf("unexpected headers: %+v", cfg.Headers)
		}
		if cfg.QueryParams["x-oss-process"] != "image/resize,w_200" || cfg.QueryParams["versionId"] != "v1" {
			t.Fatalf("unexpected query params: %+v", cfg.QueryParams)
		}
		if cfg.Metadata["biz"] != "avatar" {
			t.Fatalf("unexpected metadata: %+v", cfg.Metadata)
		}
		if cfg.Extra["accelerate"] != true {
			t.Fatalf("unexpected extra: %+v", cfg.Extra)
		}

		// Verify singular setters work when starting from nil maps.
		cfgSingle := gsr.ResolveURLOptions(
			gsr.WithURLHeader("H", "V"),
			gsr.WithURLQueryParam("Q", "V"),
		)
		if cfgSingle.Headers["H"] != "V" || cfgSingle.QueryParams["Q"] != "V" {
			t.Fatalf("singular setters failed on nil maps: %+v", cfgSingle)
		}
	})
}

func TestStorageErrors(t *testing.T) {
	cases := []struct {
		name    string
		err     error
		targets []error
	}{
		{
			name:    "file not found",
			err:     gsr.ErrFileNotFound,
			targets: []error{gsr.ErrFileNotFound, fs.ErrNotExist, os.ErrNotExist},
		},
		{
			name:    "file exists",
			err:     gsr.ErrFileExists,
			targets: []error{gsr.ErrFileExists, fs.ErrExist, os.ErrExist},
		},
		{
			name:    "permission",
			err:     gsr.ErrPermission,
			targets: []error{gsr.ErrPermission, fs.ErrPermission, os.ErrPermission},
		},
		{
			name:    "invalid path",
			err:     gsr.ErrInvalidPath,
			targets: []error{gsr.ErrInvalidPath, fs.ErrInvalid, os.ErrInvalid},
		},
		{
			name:    "unsupported",
			err:     gsr.ErrUnsupported,
			targets: []error{gsr.ErrUnsupported, errors.ErrUnsupported},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			wrapped := gsr.NewStorageError("get", "oss", "docs/readme.md", tc.err)
			for _, target := range tc.targets {
				if !errors.Is(wrapped, target) {
					t.Fatalf("expected errors.Is(%v, %v) to be true", wrapped, target)
				}
			}

			var se *gsr.StorageError
			if !errors.As(wrapped, &se) {
				t.Fatalf("expected errors.As to extract *gsr.StorageError")
			}
			if se.Op != "get" || se.Disk != "oss" || se.Path != "docs/readme.md" {
				t.Fatalf("unexpected StorageError fields: %+v", se)
			}
		})
	}

	if gsr.NewStorageError("put", "local", "a.txt", nil) != nil {
		t.Fatalf("expected NewStorageError with nil err to return nil")
	}

	var nilErr *gsr.StorageError
	if nilErr.Error() != "<nil>" || nilErr.Unwrap() != nil {
		t.Fatalf("unexpected nil *StorageError behavior")
	}

	noDiskErr := gsr.NewStorageError("delete", "", "", gsr.ErrPermission)
	if !strings.Contains(noDiskErr.Error(), "gsr storage delete:") {
		t.Fatalf("unexpected formatting without disk/path: %q", noDiskErr.Error())
	}
}

func TestNewErrorStorager(t *testing.T) {
	ctx := context.Background()
	s := gsr.NewErrorStorager("missing_disk", nil)

	checkErr := func(t *testing.T, op string, err error) {
		t.Helper()
		if !errors.Is(err, gsr.ErrDiskNotFound) {
			t.Fatalf("%s: expected ErrDiskNotFound, got %v", op, err)
		}
		var se *gsr.StorageError
		if !errors.As(err, &se) {
			t.Fatalf("%s: expected *StorageError, got %T", op, err)
		}
		if se.Disk != "missing_disk" || se.Op != op {
			t.Fatalf("%s: unexpected StorageError metadata: %+v", op, se)
		}
	}

	_, err := s.Exists(ctx, "a.txt")
	checkErr(t, "exists", err)

	_, err = s.Get(ctx, "a.txt")
	checkErr(t, "get", err)

	_, err = s.GetStream(ctx, "a.txt")
	checkErr(t, "get_stream", err)

	_, err = s.Stat(ctx, "a.txt")
	checkErr(t, "stat", err)

	_, err = s.List(ctx, "dir", true)
	checkErr(t, "list", err)

	checkErr(t, "put", s.Put(ctx, "a.txt", []byte("hi")))
	checkErr(t, "put_stream", s.PutStream(ctx, "a.txt", bytes.NewReader([]byte("hi"))))
	checkErr(t, "delete", s.Delete(ctx, "a.txt", "b.txt"))
	checkErr(t, "copy", s.Copy(ctx, "a.txt", "b.txt"))
	checkErr(t, "move", s.Move(ctx, "a.txt", "b.txt"))
	checkErr(t, "make_dir", s.MakeDir(ctx, "dir"))
	checkErr(t, "delete_dir", s.DeleteDir(ctx, "dir"))
	checkErr(t, "set_visibility", s.SetVisibility(ctx, "a.txt", gsr.VisibilityPublic))

	_, err = s.URL(ctx, "a.txt")
	checkErr(t, "url", err)

	_, err = s.TemporaryURL(ctx, "a.txt", time.Minute)
	checkErr(t, "temporary_url", err)

	_, err = s.TemporaryUploadURL(ctx, "a.txt", time.Minute)
	checkErr(t, "temporary_upload_url", err)

	custom := gsr.NewErrorStorager("sftp", gsr.ErrUnsupported)
	_, err = custom.TemporaryUploadURL(ctx, "a.txt", time.Minute)
	if !errors.Is(err, gsr.ErrUnsupported) {
		t.Fatalf("expected custom error ErrUnsupported, got %v", err)
	}
}

// memStorager is a minimal in-memory Storager verifying interface ergonomics and seam testability.
type memStorager struct {
	files map[string][]byte
}

func newMemStorager() *memStorager {
	return &memStorager{files: make(map[string][]byte)}
}

func (m *memStorager) Exists(_ context.Context, path string) (bool, error) {
	_, ok := m.files[path]
	return ok, nil
}

func (m *memStorager) Get(_ context.Context, path string) ([]byte, error) {
	b, ok := m.files[path]
	if !ok {
		return nil, gsr.NewStorageError("get", "mem", path, gsr.ErrFileNotFound)
	}
	return bytes.Clone(b), nil
}

func (m *memStorager) GetStream(ctx context.Context, path string) (io.ReadCloser, error) {
	b, err := m.Get(ctx, path)
	if err != nil {
		return nil, err
	}
	return io.NopCloser(bytes.NewReader(b)), nil
}

func (m *memStorager) Stat(_ context.Context, path string) (gsr.FileInfo, error) {
	b, ok := m.files[path]
	if !ok {
		return gsr.FileInfo{}, gsr.NewStorageError("stat", "mem", path, gsr.ErrFileNotFound)
	}
	return gsr.FileInfo{Path: path, Name: path, Size: int64(len(b))}, nil
}

func (m *memStorager) List(_ context.Context, _ string, _ bool) ([]gsr.FileInfo, error) {
	out := make([]gsr.FileInfo, 0, len(m.files))
	for k, v := range m.files {
		out = append(out, gsr.FileInfo{Path: k, Name: k, Size: int64(len(v))})
	}
	return out, nil
}

func (m *memStorager) Put(_ context.Context, path string, contents []byte, opts ...gsr.PutOption) error {
	cfg := gsr.ResolvePutOptions(opts...)
	if !cfg.Overwrite {
		if _, exists := m.files[path]; exists {
			return gsr.NewStorageError("put", "mem", path, gsr.ErrFileExists)
		}
	}
	m.files[path] = bytes.Clone(contents)
	return nil
}

func (m *memStorager) PutStream(ctx context.Context, path string, stream io.Reader, opts ...gsr.PutOption) error {
	b, err := io.ReadAll(stream)
	if err != nil {
		return err
	}
	return m.Put(ctx, path, b, opts...)
}

func (m *memStorager) Delete(_ context.Context, paths ...string) error {
	for _, p := range paths {
		delete(m.files, p)
	}
	return nil
}

func (m *memStorager) Copy(ctx context.Context, src, dst string) error {
	b, err := m.Get(ctx, src)
	if err != nil {
		return err
	}
	return m.Put(ctx, dst, b)
}

func (m *memStorager) Move(ctx context.Context, src, dst string) error {
	if err := m.Copy(ctx, src, dst); err != nil {
		return err
	}
	return m.Delete(ctx, src)
}

func (m *memStorager) MakeDir(_ context.Context, _ string) error   { return nil }
func (m *memStorager) DeleteDir(_ context.Context, _ string) error { return nil }
func (m *memStorager) SetVisibility(_ context.Context, _ string, _ gsr.Visibility) error {
	return nil
}
func (m *memStorager) URL(_ context.Context, path string) (string, error) {
	return "https://cdn.example.com/" + path, nil
}
func (m *memStorager) TemporaryURL(_ context.Context, path string, _ time.Duration, _ ...gsr.URLOption) (string, error) {
	return "https://cdn.example.com/" + path + "?token=temp", nil
}
func (m *memStorager) TemporaryUploadURL(_ context.Context, path string, ttl time.Duration, _ ...gsr.URLOption) (gsr.PresignedUpload, error) {
	return gsr.PresignedUpload{
		URL:       "https://upload.example.com/" + path,
		Method:    "PUT",
		ExpiresAt: time.Now().Add(ttl),
	}, nil
}

type memManager struct {
	gsr.Storager
	defaultDisk string
	disks       map[string]gsr.Storager
}

func (m *memManager) DefaultDisk() string { return m.defaultDisk }
func (m *memManager) HasDisk(name string) bool {
	_, ok := m.disks[name]
	return ok
}
func (m *memManager) Disk(name ...string) gsr.Storager {
	target := m.defaultDisk
	if len(name) > 0 && name[0] != "" {
		target = name[0]
	}
	if d, ok := m.disks[target]; ok {
		return d
	}
	return gsr.NewErrorStorager(target, gsr.ErrDiskNotFound)
}

func readViaReaderOnly(ctx context.Context, r gsr.StorageReader, path string) ([]byte, error) {
	return r.Get(ctx, path)
}

func TestStorageManagerAndInterfaceComposition(t *testing.T) {
	ctx := context.Background()
	local := newMemStorager()
	oss := newMemStorager()

	var mgr gsr.StorageManager = &memManager{
		Storager:    local,
		defaultDisk: "local",
		disks: map[string]gsr.Storager{
			"local": local,
			"oss":   oss,
		},
	}

	// Default disk direct call & Disk() empty arg
	if err := mgr.Put(ctx, "hello.txt", []byte("local-data")); err != nil {
		t.Fatalf("default Put failed: %v", err)
	}
	got, err := readViaReaderOnly(ctx, mgr.Disk(), "hello.txt")
	if err != nil || string(got) != "local-data" {
		t.Fatalf("expected local-data, got %q (err=%v)", got, err)
	}

	// WithOverwrite(false) returns ErrFileExists
	if err := mgr.Put(ctx, "hello.txt", []byte("new"), gsr.WithOverwrite(false)); !errors.Is(err, gsr.ErrFileExists) {
		t.Fatalf("expected ErrFileExists when Overwrite=false, got %v", err)
	}

	// Named disk switching
	if err := mgr.Disk("oss").Put(ctx, "hello.txt", []byte("oss-data")); err != nil {
		t.Fatalf("oss Put failed: %v", err)
	}
	ossGot, err := mgr.Disk("oss").Get(ctx, "hello.txt")
	if err != nil || string(ossGot) != "oss-data" {
		t.Fatalf("expected oss-data, got %q (err=%v)", ossGot, err)
	}

	// Unregistered disk fluent chaining returns ErrDiskNotFound without panic
	if err := mgr.Disk("s3").Put(ctx, "hello.txt", []byte("x")); !errors.Is(err, gsr.ErrDiskNotFound) {
		t.Fatalf("expected ErrDiskNotFound on unknown disk, got %v", err)
	}
}
