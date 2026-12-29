// Package render lays out missing cards on US-letter proxy sheets as a
// vector PDF with shared cut lines and a 1-inch calibration ruler.
package render

import (
	"errors"
	"fmt"
	"strings"

	"github.com/phpdave11/gofpdf"

	"github.com/boatski/tcg-proxy-printer/internal/fonts"
	"github.com/boatski/tcg-proxy-printer/internal/model"
)

// Page geometry (inches). Cards are printed slightly under the 2.5x3.5
// nominal so a full 3x3 grid fits letter paper while staying inside the
// unprintable-margin zone of typical home printers (0.4 in top/bottom).
const (
	pageW    = 8.5
	pageH    = 11.0
	cardW    = 2.4
	cardH    = 3.4
	cols     = 3
	rows     = 3
	perSheet = cols * rows

	gridW   = cols * cardW        // 7.2
	gridH   = rows * cardH        // 10.2
	marginX = (pageW - gridW) / 2 // 0.65
	marginY = (pageH - gridH) / 2 // 0.4

	cutLineWidth    = 0.008 // ~0.6 pt dashed cut guides
	borderInset     = 0.09  // solid card frame inside the cut line
	borderLineWidth = 0.013 // ~0.9 pt card frame
	innerPad        = 0.14
	innerW          = cardW - 2*innerPad
	blockGap        = 0.10
	lineGap         = 0.08
)

// Dash pattern for cut guides (inches).
var cutDash = []float64{0.08, 0.04}

const (
	setNamePt = 10.0
	numberPt  = 10.0
	nameMaxPt = 13.0
	nameMinPt = 7.0
)

// RenderPDF writes one or more letter-sized sheets of proxy cards.
func RenderPDF(set *model.ProxySet, outPath string) (int, error) {
	if set == nil || len(set.Cards) == 0 {
		return 0, errors.New("no cards to render")
	}
	f := gofpdf.New("P", "in", "letter", "")
	f.SetMargins(0, 0, 0)
	f.SetAutoPageBreak(false, 0)

	f.AddUTF8FontFromBytes("Inter", "", fonts.Regular)
	f.AddUTF8FontFromBytes("Inter", "B", fonts.Bold)

	chunks := chunkCards(set.Cards, perSheet)
	for i, chunk := range chunks {
		f.AddPage()
		drawSheet(f, set, chunk, i+1, len(chunks))
	}
	if err := f.OutputFileAndClose(outPath); err != nil {
		return 0, fmt.Errorf("writing %s: %w", outPath, err)
	}
	return len(chunks), nil
}

func chunkCards(cards []model.Card, n int) [][]model.Card {
	var chunks [][]model.Card
	for i := 0; i < len(cards); i += n {
		end := i + n
		if end > len(cards) {
			end = len(cards)
		}
		chunks = append(chunks, cards[i:end])
	}
	return chunks
}

func drawSheet(f *gofpdf.Fpdf, set *model.ProxySet, cards []model.Card, page, pages int) {
	f.SetDrawColor(0, 0, 0)
	f.SetFillColor(255, 255, 255)

	// Dashed cut guides: one continuous line per grid division so the dash
	// phase stays aligned across cells shared by neighbouring cards.
	f.SetLineWidth(cutLineWidth)
	f.SetDashPattern(cutDash, 0)
	for c := 0; c <= cols; c++ {
		x := marginX + float64(c)*cardW
		f.Line(x, marginY, x, marginY+gridH)
	}
	for r := 0; r <= rows; r++ {
		y := marginY + float64(r)*cardH
		f.Line(marginX, y, marginX+gridW, y)
	}

	// Solid inner frame for each card.
	f.SetDashPattern(nil, 0)
	f.SetLineWidth(borderLineWidth)
	for i, card := range cards {
		col := i % cols
		row := i / cols
		x := marginX + float64(col)*cardW
		y := marginY + float64(row)*cardH
		f.Rect(x+borderInset, y+borderInset, cardW-2*borderInset, cardH-2*borderInset, "D")
		drawCardFace(f, set.SetName, card, x, y)
	}

	drawFooter(f, set.SetName, page, pages)
}

func drawCardFace(f *gofpdf.Fpdf, setName string, card model.Card, x, y float64) {
	setSize := fitSize(f, setName, "Inter", setNamePt, innerW)
	nameSize, nameLines := fitName(f, card.Name, innerW)
	numSize := fitSize(f, card.Number, "Inter", numberPt, innerW)

	setH := pt(13)
	numH := pt(13)
	nameH := float64(len(nameLines)) * nameSize * 1.3 / 72

	total := setH + blockGap + nameH + blockGap + numH
	cy := y + (cardH-total)/2

	textLine(f, setName, "Inter", "", setSize, x, cy, cardW, setH)
	cy += setH + blockGap
	for _, line := range nameLines {
		lh := nameSize * 1.3 / 72
		textLine(f, line, "Inter", "B", nameSize, x, cy, cardW, lh)
		cy += lh
	}
	cy += blockGap - lineGap
	if cy < y+cardH-numH {
		textLine(f, card.Number, "Inter", "", numSize, x, cy, cardW, numH)
	}
}

// textLine draws text horizontally and vertically centered inside a cell.
// style is a gofpdf font style ("" or "B"); sizePt and the box are in points
// and inches respectively.
func textLine(f *gofpdf.Fpdf, text, family, style string, sizePt, x, y, w, h float64) {
	f.SetFont(family, style, sizePt)
	f.SetXY(x, y)
	f.CellFormat(w, h, text, "", 0, "C", false, 0, "")
}

// fitName shrinks a card name until it fits in at most two lines.
func fitName(f *gofpdf.Fpdf, name string, maxW float64) (sizePt float64, lines []string) {
	size := nameMaxPt
	for ; size >= nameMinPt; size -= 0.5 {
		lines = wrapText(f, name, "Inter", "B", size, maxW)
		if len(lines) <= 2 {
			return size, lines
		}
	}
	size = nameMinPt
	lines = wrapText(f, name, "Inter", "B", size, maxW)
	if len(lines) > 2 {
		lines = []string{ellipsize(f, lines[0]+" "+lines[1], "Inter", "B", size, maxW), ellipsize(f, strings.Join(lines[2:], " "), "Inter", "B", size, maxW)}
	}
	return size, lines
}

// fitSize shrinks a single-line string until it fits maxW. GetStringWidth
// returns inches in this document's unit, so no conversion is needed.
func fitSize(f *gofpdf.Fpdf, text, family string, sizePt, maxW float64) float64 {
	for size := sizePt; size > 5; size -= 0.5 {
		f.SetFont(family, "", size)
		if f.GetStringWidth(text) <= maxW {
			return size
		}
	}
	return 5
}

func wrapText(f *gofpdf.Fpdf, text, family, style string, sizePt, maxWIn float64) []string {
	words := strings.Fields(text)
	if len(words) == 0 {
		return nil
	}
	f.SetFont(family, style, sizePt)
	var lines []string
	line := words[0]
	for _, w := range words[1:] {
		candidate := line + " " + w
		if f.GetStringWidth(candidate) <= maxWIn {
			line = candidate
		} else {
			lines = append(lines, line)
			line = w
		}
	}
	return append(lines, line)
}

func ellipsize(f *gofpdf.Fpdf, text, family, style string, sizePt, maxWIn float64) string {
	f.SetFont(family, style, sizePt)
	if f.GetStringWidth(text) <= maxWIn {
		return text
	}
	r := []rune(text)
	for len(r) > 1 {
		r = r[:len(r)-1]
		if f.GetStringWidth(string(r)+"…") <= maxWIn {
			return string(r) + "…"
		}
	}
	return "…"
}

// drawFooter stamps the calibration ruler and sheet numbering in the bottom
// margin. The ruler is exactly one inch long: printing at 100% / actual size
// is what makes the cards fit standard sleeves.
func drawFooter(f *gofpdf.Fpdf, setName string, page, pages int) {
	f.SetLineWidth(0.01)
	f.SetDashPattern(nil, 0) // ruler and text are solid, not dashed
	y := marginY + gridH + 0.10
	x := marginX
	f.Line(x, y, x+1.0, y)
	f.Line(x, y-0.03, x, y+0.03)
	f.Line(x+1.0, y-0.03, x+1.0, y+0.03)

	textLine(f, "1 in — print at 100% / actual size", "Inter", "", 6.5, x, y+0.02, 1.0, 0.12)

	label := fmt.Sprintf("%s · sheet %d of %d", setName, page, pages)
	f.SetFont("Inter", "", 6.5)
	lw := f.GetStringWidth(label) // inches
	if lw > 0 && lw <= gridW {
		textLine(f, label, "Inter", "", 6.5, marginX+gridW-lw, y+0.02, lw, 0.12)
	}
}

func pt(points float64) float64 { return points / 72 }
