package main

import (
	"bufio"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ClassifyFile returns the FileType based on extension
func ClassifyFile(path string) FileType {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".pb":
		return FileTypeSource
	case ".pbi":
		return FileTypeInclude
	case ".pbf":
		return FileTypeForm
	case ".pbp":
		return FileTypeProject
	default:
		return FileTypeSource
	}
}

// ScanFile collects metadata for a single file
func ScanFile(rootDir, relPath string) (FileInfo, error) {
	absPath := filepath.Join(rootDir, relPath)

	stat, err := os.Stat(absPath)
	if err != nil {
		return FileInfo{}, err
	}

	lineCount, err := countLines(absPath)
	if err != nil {
		return FileInfo{}, err
	}

	hash, err := hashFile(absPath)
	if err != nil {
		return FileInfo{}, err
	}

	return FileInfo{
		Path:      relPath,
		Type:      ClassifyFile(relPath),
		SizeBytes: stat.Size(),
		ModTime:   stat.ModTime().UTC().Format("2006-01-02T15:04:05Z"),
		LineCount: lineCount,
		SHA256:    hash,
	}, nil
}

// ScanAllFiles scans all project files and returns FileInfo slice
func ScanAllFiles(rootDir string, relPaths []string) ([]FileInfo, error) {
	var files []FileInfo
	for _, rel := range relPaths {
		fi, err := ScanFile(rootDir, rel)
		if err != nil {
			continue // skip files that can't be read
		}
		files = append(files, fi)
	}
	return files, nil
}

// countLines counts the number of lines in a file
func countLines(path string) (int, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer f.Close()

	count := 0
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024)
	for scanner.Scan() {
		count++
	}
	return count, scanner.Err()
}

// hashFile computes the SHA256 hex hash of a file
func hashFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	h := sha256.Sum256(data)
	return fmt.Sprintf("%x", h), nil
}
