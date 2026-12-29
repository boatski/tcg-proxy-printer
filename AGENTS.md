# AGENTS.md

Single-purpose Go CLI: scrape a tcgcollector.com public share link for cards *missing* from a collection, render US-Letter proxy sheets (3×3 grid, shared cut lines, 1-inch calibration ruler) as a vector PDF.

## Commands

```sh
make build      # ./bin/tcg-proxy-printer (static)
make test       # go test ./...
make vet        # go vet ./...
make fmt        # gofmt -w .
make build-all  # cross-compile 5 targets into ./dist
```

Run this before declaring work done: `gofmt -w . && go vet ./... && go test ./... && make build`.

## Layout

- `cmd/tcg-proxy-printer` — CLI: URL → PDF. Flags may appear before or after the URL (`splitArgs`).
- `internal/scraper` — fetch + parse tcgcollector HTML. Golden fixture: `internal/scraper/testdata/delta-reign-missing.html` (25 missing cards of 141 — parser changes must keep `TestParseFixture` green).
- `internal/render` — gofpdf layout; geometry constants at the top of `render.go`.
- `internal/fonts` — embedded Inter TTFs (SIL OFL; keep `LICENSE.txt`).
- `internal/model` — `Card`/`ProxySet`, shared types.
- `.github/workflows/ci.yml` — PR/main gate: gofmt, vet, tests, build. `.github/workflows/release.yml` — tag `v*` → cross-compile + GitHub release. Binaries are published by CI; do not upload `dist/` locally.

## Hard constraints

- Only one HTTP GET per run; default is zero network calls for tests.
- Parser must tolerate unfiltered pages (`All`): exclude cards whose owned spinner > 0.
- Respect whatever scope the share link returns (`setCardCountMode`, alt arts beyond `NNN/103`) — never impose a card-count cap.
- Cloudflare challenge → `scraper.ErrBlocked` with the `--html-file` recovery hint; do not add retries/stealth.
- Card face text auto-shrinks/wraps; never let a long card name overflow its `2.4″ × 3.4″` cell.
