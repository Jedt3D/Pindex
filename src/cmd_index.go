package main

import (
	"fmt"
	"path/filepath"
	"time"
)

// cmdIndex runs a full or incremental index
func cmdIndex(path string, singleFile string) error {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return err
	}

	if singleFile != "" {
		// Incremental mode
		start := time.Now()
		fmt.Printf("Incremental index: %s\n", singleFile)

		if err := RunIncrementalIndex(absPath, singleFile); err != nil {
			return err
		}

		fmt.Printf("Updated in %s\n", time.Since(start).Round(time.Millisecond))
		return nil
	}

	// Full index
	fmt.Printf("Indexing %s...\n", absPath)

	result, err := RunFullIndex(absPath)
	if err != nil {
		return err
	}

	indexDir := filepath.Join(absPath, ".pb_index")
	if err := WriteAllIndexes(indexDir, result); err != nil {
		return err
	}

	fmt.Printf("Indexed %d files (%d lines) in %s\n",
		result.Meta.FileCount,
		result.Manifest.Stats.TotalLines,
		result.Meta.Duration)

	return nil
}
