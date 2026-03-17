package main

import (
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// skipDirs are directories to ignore during scanning
var skipDirs = map[string]bool{
	".pb_index":    true,
	".git":         true,
	"node_modules": true,
	".svn":         true,
	".hg":          true,
}

// DiscoverProject finds and configures a PureBasic project at the given path
func DiscoverProject(rootDir string) (*ProjectConfig, error) {
	absRoot, err := filepath.Abs(rootDir)
	if err != nil {
		return nil, err
	}

	info, err := os.Stat(absRoot)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("not a directory: %s", absRoot)
	}

	cfg := &ProjectConfig{
		Name:    filepath.Base(absRoot),
		RootDir: absRoot,
	}

	// Look for .pbp project file
	pbpFile, err := findPBPFile(absRoot)
	if err != nil {
		return nil, err
	}

	if pbpFile != "" {
		cfg.PBPFile = pbpFile
		files, err := parsePBPFile(absRoot, pbpFile)
		if err != nil {
			// Fall back to directory scan if .pbp parsing fails
			files, err = scanForPBFiles(absRoot)
			if err != nil {
				return nil, err
			}
		}
		cfg.Files = files
	} else {
		files, err := scanForPBFiles(absRoot)
		if err != nil {
			return nil, err
		}
		cfg.Files = files
	}

	return cfg, nil
}

// findPBPFile looks for a .pbp file in the root directory (not recursive)
func findPBPFile(rootDir string) (string, error) {
	entries, err := os.ReadDir(rootDir)
	if err != nil {
		return "", err
	}
	for _, e := range entries {
		if !e.IsDir() && strings.EqualFold(filepath.Ext(e.Name()), ".pbp") {
			return filepath.Join(rootDir, e.Name()), nil
		}
	}
	return "", nil
}

// pbpProject represents the XML structure of a .pbp file
type pbpProject struct {
	XMLName xml.Name     `xml:"project"`
	Section []pbpSection `xml:"section"`
}

type pbpSection struct {
	Name string    `xml:"name,attr"`
	File []pbpFile `xml:"file"`
}

type pbpFile struct {
	Name string `xml:"name,attr"`
}

// parsePBPFile extracts file paths from a .pbp project file
func parsePBPFile(rootDir, pbpPath string) ([]string, error) {
	data, err := os.ReadFile(pbpPath)
	if err != nil {
		return nil, err
	}

	var proj pbpProject
	if err := xml.Unmarshal(data, &proj); err != nil {
		return nil, err
	}

	var files []string
	seen := make(map[string]bool)

	for _, sec := range proj.Section {
		for _, f := range sec.File {
			if f.Name == "" {
				continue
			}
			relPath := filepath.Clean(f.Name)
			ext := strings.ToLower(filepath.Ext(relPath))
			if ext == ".pb" || ext == ".pbi" || ext == ".pbf" {
				if !seen[relPath] {
					seen[relPath] = true
					files = append(files, relPath)
				}
			}
		}
	}

	// Also scan for files not listed in .pbp
	scanned, err := scanForPBFiles(rootDir)
	if err != nil {
		return files, nil // return what we have
	}
	for _, sf := range scanned {
		if !seen[sf] {
			seen[sf] = true
			files = append(files, sf)
		}
	}

	return files, nil
}

// scanForPBFiles walks the directory tree for .pb/.pbi/.pbf files
func scanForPBFiles(rootDir string) ([]string, error) {
	var files []string

	err := filepath.WalkDir(rootDir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil // skip errors
		}
		if d.IsDir() {
			name := d.Name()
			if skipDirs[name] || (strings.HasPrefix(name, ".") && name != ".") {
				return filepath.SkipDir
			}
			return nil
		}

		ext := strings.ToLower(filepath.Ext(d.Name()))
		if ext == ".pb" || ext == ".pbi" || ext == ".pbf" {
			rel, err := filepath.Rel(rootDir, path)
			if err != nil {
				return nil
			}
			files = append(files, rel)
		}
		return nil
	})

	return files, err
}
