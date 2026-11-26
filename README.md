# BIP39 in binary — PDF and site

Generates, from the official [BIP-0039 English wordlist](https://github.com/bitcoin/bips/blob/master/bip-0039/english.txt):

- `site/bip39_english.pdf` — all 2048 words on A4 pages, with each index in binary.
- `site/` — a static site with the same content, ready for GitHub Pages.

## Project structure

- `main.go` — downloads the word list and runs both generators.
- `pdf.go` — PDF layout and drawing.
- `site.go` — static site generation.
- `assets/` — HTML template and CSS embedded into the binary.

## Running

```bash
go run .
```

You need Go installed and internet access (the list is downloaded at runtime). The command creates the `site/` directory with the PDF, the HTML page, and the CSS. The PDF is written once, directly into `site/`, because that is the directory published by GitHub Pages.

## Representation rules

- Each line of the list is a number, starting at 0.
- The number is written in binary with a fixed width: it uses the bits of the largest index (2047 = 11 bits) rounded up to a multiple of 4, that is, 12 bits.
- Digits are grouped in fours, with a space between groups: `0111 1111 1111`.
- Where the digit is `0` the background is very light; where it is `1` the background is very dark.
- Numbers and words use a monospaced font.

## PDF

- A4 portrait, with two or more columns per page (the program computes how many fit).
- Each page header shows the first and last word on that page.

## Site

- `site/index.html`, `site/style.css`, and `site/bip39_english.pdf`.
- 8 sections of 256 words. Each section has a heading with its range and its first and last word.
- No JavaScript and no external requests; the page is plain HTML and CSS.
- Works from any subdirectory (paths are relative), so it serves both `user.github.io` and `user.github.io/repository/`.
- No Node, Hugo, or front-end build step: the Go program writes the files itself.

## Publishing to GitHub Pages

1. Create the repository and push the code:

   ```bash
   git init -b main
   git add .
   git commit -m "BIP39 list in binary (PDF and site)"
   git remote add origin git@github.com:YOUR-USER/bip39pdf.git
   git push -u origin main
   ```

2. On GitHub, open **Settings → Pages** and choose **Source: GitHub Actions**.

3. On every push to `main`, the workflow `.github/workflows/pages.yml` runs `go run .`, publishes the `site/` directory, and the site is available at `https://YOUR-USER.github.io/bip39pdf/`.

The `site/` directory is listed in `.gitignore` because it is generated at build time. If you prefer publishing straight from the repository, remove that line, run `go run .`, and configure Pages to serve the `/site` directory.
