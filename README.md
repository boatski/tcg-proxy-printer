# tcg-proxy-printer

Turn a [tcgcollector.com](https://www.tcgcollector.com) share link into a printable PDF of proxy cards — the cards **missing** from your collection. One Go binary, no installs, vector output.

## Install

Download the binary for your platform from [releases](https://github.com/boatski/tcg-proxy-printer/releases) (static binaries, nothing to install):

| Platform | File |
| --- | --- |
| macOS (Apple Silicon) | `tcg-proxy-printer-darwin-arm64` |
| macOS (Intel) | `tcg-proxy-printer-darwin-amd64` |
| Windows | `tcg-proxy-printer-windows-amd64.exe` |
| Linux (x86_64) | `tcg-proxy-printer-linux-amd64` |
| Linux (ARM) | `tcg-proxy-printer-linux-arm64` |

Rename it to `tcg-proxy-printer` (`tcg-proxy-printer.exe` on Windows) and make it executable:

```sh
chmod +x tcg-proxy-printer
```

macOS may block an unsigned download on first launch: right-click the file → **Open** → **Open** (once), or run `xattr -d com.apple.quarantine tcg-proxy-printer`.

## Get your share link

1. Open your set on tcgcollector.com (e.g. *Delta Reign*).
2. Filter to **Not in collection**.
3. Use the site's **share** button so the URL contains `viewUser=<your-id>`, e.g.

   ```
   https://www.tcgcollector.com/sets/111247/delta-reign?cardSource=notInCardCollection&viewUser=24596
   ```

   Paste it into the terminal **as-is**. Some terminals (e.g. iTerm2) insert `\` before `?`, `&`, `=` when pasting; inside double quotes those backslashes stay *literal*, silently destroying the query string — including `viewUser` — and every card then counts as missing. The tool refuses such URLs, but delete any stray backslashes for best results.

## Print your first sheet

```sh
./tcg-proxy-printer "https://www.tcgcollector.com/sets/111247/delta-reign?cardSource=notInCardCollection&viewUser=24596"
```

Output: `delta-reign-proxies.pdf` — US Letter, a 3×3 grid of `2.4″ × 3.4″` proxies inside standard `2.5″ × 3.5″` sleeves. Cut along the **dashed** grid lines; each card carries a **solid inner frame**. Open it and print **at 100% / actual size** — verify the **1-inch calibration ruler** in the page footer with a real ruler before printing all sheets.

## Flags

```
-o string          output PDF path (default: <set-name>-proxies.pdf)
--html-file        parse a saved set page instead of fetching a URL
--cards-file       read cards from a JSON file instead of scraping
--list-cards       print the missing cards as text and exit
--version          print version and exit
```

### Saved HTML escape hatch

If Cloudflare ever blocks the fetch, open the filtered link in a browser, save the page (**Cmd+S / Ctrl+S**, *Web Page, Complete*), then:

```sh
./tcg-proxy-printer --html-file saved-page.html
```

## `--cards-file` format

Hand-edit a list (order is preserved):

```json
{"setName":"Delta Reign","cards":[{"name":"Mega Rayquaza ex","number":"084/103"}]}
```

## Building from source?

See [CONTRIBUTING.md](CONTRIBUTING.md).
