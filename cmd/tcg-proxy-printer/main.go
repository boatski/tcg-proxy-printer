// Command tcg-proxy-printer turns a tcgcollector.com share link into a
// printable PDF of proxy cards for the cards missing from a collection.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/boatski/tcg-proxy-printer/internal/model"
	"github.com/boatski/tcg-proxy-printer/internal/render"
	"github.com/boatski/tcg-proxy-printer/internal/scraper"
)

var version = "dev"

func main() {
	var (
		out       = flag.String("o", "", "output PDF path (default: <set-name>-proxies.pdf)")
		htmlFile  = flag.String("html-file", "", "parse a saved set page instead of fetching a URL")
		cardsFile = flag.String("cards-file", "", "read cards from a JSON file instead of scraping")
		list      = flag.Bool("list-cards", false, "print the missing cards as text and exit")
		showVer   = flag.Bool("version", false, "print version and exit")
	)
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), `tcg-proxy-printer %s — print proxy cards for cards missing from a tcgcollector.com collection

Usage:
  tcg-proxy-printer <tcgcollector-share-link> [flags]

Get the link: on tcgcollector.com, open your set, filter to "Not in collection",
then use the site's share/collection-link so the URL contains viewUser=<id>.

Flags:
`, version)
		flag.PrintDefaults()
		fmt.Fprintf(flag.CommandLine.Output(), `
Examples:
  tcg-proxy-printer "https://www.tcgcollector.com/sets/111247/delta-reign?viewUser=24596"
  tcg-proxy-printer --html-file saved-page.html
  tcg-proxy-printer --cards-file cards.json --list-cards
`)
	}
	// Go's flag package stops at the first positional argument; users paste
	// the URL wherever it is convenient, so split flags and positional args
	// manually before parsing.
	flags, positional := splitArgs(os.Args[1:])
	if err := flag.CommandLine.Parse(flags); err != nil {
		fatal(err)
	}

	if *showVer {
		fmt.Println("tcg-proxy-printer", version)
		return
	}

	set, err := loadSet(*htmlFile, *cardsFile, positional)
	if err != nil {
		fatal(err)
	}

	if *list {
		printList(set)
		return
	}

	outPath := *out
	if outPath == "" {
		outPath = set.Slug() + "-proxies.pdf"
	}
	sheets, err := render.RenderPDF(set, outPath)
	if err != nil {
		fatal(err)
	}
	total := ""
	if set.TotalCount > 0 {
		total = fmt.Sprintf(" of %d", set.TotalCount)
	}
	fmt.Printf("%d missing card(s)%s → %d sheet(s) → %s\n", len(set.Cards), total, sheets, outPath)
	fmt.Println("Print at 100% / actual size (verify the 1-inch ruler on the page).")
}

func loadSet(htmlFile, cardsFile string, args []string) (*model.ProxySet, error) {
	switch {
	case cardsFile != "":
		data, err := os.ReadFile(cardsFile)
		if err != nil {
			return nil, fmt.Errorf("reading %s: %w", cardsFile, err)
		}
		var set model.ProxySet
		if err := json.Unmarshal(data, &set); err != nil {
			return nil, fmt.Errorf("parsing %s: %w", cardsFile, err)
		}
		if set.SetName == "" || len(set.Cards) == 0 {
			return nil, fmt.Errorf("%s: JSON needs setName and a non-empty cards array", cardsFile)
		}
		return &set, nil

	case htmlFile != "":
		data, err := os.ReadFile(htmlFile)
		if err != nil {
			return nil, fmt.Errorf("reading %s: %w", htmlFile, err)
		}
		return scraper.ParseHTML(data)

	default:
		if len(args) == 0 {
			flag.Usage()
			return nil, errors.New("a tcgcollector URL is required (or use --html-file / --cards-file)")
		}
		if len(args) > 1 {
			return nil, fmt.Errorf("expected one URL, got %d arguments", len(args))
		}
		fetchURL, err := scraper.NormalizeURL(args[0])
		if err != nil {
			return nil, err
		}
		data, err := scraper.Fetch(fetchURL)
		if err != nil {
			return nil, err
		}
		return scraper.ParseHTML(data)
	}
}

func printList(set *model.ProxySet) {
	header := set.SetName
	if set.TotalCount > 0 {
		header = fmt.Sprintf("%s — %d/%d missing", set.SetName, len(set.Cards), set.TotalCount)
	}
	fmt.Println(header)
	for _, c := range set.Cards {
		fmt.Printf("  %-8s %s\n", c.Number, c.Name)
	}
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "error:", strings.TrimSpace(err.Error()))
	os.Exit(1)
}

// splitArgs separates flag tokens (with their values) from positional
// arguments, in any order.
func splitArgs(args []string) (flags, positional []string) {
	valueFlags := map[string]bool{
		"-o": true, "--o": true,
		"--html-file":  true,
		"--cards-file": true,
	}
	boolFlags := map[string]bool{
		"-list-cards": true, "--list-cards": true,
		"-version": true, "--version": true,
	}
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case valueFlags[a]:
			flags = append(flags, a)
			if i+1 < len(args) {
				flags = append(flags, args[i+1])
				i++
			}
		case boolFlags[a],
			strings.HasPrefix(a, "-o="), strings.HasPrefix(a, "--o="),
			strings.HasPrefix(a, "--html-file="), strings.HasPrefix(a, "--cards-file="):
			flags = append(flags, a)
		default:
			positional = append(positional, a)
		}
	}
	return flags, positional
}
