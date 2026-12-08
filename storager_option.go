package gsr

import "maps"

// PutOptions holds resolved configuration for Put and PutStream operations.
type PutOptions struct {
	// Overwrite controls whether an existing file may be replaced (defaults to true).
	Overwrite bool
	// Visibility specifies the initial access control (VisibilityPublic / VisibilityPrivate).
	Visibility Visibility
	// ContentType specifies the MIME type (e.g., "image/png").
	ContentType string
	// ContentLength hints the exact byte length of an io.Reader stream (-1 if unknown).
	ContentLength int64
	// CacheControl specifies the HTTP Cache-Control header for object storage.
	CacheControl string
	// ContentDisposition specifies the HTTP Content-Disposition header for object storage.
	ContentDisposition string
	// Metadata holds custom user metadata key-value pairs.
	Metadata map[string]string
	// Extra holds driver-specific extension parameters (e.g., storage class, server-side encryption).
	Extra map[string]any
}

// PutOption configures PutOptions.
type PutOption func(*PutOptions)

// ResolvePutOptions applies opts onto default PutOptions (Overwrite: true, ContentLength: -1).
func ResolvePutOptions(opts ...PutOption) PutOptions {
	cfg := PutOptions{
		Overwrite:     true,
		ContentLength: -1,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	return cfg
}

// WithOverwrite sets whether Put or PutStream may overwrite an existing target file.
func WithOverwrite(overwrite bool) PutOption {
	return func(cfg *PutOptions) {
		cfg.Overwrite = overwrite
	}
}

// WithVisibility sets the access visibility (public/private) when writing a file.
func WithVisibility(visibility Visibility) PutOption {
	return func(cfg *PutOptions) {
		cfg.Visibility = visibility
	}
}

// WithContentType sets the MIME Content-Type when writing a file.
func WithContentType(contentType string) PutOption {
	return func(cfg *PutOptions) {
		cfg.ContentType = contentType
	}
}

// WithContentLength sets the known stream byte length for PutStream.
func WithContentLength(length int64) PutOption {
	return func(cfg *PutOptions) {
		cfg.ContentLength = length
	}
}

// WithCacheControl sets the Cache-Control metadata/header when writing a file.
func WithCacheControl(cacheControl string) PutOption {
	return func(cfg *PutOptions) {
		cfg.CacheControl = cacheControl
	}
}

// WithContentDisposition sets the Content-Disposition metadata/header when writing a file.
func WithContentDisposition(disposition string) PutOption {
	return func(cfg *PutOptions) {
		cfg.ContentDisposition = disposition
	}
}

// WithMetadata sets a defensive copy of custom user metadata key-value pairs.
func WithMetadata(metadata map[string]string) PutOption {
	cloned := maps.Clone(metadata)
	return func(cfg *PutOptions) {
		cfg.Metadata = maps.Clone(cloned)
	}
}

// WithPutExtra sets a driver-specific extension parameter on PutOptions.Extra.
func WithPutExtra(key string, value any) PutOption {
	return func(cfg *PutOptions) {
		if cfg.Extra == nil {
			cfg.Extra = make(map[string]any, 1)
		}
		cfg.Extra[key] = value
	}
}

// URLOptions holds resolved configuration for TemporaryURL and TemporaryUploadURL operations.
type URLOptions struct {
	// Method overrides the HTTP method for presigning (e.g., "PUT" or "POST" for uploads).
	Method string
	// ContentType constrains upload Content-Type or overrides download response-content-type.
	ContentType string
	// ContentLength constrains expected upload byte size (-1 if unspecified).
	ContentLength int64
	// ContentDisposition overrides download response-content-disposition.
	ContentDisposition string
	// Visibility sets object ACL during presigned upload.
	Visibility Visibility
	// Headers specifies extra signed HTTP headers required on the request.
	Headers map[string]string
	// QueryParams specifies extra query parameters (e.g., image processing "x-oss-process").
	QueryParams map[string]string
	// Metadata specifies custom user metadata to bind to a presigned upload.
	Metadata map[string]string
	// Extra holds driver-specific extension parameters.
	Extra map[string]any
}

// URLOption configures URLOptions.
type URLOption func(*URLOptions)

// ResolveURLOptions applies opts onto default URLOptions (ContentLength: -1).
func ResolveURLOptions(opts ...URLOption) URLOptions {
	cfg := URLOptions{
		ContentLength: -1,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	return cfg
}

// WithURLMethod overrides the HTTP method used when generating a presigned URL.
func WithURLMethod(method string) URLOption {
	return func(cfg *URLOptions) {
		cfg.Method = method
	}
}

// WithURLContentType constrains upload Content-Type or sets download response Content-Type.
func WithURLContentType(contentType string) URLOption {
	return func(cfg *URLOptions) {
		cfg.ContentType = contentType
	}
}

// WithURLContentLength constrains expected byte length for presigned uploads.
func WithURLContentLength(length int64) URLOption {
	return func(cfg *URLOptions) {
		cfg.ContentLength = length
	}
}

// WithURLContentDisposition sets the response Content-Disposition for presigned downloads.
func WithURLContentDisposition(disposition string) URLOption {
	return func(cfg *URLOptions) {
		cfg.ContentDisposition = disposition
	}
}

// WithURLVisibility sets the target visibility for presigned uploads.
func WithURLVisibility(visibility Visibility) URLOption {
	return func(cfg *URLOptions) {
		cfg.Visibility = visibility
	}
}

// WithURLHeaders replaces signed request headers with a defensive copy of headers.
func WithURLHeaders(headers map[string]string) URLOption {
	cloned := maps.Clone(headers)
	return func(cfg *URLOptions) {
		cfg.Headers = maps.Clone(cloned)
	}
}

// WithURLHeader sets a single signed HTTP header on URLOptions.Headers.
func WithURLHeader(key, value string) URLOption {
	return func(cfg *URLOptions) {
		if cfg.Headers == nil {
			cfg.Headers = make(map[string]string, 1)
		}
		cfg.Headers[key] = value
	}
}

// WithURLQueryParams replaces extra query parameters with a defensive copy of params.
func WithURLQueryParams(params map[string]string) URLOption {
	cloned := maps.Clone(params)
	return func(cfg *URLOptions) {
		cfg.QueryParams = maps.Clone(cloned)
	}
}

// WithURLQueryParam sets a single extra query parameter on URLOptions.QueryParams.
func WithURLQueryParam(key, value string) URLOption {
	return func(cfg *URLOptions) {
		if cfg.QueryParams == nil {
			cfg.QueryParams = make(map[string]string, 1)
		}
		cfg.QueryParams[key] = value
	}
}

// WithURLMetadata replaces custom upload metadata with a defensive copy of metadata.
func WithURLMetadata(metadata map[string]string) URLOption {
	cloned := maps.Clone(metadata)
	return func(cfg *URLOptions) {
		cfg.Metadata = maps.Clone(cloned)
	}
}

// WithURLExtra sets a driver-specific extension parameter on URLOptions.Extra.
func WithURLExtra(key string, value any) URLOption {
	return func(cfg *URLOptions) {
		if cfg.Extra == nil {
			cfg.Extra = make(map[string]any, 1)
		}
		cfg.Extra[key] = value
	}
}
