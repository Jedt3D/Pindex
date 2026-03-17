package main

import (
	"testing"
)

func TestClassifyFile(t *testing.T) {
	tests := []struct {
		path     string
		expected FileType
	}{
		{"main.pb", FileTypeSource},
		{"types.pbi", FileTypeInclude},
		{"form.pbf", FileTypeForm},
		{"project.pbp", FileTypeProject},
		{"MAIN.PB", FileTypeSource},
		{"Types.PBI", FileTypeInclude},
	}

	for _, tt := range tests {
		result := ClassifyFile(tt.path)
		if result != tt.expected {
			t.Errorf("ClassifyFile(%q) = %s, want %s", tt.path, result, tt.expected)
		}
	}
}

func TestScanFile(t *testing.T) {
	testDir := findTestDataDir(t, "simple")

	fi, err := ScanFile(testDir, "main.pb")
	if err != nil {
		t.Fatalf("ScanFile failed: %v", err)
	}

	if fi.Path != "main.pb" {
		t.Errorf("expected path 'main.pb', got '%s'", fi.Path)
	}
	if fi.Type != FileTypeSource {
		t.Errorf("expected type 'source', got '%s'", fi.Type)
	}
	if fi.SizeBytes == 0 {
		t.Error("expected non-zero size")
	}
	if fi.LineCount == 0 {
		t.Error("expected non-zero line count")
	}
	if fi.SHA256 == "" {
		t.Error("expected non-empty SHA256")
	}
}

func TestScanAllFiles(t *testing.T) {
	testDir := findTestDataDir(t, "simple")

	files := []string{"main.pb", "types.pbi", "utils.pbi"}
	infos, err := ScanAllFiles(testDir, files)
	if err != nil {
		t.Fatalf("ScanAllFiles failed: %v", err)
	}

	if len(infos) != 3 {
		t.Errorf("expected 3 file infos, got %d", len(infos))
	}
}
