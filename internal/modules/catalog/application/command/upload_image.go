package command

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"

	"github.com/google/uuid"

	"qalaim-backend/internal/modules/catalog/application/port"
	"qalaim-backend/internal/modules/catalog/domain"
)

const defaultMaxImageBytes int64 = 5 << 20

var allowedImageExtensions = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
	"image/gif":  ".gif",
}

// UploadImageCommand contains inputs for uploading a catalog item image.
type UploadImageCommand struct {
	UserID uuid.UUID
	Body   io.Reader
}

// UploadImageHandler validates and stores an uploaded catalog image in object storage.
type UploadImageHandler struct {
	storage       port.ImageStorage
	maxImageBytes int64
}

// NewUploadImageHandler constructs an UploadImageHandler.
func NewUploadImageHandler(storage port.ImageStorage, maxImageBytes int64) *UploadImageHandler {
	if maxImageBytes <= 0 {
		maxImageBytes = defaultMaxImageBytes
	}
	return &UploadImageHandler{
		storage:       storage,
		maxImageBytes: maxImageBytes,
	}
}

// Handle reads, validates, and uploads an image to object storage.
func (h *UploadImageHandler) Handle(ctx context.Context, cmd UploadImageCommand) (port.UploadImageResult, error) {
	if h.storage == nil {
		return port.UploadImageResult{}, domain.ErrImageStorageDisabled
	}
	if cmd.Body == nil {
		return port.UploadImageResult{}, domain.ErrEmptyImage
	}

	data, err := io.ReadAll(io.LimitReader(cmd.Body, h.maxImageBytes+1))
	if err != nil {
		return port.UploadImageResult{}, fmt.Errorf("read image body: %w", err)
	}
	if len(data) == 0 {
		return port.UploadImageResult{}, domain.ErrEmptyImage
	}
	if int64(len(data)) > h.maxImageBytes {
		return port.UploadImageResult{}, domain.ErrImageTooLarge
	}

	contentType := http.DetectContentType(data)
	ext, ok := allowedImageExtensions[contentType]
	if !ok {
		return port.UploadImageResult{}, domain.ErrUnsupportedImageType
	}

	imageID, err := uuid.NewV7()
	if err != nil {
		imageID = uuid.New()
	}

	key := fmt.Sprintf("catalog/%s/%s%s", cmd.UserID.String(), imageID.String(), ext)
	return h.storage.Upload(ctx, port.UploadImageInput{
		Key:         key,
		ContentType: contentType,
		Size:        int64(len(data)),
		Body:        bytes.NewReader(data),
	})
}
