package main

import (
	"regexp"
	"strings"
)

// enumRe matches: Enumeration [Name] [Step N] or EnumerationBinary [Name]
var enumRe = regexp.MustCompile(`(?i)^(Enumeration(?:Binary)?)\s*(\w+)?`)

// parseEnumerationLine tries to parse an Enumeration
func parseEnumerationLine(state *ParseState, stmt string, lower string) bool {
	if !strings.HasPrefix(lower, "enumeration") {
		return false
	}

	m := enumRe.FindStringSubmatch(stmt)
	if m == nil {
		return false
	}

	name := ""
	if m[2] != "" {
		nameLower := strings.ToLower(m[2])
		// "Step" is a keyword, not the enum name
		if nameLower != "step" {
			name = m[2]
		}
	}

	// If no name, use anonymous with line number
	if name == "" {
		name = "_anonymous"
	}

	state.InEnum = name
	state.EnumValues = nil
	state.Tree.Enumerations[name] = EnumerationInfo{
		Line:   state.LineNum,
		Values: []string{},
	}

	return true
}

// collectEnumValue adds a value to the current enumeration
func collectEnumValue(state *ParseState, stmt string) {
	// Enum values start with #
	trimmed := strings.TrimSpace(stmt)
	if strings.HasPrefix(trimmed, "#") {
		// Extract the constant name (before any = or space)
		name := trimmed
		if idx := strings.IndexAny(name, " \t="); idx > 0 {
			name = name[:idx]
		}
		state.EnumValues = append(state.EnumValues, name)
	}
}

// finishEnumeration closes the current Enumeration block
func finishEnumeration(state *ParseState) {
	if state.InEnum == "" {
		return
	}
	if e, ok := state.Tree.Enumerations[state.InEnum]; ok {
		e.Values = state.EnumValues
		if e.Values == nil {
			e.Values = []string{}
		}
		state.Tree.Enumerations[state.InEnum] = e
	}
	state.InEnum = ""
	state.EnumValues = nil
}
