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
		link := `<a href="` + lang.PDFFile() + `" target="viewer"`
		if !strings.Contains(html, link) || !strings.Contains(html, ">"+lang.Name+"</a>") {
			t.Errorf("missing link for %s", lang.Code)
		}
	}
	if !strings.Contains(html, `<iframe name="viewer" title="BIP39 wordlist PDF" src="bip39_english.pdf">`) {
		t.Error("missing PDF viewer")
	}
	if strings.Contains(html, "<script") {
		t.Error("the page must not use scripts")
	}
}

func TestGeneratePDFCoreFont(t *testing.T) {
	path := filepath.Join(t.TempDir(), "list.pdf")
	if err := generatePDF([]string{"ábaco", "abdomen", "abeja"}, nil, regularStyle, path); err != nil {
		t.Fatal(err)
	}
	if err := generatePDF([]string{"あいこくしん"}, nil, regularStyle, path); err == nil {
		t.Error("expected an error for words outside cp1252 without a font")
	}
}

func TestGeneratePDFCompact(t *testing.T) {
	path := filepath.Join(t.TempDir(), "list.pdf")
	if err := generatePDF([]string{"abandon", "ability", "able"}, nil, compactStyle, path); err != nil {
		t.Fatal(err)
	}
}
