package main

import (
	"strings"
)

// parseConstantLine tries to parse a #CONSTANT = value line
func parseConstantLine(state *ParseState, stmt string) bool {
	trimmed := strings.TrimSpace(stmt)
	if !strings.HasPrefix(trimmed, "#") {
		return false
	}

	// Must contain = sign
	eqIdx := strings.Index(trimmed, "=")
	if eqIdx < 0 {
		return false
	}

	name := strings.TrimSpace(trimmed[:eqIdx])
	value := strings.TrimSpace(trimmed[eqIdx+1:])

	// Validate it's a proper constant name (#WORD)
	if len(name) < 2 || !isConstantName(name) {
		return false
	}

	state.Tree.Constants[name] = ConstantInfo{
		Line:  state.LineNum,
		Value: value,
	}

	return true
}

// isConstantName checks if s looks like #ConstantName
func isConstantName(s string) bool {
	if !strings.HasPrefix(s, "#") {
		return false
	}
	rest := s[1:]
	if rest == "" {
		return false
	}
	for _, ch := range rest {
		if !isIdentChar(ch) {
			return false
		}
	}
	return true
}

// isIdentChar returns true if ch is valid in an identifier
func isIdentChar(ch rune) bool {
	return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') ||
		(ch >= '0' && ch <= '9') || ch == '_'
}
