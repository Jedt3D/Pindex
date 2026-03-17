package main

import (
	"fmt"
	"path/filepath"
)

// cmdCheck checks if the index is fresh
func cmdCheck(path string) (bool, error) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return false, err
	}

	fresh, err := CheckFreshness(absPath)
	if err != nil {
		return false, fmt.Errorf("checking freshness: %w", err)
	}

	if fresh {
		fmt.Println("Index is fresh")
	} else {
		fmt.Println("Index is stale — run 'pindex index' to update")
	}

	return fresh, nil
}
