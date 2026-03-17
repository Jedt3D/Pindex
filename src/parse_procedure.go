package main

import (
	"regexp"
	"strings"
)

// procedureRe matches: Procedure[.type][C/CDLL/DLL] Name(params)
var procedureRe = regexp.MustCompile(`(?i)^(Procedure(?:C|CDLL|DLL)?)(\.(\w+))?\s+(\w+)\s*\((.*)\)`)

// declareProcRe matches: Declare[.type][C/CDLL/DLL] Name(params)
var declareProcRe = regexp.MustCompile(`(?i)^(Declare(?:C|CDLL|DLL)?)(\.(\w+))?\s+(\w+)\s*\((.*)\)`)

// parseProcedureLine tries to parse a Procedure definition
func parseProcedureLine(state *ParseState, stmt string, lower string) bool {
	if !strings.HasPrefix(lower, "procedure") {
		return false
	}
	// Make sure it's not just a word starting with "procedure"
	// Must be followed by space, dot, or (
	rest := lower[len("procedure"):]
	if rest != "" && rest[0] != ' ' && rest[0] != '.' && rest[0] != '(' &&
		rest[0] != 'c' && rest[0] != 'd' {
		return false
	}

	m := procedureRe.FindStringSubmatch(stmt)
	if m == nil {
		return false
	}

	returnType := ""
	if m[3] != "" {
		returnType = "." + m[3]
	}
	name := m[4]
	params := strings.TrimSpace(m[5])

	state.InProcedure = name
	state.Tree.Procedures[name] = ProcedureInfo{
		Line:       state.LineNum,
		EndLine:    0, // filled on EndProcedure
		ReturnType: returnType,
		Params:     params,
	}

	return true
}

// finishProcedure closes the current Procedure block
func finishProcedure(state *ParseState) {
	if state.InProcedure == "" {
		return
	}
	if p, ok := state.Tree.Procedures[state.InProcedure]; ok {
		p.EndLine = state.LineNum
		state.Tree.Procedures[state.InProcedure] = p
	}
	state.InProcedure = ""
}
