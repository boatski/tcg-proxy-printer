package render

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/phpdave11/gofpdf"

	"github.com/boatski/tcg-proxy-printer/internal/fonts"
	"github.com/boatski/tcg-proxy-printer/internal/model"
)

func sampleSet(n int) *model.ProxySet {
	cards := make([]model.Card, 0, n)
	for range n {
		cards = append(cards, model.Card{
			Name:   "Test Card Number Three",
			Number: "001/103",
		})
	}
	// A couple of awkward names to exercise auto-shrink and wrapping.
	if n > 1 {
		cards[1] = model.Card{Name: "Ultra Prismatic Rainbow Legend Dragonite EX-GX Ultra Phantom Rare", Number: "104/103"}
	}
	return &model.ProxySet{SetName: "Delta Reign", Cards: cards}
}

func newTestFpdf(t *testing.T) *gofpdf.Fpdf {
	t.Helper()
	f := gofpdf.New("P", "in", "letter", "")
	f.AddUTF8FontFromBytes("Inter", "", fonts.Regular)
	f.AddUTF8FontFromBytes("Inter", "B", fonts.Bold)
	return f
}

// Regression: GetStringWidth returns inches, not points — names must wrap
// within the card and never overflow at 13pt.
func TestFitNameWrapsLongName(t *testing.T) {
	f := newTestFpdf(t)
	for _, name := range []string{
		"Long Card Name That Wraps Two Lines Easily Here",
		"Ultra Prismatic Rainbow Legend Dragonite EX-GX Ultra Phantom Rare",
	} {
		size, lines := fitName(f, name, innerW)
		if len(lines) != 2 {
			t.Errorf("%q: lines = %d, want 2 at size %.1f", name, len(lines), size)
		}
		for _, line := range lines {
			f.SetFont("Inter", "B", size)
			if w := f.GetStringWidth(line); w > innerW {
				t.Errorf("%q: line %q width %.3f > %.2f", name, line, w, innerW)
			}
		}
	}
}

func TestFitNameShortNameSingleLine(t *testing.T) {
	f := newTestFpdf(t)
	size, lines := fitName(f, "Pikachu", innerW)
	if len(lines) != 1 || size != nameMaxPt {
		t.Errorf("got %d lines at %.1f, want 1 line at %.1f", len(lines), size, nameMaxPt)
	}
}

func TestRenderPDF(t *testing.T) {
	out := filepath.Join(t.TempDir(), "out.pdf")
	sheets, err := RenderPDF(sampleSet(25), out)
	if err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}
	if sheets != 3 {
		t.Errorf("sheets = %d, want 3 (25 cards / 9 per sheet)", sheets)
	}
	info, err := os.Stat(out)
	if err != nil {
		t.Fatalf("stat output: %v", err)
	}
	if info.Size() < 2000 {
		t.Errorf("PDF suspiciously small: %d bytes", info.Size())
	}
}

func TestRenderPDFExactSheetCount(t *testing.T) {
	out := filepath.Join(t.TempDir(), "out.pdf")
	sheets, err := RenderPDF(sampleSet(9), out)
	if err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}
	if sheets != 1 {
		t.Errorf("sheets = %d, want 1", sheets)
	}
}

func TestRenderPDFEmptyErrors(t *testing.T) {
	if _, err := RenderPDF(&model.ProxySet{SetName: "Empty"}, filepath.Join(t.TempDir(), "x.pdf")); err == nil {
		t.Fatal("expected error for empty card list")
	}
}
