package main

import (
	"testing"
)

func TestStripComment(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"hello ; comment", "hello "},
		{`"string ; with semicolon" ; real comment`, `"string ; with semicolon" `},
		{"no comment here", "no comment here"},
		{"; full line comment", ""},
		{`PrintN("test;value")`, `PrintN("test;value")`},
	}

	for _, tt := range tests {
		result := stripComment(tt.input)
		if result != tt.expected {
			t.Errorf("stripComment(%q) = %q, want %q", tt.input, result, tt.expected)
		}
	}
}

func TestSplitStatements(t *testing.T) {
	tests := []struct {
		input    string
		expected int
	}{
		{"Global a.i : Global b.i", 2},
		{"If x : y = 1 : EndIf", 3},
		{"ModuleName::Function()", 1}, // :: should NOT split
		{`PrintN("a:b")`, 1},          // : inside string should not split
		{"single statement", 1},
	}

	for _, tt := range tests {
		parts := splitStatements(tt.input)
		if len(parts) != tt.expected {
			t.Errorf("splitStatements(%q) = %d parts, want %d", tt.input, len(parts), tt.expected)
		}
	}
}

func TestStripBOM(t *testing.T) {
	// UTF-8 BOM: EF BB BF
	bom := string([]byte{0xEF, 0xBB, 0xBF})
	input := bom + "Procedure Test()"
	result := stripBOM(input)
	if result != "Procedure Test()" {
		t.Errorf("stripBOM failed: got %q", result)
	}

	// No BOM
	result2 := stripBOM("Procedure Test()")
	if result2 != "Procedure Test()" {
		t.Errorf("stripBOM without BOM failed: got %q", result2)
	}
}

func TestParseFullFile(t *testing.T) {
	src := `; Test file
#VERSION = "1.0"

Structure Config
  Name.s
  Value.i
EndStructure

Global g_Config.Config

Procedure.i Init()
  g_Config\Name = "test"
  ProcedureReturn 1
EndProcedure

XIncludeFile "types.pbi"
`

	tree := ParseFileContent(src, FileTypeSource)

	if len(tree.Constants) != 1 {
		t.Errorf("expected 1 constant, got %d", len(tree.Constants))
	}
	if len(tree.Structures) != 1 {
		t.Errorf("expected 1 structure, got %d", len(tree.Structures))
	}
	if len(tree.Globals) != 1 {
		t.Errorf("expected 1 global, got %d", len(tree.Globals))
	}
	if len(tree.Procedures) != 1 {
		t.Errorf("expected 1 procedure, got %d", len(tree.Procedures))
	}
	if len(tree.Includes) != 1 {
		t.Errorf("expected 1 include, got %d", len(tree.Includes))
	}
}

func TestCaseInsensitiveKeywords(t *testing.T) {
	src := `GLOBAL g_Upper.i
global g_Lower.s
Global g_Mixed.f`

	tree := ParseFileContent(src, FileTypeSource)
	if len(tree.Globals) != 3 {
		t.Errorf("expected 3 globals (case-insensitive), got %d", len(tree.Globals))
	}
}
