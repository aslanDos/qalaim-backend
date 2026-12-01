package query

import (
	"context"
	"strings"

	"qalaim-backend/internal/modules/catalog/application/port"
	"qalaim-backend/internal/modules/catalog/domain"
	"qalaim-backend/internal/modules/catalog/domain/entity"
)

// PreviewLinkHandler validates a target store URL and extracts product metadata.
type PreviewLinkHandler struct {
	fetcher port.LinkPreviewFetcher
}

// NewPreviewLinkHandler constructs a PreviewLinkHandler.
func NewPreviewLinkHandler(fetcher port.LinkPreviewFetcher) *PreviewLinkHandler {
	return &PreviewLinkHandler{fetcher: fetcher}
}

// Handle validates rawURL as a non-empty HTTP/HTTPS URL and fetches metadata preview.
func (h *PreviewLinkHandler) Handle(ctx context.Context, rawURL string) (port.LinkPreview, error) {
	if strings.TrimSpace(rawURL) == "" {
		return port.LinkPreview{}, domain.ErrInvalidURL
	}
	normalized, err := entity.NormalizeOptionalURL(rawURL)
	if err != nil || normalized == "" {
		return port.LinkPreview{}, domain.ErrInvalidURL
	}
	return h.fetcher.Fetch(ctx, normalized)
}
