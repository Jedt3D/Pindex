package main

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

// ParseFile parses a single PureBasic file and returns its code tree
func ParseFile(rootDir, relPath string) (*FileCodeTree, error) {
	absPath := filepath.Join(rootDir, relPath)
	f, err := os.Open(absPath)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	ft := ClassifyFile(relPath)
	tree := NewFileCodeTree(ft)

	state := &ParseState{
		CurrentFile: relPath,
		Tree:        tree,
	}

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024)
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		line := scanner.Text()

		// Strip UTF-8 BOM from first line
		if lineNum == 1 {
			line = stripBOM(line)
		}

		state.LineNum = lineNum
		processLine(state, line)
	}

	return tree, scanner.Err()
}

// ParseFileContent parses PureBasic source from a string (for testing)
func ParseFileContent(content string, ft FileType) *FileCodeTree {
	tree := NewFileCodeTree(ft)
	state := &ParseState{
		CurrentFile: "test.pb",
		Tree:        tree,
	}

	lines := strings.Split(content, "\n")
	for i, line := range lines {
		// Remove trailing \r for Windows line endings
		line = strings.TrimRight(line, "\r")
		state.LineNum = i + 1
		processLine(state, line)
	}

	return tree
}

// processLine handles a single source line
func processLine(state *ParseState, line string) {
	// Strip comments (but not inside strings)
	line = stripComment(line)
	line = strings.TrimSpace(line)
	if line == "" {
		return
	}

	// Split on colon (multi-statement) but NOT ::
	statements := splitStatements(line)

	for _, stmt := range statements {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" {
			continue
		}
		parseStatement(state, stmt)
	}
}

// parseStatement dispatches a single statement to the appropriate parser
func parseStatement(state *ParseState, stmt string) {
	lower := strings.ToLower(stmt)

	// Check for end-keywords first (close multi-line blocks)
	if lower == "endprocedure" {
		finishProcedure(state)
		return
	}
	if lower == "endstructure" {
		finishStructure(state)
		return
	}
	if lower == "endenumeration" {
		finishEnumeration(state)
		return
	}
	if lower == "endmacro" {
		finishMacro(state)
		return
	}
	if lower == "endinterface" {
		finishInterface(state)
		return
	}
	if lower == "enddeclaremodule" {
		finishModule(state)
		return
	}
	if lower == "endmodule" {
		finishModule(state)
		return
	}

	// If inside a multi-line block, collect content
	if state.InStructure != "" {
		collectStructureField(state, stmt)
		return
	}
	if state.InEnum != "" {
		collectEnumValue(state, stmt)
		return
	}
	if state.InMacro != "" {
		// skip macro body lines
		return
	}
	if state.InInterface != "" {
		collectInterfaceMethod(state, stmt)
		return
	}
	if state.InProcedure != "" {
		// skip procedure body lines (we already captured the signature)
		// but still check for nested definitions (shouldn't happen in PB, but be safe)
	}

	// Try to match start-keywords
	if parseProcedureLine(state, stmt, lower) {
		return
	}
	if parseStructureLine(state, stmt, lower) {
		return
	}
	if parseEnumerationLine(state, stmt, lower) {
		return
	}
	if parseConstantLine(state, stmt) {
		return
	}
	if parseMacroLine(state, stmt, lower) {
		return
	}
	if parseInterfaceLine(state, stmt, lower) {
		return
	}
	if parseModuleLine(state, stmt, lower) {
		return
	}
	if parsePrototypeLine(state, stmt, lower) {
		return
	}
	if parseGlobalLine(state, stmt, lower) {
		return
	}
	if parseIncludeLine(state, stmt, lower) {
		return
	}
}

// stripBOM removes a UTF-8 BOM if present
func stripBOM(line string) string {
	if len(line) >= 3 && line[0] == 0xEF && line[1] == 0xBB && line[2] == 0xBF {
		return line[3:]
	}
	// Also handle decoded BOM
	if r, size := utf8.DecodeRuneInString(line); r == '\uFEFF' {
		return line[size:]
	}
	return line
}

// stripComment removes ; comments but not inside strings
func stripComment(line string) string {
	inString := false
	for i := 0; i < len(line); i++ {
		ch := line[i]
		if ch == '"' {
			inString = !inString
		} else if ch == ';' && !inString {
			return line[:i]
		}
	}
	return line
}

// splitStatements splits a line on ':' but NOT '::' (module scope)
func splitStatements(line string) []string {
	var parts []string
	current := strings.Builder{}
	inString := false

	for i := 0; i < len(line); i++ {
		ch := line[i]
		if ch == '"' {
			inString = !inString
			current.WriteByte(ch)
		} else if ch == ':' && !inString {
			// Check for :: (module scope operator)
			if i+1 < len(line) && line[i+1] == ':' {
				current.WriteByte(':')
				current.WriteByte(':')
				i++ // skip next :
			} else {
				parts = append(parts, current.String())
				current.Reset()
			}
		} else {
			current.WriteByte(ch)
		}
	}
	if current.Len() > 0 {
		parts = append(parts, current.String())
	}
	return parts
}
