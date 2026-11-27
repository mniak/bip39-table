package main

import (
	"bufio"
	"fmt"
	"math/bits"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	listBaseURL = "https://raw.githubusercontent.com/bitcoin/bips/refs/heads/master/bip-0039/"
	pdfFile     = "bip39_english.pdf"
	hugoDir     = "hugo"

	// Every official BIP39 list has this many words.
	wordCount = 2048

	// Maximum width of the binary area in bits (supports up to 4096 rows).
	maxBits = 12
)

func main() {
	dataDir := filepath.Join(hugoDir, "data", "wordlists")
	staticDir := filepath.Join(hugoDir, "static")
	for _, dir := range []string{dataDir, staticDir} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			fmt.Fprintf(os.Stderr, "error creating %s: %v\n", dir, err)
			os.Exit(1)
		}
	}

	var englishWords []string
	for _, lang := range languages {
		url := listBaseURL + lang.File + ".txt"
		words, err := downloadList(url)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error downloading %s: %v\n", lang.File, err)
			os.Exit(1)
		}
		if len(words) != wordCount {
			fmt.Fprintf(os.Stderr, "%s: expected %d words, got %d\n", lang.File, wordCount, len(words))
			os.Exit(1)
		}
		if len(words) > 1<<maxBits {
			fmt.Fprintf(os.Stderr, "%s: %d words, more than supported (%d)\n", lang.File, len(words), 1<<maxBits)
			os.Exit(1)
		}
		if lang.Code == "en" {
			englishWords = words
		}

		dataPath := filepath.Join(dataDir, lang.Code+".json")
		if err := writeSiteData(words, lang.File+".txt", dataPath); err != nil {
			fmt.Fprintf(os.Stderr, "error generating the data for %s: %v\n", lang.Code, err)
			os.Exit(1)
		}
		fmt.Printf("Site data: %s (%d words)\n", dataPath, len(words))
	}

	if len(englishWords) == 0 {
		fmt.Fprintln(os.Stderr, "error: the English word list was not loaded")
		os.Exit(1)
	}

	// The PDF uses the core fonts, so it stays English-only. It is also cheap to
	// print: white background and white zero cells.
	pdfPath := filepath.Join(staticDir, pdfFile)
	if err := generatePDF(englishWords, pdfPath); err != nil {
		fmt.Fprintln(os.Stderr, "error generating the PDF:", err)
		os.Exit(1)
	}
	fmt.Printf("PDF generated: %s (%d rows)\n", pdfPath, len(englishWords))

	if err := buildSite(hugoDir); err != nil {
		fmt.Fprintln(os.Stderr, "error building the site:", err)
		os.Exit(1)
	}
	fmt.Println("Site generated: site/index.html")
}

// downloadList reads the word list; each line is a word and numbering starts at 0.
func downloadList(url string) ([]string, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %s", resp.Status)
	}

	var words []string
	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		words = append(words, strings.TrimSpace(scanner.Text()))
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if len(words) > 0 {
		// Some editors add a byte-order mark to the first line.
		words[0] = strings.TrimPrefix(words[0], "\ufeff")
	}
	return words, nil
}

// bitWidth returns how many bits every row uses: the bits of the largest index
// (the last number), rounded up to a multiple of 4.
func bitWidth(totalRows int) int {
	n := bits.Len(uint(totalRows - 1))
	if n == 0 {
		n = 1
	}
	return (n + 3) / 4 * 4
}

// binaryWithPadding returns the number in binary, padded with leading zeros up
// to the given width.
func binaryWithPadding(n int, width int) string {
	s := strconv.FormatInt(int64(n), 2)
	if len(s) < width {
		s = strings.Repeat("0", width-len(s)) + s
	}
	return s
}
