# Contributing

Thanks for helping! Small, focused pull requests are easiest to land.

## Prerequisites

- [Go](https://go.dev/dl/) 1.27+ (the toolchain is pinned in `go.mod`)
- A POSIX shell with `make` (all commands below are plain `go`/`gofmt`, so Windows PowerShell works too)

## Build & run locally

```sh
make build          # ./bin/tcg-proxy-printer (static binary)
make test           # unit tests (parser runs against the golden fixture)
make vet            # go vet
make fmt            # gofmt -w .
make build-all      # cross-compile darwin/windows/linux into ./dist
```

Before opening a pull request, run:

```sh
gofmt -w . && go vet ./... && go test ./... && make build
```

## Layout

- `cmd/tcg-proxy-printer` — CLI: URL → PDF. Flags may appear before or after the URL (`splitArgs`).
- `internal/scraper` — fetch + parse tcgcollector HTML.
- `internal/render` — gofpdf layout; page/card geometry constants live at the top of `render.go`.
- `internal/fonts` — embedded Inter TTFs (SIL OFL 1.1, see `internal/fonts/LICENSE.txt`). They are committed on purpose: the binary embeds them so PDFs render identically on every platform.
- `internal/model` — shared `Card`/`ProxySet` types.

## Testing

- Parser changes must keep `TestParseFixture` green: `internal/scraper/testdata/delta-reign-missing.html` is the golden fixture (25 missing cards of 141).
- Layout changes: render a sheet and **look at it** — rasterize with `qlmanage -t -s 1400 -o . sheet.pdf` on macOS and verify wrap, borders, and the 1-inch ruler.
- Keep tests network-free; only `Fetch` touches the internet, once per run.

## Hard constraints

- Respect whatever card scope a share link returns (alt arts beyond `NNN/103` included) — never impose a card-count cap.
- A Cloudflare challenge must produce `scraper.ErrBlocked` with the `--html-file` recovery hint — do not add retries or stealth.
- Card-face text auto-shrinks/wraps; nothing may overflow its `2.4″ × 3.4″` cell.

## Releases

Releases are built by CI, never locally. To ship:

```sh
git tag v0.1.2
git push origin v0.1.2
```

`.github/workflows/release.yml` cross-compiles all five targets via `make build-all VERSION=<tag>` and publishes the binaries to a GitHub release immediately. The README install table lists those exact file names. Validate a build without releasing by running the workflow manually (`workflow_dispatch`) — it uploads workflow artifacts only.

Binaries are unsigned: expect macOS Gatekeeper (right-click → Open, once) and possible Windows SmartScreen warnings. This is noted in the release body.
