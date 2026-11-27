package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestWriteSiteData(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ja.json")
	words := []string{"あいこくしん", "あいさつ", "あいだ"}
	if err := writeSiteData(words, "japanese.txt", path); err != nil {
		t.Fatal(err)
	}
	encoded, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var data siteData
	if err := json.Unmarshal(encoded, &data); err != nil {
		t.Fatal(err)
	}
	if data.Source != "japanese.txt" || data.Total != len(words) || data.Bits != 4 {
		t.Fatalf("unexpected metadata: source=%q total=%d bits=%d", data.Source, data.Total, data.Bits)
	}
	if !reflect.DeepEqual(data.Weights, [][]int{{8, 4, 2, 1}}) || !reflect.DeepEqual(data.Constant, []string{"0", "0", "", ""}) {
		t.Fatalf("unexpected bit metadata: weights=%v constant=%v", data.Weights, data.Constant)
	}
	for i, word := range words {
		if data.Rows[i].Number != i || data.Rows[i].Word != word || data.Rows[i].Binary != binaryWithPadding(i, 4) {
			t.Errorf("row %d = %+v", i, data.Rows[i])
		}
	}
}
