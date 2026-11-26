package main

import (
	"bufio"
	"fmt"
	"math/bits"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/go-pdf/fpdf"
)

const (
	listURL = "https://raw.githubusercontent.com/bitcoin/bips/refs/heads/master/bip-0039/english.txt"
	pdfFile = "bip39_english.pdf"

	// Maximum width of the binary area in bits (supports up to 4096 rows).
	maxBits = 12

	// Layout (millimetres, A4 portrait)
	sideMargin   = 8.0
	bottomMargin = 8.0
	contentTop   = 19.0
	rowHeight    = 4.5 // row height; also the side of each bit cell
	cellWidth    = 4.5
	groupGap     = 1.5
	wordGap      = 4.0 // space between the binary and the word
	columnGap    = 6.0 // space between word columns
	bitFontSize  = 9.0
	wordFontSize = 10.0
)

var (
	colorZero = [3]int{224, 224, 224} // light background
	colorOne  = [3]int{25, 25, 25}    // very dark background
)

// layout holds the measurements computed from the list.
type layout struct {
	bits       int     // binary digits per number (already padded)
	wordWidth  float64 // width of the longest word
	entryWidth float64 // width of one entry (number + binary + word)
	columns    int     // word columns per page
	rows       int     // rows per column
}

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

	if err := generatePDF(words, pdfFile); err != nil {
		fmt.Fprintln(os.Stderr, "error generating the PDF:", err)
		os.Exit(1)
	}
	fmt.Printf("PDF generated: %s (%d rows)\n", pdfFile, len(words))

	if err := generateSite(words, pdfFile, "site"); err != nil {
		fmt.Fprintln(os.Stderr, "error generating the site:", err)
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

// binaryWidth is the width of the binary area: cells plus the gaps between groups of 4.
func binaryWidth(bits int) float64 {
	return float64(bits)*cellWidth + float64(bits/4-1)*groupGap
}

func generatePDF(words []string, file string) error {
	pdf := fpdf.New("P", "mm", "A4", "")
	tr := pdf.UnicodeTranslatorFromDescriptor("")
	pdf.SetMargins(sideMargin, contentTop, sideMargin)
	pdf.SetAutoPageBreak(false, 0)

	// Measurements: bits, width of the longest word, and how many columns/rows fit on the page.
	var lay layout
	lay.bits = bitWidth(len(words))

	pdf.SetFont("Courier", "", wordFontSize)
	for _, w := range words {
		if width := pdf.GetStringWidth(tr(w)); width > lay.wordWidth {
			lay.wordWidth = width
		}
	}
	lay.entryWidth = binaryWidth(lay.bits) + wordGap + lay.wordWidth

	pageWidth, pageHeight := pdf.GetPageSize()
	usableWidth := pageWidth - 2*sideMargin
	usableHeight := pageHeight - contentTop - bottomMargin
	lay.columns = int((usableWidth + columnGap) / (lay.entryWidth + columnGap))
	lay.rows = int(usableHeight / rowHeight)
	if lay.columns < 2 {
		return fmt.Errorf("the layout fits only %d column(s) per page; at least 2 are required", lay.columns)
	}

	columnX := func(c int) float64 {
		return sideMargin + float64(c)*(lay.entryWidth+columnGap)
	}

	// First and last word of the current page, shown in the header.
	var first, last string

	pdf.SetHeaderFunc(func() {
		pdf.SetTextColor(0, 0, 0)

		pdf.SetFont("Helvetica", "B", 12)
		pdf.SetXY(sideMargin, 6)
		pdf.CellFormat(0, 6, tr("BIP39 wordlist"), "", 0, "L", false, 0, "")

		pdf.SetFont("Courier", "B", 9)
		pdf.SetXY(sideMargin, 6)
		pdf.CellFormat(0, 6, tr(fmt.Sprintf("First: %s   |   Last: %s", first, last)), "", 0, "R", false, 0, "")

		pdf.SetFont("Courier", "B", 8)
		for c := 0; c < lay.columns; c++ {
			x0 := columnX(c)
			pdf.SetXY(x0, 13)
			pdf.CellFormat(binaryWidth(lay.bits), 4, tr("Binary"), "", 0, "L", false, 0, "")
			pdf.SetXY(x0+binaryWidth(lay.bits)+wordGap, 13)
			pdf.CellFormat(lay.wordWidth, 4, tr("Word"), "", 0, "L", false, 0, "")
		}

		pdf.SetDrawColor(0, 0, 0)
		pdf.SetLineWidth(0.2)
		pdf.Line(sideMargin, 18, pageWidth-sideMargin, 18)
	})

	// Column-major filling: the page goes top to bottom in column 1, then column 2,
	// and so on. That way the first and last words are the page's reading-order edges.
	perPage := lay.columns * lay.rows
	for start := 0; start < len(words); start += perPage {
		end := start + perPage
		if end > len(words) {
			end = len(words)
		}
		first = words[start]
		last = words[end-1]

		pdf.AddPage()
		for k := start; k < end; k++ {
			rel := k - start
			c := rel / lay.rows
			r := rel % lay.rows
			y := contentTop + float64(r)*rowHeight
			drawEntry(pdf, tr, columnX(c), y, k, words[k], lay)
		}
	}

	return pdf.OutputFileAndClose(file)
}

// drawEntry draws one list row: decimal number, binary in cells, and the word.
func drawEntry(pdf *fpdf.Fpdf, tr func(string) string, x0, y float64, number int, word string, lay layout) {
	digits := binaryWithPadding(number, lay.bits)

	// Binary: each digit in a coloured cell
	x := x0
	pdf.SetDrawColor(255, 255, 255)
	pdf.SetLineWidth(0.2)
	pdf.SetFont("Courier", "B", bitFontSize)
	for i, bit := range digits {
		if i > 0 && i%4 == 0 {
			x += groupGap
		}

		var background, text [3]int
		if bit == '1' {
			background, text = colorOne, [3]int{255, 255, 255}
		} else {
			background, text = colorZero, [3]int{25, 25, 25}
		}

		pdf.SetFillColor(background[0], background[1], background[2])
		pdf.Rect(x, y, cellWidth, rowHeight, "FD")

		pdf.SetTextColor(text[0], text[1], text[2])
		pdf.SetXY(x, y)
		pdf.CellFormat(cellWidth, rowHeight, string(bit), "", 0, "C", false, 0, "")

		x += cellWidth
	}

	// Word
	pdf.SetFont("Courier", "", wordFontSize)
	pdf.SetTextColor(0, 0, 0)
	pdf.SetXY(x0+binaryWidth(lay.bits)+wordGap, y)
	pdf.CellFormat(lay.wordWidth, rowHeight, tr(word), "", 0, "L", false, 0, "")
}
