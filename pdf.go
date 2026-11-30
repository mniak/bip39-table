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

// pdfStyle holds the page geometry (millimetres, A4 portrait) and font sizes.
type pdfStyle struct {
	sideMargin, bottomMargin float64

	// Header positions, measured from the top of the page.
	titleY, titleHeight    float64
	columnsY, headerHeight float64
	ruleY, contentTop      float64

	// List rows and cells. rowHeight is also the height of each bit cell.
	rowHeight, cellWidth, groupGap float64
	wordGap                        float64 // space between the binary and the word
	columnGap                      float64 // space between word columns

	titleFontSize, metaFontSize, headerFontSize, bitFontSize, wordFontSize float64
}

var (
	regularStyle = pdfStyle{
		sideMargin: 8, bottomMargin: 8,
		titleY: 6, titleHeight: 6,
		columnsY: 13, headerHeight: 4,
		ruleY: 18, contentTop: 19,
		rowHeight: 4.5, cellWidth: 4.5, groupGap: 1.5,
		wordGap: 4, columnGap: 6,
		titleFontSize: 12, metaFontSize: 9, headerFontSize: 8, bitFontSize: 9, wordFontSize: 10,
	}

	// compactStyle shrinks cells, fonts and margins to use as few pages as possible.
	compactStyle = pdfStyle{
		sideMargin: 6, bottomMargin: 6,
		titleY: 4, titleHeight: 4,
		columnsY: 8.5, headerHeight: 3,
		ruleY: 12, contentTop: 12.5,
		rowHeight: 2.5, cellWidth: 2.5, groupGap: 0.8,
		wordGap: 1.5, columnGap: 3,
		titleFontSize: 9, metaFontSize: 7, headerFontSize: 6, bitFontSize: 6, wordFontSize: 7,
	}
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
	st        pdfStyle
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
func generatePDF(words []string, font []byte, st pdfStyle, file string) error {
	doc, err := newPDFDoc(words, font, st)
	if err != nil {
		return err
	}
	doc.writePages(words)
	return doc.pdf.OutputFileAndClose(file)
}

func newPDFDoc(words []string, font []byte, st pdfStyle) (*pdfDoc, error) {
	pdf := fpdf.New("P", "mm", "A4", "")
	doc := &pdfDoc{
		pdf:      pdf,
		st:       st,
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

	pdf.SetMargins(st.sideMargin, st.contentTop, st.sideMargin)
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

	pdf.SetFont("Courier", "B", d.st.headerFontSize)
	lay.wordWidth = pdf.GetStringWidth("Word")

	pdf.SetFont(d.wordFont, "", d.st.wordFontSize)
	for _, word := range words {
		lay.wordWidth = max(lay.wordWidth, pdf.GetStringWidth(d.word(word)))
	}
	lay.entryWidth = d.binaryWidth(lay.bits) + d.st.wordGap + lay.wordWidth

	pageWidth, pageHeight := pdf.GetPageSize()
	usableWidth := pageWidth - 2*d.st.sideMargin
	usableHeight := pageHeight - d.st.contentTop - d.st.bottomMargin
	lay.columns = int((usableWidth + d.st.columnGap) / (lay.entryWidth + d.st.columnGap))
	lay.rows = int(usableHeight / d.st.rowHeight)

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
	y := d.st.contentTop + float64(row)*d.st.rowHeight

	d.writeBinary(x, y, number)
	d.writeWord(x, y, word)
}

// writeHeader draws the page title, the page's first and last words, the column
// labels and the rule below them.
func (d *pdfDoc) writeHeader() {
	d.pdf.SetTextColor(0, 0, 0)

	d.pdf.SetFont("Helvetica", "B", d.st.titleFontSize)
	d.pdf.SetXY(d.st.sideMargin, d.st.titleY)
	d.pdf.CellFormat(0, d.st.titleHeight, d.tr("BIP39 wordlist"), "", 0, "L", false, 0, "")

	if d.wordFont == "Courier" {
		d.pdf.SetFont("Courier", "B", d.st.metaFontSize)
	} else {
		d.pdf.SetFont(d.wordFont, "", d.st.metaFontSize)
	}
	d.pdf.SetXY(d.st.sideMargin, d.st.titleY)
	d.pdf.CellFormat(0, d.st.titleHeight, d.word(fmt.Sprintf("First: %s   |   Last: %s", d.first, d.last)), "", 0, "R", false, 0, "")

	d.writeColumnLabels()

	d.pdf.SetDrawColor(0, 0, 0)
	d.pdf.SetLineWidth(0.2)
	d.pdf.Line(d.st.sideMargin, d.st.ruleY, d.pageWidth-d.st.sideMargin, d.st.ruleY)
}

// writeColumnLabels writes "Binary" and "Word" above each column.
func (d *pdfDoc) writeColumnLabels() {
	d.pdf.SetFont("Courier", "B", d.st.headerFontSize)
	for column := 0; column < d.lay.columns; column++ {
		x := d.columnX(column)
		d.pdf.SetXY(x, d.st.columnsY)
		d.pdf.CellFormat(d.binaryWidth(d.lay.bits), d.st.headerHeight, d.tr("Binary"), "", 0, "L", false, 0, "")
		d.pdf.SetXY(x+d.binaryWidth(d.lay.bits)+d.st.wordGap, d.st.columnsY)
		d.pdf.CellFormat(d.lay.wordWidth, d.st.headerHeight, d.tr("Word"), "", 0, "L", false, 0, "")
	}
}

// writeBinary draws the number as padded binary, grouping the digits in fours.
func (d *pdfDoc) writeBinary(x, y float64, number int) {
	digits := binaryWithPadding(number, d.lay.bits)

	d.pdf.SetFont("Courier", "B", d.st.bitFontSize)
	// Light grey borders keep the grid visible on white paper with little ink.
	d.pdf.SetDrawColor(cellBorder[0], cellBorder[1], cellBorder[2])
	d.pdf.SetLineWidth(0.2)

	for i, digit := range digits {
		if i > 0 && i%4 == 0 {
			x += d.st.groupGap
		}
		d.writeBit(x, y, digit)
		x += d.st.cellWidth
	}
}

// writeBit draws a single binary digit in a coloured cell.
func (d *pdfDoc) writeBit(x, y float64, digit rune) {
	style := styleZero
	if digit == '1' {
		style = styleOne
	}

	d.pdf.SetFillColor(style.background[0], style.background[1], style.background[2])
	d.pdf.Rect(x, y, d.st.cellWidth, d.st.rowHeight, "FD")

	d.pdf.SetTextColor(style.text[0], style.text[1], style.text[2])
	d.pdf.SetXY(x, y)
	d.pdf.CellFormat(d.st.cellWidth, d.st.rowHeight, string(digit), "", 0, "C", false, 0, "")
}

// writeWord draws the word to the right of the binary.
func (d *pdfDoc) writeWord(x, y float64, word string) {
	d.pdf.SetFont(d.wordFont, "", d.st.wordFontSize)
	d.pdf.SetTextColor(0, 0, 0)
	d.pdf.SetXY(x+d.binaryWidth(d.lay.bits)+d.st.wordGap, y)
	d.pdf.CellFormat(d.lay.wordWidth, d.st.rowHeight, d.word(word), "", 0, "L", false, 0, "")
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
	return d.st.sideMargin + float64(column)*(d.lay.entryWidth+d.st.columnGap)
}

// binaryWidth is the width of the binary area: cells plus the gaps between groups of 4.
func (d *pdfDoc) binaryWidth(bits int) float64 {
	return float64(bits)*d.st.cellWidth + float64(bits/4-1)*d.st.groupGap
}
