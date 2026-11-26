package main

import (
	"bytes"
	"embed"
	"fmt"
	"html/template"
	"io"
	"os"
	"path/filepath"
	"strings"
)

//go:embed assets/index.html.tmpl assets/style.css
var assets embed.FS

var siteTemplate = template.Must(template.ParseFS(assets, "assets/index.html.tmpl"))

// wordsPerSection is how many words each site section holds. Each section has a
// heading with its first and last word, just like the PDF pages.
const wordsPerSection = 256

type siteData struct {
	Total    int
	Sections []siteSection
}

type siteSection struct {
	Start int
	End   int
	First string
	Last  string
	Rows  []siteRow
}

type siteRow struct {
	Number int
	Word   string
	Binary string // spaced every 4 digits, for screen readers
	Groups [][]siteBit
}

type siteBit struct {
	One bool
}

// generateSite writes the static site into dir and copies the PDF there.
func generateSite(words []string, pdfPath, dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	width := bitWidth(len(words))
	data := siteData{Total: len(words)}
	for start := 0; start < len(words); start += wordsPerSection {
		end := min(start+wordsPerSection, len(words))
		section := siteSection{
			Start: start,
			End:   end - 1,
			First: words[start],
			Last:  words[end-1],
		}
		for k := start; k < end; k++ {
			section.Rows = append(section.Rows, buildRow(k, words[k], width))
		}
		data.Sections = append(data.Sections, section)
	}

	var html bytes.Buffer
	if err := siteTemplate.Execute(&html, data); err != nil {
		return err
	}

	css, err := assets.ReadFile("assets/style.css")
	if err != nil {
		return err
	}

	files := map[string][]byte{
		"index.html": html.Bytes(),
		"style.css":  css,
		".nojekyll":  nil, // stops GitHub Pages from processing the site with Jekyll
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), content, 0o644); err != nil {
			return err
		}
	}

	return copyFile(pdfPath, filepath.Join(dir, filepath.Base(pdfPath)))
}

func buildRow(number int, word string, width int) siteRow {
	digits := binaryWithPadding(number, width)
	groups := make([][]siteBit, 0, width/4)
	for i := 0; i < len(digits); i += 4 {
		group := make([]siteBit, 0, 4)
		for _, d := range digits[i : i+4] {
			group = append(group, siteBit{One: d == '1'})
		}
		groups = append(groups, group)
	}
	return siteRow{
		Number: number,
		Word:   word,
		Binary: groupBinary(digits),
		Groups: groups,
	}
}

// groupBinary inserts a space every 4 digits: "000000000000" -> "0000 0000 0000".
func groupBinary(digits string) string {
	var b strings.Builder
	for i, d := range digits {
		if i > 0 && i%4 == 0 {
			b.WriteByte(' ')
		}
		b.WriteRune(d)
	}
	return b.String()
}

func copyFile(source, destination string) error {
	in, err := os.Open(source)
	if err != nil {
		return fmt.Errorf("open %s: %w", source, err)
	}
	defer in.Close()

	out, err := os.Create(destination)
	if err != nil {
		return fmt.Errorf("create %s: %w", destination, err)
	}
	defer out.Close()

	if _, err := io.Copy(out, in); err != nil {
		return fmt.Errorf("copy to %s: %w", destination, err)
	}
	return out.Close()
}
