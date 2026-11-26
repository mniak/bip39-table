package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// siteData is the JSON consumed by the Hugo templates (hugo/data/words.json).
type siteData struct {
	Total   int       `json:"total"`
	Bits    int       `json:"bits"`
	Weights [][]int   `json:"weights"` // bit values, most significant first, grouped in fours
	Rows    []siteRow `json:"rows"`
}

type siteRow struct {
	Number int        `json:"number"`
	Word   string     `json:"word"`
	Binary string     `json:"binary"` // spaced every 4 digits, for screen readers
	Groups [][]string `json:"groups"`
}

// writeSiteData writes the JSON that Hugo reads from its data directory.
func writeSiteData(words []string, path string) error {
	width := bitWidth(len(words))
	data := siteData{
		Total:   len(words),
		Bits:    width,
		Weights: bitWeights(width),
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
	return nil
}
