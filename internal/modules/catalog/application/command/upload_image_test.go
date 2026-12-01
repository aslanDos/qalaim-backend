package command_test

import (
	"bytes"
	"context"
	"io"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"qalaim-backend/internal/modules/catalog/application/command"
	"qalaim-backend/internal/modules/catalog/application/port"
	"qalaim-backend/internal/modules/catalog/domain"
)

type stubImageStorage struct {
	lastInput port.UploadImageInput
	bodyBytes []byte
}

func (s *stubImageStorage) Upload(_ context.Context, input port.UploadImageInput) (port.UploadImageResult, error) {
	s.lastInput = input
	raw, err := io.ReadAll(input.Body)
	if err != nil {
		return port.UploadImageResult{}, err
	}
	s.bodyBytes = raw
	return port.UploadImageResult{
		Key:         input.Key,
		URL:         "http://localhost:9000/qalaim/" + input.Key,
		ContentType: input.ContentType,
		Size:        input.Size,
	}, nil
}

func TestUploadImageHandler(t *testing.T) {
	userID := uuid.New()
	pngHeader := []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n', 0x00, 0x00, 0x00, 0x0d}

	// Disabled storage
	disabled := command.NewUploadImageHandler(nil, 1024)
	_, err := disabled.Handle(context.Background(), command.UploadImageCommand{
		UserID: userID,
		Body:   bytes.NewReader(pngHeader),
	})
	assert.ErrorIs(t, err, domain.ErrImageStorageDisabled)

	storage := &stubImageStorage{}
	h := command.NewUploadImageHandler(storage, 64)

	// Empty image
	_, err = h.Handle(context.Background(), command.UploadImageCommand{
		UserID: userID,
		Body:   bytes.NewReader(nil),
	})
	assert.ErrorIs(t, err, domain.ErrEmptyImage)

	// Too large
	_, err = h.Handle(context.Background(), command.UploadImageCommand{
		UserID: userID,
		Body:   bytes.NewReader(bytes.Repeat([]byte("a"), 65)),
	})
	assert.ErrorIs(t, err, domain.ErrImageTooLarge)

	// Unsupported type (plain text)
	_, err = h.Handle(context.Background(), command.UploadImageCommand{
		UserID: userID,
		Body:   strings.NewReader("not an image"),
	})
	assert.ErrorIs(t, err, domain.ErrUnsupportedImageType)

	// Valid PNG
	res, err := h.Handle(context.Background(), command.UploadImageCommand{
		UserID: userID,
		Body:   bytes.NewReader(pngHeader),
	})
	require.NoError(t, err)
	assert.Equal(t, "image/png", res.ContentType)
	assert.Equal(t, int64(len(pngHeader)), res.Size)
	assert.Contains(t, res.Key, "catalog/"+userID.String()+"/")
	assert.True(t, strings.HasSuffix(res.Key, ".png"))
	assert.Equal(t, "http://localhost:9000/qalaim/"+res.Key, res.URL)
	assert.Equal(t, pngHeader, storage.bodyBytes)
}
