# BIP39 in binary — PDFs and a minimal site

Generates PDFs of the ten official [BIP-0039 wordlists](https://github.com/bitcoin/bips/tree/master/bip-0039), with every index in binary, in two variants each (bits as dots or as `1` and `0`), and a single page that shows them.

## Requirements

- Go

## How it works

`go run .`:

1. Downloads the ten official wordlists and checks each contains 2048 words.
2. Generates `site/bip39-<language>-<options>.pdf` for each list and variant: the language code, then one letter per option. Today the only option is the bits, `d` for dots and `n` for `1` and `0` (for example `site/bip39-en-d.pdf`, `site/bip39-ja-n.pdf`).
3. Writes `site/index.html`: a language and a bits selector, an Apply button and a frame that shows the PDF. English with dots is shown first; changing the options only enables Apply, so a PDF is downloaded only when the reader applies them. A small inline script does this; without scripts the page shows a link to every PDF. The page makes no external requests.

Latin-script lists use the PDF core fonts. Japanese, Korean and Chinese use Noto Sans fonts downloaded from the Google Fonts repository (pinned to a commit) and cached in `.cache/fonts/`. The worksheet text uses the same fonts; Czech, whose letters are outside the core fonts, uses Noto Sans for it.

## Project structure

- `main.go` — command line, downloads the lists and runs the steps.
- `languages.go` — official list filenames, language names and fonts.
- `pdf.go` — everything about the PDFs: fonts, layout, the list pages and the worksheet.
- `site.go` — writes `index.html`.

The site offers three sizes:
- **Small** — compact cells and fonts (5 list pages for most languages, 4 for Chinese, 7 for Japanese). Not available for Chinese, Japanese or Korean because ideograms become too small.
- **Compact** — larger than small, still compact (9 list pages for most, 14 for Japanese). Works well with every language.
- **Large** — bigger cells, fonts and margins (18 list pages). Every language gets it.

Flags (`go run . --help`):

- `-o, --output` — output directory, emptied before each build (default `site`).
- `--font-cache` — where downloaded fonts are kept (default `.cache/fonts`).

## Preview

```bash
go run .
python3 -m http.server -d site
```

## Representation rules

- Each line of the list is a number, starting at 0.
- The number is written in binary with a fixed width: the bits of the largest index (2047 = 11 bits), grouped in fours from the right (3 + 4 + 4).
- A4 portrait, with two or more columns per page; each page header shows the first and last word on that page.
- The last page is a worksheet, in the language of the list: optional fields (key name, generation date, number of words, production or not, notes) and lines 1 to 24, each with 11 empty bit cells and a line for the word, shaded light blue every other line, to keep a phrase or convert between words and binary by hand.
- Every page has a footer with https://bip39.mniak.dev (a link) and the page number ("3 / 6").
- The words are spread evenly over the pages and columns, so every page holds about the same number of words.
- Every other row has a light blue background, in the table (`0` cells included) and in the worksheet.
- White background, bits drawn as dots without digits (black for `1`, white for `0`), or as digits in the `n` variant (white `1` on a black cell, black `0` on the row background), inside one light grey box per group, with no grid between the bits.

## Publishing to Vercel

Import the repository into Vercel with the root directory set to the repository root. The checked-in `vercel.json` runs `scripts/vercel-build.sh`, which downloads the Go version from `go.mod` (the Vercel build image has no Go), runs `go run .` and publishes `site/`. The build needs network access to go.dev, GitHub and the Go module proxy.

## Publishing to GitHub Pages

On GitHub, open **Settings → Pages** and choose **Source: GitHub Actions**. On every push to `main`, `.github/workflows/pages.yml` runs `go run .` and publishes `site/`.

The `site/` and `.cache/` directories are listed in `.gitignore` because they are created at build time.
