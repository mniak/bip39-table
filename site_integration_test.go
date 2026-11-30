package main

import (
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Exercise actual Hugo rendering, including a GitHub Pages-style path prefix.
// Small fixture lists keep the test independent of network and PDF generation.
func TestMultilingualSite(t *testing.T) {
	if _, err := exec.LookPath("hugo"); err != nil {
		t.Skip("Hugo is not installed")
	}
	root := t.TempDir()
	source := filepath.Join(root, "hugo")
	if err := os.MkdirAll(source, 0o755); err != nil {
		t.Fatal(err)
	}
	config, err := os.ReadFile("hugo/hugo.toml")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "hugo.toml"), config, 0o644); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"layouts", "assets", "content"} {
		if err := os.CopyFS(filepath.Join(source, name), os.DirFS(filepath.Join("hugo", name))); err != nil {
			t.Fatal(err)
		}
	}
	dataDir := filepath.Join(source, "data", "wordlists")
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, lang := range languages {
		if err := writeSiteData([]string{lang.Code + "-first", lang.Code + "-middle", lang.Code + "-last"}, lang.File+".txt", filepath.Join(dataDir, lang.Code+".json")); err != nil {
			t.Fatal(err)
		}
	}
	// A previous version generated this file. It must not shadow wordlists/.
	if err := os.WriteFile(filepath.Join(source, "data", "words.json"), []byte(`{"rows":[{"word":"legacy"}]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	staticDir := filepath.Join(source, "static")
	if err := os.MkdirAll(staticDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(staticDir, pdfFile), []byte("PDF fixture"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := buildSite(source); err != nil {
		t.Fatal(err)
	}

	pages := append([]language{{"", "English", "english"}}, languages...)
	linkPattern := regexp.MustCompile(`(?:href|src)="([^"]+)"`)
	for _, lang := range pages {
		t.Run(fmt.Sprintf("page-%s", lang.Code), func(t *testing.T) {
			filename := filepath.Join(root, "site", lang.Code, "index.html")
			page, err := os.ReadFile(filename)
			if err != nil {
				t.Fatal(err)
			}
			html := string(page)
			code := lang.Code
			if code == "" {
				code = "en"
			}
			for _, want := range []string{code + "-first", code + "-last", "/" + lang.File + ".txt", "English only"} {
				if !strings.Contains(html, want) {
					t.Errorf("page missing %q", want)
				}
			}
			if count := strings.Count(html, `<tr id="p`); count != 3 {
				t.Errorf("got %d word rows, want 3", count)
			}
			// Four bits are rendered both in the table header and in the dialog.
			if count := strings.Count(html, `class="bit-head`); count != 8 {
				t.Errorf("got %d bit buttons, want 8", count)
			}
			basePath := "https://example.com/bip39pdf/"
			if lang.Code != "" {
				basePath += lang.Code + "/"
			}
			base, _ := url.Parse(basePath)
			for _, match := range linkPattern.FindAllStringSubmatch(html, -1) {
				ref, err := url.Parse(match[1])
				if err != nil {
					t.Errorf("bad URL %q: %v", match[1], err)
					continue
				}
				resolved := base.ResolveReference(ref)
				if resolved.Host != base.Host {
					continue
				}
				if !strings.HasPrefix(resolved.Path, "/bip39pdf/") {
					t.Errorf("link %q escapes deployment prefix", match[1])
					continue
				}
				relative := strings.TrimPrefix(resolved.Path, "/bip39pdf/")
				if strings.HasSuffix(relative, "/") {
					relative = path.Join(relative, "index.html")
				}
				if _, err := os.Stat(filepath.Join(root, "site", filepath.FromSlash(relative))); err != nil {
					t.Errorf("link %q does not resolve: %v", match[1], err)
				}
			}
		})
	}
}
