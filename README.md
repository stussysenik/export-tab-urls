<p align="center">
  <h1 align="center">export-tab-urls</h1>
</p>

<p align="center">
  <a href="https://github.com/stussysenik/export-tab-urls/releases"><img src="https://img.shields.io/github/v/release/stussysenik/export-tab-urls?style=flat-square&color=18181b" alt="Latest Release"></a>
  <a href="https://pkg.go.dev/github.com/s3nik/export-tab-urls"><img src="https://img.shields.io/badge/go-reference-007d9c?style=flat-square&logo=go&logoColor=white" alt="Go Reference"></a>
  <a href="https://github.com/stussysenik/export-tab-urls/blob/main/LICENSE"><img src="https://img.shields.io/badge/license-MIT-18181b?style=flat-square" alt="License"></a>
</p>

<p align="center">
  <em>Know your tabs. All of them. Everywhere.</em>
</p>

&nbsp;

A cross-platform CLI + browser extension that batch-exports every open tab across Chrome, Firefox, and Safari — with rich metadata, window grouping, and pattern analysis that tells you *what* you were doing, not just *where* you were.

## Quick Start

```bash
go install github.com/s3nik/export-tab-urls@latest
```

```bash
# Export all Chrome tabs to clipboard
export-tab-urls export -b chrome -c

# See what you've got open
export-tab-urls list
```

That's it. Your tabs are on the clipboard.

## Usage

### Export tabs

```bash
# Plain text to stdout
export-tab-urls export

# JSON with full metadata
export-tab-urls export -f json

# Markdown, straight to a file
export-tab-urls export -f markdown -o tabs.md

# CSV for the spreadsheet people
export-tab-urls export -f csv

# Just one browser
export-tab-urls export -b firefox

# Only active tabs
export-tab-urls export --active-only

# Filter by tab group name
export-tab-urls export --group "Research"
```

### List windows

Quick inventory without the full export:

```bash
export-tab-urls list
```

```
chrome: 3 windows, 25 tabs
  Window 3: 17 tabs
  Window 1: 6 tabs
  Window 0: 2 tabs
```

### Pattern analysis

The `--enrich` flag runs local pattern detection on your tabs. No external APIs, no data leaves your machine.

```bash
export-tab-urls export -f json --enrich
```

This adds an `analysis` block to the JSON with:

- **Domain clustering** — groups tabs by registered domain, flags "research sessions" (5+ tabs from the same site)
- **Topic inference** — TF-IDF keyword extraction + intent classification (development, debugging, shopping, entertainment, research...)
- **Temporal patterns** — stale tabs, access bursts, reading queue detection
- **Relationship mapping** — opener chains (which tab opened which), search-to-results paths, same-origin groups

```json
{
  "domainClusters": [
    { "domain": "github.com", "count": 8, "isResearchSession": true }
  ],
  "topicClusters": [
    { "topic": "generics", "intent": "research", "confidence": 0.85 }
  ],
  "summary": {
    "totalTabs": 47,
    "uniqueRegisteredDomains": 19,
    "topDomains": [{"domain": "github.com", "count": 8}]
  }
}
```

## Export Formats

| Format | Flag | Best for |
|--------|------|----------|
| Plain text | `-f text` | Quick copy-paste, readable at a glance |
| JSON | `-f json` | Scripts, reimport, full metadata preservation |
| Markdown | `-f markdown` | Notes, docs, sharing with humans |
| CSV | `-f csv` | Spreadsheets, sorting, filtering |

## Browser Extension

The optional browser extension reads live tab data (groups, favicons, access times) and pipes it through the Go binary via native messaging. The CLI works fine on its own — the extension just gives you richer metadata and an in-browser trigger.

### Firefox

1. Download the `.xpi` from [Releases](https://github.com/stussysenik/export-tab-urls/releases)
2. Open `about:addons` → gear icon → **Install Add-on From File...**
3. Register the native messaging host:

```bash
export-tab-urls install -b firefox
```

<details>
<summary>Firefox Developer Edition (persistent unsigned install)</summary>

Set `xpinstall.signatures.required` to `false` in `about:config`, then install the `.xpi` normally through `about:addons`.

</details>

### Chrome / Chromium

1. Go to `chrome://extensions` → enable **Developer mode**
2. Click **Load unpacked** → select the `extension/` directory
3. Register the native messaging host:

```bash
export-tab-urls install -b chrome
```

### Keyboard shortcut

Once the extension is loaded: **Cmd+Shift+E** (Mac) / **Ctrl+Shift+E** exports all tabs to your clipboard instantly.

## Installation

### Go

```bash
go install github.com/s3nik/export-tab-urls@latest
```

### Build from source

```bash
git clone https://github.com/stussysenik/export-tab-urls.git
cd export-tab-urls
make build
```

The binary lands in `bin/export-tab-urls`.

<details>
<summary>Cross-compilation</summary>

```bash
make build-all
```

Builds for macOS (arm64, amd64), Linux (amd64), and Windows (amd64). Artifacts go to `bin/`.

</details>

<details>
<summary>Package browser extensions</summary>

```bash
make ext-chrome    # → dist/export-tab-urls-chrome.zip
make ext-firefox   # → dist/export-tab-urls-firefox.zip
```

</details>

## How It Works

**Standalone mode** — The CLI reads browser session files directly from disk:
- Chrome: parses SNSS v3 binary session files
- Firefox: decompresses `sessionstore.jsonlz4` (Mozilla's LZ4 variant)
- Safari: queries live tabs via AppleScript/JXA

**Extension mode** — The browser extension collects live tab data via `chrome.tabs.query()` and sends it to the Go binary through the native messaging protocol (length-prefixed JSON over stdin/stdout). All processing happens in Go.

## Browsers

| Browser | Standalone | Extension | Tab Groups |
|---------|-----------|-----------|------------|
| Chrome / Chromium | yes | yes (Manifest V3) | yes |
| Firefox | yes | yes (Manifest V2) | yes (139+) |
| Safari | yes (macOS) | planned | no |

## License

[MIT](LICENSE)

---

<p align="center">
  Built by <a href="https://github.com/stussysenik">stussysenik</a>
  <br>
  <sub>because "I swear I had that tab open" is not a search strategy</sub>
</p>
