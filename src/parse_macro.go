package main

import (
	"regexp"
	"strings"
)

// macroRe matches: Macro Name(params) or Macro Name
var macroRe = regexp.MustCompile(`(?i)^Macro\s+(\w+)\s*(?:\((.*)\))?`)

// parseMacroLine tries to parse a Macro definition
func parseMacroLine(state *ParseState, stmt string, lower string) bool {
	if !strings.HasPrefix(lower, "macro") {
		return false
	}
	// Ensure it's "macro " not "macroexpandedlist" or similar
	if len(lower) > 5 && lower[5] != ' ' && lower[5] != '\t' {
		return false
	}

	m := macroRe.FindStringSubmatch(stmt)
	if m == nil {
		return false
	}

	name := m[1]
	params := ""
	if m[2] != "" {
		params = strings.TrimSpace(m[2])
	}

	state.InMacro = name
	state.Tree.Macros[name] = MacroInfo{
		Line:    state.LineNum,
		EndLine: 0,
		Params:  params,
	}

	return true
}

// finishMacro closes the current Macro block
func finishMacro(state *ParseState) {
	if state.InMacro == "" {
		return
	}
	if m, ok := state.Tree.Macros[state.InMacro]; ok {
		m.EndLine = state.LineNum
		state.Tree.Macros[state.InMacro] = m
	}
	state.InMacro = ""
}
