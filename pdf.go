package main

import (
	"fmt"
	"io"
	"math/bits"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/go-pdf/fpdf"
	"golang.org/x/text/encoding/charmap"
)

// PDF generation.
//
// generatePDF builds the document in three steps:
//  1. newPDFDoc computes the layout (columns, rows, cell sizes) from the word list.
//  2. writePages splits the list into pages and draws each row.
//  3. OutputFileAndClose writes the file.

// fontBaseURL is the Google Fonts repository, pinned to a commit, where the
// fonts for non-Latin lists are downloaded from.
const fontBaseURL = "https://raw.githubusercontent.com/google/fonts/5026800714d07231937d92eb4cceabf06e05d74e/"

// bitVariant is one way of drawing the bits. Every language gets a PDF of each
// variant, and the site lets the reader choose. Code is a single letter, one
// of the option letters at the end of the file name.
type bitVariant struct {
	Code   string
	Label  string // shown on the site
	digits bool   // draw bits as 1 and 0 instead of dots
}

var bitVariants = []bitVariant{
	{Code: "d", Label: "Dots"},
	{Code: "n", Label: "1 and 0", digits: true},
}

// sizeVariant is the page size and font scale. Every language that is not
// excluded gets a PDF of each size variant. Code is a single letter, part
// of the file name.
type sizeVariant struct {
	Code    string
	Label   string // shown on the site
	style   pdfStyle
	exclude func(l language) bool // when true, this language does not get this size
}

var sizeVariants = []sizeVariant{
	{
		Code: "c", Label: "Compact",
		style: compactStyle,
	},
	{
		Code: "s", Label: "Small",
		style: smallStyle,
		exclude: func(l language) bool {
			// Ideogram languages are too small to read in the smallest size.
			return l.Font != ""
		},
	},
	{
		Code: "l", Label: "Large",
		style: largeStyle,
	},
}

// siteURL is printed in the footer of every page.
const siteURL = "https://bip39.mniak.dev"

// footerOffset is the distance from the bottom edge of the page to the footer.
const footerOffset = 3.0

// pdfStyle holds the page geometry (millimetres, A4 portrait) and font sizes.
type pdfStyle struct {
	digits bool // draw bits as 1 and 0 instead of dots

	// bottomMargin leaves room for the footer below the list.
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
	largeStyle = pdfStyle{
		sideMargin: 8, bottomMargin: 10,
		titleY: 6, titleHeight: 6,
		columnsY: 13, headerHeight: 4,
		ruleY: 18, contentTop: 19,
		rowHeight: 4.5, cellWidth: 4.5, groupGap: 1.5,
		wordGap: 2.5, columnGap: 8,
		titleFontSize: 12, metaFontSize: 9, headerFontSize: 8, bitFontSize: 9, wordFontSize: 10,
	}

	// smallStyle shrinks cells, fonts and margins to use as few pages as possible.
	smallStyle = pdfStyle{
		sideMargin: 6, bottomMargin: 8,
		titleY: 4, titleHeight: 4,
		columnsY: 8.5, headerHeight: 3,
		ruleY: 12, contentTop: 12.5,
		rowHeight: 2.5, cellWidth: 2.5, groupGap: 0.8,
		wordGap: 1, columnGap: 4,
		titleFontSize: 9, metaFontSize: 7, headerFontSize: 6, bitFontSize: 6, wordFontSize: 7,
	}

	// compactStyle is larger than small but still compact; it works well with
	// ideogram languages that cannot use the small size.
	compactStyle = pdfStyle{
		sideMargin: 7, bottomMargin: 9,
		titleY: 5, titleHeight: 5,
		columnsY: 10, headerHeight: 3.5,
		ruleY: 14, contentTop: 14.5,
		rowHeight: 3.5, cellWidth: 3.5, groupGap: 1.0,
		wordGap: 1.5, columnGap: 5,
		titleFontSize: 10, metaFontSize: 8, headerFontSize: 7, bitFontSize: 7, wordFontSize: 8,
	}
)

var (
	// dotColor draws the bits: the dots (filled for 1, outlined for 0) and,
	// with digits, the black cells of the 1s and the text of the 0s.
	dotColor = [3]int{25, 25, 25}

	// cellBorder keeps the grid visible on white paper without filling the
	// cells with ink.
	cellBorder = [3]int{200, 200, 200}

	// separatorColor is a mid grey: enough to split the entries without
	// competing with the bits.
	separatorColor = [3]int{150, 150, 150}

	// rowShade is the light blue behind every other row, in the table and in
	// the worksheet, so each row is easy to follow.
	rowShade = [3]int{232, 241, 252}
)

// layout holds the measurements computed from the word list.
type layout struct {
	bits       int     // binary digits per number (already padded)
	wordWidth  float64 // width of the word cell: the longest word plus its share of the free width
	entryWidth float64 // width of one entry (binary + word)
	columnGap  float64
	columns    int // word columns per page
	rows       int // rows per column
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
	pageColumns int    // columns with words on the current page
	first, last string // first and last word on the current page
	worksheet   bool   // the worksheet page has its own header

	text     worksheetText
	textFont string // family for the worksheet text: Helvetica or an embedded font
}

// pdfContent is what goes into one PDF. WordFont is a TrueType font for words
// the core fonts cannot show; when it is nil, words are written in Courier.
// TextFont does the same for the worksheet text, which falls back to Helvetica.
type pdfContent struct {
	Words     []string
	WordFont  []byte
	Worksheet worksheetText
	TextFont  []byte
}

func generatePDF(c pdfContent, st pdfStyle, file string) error {
	doc, err := newPDFDoc(c, st)
	if err != nil {
		return err
	}
	doc.writePages(c.Words)
	doc.writeWorksheet(len(c.Words))
	return doc.pdf.OutputFileAndClose(file)
}

func newPDFDoc(c pdfContent, st pdfStyle) (*pdfDoc, error) {
	words := c.Words
	pdf := fpdf.New("P", "mm", "A4", "")
	doc := &pdfDoc{
		pdf:      pdf,
		st:       st,
		tr:       pdf.UnicodeTranslatorFromDescriptor(""),
		wordFont: "Courier",
		text:     c.Worksheet,
		textFont: "Helvetica",
	}
	if c.WordFont != nil {
		pdf.AddUTF8FontFromBytes("Word", "", c.WordFont)
		doc.wordFont = "Word"
	} else if !fitsCoreFonts(words...) {
		return nil, fmt.Errorf("the words cannot be written with the core fonts; set a font for this language")
	}
	if c.TextFont != nil {
		pdf.AddUTF8FontFromBytes("Text", "", c.TextFont)
		doc.textFont = "Text"
	} else if !fitsCoreFonts(c.Worksheet.all()...) {
		return nil, fmt.Errorf("the worksheet text cannot be written with the core fonts; set a font for it")
	}
	if err := pdf.Error(); err != nil {
		return nil, fmt.Errorf("loading the fonts: %w", err)
	}

	pdf.SetMargins(st.sideMargin, st.contentTop, st.sideMargin)
	pdf.SetAutoPageBreak(false, 0)

	doc.lay = doc.computeLayout(words)
	if doc.lay.columns < 2 {
		return nil, fmt.Errorf("the layout fits only %d column(s) per page; at least 2 are required", doc.lay.columns)
	}
	doc.pageWidth, _ = pdf.GetPageSize()
	pdf.SetHeaderFunc(doc.writeHeader)
	pdf.SetFooterFunc(doc.writeFooter)
	pdf.AliasNbPages("")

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
	// Cells pad their text; words are drawn one margin to the left (see
	// wordX) and the width keeps one margin on the right, so the longest word
	// stays inside the row shading.
	lay.wordWidth += pdf.GetCellMargin()
	lay.entryWidth = d.binaryWidth(lay.bits) + d.st.wordGap + lay.wordWidth

	pageWidth, pageHeight := pdf.GetPageSize()
	usableWidth := pageWidth - 2*d.st.sideMargin
	usableHeight := pageHeight - d.st.contentTop - d.st.bottomMargin
	lay.columns = int((usableWidth + d.st.columnGap) / (lay.entryWidth + d.st.columnGap))
	lay.rows = int(usableHeight / d.st.rowHeight)

	lay.columnGap = d.st.columnGap
	if lay.columns > 1 {
		free := usableWidth - float64(lay.columns)*lay.entryWidth - float64(lay.columns-1)*lay.columnGap
		share := free / float64(2*lay.columns-1)
		lay.wordWidth += share
		lay.entryWidth += share
		lay.columnGap += share
	}
	// Spread the words evenly: the same number of pages, but with about the
	// same number of words on each page and in each column.
	if lay.columns > 0 && lay.rows > 0 {
		pages := ceilDiv(len(words), lay.columns*lay.rows)
		lay.rows = ceilDiv(ceilDiv(len(words), pages), lay.columns)
	}

	return lay
}

// writePages splits the list into pages of columns*rows words.
func (d *pdfDoc) writePages(words []string) {
	perPage := d.lay.columns * d.lay.rows
	for start := 0; start < len(words); start += perPage {
		end := min(start+perPage, len(words))
		d.startPage(start, end, words[start], words[end-1])
		for number := start; number < end; number++ {
			d.writeRow(number, words[number])
		}
	}
}

// startPage adds a page and records the words shown in its header.
func (d *pdfDoc) startPage(start, end int, first, last string) {
	d.pageStart = start
	d.pageColumns = ceilDiv(end-start, d.lay.rows)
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

	if row%2 == 1 {
		d.pdf.SetFillColor(rowShade[0], rowShade[1], rowShade[2])
		d.pdf.Rect(x, y, d.lay.entryWidth, d.st.rowHeight, "F")
	}
	d.writeBinary(x, y, number, row%2 == 1)
	d.writeWord(x, y, word)
}

// writeHeader draws the page title, the page's first and last words, the column
// labels and the rule below them.
func (d *pdfDoc) writeHeader() {
	if d.worksheet {
		return
	}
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

	d.writeColumnSeparators()
}

// writeFooter writes the site address and the page number at the bottom of
// every page, including the worksheet.
func (d *pdfDoc) writeFooter() {
	const height = 3.0
	margin := d.st.sideMargin
	if d.worksheet {
		margin = wsMargin
	}
	_, pageHeight := d.pdf.GetPageSize()
	y := pageHeight - footerOffset - height
	d.pdf.SetFont("Helvetica", "", 7)
	d.pdf.SetTextColor(120, 120, 120)

	d.pdf.SetXY(margin, y)
	d.pdf.CellFormat(d.pdf.GetStringWidth(siteURL), height, siteURL, "", 0, "L", false, 0, siteURL)

	page := fmt.Sprintf("%d / {nb}", d.pdf.PageNo())
	d.pdf.SetXY(margin, y)
	d.pdf.CellFormat(d.pageWidth-2*margin, height, page, "", 0, "R", false, 0, "")
}

// writeColumnSeparators draws a vertical rule between entries, so each binary
// column is clearly paired with the word column to its right.
func (d *pdfDoc) writeColumnSeparators() {
	bottom := d.st.contentTop + float64(d.lay.rows)*d.st.rowHeight
	d.pdf.SetDrawColor(separatorColor[0], separatorColor[1], separatorColor[2])
	d.pdf.SetLineWidth(0.15)
	for column := 1; column < d.pageColumns; column++ {
		x := d.columnX(column) - d.lay.columnGap/2
		d.pdf.Line(x, d.st.columnsY, x, bottom)
	}
}

// writeColumnLabels writes "Binary" and "Word" above each column.
func (d *pdfDoc) writeColumnLabels() {
	d.pdf.SetFont("Courier", "B", d.st.headerFontSize)
	for column := 0; column < d.pageColumns; column++ {
		x := d.columnX(column)
		d.pdf.SetXY(x, d.st.columnsY)
		d.pdf.CellFormat(d.binaryWidth(d.lay.bits), d.st.headerHeight, d.tr("Binary"), "", 0, "L", false, 0, "")
		d.pdf.SetXY(d.wordX(x), d.st.columnsY)
		d.pdf.CellFormat(d.lay.wordWidth, d.st.headerHeight, d.tr("Word"), "", 0, "L", false, 0, "")
	}
}

// writeBinary draws the number as dots, grouped in fours from the right
// (2048 words give 3 + 4 + 4). Each group is a single box with no grid inside.
func (d *pdfDoc) writeBinary(x, y float64, number int, shaded bool) {
	digits := binaryWithPadding(number, d.lay.bits)

	background := [3]int{255, 255, 255}
	if shaded {
		background = rowShade
	}
	d.pdf.SetDrawColor(cellBorder[0], cellBorder[1], cellBorder[2])
	d.pdf.SetLineWidth(0.2)
	d.pdf.SetFillColor(background[0], background[1], background[2])
	for start := 0; start < len(digits); {
		size := bitGroupSize(len(digits), start)
		d.pdf.Rect(d.bitX(x, start), y, float64(size)*d.st.cellWidth, d.st.rowHeight, "FD")
		start += size
	}

	for i, digit := range digits {
		d.writeBit(d.bitX(x, i), y, digit)
	}
}

// bitGroupSize is the size of the group of bits that starts at index start.
func bitGroupSize(total, start int) int {
	if start == 0 && total%4 != 0 {
		return total % 4
	}
	return 4
}

// bitX is the left edge of bit i, counting the gaps between groups.
func (d *pdfDoc) bitX(x float64, i int) float64 {
	gaps := (i + (4-d.lay.bits%4)%4) / 4
	return x + float64(i)*d.st.cellWidth + float64(gaps)*d.st.groupGap
}

// writeBit draws a single binary digit: as a dot, black for 1 and white for
// 0, or as the digit itself.
func (d *pdfDoc) writeBit(x, y float64, digit rune) {
	if d.st.digits {
		d.writeDigit(x, y, digit)
		return
	}
	fill := [3]int{255, 255, 255}
	if digit == '1' {
		fill = dotColor
	}
	radius := min(d.st.cellWidth, d.st.rowHeight) * 0.32
	d.pdf.SetDrawColor(dotColor[0], dotColor[1], dotColor[2])
	d.pdf.SetLineWidth(radius * 0.18)
	d.pdf.SetFillColor(fill[0], fill[1], fill[2])
	d.pdf.Circle(x+d.st.cellWidth/2, y+d.st.rowHeight/2, radius, "FD")
}

// writeDigit writes a bit as 1 or 0, as in the original table: a 1 is white
// on a black cell and a 0 is black on the row background.
func (d *pdfDoc) writeDigit(x, y float64, digit rune) {
	d.pdf.SetFont("Courier", "B", d.st.bitFontSize)
	if digit == '1' {
		d.pdf.SetFillColor(dotColor[0], dotColor[1], dotColor[2])
		d.pdf.Rect(x, y, d.st.cellWidth, d.st.rowHeight, "F")
		d.pdf.SetTextColor(255, 255, 255)
	} else {
		d.pdf.SetTextColor(dotColor[0], dotColor[1], dotColor[2])
	}
	d.pdf.SetXY(x, y)
	d.pdf.CellFormat(d.st.cellWidth, d.st.rowHeight, string(digit), "", 0, "C", false, 0, "")
}

// writeWord draws the word to the right of the binary.
func (d *pdfDoc) writeWord(x, y float64, word string) {
	d.pdf.SetFont(d.wordFont, "", d.st.wordFontSize)
	d.pdf.SetTextColor(0, 0, 0)
	d.pdf.SetXY(d.wordX(x), y)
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

// wordX is where the word cell of a column at x starts: one cell margin before
// the word itself, so the text begins wordGap after the bits.
func (d *pdfDoc) wordX(x float64) float64 {
	return x + d.binaryWidth(d.lay.bits) + d.st.wordGap - d.pdf.GetCellMargin()
}

// columnX returns the left edge of a column.
func (d *pdfDoc) columnX(column int) float64 {
	return d.st.sideMargin + float64(column)*(d.lay.entryWidth+d.lay.columnGap)
}

// binaryWidth is the width of the binary area: cells plus the gaps between groups of 4.
func (d *pdfDoc) binaryWidth(bits int) float64 {
	return float64(bits)*d.st.cellWidth + float64((bits+3)/4-1)*d.st.groupGap
}

// loadFont returns a font from the Google Fonts repository, keeping a copy in
// fontDir so later builds do not download it again.
func loadFont(path, fontDir string) ([]byte, error) {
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

// fitsCoreFonts reports whether the core fonts, which use cp1252, can show
// every text.
func fitsCoreFonts(texts ...string) bool {
	encoder := charmap.Windows1252.NewEncoder()
	for _, text := range texts {
		if _, err := encoder.String(text); err != nil {
			return false
		}
	}
	return true
}

func ceilDiv(a, b int) int {
	return (a + b - 1) / b
}

// bitWidth returns how many bits every row uses: the bits of the largest index
// (the last number).
func bitWidth(totalRows int) int {
	return max(bits.Len(uint(totalRows-1)), 1)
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

// The worksheet is the last page of every PDF: optional metadata fields and
// one numbered line per mnemonic word, with empty bit cells and room for the
// word, so a phrase can be written down and converted with the table.

// worksheetText is the worksheet page text, in the language of the list.
type worksheetText struct {
	Title, Intro                   string
	KeyName, GeneratedOn           string
	WordCount, Production, Yes, No string
	Notes, Word                    string
}

func (t worksheetText) all() []string {
	return []string{t.Title, t.Intro, t.KeyName, t.GeneratedOn, t.WordCount, t.Production, t.Yes, t.No, t.Notes, t.Word}
}

// latinFont is used for worksheet text that the core fonts cannot show, such
// as Czech, when the list has no font of its own.
const latinFont = "ofl/notosans/NotoSans[wdth,wght].ttf"

// worksheetFont returns the font for the worksheet text: the list's own font
// when it has one, nil (the core fonts) when the text fits cp1252, and the
// Latin Unicode font otherwise.
func worksheetFont(text worksheetText, wordFont []byte, fontDir string) ([]byte, error) {
	if wordFont != nil {
		return wordFont, nil
	}
	if fitsCoreFonts(text.all()...) {
		return nil, nil
	}
	return loadFont(latinFont, fontDir)
}

const (
	wsMargin       = 12.0
	wsMaxWords     = 24
	wsRowHeight    = 8.3
	wsCellSize     = 6.5
	wsGroupGap     = 2.0
	wsNumberWidth  = 10.0
	wsWordGap      = 6.0
	wsFieldHeight  = 8.0
	wsCheckboxSize = 3.5
	wsNotesHeight  = 18.0
)

func (d *pdfDoc) writeWorksheet(totalWords int) {
	t := d.text
	d.worksheet = true
	d.pdf.AddPage()

	width := d.pageWidth - 2*wsMargin
	right := d.pageWidth - wsMargin
	y := wsMargin

	d.pdf.SetTextColor(0, 0, 0)
	d.setTextFont("B", 14)
	d.pdf.SetXY(wsMargin, y)
	d.pdf.CellFormat(width, 7, d.encodeText(t.Title), "", 0, "L", false, 0, "")
	y += 7
	d.setTextFont("", 8)
	d.pdf.SetTextColor(90, 90, 90)
	d.pdf.SetXY(wsMargin, y)
	d.pdf.MultiCell(width, 4, d.encodeText(t.Intro), "", "L", false)
	y = d.pdf.GetY() + 3

	half := wsMargin + width/2
	d.wsTextField(t.KeyName, wsMargin, y, half-4)
	d.wsTextField(t.GeneratedOn, half+4, y, right)
	y += wsFieldHeight + 2

	x := d.wsLabel(t.WordCount, wsMargin, y)
	for _, n := range []int{12, 15, 18, 21, 24} {
		x = d.wsCheckbox(strconv.Itoa(n), x, y)
	}
	x = d.wsLabel(t.Production, max(half+4, x+4), y)
	x = d.wsCheckbox(t.Yes, x, y)
	d.wsCheckbox(t.No, x, y)
	y += wsFieldHeight + 2

	d.wsLabel(t.Notes, wsMargin, y)
	y += 6
	d.pdf.SetDrawColor(cellBorder[0], cellBorder[1], cellBorder[2])
	d.pdf.SetLineWidth(0.2)
	d.pdf.Rect(wsMargin, y, width, wsNotesHeight, "D")
	y += wsNotesHeight + 5

	d.wsRows(bits.Len(uint(totalWords-1)), y, right)
}

// wsRows draws the column header (bit values) and the numbered lines.
func (d *pdfDoc) wsRows(bitCount int, y, right float64) {
	cellsX := wsMargin + wsNumberWidth + 2
	cellX := func(i int) float64 {
		groups := (bitCount - 1 - i) / 4
		return cellsX + float64(i)*wsCellSize + float64((bitCount-1)/4-groups)*wsGroupGap
	}
	wordX := cellX(bitCount-1) + wsCellSize + wsWordGap

	d.pdf.SetTextColor(90, 90, 90)
	d.pdf.SetFont("Helvetica", "", 6)
	for i := 0; i < bitCount; i++ {
		d.pdf.SetXY(cellX(i), y)
		d.pdf.CellFormat(wsCellSize, 4, strconv.Itoa(1<<(bitCount-1-i)), "", 0, "C", false, 0, "")
	}
	d.setTextFont("B", 8)
	d.pdf.SetXY(wordX, y)
	d.pdf.CellFormat(right-wordX, 4, d.encodeText(d.text.Word), "", 0, "L", false, 0, "")
	y += 5

	for n := 1; n <= wsMaxWords; n++ {
		if n%2 == 0 {
			d.pdf.SetFillColor(rowShade[0], rowShade[1], rowShade[2])
			d.pdf.Rect(wsMargin, y, right-wsMargin, wsRowHeight, "F")
		}
		cellY := y + (wsRowHeight-wsCellSize)/2

		d.pdf.SetTextColor(0, 0, 0)
		d.pdf.SetFont("Helvetica", "B", 10)
		d.pdf.SetXY(wsMargin, cellY)
		d.pdf.CellFormat(wsNumberWidth, wsCellSize, strconv.Itoa(n), "", 0, "R", false, 0, "")

		d.pdf.SetDrawColor(cellBorder[0], cellBorder[1], cellBorder[2])
		d.pdf.SetFillColor(255, 255, 255)
		d.pdf.SetLineWidth(0.2)
		for i := 0; i < bitCount; i++ {
			d.pdf.Rect(cellX(i), cellY, wsCellSize, wsCellSize, "FD")
		}

		d.pdf.SetDrawColor(separatorColor[0], separatorColor[1], separatorColor[2])
		d.pdf.Line(wordX, cellY+wsCellSize, right, cellY+wsCellSize)
		y += wsRowHeight
	}
}

// wsLabel writes a field label and returns the x position after it.
func (d *pdfDoc) wsLabel(label string, x, y float64) float64 {
	d.pdf.SetTextColor(0, 0, 0)
	d.setTextFont("B", 9)
	label = d.encodeText(label)
	w := d.pdf.GetStringWidth(label) + 3
	d.pdf.SetXY(x, y)
	d.pdf.CellFormat(w, wsFieldHeight, label, "", 0, "L", false, 0, "")
	return x + w
}

// wsTextField writes a label followed by a line to write on, up to right.
func (d *pdfDoc) wsTextField(label string, x, y, right float64) {
	x = d.wsLabel(label, x, y)
	d.pdf.SetDrawColor(separatorColor[0], separatorColor[1], separatorColor[2])
	d.pdf.SetLineWidth(0.2)
	d.pdf.Line(x, y+wsFieldHeight-1.5, right, y+wsFieldHeight-1.5)
}

// wsCheckbox draws an empty box followed by its label and returns the x
// position after it.
func (d *pdfDoc) wsCheckbox(label string, x, y float64) float64 {
	d.pdf.SetDrawColor(0, 0, 0)
	d.pdf.SetLineWidth(0.2)
	d.pdf.Rect(x, y+(wsFieldHeight-wsCheckboxSize)/2, wsCheckboxSize, wsCheckboxSize, "D")
	d.pdf.SetTextColor(0, 0, 0)
	d.setTextFont("", 9)
	label = d.encodeText(label)
	w := d.pdf.GetStringWidth(label) + 4
	d.pdf.SetXY(x+wsCheckboxSize+1, y)
	d.pdf.CellFormat(w, wsFieldHeight, label, "", 0, "L", false, 0, "")
	return x + wsCheckboxSize + 1 + w
}

// setTextFont selects the worksheet text font. An embedded font has a single
// style, so the style only applies to the core font.
func (d *pdfDoc) setTextFont(style string, size float64) {
	if d.textFont == "Helvetica" {
		d.pdf.SetFont("Helvetica", style, size)
		return
	}
	d.pdf.SetFont(d.textFont, "", size)
}

func (d *pdfDoc) encodeText(text string) string {
	if d.textFont == "Helvetica" {
		return d.tr(text)
	}
	return text
}
