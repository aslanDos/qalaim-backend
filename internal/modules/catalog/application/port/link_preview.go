package port

import "context"

// LinkPreview holds product metadata extracted from an external store URL.
type LinkPreview struct {
	URL        string
	Title      string
	Store      string
	ImageURL   string
	PriceMinor *int64
	Currency   *string
}

// LinkPreviewFetcher fetches and extracts product metadata from an external URL.
type LinkPreviewFetcher interface {
	Fetch(ctx context.Context, rawURL string) (LinkPreview, error)
}
