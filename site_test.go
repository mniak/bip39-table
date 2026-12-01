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
		if !strings.Contains(html, `<option value="`+lang.Code+`" lang="`+lang.Code+`">`+lang.Name+`</option>`) {
			t.Errorf("missing option for %s", lang.Code)
		}
		for _, v := range bitVariants {
			if !strings.Contains(html, `"`+lang.PDFFile(v)+`"`) {
				t.Errorf("missing %s", lang.PDFFile(v))
			}
		}
	}
	for _, v := range bitVariants {
		if !strings.Contains(html, `<option value="`+v.Code+`">`) {
			t.Errorf("missing option for %s", v.Label)
		}
	}
	if !strings.Contains(html, `<iframe name="viewer" title="BIP39 wordlist PDF" src="bip39-en-d.pdf">`) {
		t.Error("the viewer must show the English PDF with dots by default")
	}
	if !strings.Contains(html, `<button type="submit" disabled>Apply</button>`) {
		t.Error("missing the Apply button")
	}
}
