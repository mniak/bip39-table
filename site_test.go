package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWriteIndex(t *testing.T) {
	path := filepath.Join(t.TempDir(), "index.html")
	if err := writeIndex(path); err != nil {
		t.Fatal(err)
	}
	page, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	html := string(page)
	for _, lang := range languages {
		if !strings.Contains(html, `<option value="`+lang.Code+`" lang="`+lang.Code+`">`+lang.DisplayName()+`</option>`) {
			t.Errorf("missing option for %s", lang.Code)
		}
		for _, v := range bitVariants {
			for _, s := range sizeVariants {
				if s.exclude != nil && s.exclude(lang) {
					continue
				}
				if !strings.Contains(html, `"`+lang.PDFFile(v, s)+`"`) {
					t.Errorf("missing %s", lang.PDFFile(v, s))
				}
			}
		}
	}
	for _, v := range bitVariants {
		if !strings.Contains(html, `<option value="`+v.Code+`">`) {
			t.Errorf("missing option for %s", v.Label)
		}
	}
	for _, s := range sizeVariants {
		if !strings.Contains(html, `<option value="`+s.Code+`">`) {
			t.Errorf("missing option for %s", s.Label)
		}
	}
	if !strings.Contains(html, `let shown = "BIP39 English - Dots - Compact.pdf";`) {
		t.Error("the viewer must show the English PDF with dots in compact size by default")
	}
	if !strings.Contains(html, `<button type="submit" disabled>Apply</button>`) {
		t.Error("missing the Apply button")
	}
	if !strings.Contains(html, `form.elements.language.addEventListener`) {
		t.Error("missing the language change handler")
	}
	if !strings.Contains(html, `pdfjsLib.getDocument`) {
		t.Error("missing PDF.js integration")
	}
	if !strings.Contains(html, `workerSrc`) {
		t.Error("missing PDF.js worker configuration")
	}
}
