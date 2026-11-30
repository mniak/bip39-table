# BIP39 in binary — PDFs and a minimal site

Generates one PDF for each of the ten official [BIP-0039 wordlists](https://github.com/bitcoin/bips/tree/master/bip-0039), with every index in binary, and a single page that shows them.

## Requirements

- Go

## How it works

`go run .`:

1. Downloads the ten official wordlists and checks each contains 2048 words.
2. Generates `site/bip39_<list>.pdf` for each list (for example `site/bip39_english.pdf`, `site/bip39_japanese.pdf`).
3. Writes `site/index.html`: a row of language links and a frame that shows the selected PDF. The page has no scripts and makes no external requests.

Latin-script lists use the PDF core fonts. Japanese, Korean and Chinese use Noto Sans fonts downloaded from the Google Fonts repository (pinned to a commit) and cached in `.cache/fonts/`. The worksheet text uses the same fonts; Czech, whose letters are outside the core fonts, uses Noto Sans for it.

## Project structure

- `main.go` — command line, downloads the lists and runs the steps.
- `languages.go` — official list filenames, language names and fonts.
- `pdf.go` — everything about the PDFs: fonts, layout, the list pages and the worksheet.
- `site.go` — writes `index.html`.

Flags (`go run . --help`):

- `--large` — bigger cells, fonts and margins (18 list pages). By default the compact layout is used: 5 list pages for most languages, 7 for Japanese.
- `-o, --output` — output directory, emptied before each build (default `site`).
- `--font-cache` — where downloaded fonts are kept (default `.cache/fonts`).

## Preview

```bash
go run .
python3 -m http.server -d site
```

## Representation rules

- Each line of the list is a number, starting at 0.
- The number is written in binary with a fixed width: the bits of the largest index (2047 = 11 bits) rounded up to a multiple of 4, that is, 12 bits, grouped in fours.
- A4 portrait, with two or more columns per page; each page header shows the first and last word on that page.
- The last page is a worksheet, in the language of the list: optional fields (key name, generation date, number of words, production or not, notes) and lines 1 to 24, each with 11 empty bit cells and a line for the word, shaded light blue every other line, to keep a phrase or convert between words and binary by hand.
- White background, white `0` cells, near-black `1` cells and light grey borders, so printing uses little ink.

## Publishing to Vercel

Import the repository into Vercel with the root directory set to the repository root. The checked-in `vercel.json` runs `scripts/vercel-build.sh`, which downloads the Go version from `go.mod` (the Vercel build image has no Go), runs `go run .` and publishes `site/`. The build needs network access to go.dev, GitHub and the Go module proxy.

## Publishing to GitHub Pages

On GitHub, open **Settings → Pages** and choose **Source: GitHub Actions**. On every push to `main`, `.github/workflows/pages.yml` runs `go run .` and publishes `site/`.

The `site/` and `.cache/` directories are listed in `.gitignore` because they are created at build time.
