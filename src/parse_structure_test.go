package main

import (
	"testing"
)

func TestParseStructureSimple(t *testing.T) {
	src := `Structure Point
  X.i
  Y.i
EndStructure`

	tree := ParseFileContent(src, FileTypeInclude)
	s, ok := tree.Structures["Point"]
	if !ok {
		t.Fatal("expected structure Point")
	}
	if s.Line != 1 {
		t.Errorf("expected line 1, got %d", s.Line)
	}
	if s.EndLine != 4 {
		t.Errorf("expected endLine 4, got %d", s.EndLine)
	}
	if len(s.Fields) != 2 {
		t.Errorf("expected 2 fields, got %d", len(s.Fields))
	}
	if s.Extends != "" {
		t.Errorf("expected no extends, got '%s'", s.Extends)
	}
}

func TestParseStructureExtends(t *testing.T) {
	src := `Structure ColorPoint Extends Point
  Color.i
EndStructure`

	tree := ParseFileContent(src, FileTypeInclude)
	s, ok := tree.Structures["ColorPoint"]
	if !ok {
		t.Fatal("expected structure ColorPoint")
	}
	if s.Extends != "Point" {
		t.Errorf("expected extends 'Point', got '%s'", s.Extends)
	}
	if len(s.Fields) != 1 {
		t.Errorf("expected 1 field, got %d", len(s.Fields))
	}
}

func TestParseStructureWithArrayField(t *testing.T) {
	src := `Structure Config
  Name.s
  Values.i[10]
  *Data
EndStructure`

	tree := ParseFileContent(src, FileTypeInclude)
	s, ok := tree.Structures["Config"]
	if !ok {
		t.Fatal("expected structure Config")
	}
	if len(s.Fields) != 3 {
		t.Errorf("expected 3 fields, got %d", len(s.Fields))
	}
}

func TestParseStructureUnion(t *testing.T) {
	src := `StructureUnion Value
  AsInt.i
  AsFloat.f
  AsString.s
EndStructure`

	tree := ParseFileContent(src, FileTypeInclude)
	_, ok := tree.Structures["Value"]
	if !ok {
		t.Fatal("expected structure union Value")
	}
}
