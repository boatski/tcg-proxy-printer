package scraper

import (
	"errors"
	"os"
	"testing"
)

func TestParseFixture(t *testing.T) {
	data, err := os.ReadFile("testdata/delta-reign-missing.html")
	if err != nil {
		t.Fatalf("reading fixture: %v", err)
	}
	set, err := ParseHTML(data)
	if err != nil {
		t.Fatalf("ParseHTML: %v", err)
	}
	if set.SetName != "Delta Reign" {
		t.Errorf("SetName = %q, want %q", set.SetName, "Delta Reign")
	}
	if set.TotalCount != 141 {
		t.Errorf("TotalCount = %d, want 141", set.TotalCount)
	}
	if len(set.Cards) != 25 {
		t.Fatalf("len(Cards) = %d, want 25", len(set.Cards))
	}
	first := set.Cards[0]
	if first.Name != "Mega Rayquaza ex" || first.Number != "084/103" {
		t.Errorf("first card = %+v, want {Mega Rayquaza ex, 084/103}", first)
	}
	for i, c := range set.Cards {
		if c.Name == "" || c.Number == "" {
			t.Errorf("card %d has empty name or number: %+v", i, c)
		}
	}
}

func TestNormalizeURL(t *testing.T) {
	got, err := NormalizeURL("https://www.tcgcollector.com/sets/111247/delta-reign?viewUser=24596")
	if err != nil {
		t.Fatalf("NormalizeURL: %v", err)
	}
	want := "https://www.tcgcollector.com/sets/111247/delta-reign?cardSource=notInCardCollection&viewUser=24596"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}

	// An explicit filter must be preserved untouched.
	explicit := "https://www.tcgcollector.com/sets/111247/delta-reign?cardSource=all&viewUser=1"
	got, err = NormalizeURL(explicit)
	if err != nil {
		t.Fatalf("NormalizeURL: %v", err)
	}
	if got != explicit {
		t.Errorf("got %q, want unchanged %q", got, explicit)
	}
}

func TestNormalizeURLRequiresShareToken(t *testing.T) {
	// Without viewUser there is no collection context — the whole set would
	// silently count as missing. Must fail before any fetch.
	_, err := NormalizeURL("https://www.tcgcollector.com/sets/11820/30th-celebration?cardSource=notInCardCollection")
	if !errors.Is(err, ErrNoShareToken) {
		t.Fatalf("err = %v, want ErrNoShareToken", err)
	}
}

func TestParseUnfilteredPageExcludesOwned(t *testing.T) {
	// A plain "All" page: only the item whose owned spinner reads 0 is missing.
	const page = `<html><body>
<h1 id="cards-page-header-title-main-text">Delta Reign</h1>
<div id="card-search-result" class="card-source-all">
  <div id="card-search-result-title"><span id="card-search-result-entity-numerator-card-count">1</span>/141</div>
  <div id="card-image-grid">
    <div class="card-image-grid-item card-search-result-item" data-card-id="1">
      <a href="/cards/1/a-delta-reign-001-103" title="Bulbasaur (Delta Reign 001/103)" class="card-image-grid-item-link">
        <div class="card-image-grid-item-info-overlay-number">001/103</div>
      </a>
      <div class="number-spinner-value">0</div>
    </div>
    <div class="card-image-grid-item card-search-result-item" data-card-id="2">
      <a href="/cards/2/b-delta-reign-002-103" title="Charmander (Delta Reign 002/103)" class="card-image-grid-item-link">
        <div class="card-image-grid-item-info-overlay-number">002/103</div>
      </a>
      <div class="number-spinner-value">2</div>
    </div>
  </div>
</div>
</body></html>`

	set, err := ParseHTML([]byte(page))
	if err != nil {
		t.Fatalf("ParseHTML: %v", err)
	}
	if len(set.Cards) != 1 {
		t.Fatalf("len(Cards) = %d, want 1 (owned card must be excluded)", len(set.Cards))
	}
	if set.Cards[0].Name != "Bulbasaur" || set.Cards[0].Number != "001/103" {
		t.Errorf("card = %+v, want {Bulbasaur, 001/103}", set.Cards[0])
	}
}

func TestParseHTMLRejectsNonSetPage(t *testing.T) {
	if _, err := ParseHTML([]byte("<html><body><p>nothing here</p></body></html>")); err == nil {
		t.Fatal("expected error for a page without a set header")
	}
}
