package main

import (
	"fmt"

	"github.com/go-pdf/fpdf"
	"golang.org/x/text/encoding/charmap"
)

// PDF generation.
//
// generatePDF builds the document in three steps:
//  1. newPDFDoc computes the layout (columns, rows, cell sizes) from the word list.
//  2. writePages splits the list into pages and draws each row.
//  3. OutputFileAndClose writes the file.

const (
	// Page geometry (millimetres, A4 portrait).
	sideMargin   = 8.0
	bottomMargin = 8.0

	// Header positions, measured from the top of the page.
	titleY       = 6.0
	titleHeight  = 6.0
	columnsY     = 13.0
	headerHeight = 4.0
	ruleY        = 18.0
	contentTop   = ruleY + 1.0 // first row of the list

	// List rows and cells.
	rowHeight = 4.5 // row height; also the side of each bit cell
	cellWidth = 4.5
	groupGap  = 1.5
	wordGap   = 4.0 // space between the binary and the word
	columnGap = 6.0 // space between word columns

	// Font sizes.
	titleFontSize  = 12.0
	metaFontSize   = 9.0
	headerFontSize = 8.0
	bitFontSize    = 9.0
	wordFontSize   = 10.0
)

// bitStyle is the background and text colour used for a binary digit.
type bitStyle struct {
	background [3]int
	text       [3]int
}

var (
	styleZero = bitStyle{background: [3]int{255, 255, 255}, text: [3]int{25, 25, 25}}
	styleOne  = bitStyle{background: [3]int{25, 25, 25}, text: [3]int{255, 255, 255}}

	// cellBorder keeps the grid visible on white paper without filling the
	// cells with ink.
	cellBorder = [3]int{200, 200, 200}
)

// layout holds the measurements computed from the word list.
type layout struct {
	bits       int     // binary digits per number (already padded)
	wordWidth  float64 // width of the longest word
	entryWidth float64 // width of one entry (binary + word)
	columns    int     // word columns per page
	rows       int     // rows per column
}

// pdfDoc draws the word list into a PDF document.
type pdfDoc struct {
	pdf       *fpdf.Fpdf
	tr        func(string) string
	lay       layout
	pageWidth float64

	// wordFont is the family used for words; it is Courier unless the list
	// needs an embedded Unicode font.
	wordFont string

	pageStart   int    // index of the first word on the current page
	first, last string // first and last word on the current page
}

// generatePDF writes the list to file. font is a TrueType font for words that
// the core fonts cannot show; when it is nil, words are written in Courier.
func generatePDF(words []string, font []byte, file string) error {
	doc, err := newPDFDoc(words, font)
	if err != nil {
		return err
	}
	doc.writePages(words)
	return doc.pdf.OutputFileAndClose(file)
}

func newPDFDoc(words []string, font []byte) (*pdfDoc, error) {
	pdf := fpdf.New("P", "mm", "A4", "")
	doc := &pdfDoc{
		pdf:      pdf,
		tr:       pdf.UnicodeTranslatorFromDescriptor(""),
		wordFont: "Courier",
	}
	if font != nil {
		pdf.AddUTF8FontFromBytes("Word", "", font)
		if err := pdf.Error(); err != nil {
			return nil, fmt.Errorf("loading the font: %w", err)
		}
		doc.wordFont = "Word"
	} else {
		encoder := charmap.Windows1252.NewEncoder()
		for _, word := range words {
			if _, err := encoder.String(word); err != nil {
				return nil, fmt.Errorf("%q cannot be written with the core fonts; set a font for this language", word)
			}
		}
	}

	pdf.SetMargins(sideMargin, contentTop, sideMargin)
	pdf.SetAutoPageBreak(false, 0)

	doc.lay = doc.computeLayout(words)
	if doc.lay.columns < 2 {
		return nil, fmt.Errorf("the layout fits only %d column(s) per page; at least 2 are required", doc.lay.columns)
	}
	doc.pageWidth, _ = pdf.GetPageSize()
	pdf.SetHeaderFunc(doc.writeHeader)

	return doc, nil
}

// computeLayout measures the longest word and works out how many columns and
// rows fit on a page.
func (d *pdfDoc) computeLayout(words []string) layout {
	pdf := d.pdf
	lay := layout{bits: bitWidth(len(words))}

	pdf.SetFont("Courier", "B", headerFontSize)
	lay.wordWidth = pdf.GetStringWidth("Word")

	pdf.SetFont(d.wordFont, "", wordFontSize)
	for _, word := range words {
		lay.wordWidth = max(lay.wordWidth, pdf.GetStringWidth(d.word(word)))
	}
	lay.entryWidth = binaryWidth(lay.bits) + wordGap + lay.wordWidth

	pageWidth, pageHeight := pdf.GetPageSize()
	usableWidth := pageWidth - 2*sideMargin
	usableHeight := pageHeight - contentTop - bottomMargin
	lay.columns = int((usableWidth + columnGap) / (lay.entryWidth + columnGap))
	lay.rows = int(usableHeight / rowHeight)

	return lay
}

// writePages splits the list into pages of columns*rows words.
func (d *pdfDoc) writePages(words []string) {
	perPage := d.lay.columns * d.lay.rows
	for start := 0; start < len(words); start += perPage {
		end := min(start+perPage, len(words))
		d.startPage(start, words[start], words[end-1])
		for number := start; number < end; number++ {
			d.writeRow(number, words[number])
		}
	}
}

// startPage adds a page and records the words shown in its header.
func (d *pdfDoc) startPage(start int, first, last string) {
	d.pageStart = start
	d.first, d.last = first, last
	d.pdf.AddPage()
}

// writeRow draws one list row. Rows fill the first column top to bottom, then
// the next column, and so on.
func (d *pdfDoc) writeRow(number int, word string) {
	slot := number - d.pageStart
	column := slot / d.lay.rows
	row := slot % d.lay.rows

	x := d.columnX(column)
	y := contentTop + float64(row)*rowHeight

	d.writeBinary(x, y, number)
	d.writeWord(x, y, word)
}

// writeHeader draws the page title, the page's first and last words, the column
// labels and the rule below them.
func (d *pdfDoc) writeHeader() {
	d.pdf.SetTextColor(0, 0, 0)

	d.pdf.SetFont("Helvetica", "B", titleFontSize)
	d.pdf.SetXY(sideMargin, titleY)
	d.pdf.CellFormat(0, titleHeight, d.tr("BIP39 wordlist"), "", 0, "L", false, 0, "")

	if d.wordFont == "Courier" {
		d.pdf.SetFont("Courier", "B", metaFontSize)
	} else {
		d.pdf.SetFont(d.wordFont, "", metaFontSize)
	}
	d.pdf.SetXY(sideMargin, titleY)
	d.pdf.CellFormat(0, titleHeight, d.word(fmt.Sprintf("First: %s   |   Last: %s", d.first, d.last)), "", 0, "R", false, 0, "")

	d.writeColumnLabels()

	d.pdf.SetDrawColor(0, 0, 0)
	d.pdf.SetLineWidth(0.2)
	d.pdf.Line(sideMargin, ruleY, d.pageWidth-sideMargin, ruleY)
}

// writeColumnLabels writes "Binary" and "Word" above each column.
func (d *pdfDoc) writeColumnLabels() {
	d.pdf.SetFont("Courier", "B", headerFontSize)
	for column := 0; column < d.lay.columns; column++ {
		x := d.columnX(column)
		d.pdf.SetXY(x, columnsY)
		d.pdf.CellFormat(binaryWidth(d.lay.bits), headerHeight, d.tr("Binary"), "", 0, "L", false, 0, "")
		d.pdf.SetXY(x+binaryWidth(d.lay.bits)+wordGap, columnsY)
		d.pdf.CellFormat(d.lay.wordWidth, headerHeight, d.tr("Word"), "", 0, "L", false, 0, "")
	}
}

// writeBinary draws the number as padded binary, grouping the digits in fours.
func (d *pdfDoc) writeBinary(x, y float64, number int) {
	digits := binaryWithPadding(number, d.lay.bits)

	d.pdf.SetFont("Courier", "B", bitFontSize)
	// Light grey borders keep the grid visible on white paper with little ink.
	d.pdf.SetDrawColor(cellBorder[0], cellBorder[1], cellBorder[2])
	d.pdf.SetLineWidth(0.2)

	for i, digit := range digits {
		if i > 0 && i%4 == 0 {
			x += groupGap
		}
		d.writeBit(x, y, digit)
		x += cellWidth
	}
}

// writeBit draws a single binary digit in a coloured cell.
func (d *pdfDoc) writeBit(x, y float64, digit rune) {
	style := styleZero
	if digit == '1' {
		style = styleOne
	}

	d.pdf.SetFillColor(style.background[0], style.background[1], style.background[2])
	d.pdf.Rect(x, y, cellWidth, rowHeight, "FD")

	d.pdf.SetTextColor(style.text[0], style.text[1], style.text[2])
	d.pdf.SetXY(x, y)
	d.pdf.CellFormat(cellWidth, rowHeight, string(digit), "", 0, "C", false, 0, "")
}

// writeWord draws the word to the right of the binary.
func (d *pdfDoc) writeWord(x, y float64, word string) {
	d.pdf.SetFont(d.wordFont, "", wordFontSize)
	d.pdf.SetTextColor(0, 0, 0)
	d.pdf.SetXY(x+binaryWidth(d.lay.bits)+wordGap, y)
	d.pdf.CellFormat(d.lay.wordWidth, rowHeight, d.word(word), "", 0, "L", false, 0, "")
}

// word encodes text for the word font: core fonts need cp1252, while an
// embedded Unicode font takes UTF-8 as is.
func (d *pdfDoc) word(text string) string {
	if d.wordFont == "Courier" {
		return d.tr(text)
	}
	return text
}

// columnX returns the left edge of a column.
func (d *pdfDoc) columnX(column int) float64 {
	return sideMargin + float64(column)*(d.lay.entryWidth+columnGap)
}

// binaryWidth is the width of the binary area: cells plus the gaps between groups of 4.
func binaryWidth(bits int) float64 {
	return float64(bits)*cellWidth + float64(bits/4-1)*groupGap
}
