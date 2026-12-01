package preview

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"time"

	"golang.org/x/net/html"

	"qalaim-backend/internal/modules/catalog/application/port"
	"qalaim-backend/internal/modules/catalog/domain"
	"qalaim-backend/internal/modules/catalog/domain/entity"
)

const (
	defaultFetchTimeout = 10 * time.Second
	maxHTMLBytes        = 2 << 20 // 2 MiB
	maxRedirects        = 5
	userAgent           = "QalaimBot/1.0 (+https://qalaim.app)"
)

// Fetcher fetches store product pages with SSRF protections and extracts JSON-LD / OpenGraph metadata.
type Fetcher struct {
	client          *http.Client
	allowPrivateIPs bool
}

// NewFetcher constructs a production SSRF-safe LinkPreviewFetcher.
func NewFetcher() *Fetcher {
	return newFetcher(false)
}

func newFetcher(allowPrivateIPs bool) *Fetcher {
	dialer := &net.Dialer{
		Timeout:   5 * time.Second,
		KeepAlive: 30 * time.Second,
	}

	transport := &http.Transport{
		Proxy:                 nil, // Ignore ambient proxy env vars to prevent SSRF bypasses.
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          10,
		IdleConnTimeout:       30 * time.Second,
		TLSHandshakeTimeout:   5 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			return dialSafe(ctx, dialer, network, addr, allowPrivateIPs)
		},
	}

	client := &http.Client{
		Timeout:   defaultFetchTimeout,
		Transport: transport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= maxRedirects {
				return errors.New("too many redirects")
			}
			if req.URL.Scheme != "http" && req.URL.Scheme != "https" {
				return domain.ErrInvalidURL
			}
			return nil
		},
	}

	return &Fetcher{
		client:          client,
		allowPrivateIPs: allowPrivateIPs,
	}
}

// Fetch downloads the target URL and extracts product metadata.
func (f *Fetcher) Fetch(ctx context.Context, rawURL string) (port.LinkPreview, error) {
	parsed, err := url.ParseRequestURI(rawURL)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return port.LinkPreview{}, domain.ErrInvalidURL
	}

	if !f.allowPrivateIPs && isDisallowedHostname(parsed.Hostname()) {
		return port.LinkPreview{}, domain.ErrPreviewBlockedURL
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, parsed.String(), nil)
	if err != nil {
		return port.LinkPreview{}, domain.ErrInvalidURL
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml;q=0.9,*/*;q=0.8")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9,ru;q=0.8")

	resp, err := f.client.Do(req)
	if err != nil {
		if errors.Is(err, domain.ErrPreviewBlockedURL) {
			return port.LinkPreview{}, domain.ErrPreviewBlockedURL
		}
		if errors.Is(err, domain.ErrInvalidURL) {
			return port.LinkPreview{}, domain.ErrInvalidURL
		}
		return port.LinkPreview{}, fmt.Errorf("%w: %w", domain.ErrPreviewFetchFailed, err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return port.LinkPreview{}, fmt.Errorf("%w: upstream status %d", domain.ErrPreviewFetchFailed, resp.StatusCode)
	}

	finalURL := parsed.String()
	if resp.Request != nil && resp.Request.URL != nil {
		finalURL = resp.Request.URL.String()
	}

	limited := io.LimitReader(resp.Body, maxHTMLBytes)
	return ParseHTML(finalURL, limited)
}

func dialSafe(ctx context.Context, dialer *net.Dialer, network, addr string, allowPrivateIPs bool) (net.Conn, error) {
	host, portStr, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, err
	}
	if !allowPrivateIPs && isDisallowedHostname(host) {
		return nil, domain.ErrPreviewBlockedURL
	}

	ips, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
	if err != nil {
		return nil, err
	}
	if len(ips) == 0 {
		return nil, fmt.Errorf("%w: no IP addresses resolved", domain.ErrPreviewFetchFailed)
	}

	for _, ip := range ips {
		if !allowPrivateIPs && isDisallowedIP(ip) {
			return nil, domain.ErrPreviewBlockedURL
		}
	}

	return dialer.DialContext(ctx, network, net.JoinHostPort(ips[0].String(), portStr))
}

func isDisallowedHostname(host string) bool {
	lower := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(host), "."))
	if lower == "" || lower == "localhost" || strings.HasSuffix(lower, ".localhost") || strings.HasSuffix(lower, ".local") || strings.HasSuffix(lower, ".internal") {
		return true
	}
	if ip, err := netip.ParseAddr(lower); err == nil {
		return isDisallowedIP(ip)
	}
	return false
}

var cgnatPrefix = netip.MustParsePrefix("100.64.0.0/10")

func isDisallowedIP(ip netip.Addr) bool {
	ip = ip.Unmap()
	return ip.IsLoopback() ||
		ip.IsPrivate() ||
		ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() ||
		ip.IsMulticast() ||
		ip.IsUnspecified() ||
		cgnatPrefix.Contains(ip)
}

// ParseHTML extracts product metadata from an HTML document using JSON-LD and OpenGraph/meta tags.
func ParseHTML(pageURL string, r io.Reader) (port.LinkPreview, error) {
	doc, err := html.Parse(r)
	if err != nil {
		return port.LinkPreview{}, fmt.Errorf("%w: parse html: %w", domain.ErrPreviewFetchFailed, err)
	}

	collected := collectHTMLSignals(doc)

	var preview port.LinkPreview
	preview.URL = pageURL
	if collected.canonicalURL != "" {
		if resolved := resolveURL(pageURL, collected.canonicalURL); resolved != "" {
			preview.URL = resolved
		}
	}

	// 1. Prefer JSON-LD Product schema when present.
	for _, rawLD := range collected.jsonLDBlocks {
		ld := extractProductFromJSONLD(rawLD)
		if preview.Title == "" && ld.title != "" {
			preview.Title = ld.title
		}
		if preview.Store == "" && ld.store != "" {
			preview.Store = ld.store
		}
		if preview.ImageURL == "" && ld.imageURL != "" {
			preview.ImageURL = ld.imageURL
		}
		if preview.Currency == nil && ld.currency != "" {
			curr := ld.currency
			preview.Currency = &curr
		}
		if preview.PriceMinor == nil && ld.priceRaw != "" {
			currencyCode := ""
			if preview.Currency != nil {
				currencyCode = *preview.Currency
			}
			if minor, ok := parsePriceMinor(ld.priceRaw, currencyCode); ok {
				preview.PriceMinor = &minor
			}
		}
	}

	// 2. Fallback to OpenGraph / Twitter / standard HTML tags.
	if preview.Title == "" {
		preview.Title = firstNonEmpty(
			collected.meta["og:title"],
			collected.meta["twitter:title"],
			collected.titleTag,
		)
	}
	if preview.ImageURL == "" {
		preview.ImageURL = firstNonEmpty(
			collected.meta["og:image"],
			collected.meta["og:image:secure_url"],
			collected.meta["twitter:image"],
			collected.meta["twitter:image:src"],
		)
	}
	if preview.Store == "" {
		preview.Store = firstNonEmpty(
			collected.meta["og:site_name"],
			hostToStoreName(preview.URL),
		)
	}
	if preview.Currency == nil {
		rawCurr := firstNonEmpty(
			collected.meta["product:price:currency"],
			collected.meta["og:price:currency"],
		)
		if normCurr, ok := normalizeCurrencyCode(rawCurr); ok {
			preview.Currency = &normCurr
		}
	}
	if preview.PriceMinor == nil {
		rawPrice := firstNonEmpty(
			collected.meta["product:price:amount"],
			collected.meta["og:price:amount"],
		)
		if rawPrice != "" {
			currencyCode := ""
			if preview.Currency != nil {
				currencyCode = *preview.Currency
			}
			if minor, ok := parsePriceMinor(rawPrice, currencyCode); ok {
				preview.PriceMinor = &minor
			}
		}
	}

	// Ensure priceMinor and currency are paired cleanly for CatalogItem compatibility.
	if preview.PriceMinor != nil && preview.Currency == nil {
		preview.PriceMinor = nil
	}
	if preview.Currency != nil && preview.PriceMinor == nil {
		preview.Currency = nil
	}

	preview.Title = truncateRunes(strings.TrimSpace(preview.Title), entity.MaxItemTitleLength)
	preview.Store = truncateRunes(strings.TrimSpace(preview.Store), entity.MaxItemStoreLength)
	preview.ImageURL = resolveURL(preview.URL, preview.ImageURL)

	return preview, nil
}

type htmlSignals struct {
	titleTag     string
	canonicalURL string
	meta         map[string]string
	jsonLDBlocks []string
}

func collectHTMLSignals(doc *html.Node) htmlSignals {
	signals := htmlSignals{
		meta: make(map[string]string),
	}

	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			switch strings.ToLower(n.Data) {
			case "title":
				if signals.titleTag == "" && n.FirstChild != nil {
					signals.titleTag = strings.TrimSpace(collectText(n))
				}
			case "meta":
				key := strings.ToLower(strings.TrimSpace(firstNonEmpty(getAttr(n, "property"), getAttr(n, "name"))))
				val := strings.TrimSpace(getAttr(n, "content"))
				if key != "" && val != "" {
					if _, exists := signals.meta[key]; !exists {
						signals.meta[key] = val
					}
				}
			case "link":
				if strings.EqualFold(strings.TrimSpace(getAttr(n, "rel")), "canonical") && signals.canonicalURL == "" {
					signals.canonicalURL = strings.TrimSpace(getAttr(n, "href"))
				}
			case "script":
				if strings.Contains(strings.ToLower(getAttr(n, "type")), "ld+json") {
					if raw := strings.TrimSpace(collectText(n)); raw != "" {
						signals.jsonLDBlocks = append(signals.jsonLDBlocks, raw)
					}
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	return signals
}

func collectText(n *html.Node) string {
	var sb strings.Builder
	var walk func(*html.Node)
	walk = func(cur *html.Node) {
		if cur.Type == html.TextNode {
			sb.WriteString(cur.Data)
		}
		for c := cur.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return sb.String()
}

func getAttr(n *html.Node, name string) string {
	for _, a := range n.Attr {
		if strings.EqualFold(a.Key, name) {
			return a.Val
		}
	}
	return ""
}

type ldProduct struct {
	title    string
	store    string
	imageURL string
	priceRaw string
	currency string
}

func extractProductFromJSONLD(raw string) ldProduct {
	var parsed any
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		return ldProduct{}
	}
	return findProductNode(parsed)
}

func findProductNode(node any) ldProduct {
	switch v := node.(type) {
	case []any:
		for _, item := range v {
			if found := findProductNode(item); found.title != "" || found.priceRaw != "" || found.imageURL != "" {
				return found
			}
		}
	case map[string]any:
		if hasProductType(v["@type"]) {
			res := ldProduct{
				title:    asString(v["name"]),
				imageURL: extractImageField(v["image"]),
				store:    extractBrandName(v["brand"]),
			}
			res.priceRaw, res.currency = extractOfferPrice(v["offers"])
			return res
		}
		if graph, ok := v["@graph"]; ok {
			return findProductNode(graph)
		}
	}
	return ldProduct{}
}

func hasProductType(val any) bool {
	switch t := val.(type) {
	case string:
		return strings.EqualFold(strings.TrimSpace(t), "Product")
	case []any:
		for _, item := range t {
			if hasProductType(item) {
				return true
			}
		}
	}
	return false
}

func extractImageField(val any) string {
	switch img := val.(type) {
	case string:
		return strings.TrimSpace(img)
	case []any:
		for _, item := range img {
			if s := extractImageField(item); s != "" {
				return s
			}
		}
	case map[string]any:
		return firstNonEmpty(asString(img["url"]), asString(img["contentUrl"]))
	}
	return ""
}

func extractBrandName(val any) string {
	switch b := val.(type) {
	case string:
		return strings.TrimSpace(b)
	case map[string]any:
		return asString(b["name"])
	case []any:
		for _, item := range b {
			if s := extractBrandName(item); s != "" {
				return s
			}
		}
	}
	return ""
}

func extractOfferPrice(val any) (string, string) {
	switch o := val.(type) {
	case []any:
		for _, item := range o {
			p, c := extractOfferPrice(item)
			if p != "" || c != "" {
				return p, c
			}
		}
	case map[string]any:
		price := firstNonEmpty(asScalarString(o["price"]), asScalarString(o["lowPrice"]))
		curr, _ := normalizeCurrencyCode(asString(o["priceCurrency"]))
		return price, curr
	}
	return "", ""
}

func asString(val any) string {
	s, ok := val.(string)
	if !ok {
		return ""
	}
	return strings.TrimSpace(s)
}

func asScalarString(val any) string {
	switch v := val.(type) {
	case string:
		return strings.TrimSpace(v)
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	default:
		return ""
	}
}

func normalizeCurrencyCode(raw string) (string, bool) {
	trimmed := strings.ToUpper(strings.TrimSpace(raw))
	if len(trimmed) != 3 {
		return "", false
	}
	for i := 0; i < 3; i++ {
		if trimmed[i] < 'A' || trimmed[i] > 'Z' {
			return "", false
		}
	}
	return trimmed, true
}

func parsePriceMinor(raw, currency string) (int64, bool) {
	var cleaned strings.Builder
	for _, r := range raw {
		if (r >= '0' && r <= '9') || r == '.' || r == ',' {
			cleaned.WriteRune(r)
		}
	}
	s := cleaned.String()
	if s == "" {
		return 0, false
	}

	// Normalize thousand vs decimal separators.
	lastDot := strings.LastIndexByte(s, '.')
	lastComma := strings.LastIndexByte(s, ',')
	switch {
	case lastDot >= 0 && lastComma >= 0:
		if lastComma > lastDot {
			// European style: 1.299,50 -> 1299.50
			s = strings.ReplaceAll(s, ".", "")
			s = strings.Replace(s, ",", ".", 1)
		} else {
			// US style: 1,299.50 -> 1299.50
			s = strings.ReplaceAll(s, ",", "")
		}
	case lastComma >= 0:
		// If 1 or 2 digits follow comma (e.g. 140,50), treat comma as decimal separator; otherwise thousand separator.
		after := len(s) - lastComma - 1
		if after == 1 || after == 2 {
			s = strings.Replace(s, ",", ".", 1)
		} else {
			s = strings.ReplaceAll(s, ",", "")
		}
	}

	val, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(val) || math.IsInf(val, 0) || val < 0 {
		return 0, false
	}

	scale := math.Pow10(currencyDecimals(currency))
	return int64(math.Round(val * scale)), true
}

func currencyDecimals(currency string) int {
	switch strings.ToUpper(currency) {
	case "JPY", "KRW", "VND":
		return 0
	default:
		return 2
	}
}

func resolveURL(baseRaw, targetRaw string) string {
	trimmed := strings.TrimSpace(targetRaw)
	if trimmed == "" {
		return ""
	}
	baseParsed, err := url.Parse(baseRaw)
	if err != nil {
		return ""
	}
	targetParsed, err := url.Parse(trimmed)
	if err != nil {
		return ""
	}
	resolved := baseParsed.ResolveReference(targetParsed).String()
	normalized, err := entity.NormalizeOptionalURL(resolved)
	if err != nil {
		return ""
	}
	return normalized
}

func hostToStoreName(rawURL string) string {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return ""
	}
	host := strings.TrimPrefix(strings.ToLower(parsed.Hostname()), "www.")
	return host
}

func truncateRunes(s string, max int) string {
	if max <= 0 {
		return ""
	}
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	return string(runes[:max])
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if trimmed := strings.TrimSpace(v); trimmed != "" {
			return trimmed
		}
	}
	return ""
}
