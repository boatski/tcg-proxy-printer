// Package scraper fetches a tcgcollector.com set page and extracts the
// cards listed as missing from the collection behind a public share link.
package scraper

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"golang.org/x/net/html"

	"github.com/boatski/tcg-proxy-printer/internal/model"
)

// MissingFilter is the tcgcollector cardSource value that restricts the page
// to cards not in the viewed collection.
const MissingFilter = "notInCardCollection"

const userAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0.0.0 Safari/537.36 tcg-proxy-printer"

// ErrBlocked reports that tcgcollector (via Cloudflare) answered with an
// interactive challenge instead of the set page.
var ErrBlocked = errors.New("tcgcollector answered with a Cloudflare challenge; open the link in a browser, save the page (Cmd+S / Ctrl+S), and pass it with --html-file")

// ErrNoShareToken reports a set URL without the viewUser share token, e.g.
// a plain set-browser link. Anonymously there is then no collection context
// and "not in collection" matches every card in the set.
var ErrNoShareToken = errors.New("URL has no viewUser=<share-id>: tcgcollector would not know whose collection you mean, and every card counts as missing. Use the link from the Share button on your collection page (it contains viewUser=<id>), or pass --cards-file/--html-file")

// NormalizeURL returns the fetch URL for a user-supplied tcgcollector link,
// ensuring the not-in-collection filter is active. All other query
// parameters (viewUser, setCardCountMode, ...) are preserved as-is.
func NormalizeURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", errors.New("empty URL")
	}
	u, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("invalid URL: %w", err)
	}
	if u.Scheme == "" {
		u.Scheme = "https"
	}
	if u.Host == "" {
		return "", fmt.Errorf("%q does not look like a URL", raw)
	}
	q := u.Query()
	if q.Get("viewUser") == "" {
		return "", ErrNoShareToken
	}
	if q.Get("cardSource") == "" {
		q.Set("cardSource", MissingFilter)
	}
	u.RawQuery = q.Encode()
	return u.String(), nil
}

// Fetch retrieves a set page. It performs exactly one GET per run.
func Fetch(fetchURL string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, fetchURL, nil)
	if err != nil {
		return nil, fmt.Errorf("invalid request: %w", err)
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")

	client := &http.Client{Timeout: 45 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetching %s: %w", fetchURL, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("tcgcollector returned HTTP %d for %s", resp.StatusCode, fetchURL)
	}
	if resp.Header.Get("Cf-Mitigated") == "challenge" {
		return nil, ErrBlocked
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 12<<20))
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}
	if looksLikeChallenge(data) {
		return nil, ErrBlocked
	}
	return data, nil
}

var challengeMarkers = []string{
	"Just a moment",
	"challenge-platform",
	"cf-turnstile",
}

func looksLikeChallenge(data []byte) bool {
	head := data
	if len(head) > 64<<10 {
		head = head[:64<<10]
	}
	s := string(head)
	for _, m := range challengeMarkers {
		if strings.Contains(s, m) {
			return true
		}
	}
	return false
}

// ParseHTML extracts the set name and the listed cards from a set page.
//
// When the page reports the not-in-collection filter is active, every
// result item is treated as missing. Otherwise (a plain "All" page), only
// items whose owned-count spinner reads 0 are kept, so an unfiltered saved
// page still yields just the missing cards.
func ParseHTML(data []byte) (*model.ProxySet, error) {
	doc, err := html.Parse(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("parsing HTML: %w", err)
	}

	parsed := parseSetPage(doc)
	if parsed.SetName == "" {
		return nil, errors.New("set name not found; is this a tcgcollector set page?")
	}
	if len(parsed.Cards) == 0 {
		return nil, fmt.Errorf("no cards found on the page for %q; check that the link uses cardSource=%s and a valid viewUser share id", parsed.SetName, MissingFilter)
	}
	return parsed, nil
}

// countRE matches the "25/141 not in collection" header.
var countRE = regexp.MustCompile(`(\d+)\s*/\s*(\d+)`)

// titleNameRE strips the trailing " (Set 084/103)" from a card title.
var titleNameRE = regexp.MustCompile(`\s*\([^()]*\)\s*$`)

// titleNumberRE is a fallback for the card number inside a title.
var titleNumberRE = regexp.MustCompile(`(\d+/\d+)`)

type rawCard struct {
	title  string
	number string
	owned  int
}

func parseSetPage(doc *html.Node) *model.ProxySet {
	set := &model.ProxySet{}
	var items []rawCard
	filterActive := false

	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			id := attr(n, "id")
			cls := attr(n, "class")
			switch {
			case id == "cards-page-header-title-main-text" && set.SetName == "":
				set.SetName = strings.TrimSpace(textContent(n))
			case id == "card-search-result":
				filterActive = hasClass(cls, "card-source-not-in-card-collection")
			case id == "card-search-result-title" && set.TotalCount == 0:
				if m := countRE.FindStringSubmatch(strings.TrimSpace(textContent(n))); m != nil {
					set.TotalCount, _ = strconv.Atoi(m[2])
				}
			}
			if hasClass(cls, "card-search-result-item") {
				items = append(items, extractCard(n))
				return // subtree already consumed
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)

	for _, item := range items {
		if item.owned > 0 && !filterActive {
			continue // owned card on an unfiltered page
		}
		name := titleNameRE.ReplaceAllString(strings.TrimSpace(item.title), "")
		number := strings.TrimSpace(item.number)
		if name == "" {
			continue
		}
		if number == "" {
			number = titleNumberRE.FindString(strings.TrimSpace(item.title))
		}
		set.Cards = append(set.Cards, model.Card{Name: name, Number: number})
	}
	return set
}

func extractCard(n *html.Node) rawCard {
	var card rawCard
	var walk func(*html.Node)
	walk = func(m *html.Node) {
		if m.Type == html.ElementNode {
			cls := attr(m, "class")
			switch {
			case card.title == "" && hasClass(cls, "card-image-grid-item-link"):
				card.title = attr(m, "title")
			case card.number == "" && hasClass(cls, "card-image-grid-item-info-overlay-number"):
				card.number = textContent(m)
			case hasClass(cls, "number-spinner-value"):
				if v, err := strconv.Atoi(strings.TrimSpace(textContent(m))); err == nil {
					card.owned = v
				}
			}
		}
		for c := m.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return card
}

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

func hasClass(cls, want string) bool {
	for _, c := range strings.Fields(cls) {
		if c == want {
			return true
		}
	}
	return false
}

func textContent(n *html.Node) string {
	var sb strings.Builder
	var walk func(*html.Node)
	walk = func(m *html.Node) {
		if m.Type == html.TextNode {
			sb.WriteString(m.Data)
			return
		}
		for c := m.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return sb.String()
}
