package preview

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"qalaim-backend/internal/modules/catalog/domain"
)

func TestParseHTML_JSONLDProduct(t *testing.T) {
	t.Parallel()

	doc := `<!doctype html>
<html>
<head>
  <title>Ignored Title</title>
  <link rel="canonical" href="/products/pegasus-41">
  <meta property="og:site_name" content="Fallback Store">
  <script type="application/ld+json">
  {
    "@context": "https://schema.org",
    "@graph": [
      {
        "@type": "WebPage",
        "name": "Page"
      },
      {
        "@type": "Product",
        "name": "Pegasus 41 Running Shoes",
        "image": ["/images/pegasus-41.jpg"],
        "brand": {"@type": "Brand", "name": "Nike"},
        "offers": [
          {
            "@type": "Offer",
            "price": "140.00",
            "priceCurrency": "usd"
          }
        ]
      }
    ]
  }
  </script>
</head>
<body></body>
</html>`

	res, err := ParseHTML("https://shop.example.com/item?ref=1", strings.NewReader(doc))
	require.NoError(t, err)
	assert.Equal(t, "https://shop.example.com/products/pegasus-41", res.URL)
	assert.Equal(t, "Pegasus 41 Running Shoes", res.Title)
	assert.Equal(t, "Nike", res.Store)
	assert.Equal(t, "https://shop.example.com/images/pegasus-41.jpg", res.ImageURL)
	require.NotNil(t, res.PriceMinor)
	assert.Equal(t, int64(14000), *res.PriceMinor)
	require.NotNil(t, res.Currency)
	assert.Equal(t, "USD", *res.Currency)
}

func TestParseHTML_OpenGraphFallbackAndPriceFormats(t *testing.T) {
	t.Parallel()

	doc := `<!doctype html>
<html>
<head>
  <meta property="og:title" content="Espresso Machine">
  <meta property="og:site_name" content="Coffee Hub">
  <meta property="og:image" content="https://cdn.example.com/espresso.png">
  <meta property="product:price:amount" content="1.299,50">
  <meta property="product:price:currency" content="EUR">
</head>
</html>`

	res, err := ParseHTML("https://www.coffeehub.example.com/p/1", strings.NewReader(doc))
	require.NoError(t, err)
	assert.Equal(t, "Espresso Machine", res.Title)
	assert.Equal(t, "Coffee Hub", res.Store)
	assert.Equal(t, "https://cdn.example.com/espresso.png", res.ImageURL)
	require.NotNil(t, res.PriceMinor)
	assert.Equal(t, int64(129950), *res.PriceMinor)
	require.NotNil(t, res.Currency)
	assert.Equal(t, "EUR", *res.Currency)

	jpyDoc := `<!doctype html>
<html>
<head>
  <title>Matcha Whisk</title>
  <meta property="og:price:amount" content="3,500">
  <meta property="og:price:currency" content="JPY">
</head>
</html>`

	jpyRes, err := ParseHTML("https://www.kyoto.example.jp/whisk", strings.NewReader(jpyDoc))
	require.NoError(t, err)
	assert.Equal(t, "Matcha Whisk", jpyRes.Title)
	assert.Equal(t, "kyoto.example.jp", jpyRes.Store)
	require.NotNil(t, jpyRes.PriceMinor)
	assert.Equal(t, int64(3500), *jpyRes.PriceMinor)
	require.NotNil(t, jpyRes.Currency)
	assert.Equal(t, "JPY", *jpyRes.Currency)
}

func TestFetcher_SSRFProtection(t *testing.T) {
	t.Parallel()

	f := NewFetcher()
	blockedURLs := []string{
		"http://localhost:8080/secret",
		"http://127.0.0.1:9000/minio",
		"http://169.254.169.254/latest/meta-data/",
		"http://10.0.0.1/admin",
		"http://[::1]/local",
	}

	for _, u := range blockedURLs {
		_, err := f.Fetch(context.Background(), u)
		assert.ErrorIs(t, err, domain.ErrPreviewBlockedURL, "expected blocked error for %s", u)
	}
}

func TestFetcher_FetchSuccessAndUpstreamError(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/not-found" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(`<html><head><meta property="og:title" content="Test Item"><meta property="og:site_name" content="Demo Store"></head></html>`))
	}))
	defer srv.Close()

	f := newFetcher(true)

	res, err := f.Fetch(context.Background(), srv.URL+"/product")
	require.NoError(t, err)
	assert.Equal(t, "Test Item", res.Title)
	assert.Equal(t, "Demo Store", res.Store)

	_, err = f.Fetch(context.Background(), srv.URL+"/not-found")
	assert.ErrorIs(t, err, domain.ErrPreviewFetchFailed)
}
