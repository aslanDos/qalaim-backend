package port

import (
	"context"
	"io"
)

// UploadImageInput contains the validated image payload to store in object storage.
type UploadImageInput struct {
	Key         string
	ContentType string
	Size        int64
	Body        io.Reader
}

// UploadImageResult describes a stored image object.
type UploadImageResult struct {
	Key         string
	URL         string
	ContentType string
	Size        int64
}

// ImageStorage defines object storage operations for catalog images.
type ImageStorage interface {
	Upload(ctx context.Context, input UploadImageInput) (UploadImageResult, error)
}
