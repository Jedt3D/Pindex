package main

import (
	"regexp"
	"strings"
)

// interfaceRe matches: Interface Name [Extends Parent]
var interfaceRe = regexp.MustCompile(`(?i)^Interface\s+(\w+)(?:\s+Extends\s+(\w+))?`)

// parseInterfaceLine tries to parse an Interface definition
func parseInterfaceLine(state *ParseState, stmt string, lower string) bool {
	if !strings.HasPrefix(lower, "interface") {
		return false
	}
	// Ensure it's "interface " not "interfacefoo"
	if len(lower) > 9 && lower[9] != ' ' && lower[9] != '\t' {
		return false
	}

	m := interfaceRe.FindStringSubmatch(stmt)
	if m == nil {
		return false
	}

	name := m[1]
	extends := ""
	if m[2] != "" {
		extends = m[2]
	}

	state.InInterface = name
	state.InterfaceMethods = nil
	state.Tree.Interfaces[name] = InterfaceInfo{
		Line:    state.LineNum,
		EndLine: 0,
		Methods: []string{},
		Extends: extends,
	}

	return true
}

// collectInterfaceMethod adds a method to the current interface
func collectInterfaceMethod(state *ParseState, stmt string) {
	trimmed := strings.TrimSpace(stmt)
	if trimmed != "" {
		state.InterfaceMethods = append(state.InterfaceMethods, trimmed)
	}
}

// finishInterface closes the current Interface block
func finishInterface(state *ParseState) {
	if state.InInterface == "" {
		return
	}
	if iface, ok := state.Tree.Interfaces[state.InInterface]; ok {
		iface.EndLine = state.LineNum
		iface.Methods = state.InterfaceMethods
		if iface.Methods == nil {
			iface.Methods = []string{}
		}
		state.Tree.Interfaces[state.InInterface] = iface
	}
	state.InInterface = ""
	state.InterfaceMethods = nil
}
