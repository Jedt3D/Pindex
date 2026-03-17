package main

import (
	"regexp"
	"strings"
)

// prototypeRe matches: Prototype[.type] Name(params)
var prototypeRe = regexp.MustCompile(`(?i)^(Prototype(?:C)?)(\.(\w+))?\s+(\w+)\s*\((.*)\)`)

// globalRe matches: Global[.type] name[.type] or Global name.type
var globalRe = regexp.MustCompile(`(?i)^Global\s+(.+)`)

// includeRe matches: XIncludeFile "path" or IncludeFile "path"
var includeRe = regexp.MustCompile(`(?i)^(X?IncludeFile)\s+"([^"]+)"`)

// includePathRe matches: IncludePath "path"
var includePathRe = regexp.MustCompile(`(?i)^IncludePath\s+"([^"]+)"`)

// parsePrototypeLine tries to parse a Prototype definition
func parsePrototypeLine(state *ParseState, stmt string, lower string) bool {
	if !strings.HasPrefix(lower, "prototype") {
		return false
	}

	m := prototypeRe.FindStringSubmatch(stmt)
	if m == nil {
		return false
	}

	returnType := ""
	if m[3] != "" {
		returnType = "." + m[3]
	}
	name := m[4]
	params := strings.TrimSpace(m[5])

	state.Tree.Prototypes[name] = PrototypeInfo{
		Line:       state.LineNum,
		ReturnType: returnType,
		Params:     params,
	}

	return true
}

// parseGlobalLine tries to parse a Global variable declaration
func parseGlobalLine(state *ParseState, stmt string, lower string) bool {
	if !strings.HasPrefix(lower, "global") {
		return false
	}
	// Ensure it's "global " not "globalfoo"
	if len(lower) > 6 && lower[6] != ' ' && lower[6] != '\t' {
		return false
	}

	m := globalRe.FindStringSubmatch(stmt)
	if m == nil {
		return false
	}

	rest := strings.TrimSpace(m[1])

	// Parse comma-separated globals: Global a.i, b.s, c.l
	parts := strings.Split(rest, ",")
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		// Remove default value
		if eqIdx := strings.Index(part, "="); eqIdx > 0 {
			part = strings.TrimSpace(part[:eqIdx])
		}

		// Extract name and type
		name, typ := extractVarNameType(part)
		if name != "" {
			state.Tree.Globals[name] = GlobalInfo{
				Line: state.LineNum,
				Type: typ,
			}
		}
	}

	return true
}

// extractVarNameType splits "name.type" or "*name.type" into name and .type
func extractVarNameType(s string) (string, string) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", ""
	}

	// Handle pointer: *name.Type
	pointer := ""
	if strings.HasPrefix(s, "*") {
		pointer = "*"
		s = s[1:]
	}

	// Find the type separator (.)
	dotIdx := strings.Index(s, ".")
	if dotIdx > 0 {
		name := pointer + s[:dotIdx]
		typ := s[dotIdx:]
		return name, typ
	}

	return pointer + s, ""
}

// parseIncludeLine tries to parse an Include directive
func parseIncludeLine(state *ParseState, stmt string, lower string) bool {
	if strings.HasPrefix(lower, "includepath") {
		// Just track IncludePath but don't add to includes
		return includePathRe.MatchString(stmt)
	}

	if !strings.HasPrefix(lower, "includefile") && !strings.HasPrefix(lower, "xincludefile") {
		return false
	}

	m := includeRe.FindStringSubmatch(stmt)
	if m == nil {
		return false
	}

	directive := m[1]
	path := m[2]

	state.Tree.Includes = append(state.Tree.Includes, IncludeRef{
		Line:      state.LineNum,
		Path:      path,
		Directive: directive,
	})

	return true
}
