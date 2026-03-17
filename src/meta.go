package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"
)

// BuildMeta creates the meta.json structure from scan results
func BuildMeta(files []FileInfo, startTime time.Time) Meta {
	meta := Meta{
		Version:   Version,
		IndexedAt: time.Now().UTC().Format("2006-01-02T15:04:05Z"),
		FileCount: len(files),
		Duration:  time.Since(startTime).Round(time.Millisecond).String(),
		Files:     make(map[string]MetaFileInfo),
	}

	meta.ProjectHash = computeProjectHash(files)

	for _, f := range files {
		meta.Files[f.Path] = MetaFileInfo{
			MTime: f.ModTime,
			Size:  f.SizeBytes,
		}
	}

	return meta
}

// computeProjectHash creates a deterministic hash over all file hashes
func computeProjectHash(files []FileInfo) string {
	// Sort files for deterministic ordering
	sorted := make([]FileInfo, len(files))
	copy(sorted, files)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Path < sorted[j].Path
	})

	h := sha256.New()
	for _, f := range sorted {
		fmt.Fprintf(h, "%s:%s:%d\n", f.Path, f.SHA256, f.SizeBytes)
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}

// CheckFreshness loads meta.json and compares with current file state
func CheckFreshness(rootDir string) (bool, error) {
	indexDir := filepath.Join(rootDir, ".pb_index")
	metaPath := filepath.Join(indexDir, "meta.json")

	data, err := os.ReadFile(metaPath)
	if err != nil {
		return false, err
	}

	var meta Meta
	if err := json.Unmarshal(data, &meta); err != nil {
		return false, err
	}

	// Check each tracked file
	for relPath, tracked := range meta.Files {
		absPath := filepath.Join(rootDir, relPath)
		stat, err := os.Stat(absPath)
		if err != nil {
			return false, nil // file missing = stale
		}

		currentMTime := stat.ModTime().UTC().Format("2006-01-02T15:04:05Z")
		if currentMTime != tracked.MTime || stat.Size() != tracked.Size {
			return false, nil // modified = stale
		}
	}

	// Check for new files not in meta
	cfg, err := DiscoverProject(rootDir)
	if err != nil {
		return false, nil
	}
	if len(cfg.Files) != meta.FileCount {
		return false, nil // file count changed = stale
	}

	return true, nil
}
