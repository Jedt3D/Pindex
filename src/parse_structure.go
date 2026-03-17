package main

import (
	"regexp"
	"strings"
)

// structureRe matches: Structure Name [Extends Parent] or StructureUnion
var structureRe = regexp.MustCompile(`(?i)^(Structure(?:Union)?)\s+(\w+)(?:\s+Extends\s+(\w+))?`)

// parseStructureLine tries to parse a Structure definition
func parseStructureLine(state *ParseState, stmt string, lower string) bool {
	if !strings.HasPrefix(lower, "structure") {
		return false
	}

	m := structureRe.FindStringSubmatch(stmt)
	if m == nil {
		return false
	}

	name := m[2]
	extends := ""
	if m[3] != "" {
		extends = m[3]
	}

	state.InStructure = name
	state.StructFields = nil
	state.Tree.Structures[name] = StructureInfo{
		Line:    state.LineNum,
		EndLine: 0,
		Fields:  []string{},
		Extends: extends,
	}

	return true
}

// collectStructureField adds a field to the current structure
func collectStructureField(state *ParseState, stmt string) {
	lower := strings.ToLower(stmt)
	// Skip sub-structures, arrays within structures, etc - just capture the field declaration
	if strings.HasPrefix(lower, "structure") || strings.HasPrefix(lower, "endstructure") {
		return
	}

	// Extract field name and type: "FieldName.Type" or "FieldName.Type[size]" or "*FieldName.Type"
	field := strings.TrimSpace(stmt)
	if field != "" && !strings.HasPrefix(lower, "align") && !strings.HasPrefix(lower, "compilerif") &&
		!strings.HasPrefix(lower, "compilerelse") && !strings.HasPrefix(lower, "compilerendif") {
		state.StructFields = append(state.StructFields, field)
	}
}

// finishStructure closes the current Structure block
func finishStructure(state *ParseState) {
	if state.InStructure == "" {
		return
	}
	if s, ok := state.Tree.Structures[state.InStructure]; ok {
		s.EndLine = state.LineNum
		s.Fields = state.StructFields
		if s.Fields == nil {
			s.Fields = []string{}
		}
		state.Tree.Structures[state.InStructure] = s
	}
	state.InStructure = ""
	state.StructFields = nil
}
