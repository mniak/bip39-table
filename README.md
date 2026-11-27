# BIP39 in binary — PDF and Hugo site

Generates from the ten official [BIP-0039 wordlists](https://github.com/bitcoin/bips/tree/master/bip-0039):

- `site/bip39_english.pdf` — the English list only, all 2048 words on A4 pages, with each index in binary.
- `site/` — a multilingual static site built with [Hugo](https://gohugo.io/).

## Requirements

- Go
- Hugo (tested with 0.170.1)

## How it works

`go run .` does three things:

1. Downloads the ten official wordlists and checks each contains 2048 words.
2. Writes `hugo/data/wordlists/<language-code>.json` and generates the English PDF at `hugo/static/bip39_english.pdf`.
3. Runs Hugo, which builds the final site into `site/`, including a separately rendered English page at `/en/` as well as the default root page.

## Project structure

- `main.go` — downloads the lists and runs the steps.
- `languages.go` — official list filenames and language codes.
- `pdf.go` — PDF layout and drawing.
- `site.go` — writes the Hugo data file and runs Hugo.
- `hugo/` — Hugo project.
  - `hugo/hugo.toml` — site configuration (`publishDir = "../site"`, relative URLs).
  - `hugo/layouts/` — page templates.
  - `hugo/assets/css/style.css` — styles, minified and fingerprinted by Hugo Pipes.
  - `hugo/data/wordlists/` — generated per-language data read by the templates.
  - `hugo/static/bip39_english.pdf` — generated PDF copied to the site.

## Preview

Build the data and the PDF first, then start Hugo's server:

```bash
go run .
hugo server --source hugo
```

The Hugo development server serves English at the root and redirects `/en/` there. The standalone `/en/` page is produced by `go run .`; serve the built `site/` directory to preview it.

## Representation rules

- Each line of the list is a number, starting at 0.
- The number is written in binary with a fixed width: it uses the bits of the largest index (2047 = 11 bits) rounded up to a multiple of 4, that is, 12 bits.
- Digits are grouped in fours, with a space between groups: `0111 1111 1111`.
- The site has a medium dusty-blue background. The PDF keeps a white background so it stays cheap to print.
- Where the digit is `0` the cell is light (white in the PDF, cream on the site); where it is `1` the cell is dark (near-black in the PDF, deep plum on the site).
- Numbers and words use a monospaced font.

## PDF

- A4 portrait, with two or more columns per page (the program computes how many fit).
- Each page header shows the first and last word on that page.
- White background, white `0` cells and light grey borders, so printing uses little ink.

## Site

- English is at `/` and `/en/`; Spanish, French, Italian, Portuguese, Czech, Japanese, Korean, Simplified Chinese and Traditional Chinese are at `/es/`, `/fr/`, `/it/`, `/pt/`, `/cs/`, `/ja/`, `/ko/`, `/zh-cn/` and `/zh-tw/`.
- One single table for the whole list, with a frozen header that shows the value of each bit (2048, 1024, …, 1) rotated 90 degrees counter-clockwise.
- The table is not filtered. Clicking a bit value in the header opens a dialog with one word whose bit is 1 (the first in the list).
- In that dialog each bit cycles any → 1 → 0. The word shown is the first one in the list that matches every chosen bit.
- A bit whose digit is the same in every word (for 2048 words, the 2048 bit is always 0) has no options: it is not clickable and its header and values are faded.
- Small JavaScript files for the two dialogs (`word-dialog.js` and `bit-dialog.js`); no external requests.
- Relative URLs, so it works under any subdirectory (`user.github.io` or `user.github.io/repository/`).
- The CSS is processed by Hugo Pipes, which minifies it and adds a content hash.

## Publishing to GitHub Pages

1. Create the repository and push the code:

   ```bash
   git init -b main
   git add .
   git commit -m "BIP39 list in binary (PDF and Hugo site)"
   git remote add origin git@github.com:YOUR-USER/bip39pdf.git
   git push -u origin main
   ```

2. On GitHub, open **Settings → Pages** and choose **Source: GitHub Actions**.

3. On every push to `main`, the workflow `.github/workflows/pages.yml` installs Go and Hugo, runs `go run .`, publishes the `site/` directory, and the site is available at `https://YOUR-USER.github.io/bip39pdf/`.

The `site/` directory, generated data files, and the generated PDF are listed in `.gitignore` because they are created at build time.
