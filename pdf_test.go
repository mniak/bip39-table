package main

import (
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestGeneratePDFCoreFont(t *testing.T) {
	path := filepath.Join(t.TempDir(), "list.pdf")
	if err := generatePDF(englishContent("ábaco", "abdomen", "abeja"), largeStyle, path); err != nil {
		t.Fatal(err)
	}
	if err := generatePDF(englishContent("あいこくしん"), largeStyle, path); err == nil {
		t.Error("expected an error for words outside cp1252 without a font")
	}
}

func TestGeneratePDFIsA4(t *testing.T) {
	for name, st := range map[string]pdfStyle{"small": smallStyle, "compact": compactStyle, "large": largeStyle} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "list.pdf")
			if err := generatePDF(englishContent("abandon", "ability", "able"), st, path); err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			// A4 is 210 x 297 mm, that is 595.28 x 841.89 points.
			if !strings.Contains(string(data), "/MediaBox [0 0 595.28 841.89]") {
				t.Error("the PDF pages are not A4")
			}
		})
	}
}

func TestGeneratePDFAddsWorksheet(t *testing.T) {
	for name, st := range map[string]pdfStyle{"small": smallStyle, "compact": compactStyle, "large": largeStyle} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "list.pdf")
			if err := generatePDF(englishContent("abandon", "ability", "able"), st, path); err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if pages := regexp.MustCompile(`/Type /Page\b[^s]`).FindAll(data, -1); len(pages) != 2 {
				t.Errorf("got %d pages, want the list page and the worksheet", len(pages))
			}
		})
	}
}

func englishContent(words ...string) pdfContent {
	return pdfContent{Words: words, Worksheet: languages[0].Worksheet}
}

func TestWorksheetTranslations(t *testing.T) {
	for _, lang := range languages {
		for i, text := range lang.Worksheet.all() {
			if text == "" {
				t.Errorf("%s: worksheet text %d is empty", lang.Code, i)
			}
		}
	}
	czech := languages[5]
	if czech.Code != "cs" || fitsCoreFonts(czech.Worksheet.all()...) {
		t.Fatal("expected the Czech worksheet text to need a Unicode font")
	}
	path := filepath.Join(t.TempDir(), "list.pdf")
	c := pdfContent{Words: []string{"abdikace"}, Worksheet: czech.Worksheet}
	if err := generatePDF(c, smallStyle, path); err == nil {
		t.Error("expected an error for the Czech worksheet without a font")
	}
}

func TestLayoutBalancesPages(t *testing.T) {
	words := make([]string, wordCount)
	for i := range words {
		words[i] = "word"
	}
	for name, st := range map[string]pdfStyle{"small": smallStyle, "compact": compactStyle, "large": largeStyle} {
		t.Run(name, func(t *testing.T) {
			d, err := newPDFDoc(englishContent(words...), st)
			if err != nil {
				t.Fatal(err)
			}
			perPage := d.lay.columns * d.lay.rows
			pages := ceilDiv(len(words), perPage)
			last := len(words) - (pages-1)*perPage
			if perPage-last > d.lay.columns*pages {
				t.Errorf("unbalanced pages: %d words per page, %d on the last", perPage, last)
			}
		})
	}
}

func TestLayoutFillsPageWidth(t *testing.T) {
	words := make([]string, wordCount)
	for i := range words {
		words[i] = "word"
	}
	for name, st := range map[string]pdfStyle{"small": smallStyle, "compact": compactStyle, "large": largeStyle} {
		t.Run(name, func(t *testing.T) {
			d, err := newPDFDoc(englishContent(words...), st)
			if err != nil {
				t.Fatal(err)
			}
			right := d.columnX(d.lay.columns-1) + d.lay.entryWidth
			if want := d.pageWidth - st.sideMargin; math.Abs(right-want) > 0.001 {
				t.Errorf("the last column ends at %.3f mm, want the right margin at %.3f mm", right, want)
			}
			if d.lay.columnGap < st.columnGap {
				t.Errorf("the gap between columns shrank to %.3f mm, below the %.3f mm minimum", d.lay.columnGap, st.columnGap)
			}
		})
	}
}

func TestGeneratePDFDigits(t *testing.T) {
	st := smallStyle
	st.digits = true
	path := filepath.Join(t.TempDir(), "list.pdf")
	if err := generatePDF(englishContent("abandon", "ability", "able"), st, path); err != nil {
		t.Fatal(err)
	}
}
