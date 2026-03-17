package main

import (
	"testing"
)

func TestParseMacroNoParams(t *testing.T) {
	src := `Macro DebugLog
  Debug "log"
EndMacro`

	tree := ParseFileContent(src, FileTypeInclude)
	m, ok := tree.Macros["DebugLog"]
	if !ok {
		t.Fatal("expected macro DebugLog")
	}
	if m.Line != 1 {
		t.Errorf("expected line 1, got %d", m.Line)
	}
	if m.EndLine != 3 {
		t.Errorf("expected endLine 3, got %d", m.EndLine)
	}
	if m.Params != "" {
		t.Errorf("expected no params, got '%s'", m.Params)
	}
}

func TestParseMacroWithParams(t *testing.T) {
	src := `Macro LogMsg(level, msg)
  PrintN("[" + level + "] " + msg)
EndMacro`

	tree := ParseFileContent(src, FileTypeInclude)
	m, ok := tree.Macros["LogMsg"]
	if !ok {
		t.Fatal("expected macro LogMsg")
	}
	if m.Params != "level, msg" {
		t.Errorf("expected params 'level, msg', got '%s'", m.Params)
	}
}

func TestParseMacroMultiLine(t *testing.T) {
	src := `Macro Assert(cond)
  If Not (cond)
    PrintN("Assertion failed!")
    End 1
  EndIf
EndMacro`

	tree := ParseFileContent(src, FileTypeInclude)
	m, ok := tree.Macros["Assert"]
	if !ok {
		t.Fatal("expected macro Assert")
	}
	if m.EndLine != 6 {
		t.Errorf("expected endLine 6, got %d", m.EndLine)
	}
}
