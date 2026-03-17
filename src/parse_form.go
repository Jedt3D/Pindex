package main

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Form file (.pbf) parsing
// PureBasic form files contain GUI definitions with gadget declarations

var formGadgetRe = regexp.MustCompile(`(?i)(\w+Gadget)\s*\(`)
var formProcedureRe = regexp.MustCompile(`(?i)^Procedure\b`)

// ParseFormFile parses a .pbf form file
func ParseFormFile(rootDir, relPath string) (*FileCodeTree, error) {
	absPath := filepath.Join(rootDir, relPath)
	f, err := os.Open(absPath)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	tree := NewFileCodeTree(FileTypeForm)

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024)
	lineNum := 0

	state := &ParseState{
		CurrentFile: relPath,
		Tree:        tree,
	}

	for scanner.Scan() {
		lineNum++
		line := scanner.Text()
		if lineNum == 1 {
			line = stripBOM(line)
		}

		state.LineNum = lineNum
		stripped := stripComment(line)
		trimmed := strings.TrimSpace(stripped)

		if trimmed == "" {
			continue
		}

		// Parse the form file like a regular PB file
		processLine(state, line)
	}

	return tree, scanner.Err()
}
