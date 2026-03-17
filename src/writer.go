package main

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// WriteJSON atomically writes a JSON file (write to temp, then rename)
func WriteJSON(dir, filename string, data interface{}) error {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	finalPath := filepath.Join(dir, filename)
	tmpPath := finalPath + ".tmp"

	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}
	jsonData = append(jsonData, '\n')

	if err := os.WriteFile(tmpPath, jsonData, 0644); err != nil {
		return err
	}

	return os.Rename(tmpPath, finalPath)
}

// WriteAllIndexes writes all 4 index files atomically
func WriteAllIndexes(indexDir string, result *IndexResult) error {
	if err := WriteJSON(indexDir, "codetree.json", result.CodeTree); err != nil {
		return err
	}
	if err := WriteJSON(indexDir, "manifest.json", result.Manifest); err != nil {
		return err
	}
	if err := WriteJSON(indexDir, "dependencies.json", result.Dependencies); err != nil {
		return err
	}
	if err := WriteJSON(indexDir, "meta.json", result.Meta); err != nil {
		return err
	}
	return nil
}
