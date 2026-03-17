package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// RunFullIndex performs a complete index of the project
func RunFullIndex(rootDir string) (*IndexResult, error) {
	startTime := time.Now()

	// Discover project
	cfg, err := DiscoverProject(rootDir)
	if err != nil {
		return nil, fmt.Errorf("project discovery: %w", err)
	}

	if len(cfg.Files) == 0 {
		return nil, fmt.Errorf("no PureBasic files found in %s", rootDir)
	}

	// Scan all files
	fileInfos, err := ScanAllFiles(cfg.RootDir, cfg.Files)
	if err != nil {
		return nil, fmt.Errorf("scanning files: %w", err)
	}

	// Parse all files
	codeTree := make(CodeTree)
	for _, fi := range fileInfos {
		var tree *FileCodeTree
		var parseErr error

		if fi.Type == FileTypeForm {
			tree, parseErr = ParseFormFile(cfg.RootDir, fi.Path)
		} else {
			tree, parseErr = ParseFile(cfg.RootDir, fi.Path)
		}

		if parseErr != nil {
			fmt.Fprintf(os.Stderr, "warning: parse error in %s: %v\n", fi.Path, parseErr)
			continue
		}
		codeTree[fi.Path] = tree
	}

	// Build dependencies
	deps := BuildDependencies(codeTree)

	// Build manifest
	manifest := buildManifest(cfg, fileInfos)

	// Build meta
	meta := BuildMeta(fileInfos, startTime)

	return &IndexResult{
		CodeTree:     codeTree,
		Manifest:     manifest,
		Dependencies: deps,
		Meta:         meta,
		StartTime:    startTime,
	}, nil
}

// RunIncrementalIndex re-indexes a single file
func RunIncrementalIndex(rootDir, singleFile string) error {
	indexDir := filepath.Join(rootDir, ".pb_index")

	// Load existing indexes
	codeTree, err := loadCodeTree(indexDir)
	if err != nil {
		// Fall back to full index
		return runAndWrite(rootDir)
	}

	// Re-scan the single file
	fi, err := ScanFile(rootDir, singleFile)
	if err != nil {
		return fmt.Errorf("scanning %s: %w", singleFile, err)
	}

	// Re-parse the single file
	var tree *FileCodeTree
	if fi.Type == FileTypeForm {
		tree, err = ParseFormFile(rootDir, singleFile)
	} else {
		tree, err = ParseFile(rootDir, singleFile)
	}
	if err != nil {
		return fmt.Errorf("parsing %s: %w", singleFile, err)
	}

	// Update code tree
	codeTree[singleFile] = tree

	// Rebuild dependencies from updated code tree
	deps := BuildDependencies(codeTree)

	// Reload and update manifest
	manifest, err := loadManifest(indexDir)
	if err != nil {
		return runAndWrite(rootDir) // fall back to full
	}
	updateManifestFile(&manifest, fi)

	// Reload and update meta
	meta, err := loadMeta(indexDir)
	if err != nil {
		return runAndWrite(rootDir)
	}
	meta.IndexedAt = time.Now().UTC().Format("2006-01-02T15:04:05Z")
	meta.Files[singleFile] = MetaFileInfo{
		MTime: fi.ModTime,
		Size:  fi.SizeBytes,
	}

	// Write all
	result := &IndexResult{
		CodeTree:     codeTree,
		Manifest:     manifest,
		Dependencies: deps,
		Meta:         meta,
	}
	return WriteAllIndexes(indexDir, result)
}

// runAndWrite is a helper that runs full index and writes output
func runAndWrite(rootDir string) error {
	result, err := RunFullIndex(rootDir)
	if err != nil {
		return err
	}
	indexDir := filepath.Join(rootDir, ".pb_index")
	return WriteAllIndexes(indexDir, result)
}

// buildManifest creates the manifest from config and file info
func buildManifest(cfg *ProjectConfig, files []FileInfo) Manifest {
	stats := ManifestStats{
		TotalFiles: len(files),
	}

	for _, f := range files {
		stats.TotalLines += f.LineCount
		switch f.Type {
		case FileTypeSource:
			stats.SourceFiles++
		case FileTypeInclude:
			stats.IncludeFiles++
		case FileTypeForm:
			stats.FormFiles++
		}
	}

	return Manifest{
		ProjectName: cfg.Name,
		RootDir:     cfg.RootDir,
		Files:       files,
		Stats:       stats,
	}
}

// updateManifestFile updates a single file entry in the manifest
func updateManifestFile(manifest *Manifest, fi FileInfo) {
	for i, f := range manifest.Files {
		if f.Path == fi.Path {
			manifest.Files[i] = fi
			return
		}
	}
	manifest.Files = append(manifest.Files, fi)
	manifest.Stats.TotalFiles = len(manifest.Files)
}

// loadCodeTree loads codetree.json
func loadCodeTree(indexDir string) (CodeTree, error) {
	data, err := os.ReadFile(filepath.Join(indexDir, "codetree.json"))
	if err != nil {
		return nil, err
	}
	var ct CodeTree
	return ct, json.Unmarshal(data, &ct)
}

// loadManifest loads manifest.json
func loadManifest(indexDir string) (Manifest, error) {
	data, err := os.ReadFile(filepath.Join(indexDir, "manifest.json"))
	if err != nil {
		return Manifest{}, err
	}
	var m Manifest
	return m, json.Unmarshal(data, &m)
}

// loadMeta loads meta.json
func loadMeta(indexDir string) (Meta, error) {
	data, err := os.ReadFile(filepath.Join(indexDir, "meta.json"))
	if err != nil {
		return Meta{}, err
	}
	var m Meta
	return m, json.Unmarshal(data, &m)
}
