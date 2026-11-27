package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// siteData is the JSON consumed by the Hugo templates (hugo/data/wordlists/<code>.json).
type siteData struct {
	Source   string    `json:"source"`
	Total    int       `json:"total"`
	Bits     int       `json:"bits"`
	Weights  [][]int   `json:"weights"`  // bit values, most significant first, grouped in fours
	Constant []string  `json:"constant"` // per bit: "" when both digits occur, otherwise the only digit
	Rows     []siteRow `json:"rows"`
}

type siteRow struct {
	Number int        `json:"number"`
	Word   string     `json:"word"`
	Binary string     `json:"binary"` // spaced every 4 digits, for screen readers
	Groups [][]string `json:"groups"`
}

// writeSiteData writes the JSON that Hugo reads from its data directory.
func writeSiteData(words []string, source, path string) error {
	width := bitWidth(len(words))
	data := siteData{
		Source:   source,
		Total:    len(words),
		Bits:     width,
		Weights:  bitWeights(width),
		Constant: constantDigits(len(words), width),
	}
	for number, word := range words {
		data.Rows = append(data.Rows, buildRow(number, word, width))
	}

	encoded, err := json.Marshal(data)
	if err != nil {
		return err
	}
	return os.WriteFile(path, encoded, 0o644)
}

// bitWeights lists the value of each binary digit from left to right, grouped
// in fours: for 12 bits, [[2048 1024 512 256] [128 64 32 16] [8 4 2 1]].
func bitWeights(bits int) [][]int {
	groups := make([][]int, 0, bits/4)
	for i := 0; i < bits; i += 4 {
		group := make([]int, 0, 4)
		for j := 0; j < 4; j++ {
			group = append(group, 1<<(bits-1-(i+j)))
		}
		groups = append(groups, group)
	}
	return groups
}

// constantDigits reports, for each bit position, the only digit that every
// index uses there. It returns "" when both 0 and 1 occur, meaning the column
// has options and can be chosen in the bit dialog. For 2048 words in 12 bits,
// only the 2048 bit is constant (always 0).
func constantDigits(total, width int) []string {
	seen := make([]byte, width) // bit 1: saw '0'; bit 2: saw '1'
	for number := 0; number < total; number++ {
		digits := binaryWithPadding(number, width)
		for i := 0; i < width; i++ {
			if digits[i] == '0' {
				seen[i] |= 1
			} else {
				seen[i] |= 2
			}
		}
	}

	constant := make([]string, width)
	for i, mask := range seen {
		switch mask {
		case 1:
			constant[i] = "0"
		case 2:
			constant[i] = "1"
		}
	}
	return constant
}

func buildRow(number int, word string, width int) siteRow {
	digits := binaryWithPadding(number, width)
	groups := make([][]string, 0, width/4)
	for i := 0; i < len(digits); i += 4 {
		group := make([]string, 0, 4)
		for _, digit := range digits[i : i+4] {
			group = append(group, string(digit))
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
	for i, digit := range digits {
		if i > 0 && i%4 == 0 {
			b.WriteByte(' ')
		}
		b.WriteRune(digit)
	}
	return b.String()
}

// buildSite runs Hugo on the project in sourceDir. Hugo reads the generated data
// and PDF and writes the final site to the publishDir set in hugo.toml.
func buildSite(sourceDir string) error {
	hugo, err := exec.LookPath("hugo")
	if err != nil {
		return fmt.Errorf("hugo not found in PATH; install it from https://gohugo.io/installation/")
	}

	cmd := exec.Command(hugo, "--source", sourceDir, "--quiet", "--cleanDestinationDir")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("hugo: %w", err)
	}

	// Render English again with the default language in a subdirectory. Copying
	// the root HTML would leave its relative asset and navigation links wrong.
	tmp, err := os.MkdirTemp("", "bip39-hugo-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	cmd = exec.Command(hugo, "--source", sourceDir, "--destination", tmp, "--quiet")
	cmd.Env = append(os.Environ(), "HUGO_DEFAULTCONTENTLANGUAGEINSUBDIR=true")
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("hugo English subdirectory: %w", err)
	}
	page, err := os.ReadFile(filepath.Join(tmp, "en", "index.html"))
	if err != nil {
		return err
	}
	dest := filepath.Join(sourceDir, "..", "site", "en")
	if err := os.MkdirAll(dest, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dest, "index.html"), page, 0o644)
}
