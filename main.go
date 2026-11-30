package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"math/bits"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"golang.org/x/text/unicode/norm"
)

const (
	listBaseURL = "https://raw.githubusercontent.com/bitcoin/bips/refs/heads/master/bip-0039/"
	fontBaseURL = "https://raw.githubusercontent.com/google/fonts/5026800714d07231937d92eb4cceabf06e05d74e/"
	siteDir     = "site"
	fontDir     = ".cache/fonts"

	// Every official BIP39 list has this many words.
	wordCount = 2048

	// Maximum width of the binary area in bits (supports up to 4096 rows).
	maxBits = 12
)

func main() {
	compact := flag.Bool("compact", false, "use smaller cells and fonts to fit the list in fewer pages")
	flag.Parse()

	st := regularStyle
	if *compact {
		st = compactStyle
	}
	if err := run(st); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(st pdfStyle) error {
	if err := os.RemoveAll(siteDir); err != nil {
		return err
	}
	if err := os.MkdirAll(siteDir, 0o755); err != nil {
		return err
	}

	for _, lang := range languages {
		words, err := downloadList(listBaseURL + lang.File + ".txt")
		if err != nil {
			return fmt.Errorf("downloading %s: %w", lang.File, err)
		}
		if len(words) != wordCount {
			return fmt.Errorf("%s: expected %d words, got %d", lang.File, wordCount, len(words))
		}
		if len(words) > 1<<maxBits {
			return fmt.Errorf("%s: %d words, more than supported (%d)", lang.File, len(words), 1<<maxBits)
		}

		var font []byte
		if lang.Font != "" {
			if font, err = loadFont(lang.Font); err != nil {
				return fmt.Errorf("font for %s: %w", lang.Code, err)
			}
		}

		pdfPath := filepath.Join(siteDir, lang.PDFFile())
		if err := generatePDF(words, font, st, pdfPath); err != nil {
			return fmt.Errorf("generating the %s PDF: %w", lang.Code, err)
		}
		fmt.Printf("PDF generated: %s (%d rows)\n", pdfPath, len(words))
	}

	indexPath := filepath.Join(siteDir, "index.html")
	if err := writeIndex(indexPath); err != nil {
		return fmt.Errorf("writing %s: %w", indexPath, err)
	}
	fmt.Println("Site generated:", indexPath)
	return nil
}

// downloadList reads the word list; each line is a word and numbering starts at 0.
// Words are normalized to NFC because some lists use decomposed accents.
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
		words = append(words, norm.NFC.String(strings.TrimSpace(scanner.Text())))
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

// loadFont returns a font from the Google Fonts repository, keeping a copy in
// fontDir so later builds do not download it again.
func loadFont(path string) ([]byte, error) {
	cached := filepath.Join(fontDir, filepath.Base(path))
	if data, err := os.ReadFile(cached); err == nil {
		return data, nil
	}

	url := fontBaseURL + strings.NewReplacer("[", "%5B", "]", "%5D").Replace(path)
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %s", resp.Status)
	}
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if err := os.MkdirAll(fontDir, 0o755); err != nil {
		return nil, err
	}
	if err := os.WriteFile(cached, data, 0o644); err != nil {
		return nil, err
	}
	return data, nil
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
