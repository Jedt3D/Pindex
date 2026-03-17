package main

import (
	"regexp"
	"strings"
)

// declareModuleRe matches: DeclareModule Name
var declareModuleRe = regexp.MustCompile(`(?i)^DeclareModule\s+(\w+)`)

// moduleRe matches: Module Name
var moduleRe = regexp.MustCompile(`(?i)^Module\s+(\w+)`)

// parseModuleLine tries to parse a DeclareModule or Module definition
func parseModuleLine(state *ParseState, stmt string, lower string) bool {
	if strings.HasPrefix(lower, "declaremodule") {
		m := declareModuleRe.FindStringSubmatch(stmt)
		if m == nil {
			return false
		}
		name := m[1]
		state.InModule = name
		state.ModuleKind = "declare"
		state.Tree.Modules[name+"_declare"] = ModuleInfo{
			Line:    state.LineNum,
			EndLine: 0,
			Kind:    "declare",
		}
		return true
	}

	if strings.HasPrefix(lower, "module") {
		// Ensure it's "module " not "moduleblah"
		if len(lower) > 6 && lower[6] != ' ' && lower[6] != '\t' {
			return false
		}
		m := moduleRe.FindStringSubmatch(stmt)
		if m == nil {
			return false
		}
		name := m[1]
		state.InModule = name
		state.ModuleKind = "impl"
		state.Tree.Modules[name+"_impl"] = ModuleInfo{
			Line:    state.LineNum,
			EndLine: 0,
			Kind:    "impl",
		}
		return true
	}

	return false
}

// finishModule closes the current module block
func finishModule(state *ParseState) {
	if state.InModule == "" {
		return
	}
	key := state.InModule + "_" + state.ModuleKind
	if mod, ok := state.Tree.Modules[key]; ok {
		mod.EndLine = state.LineNum
		state.Tree.Modules[key] = mod
	}
	state.InModule = ""
	state.ModuleKind = ""
}
