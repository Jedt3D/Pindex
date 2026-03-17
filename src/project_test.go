package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDiscoverProjectSimple(t *testing.T) {
	// Use testdata/simple
	testDir := findTestDataDir(t, "simple")

	cfg, err := DiscoverProject(testDir)
	if err != nil {
		t.Fatalf("DiscoverProject failed: %v", err)
	}

	if cfg.Name != "simple" {
		t.Errorf("expected name 'simple', got '%s'", cfg.Name)
	}

	if len(cfg.Files) == 0 {
		t.Fatal("expected to find PureBasic files")
	}

	// Should find main.pb, types.pbi, utils.pbi
	if len(cfg.Files) < 3 {
		t.Errorf("expected at least 3 files, got %d", len(cfg.Files))
	}
}

func TestDiscoverProjectEmptyDir(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "pindex-test-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	cfg, err := DiscoverProject(tmpDir)
	if err != nil {
		t.Fatalf("DiscoverProject failed: %v", err)
	}

	if len(cfg.Files) != 0 {
		t.Errorf("expected 0 files in empty dir, got %d", len(cfg.Files))
	}
}

func TestScanForPBFiles(t *testing.T) {
	testDir := findTestDataDir(t, "simple")

	files, err := scanForPBFiles(testDir)
	if err != nil {
		t.Fatalf("scanForPBFiles failed: %v", err)
	}

	if len(files) < 3 {
		t.Errorf("expected at least 3 files, got %d: %v", len(files), files)
	}
}

func TestSkipHiddenDirs(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "pindex-test-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	// Create a hidden dir with a .pb file
	hiddenDir := filepath.Join(tmpDir, ".hidden")
	os.MkdirAll(hiddenDir, 0755)
	os.WriteFile(filepath.Join(hiddenDir, "secret.pb"), []byte("test"), 0644)

	// Create a normal .pb file
	os.WriteFile(filepath.Join(tmpDir, "normal.pb"), []byte("test"), 0644)

	files, err := scanForPBFiles(tmpDir)
	if err != nil {
		t.Fatal(err)
	}

	if len(files) != 1 {
		t.Errorf("expected 1 file (should skip hidden), got %d: %v", len(files), files)
	}
}

// findTestDataDir locates a testdata subdirectory
func findTestDataDir(t *testing.T, name string) string {
	t.Helper()
	// Try relative to source dir
	candidates := []string{
		filepath.Join("..", "testdata", name),
		filepath.Join("testdata", name),
	}
	for _, c := range candidates {
		abs, _ := filepath.Abs(c)
		if info, err := os.Stat(abs); err == nil && info.IsDir() {
			return abs
		}
	}
	t.Skipf("testdata/%s not found", name)
	return ""
}
