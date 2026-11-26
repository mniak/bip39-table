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
	listURL = "https://raw.githubusercontent.com/bitcoin/bips/refs/heads/master/bip-0039/english.txt"
	pdfFile = "bip39_english.pdf"
	hugoDir = "hugo"

	// Maximum width of the binary area in bits (supports up to 4096 rows).
	maxBits = 12
)

func main() {
	words, err := downloadList(listURL)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error downloading the list:", err)
		os.Exit(1)
	}
	if len(words) == 0 {
		fmt.Fprintln(os.Stderr, "error: the list is empty")
		os.Exit(1)
	}
	if len(words) > 1<<maxBits {
		fmt.Fprintf(os.Stderr, "the list has %d words, more than supported (%d)\n", len(words), 1<<maxBits)
		os.Exit(1)
	}

	dataDir := filepath.Join(hugoDir, "data")
	staticDir := filepath.Join(hugoDir, "static")
	for _, dir := range []string{dataDir, staticDir} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			fmt.Fprintf(os.Stderr, "error creating %s: %v\n", dir, err)
			os.Exit(1)
		}
	}

	// The PDF is written once, into Hugo's static directory, so Hugo copies it
	// to the published site.
	pdfPath := filepath.Join(staticDir, pdfFile)
	if err := generatePDF(words, pdfPath); err != nil {
		fmt.Fprintln(os.Stderr, "error generating the PDF:", err)
		os.Exit(1)
	}
	fmt.Printf("PDF generated: %s (%d rows)\n", pdfPath, len(words))

	dataPath := filepath.Join(dataDir, "words.json")
	if err := writeSiteData(words, dataPath); err != nil {
		fmt.Fprintln(os.Stderr, "error generating the site data:", err)
		os.Exit(1)
	}
	fmt.Printf("Site data generated: %s\n", dataPath)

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
