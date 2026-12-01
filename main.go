package main

import (
	"bufio"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/text/unicode/norm"
)

const (
	listBaseURL = "https://raw.githubusercontent.com/bitcoin/bips/refs/heads/master/bip-0039/"

	// Every official BIP39 list has this many words.
	wordCount = 2048

	// Maximum width of the binary area in bits (supports up to 4096 rows).
	maxBits = 12
)

// options holds the command-line settings.
type options struct {
	outputDir string
	fontDir   string
	large     bool
}

func main() {
	if err := newRootCmd().Execute(); err != nil {
		os.Exit(1)
	}
}

func newRootCmd() *cobra.Command {
	var opts options
	cmd := &cobra.Command{
		Use:          "bip39_table",
		Short:        "Generate the BIP39 wordlists in binary as PDFs and a minimal site",
		Long:         "Downloads the official BIP39 wordlists, writes one PDF per language with every index in binary, and an index.html that shows them.",
		Args:         cobra.NoArgs,
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return run(opts)
		},
	}
	flags := cmd.Flags()
	flags.StringVarP(&opts.outputDir, "output", "o", "site", "directory for the PDFs and index.html; it is emptied first")
	flags.StringVar(&opts.fontDir, "font-cache", ".cache/fonts", "directory where downloaded fonts are kept")
	flags.BoolVar(&opts.large, "large", false, "use the larger layout (bigger cells and fonts, more pages) instead of the compact one")
	return cmd
}

func run(opts options) error {
	st := compactStyle
	if opts.large {
		st = largeStyle
	}

	if err := os.RemoveAll(opts.outputDir); err != nil {
		return err
	}
	if err := os.MkdirAll(opts.outputDir, 0o755); err != nil {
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
			if font, err = loadFont(lang.Font, opts.fontDir); err != nil {
				return fmt.Errorf("font for %s: %w", lang.Code, err)
			}
		}

		textFont, err := worksheetFont(lang.Worksheet, font, opts.fontDir)
		if err != nil {
			return fmt.Errorf("worksheet font for %s: %w", lang.Code, err)
		}

		content := pdfContent{Words: words, WordFont: font, Worksheet: lang.Worksheet, TextFont: textFont}
		for _, v := range bitVariants {
			pdfPath := filepath.Join(opts.outputDir, lang.PDFFile(v))
			vst := st
			vst.digits = v.digits
			if err := generatePDF(content, vst, pdfPath); err != nil {
				return fmt.Errorf("generating the %s %s PDF: %w", lang.Code, v.Label, err)
			}
			fmt.Printf("PDF generated: %s (%d rows)\n", pdfPath, len(words))
		}
	}

	indexPath := filepath.Join(opts.outputDir, "index.html")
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
