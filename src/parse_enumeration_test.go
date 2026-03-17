package main

import (
	"testing"
)

func TestParseEnumerationNamed(t *testing.T) {
	src := `Enumeration Colors
  #COLOR_RED
  #COLOR_GREEN
  #COLOR_BLUE
EndEnumeration`

	tree := ParseFileContent(src, FileTypeInclude)
	e, ok := tree.Enumerations["Colors"]
	if !ok {
		t.Fatal("expected enumeration Colors")
	}
	if e.Line != 1 {
		t.Errorf("expected line 1, got %d", e.Line)
	}
	if len(e.Values) != 3 {
		t.Errorf("expected 3 values, got %d", len(e.Values))
	}
}

func TestParseEnumerationAnonymous(t *testing.T) {
	src := `Enumeration
  #FIRST
  #SECOND
EndEnumeration`

	tree := ParseFileContent(src, FileTypeInclude)
	e, ok := tree.Enumerations["_anonymous"]
	if !ok {
		t.Fatal("expected anonymous enumeration")
	}
	if len(e.Values) != 2 {
		t.Errorf("expected 2 values, got %d", len(e.Values))
	}
}

func TestParseEnumerationBinary(t *testing.T) {
	src := `EnumerationBinary Flags
  #FLAG_A
  #FLAG_B
  #FLAG_C
EndEnumeration`

	tree := ParseFileContent(src, FileTypeInclude)
	_, ok := tree.Enumerations["Flags"]
	if !ok {
		t.Fatal("expected enumeration Flags")
	}
}

func TestParseEnumerationWithStep(t *testing.T) {
	src := `Enumeration Step 10
  #VAL_10
  #VAL_20
  #VAL_30
EndEnumeration`

	tree := ParseFileContent(src, FileTypeInclude)
	// "Step" should not be treated as the enum name
	_, ok := tree.Enumerations["_anonymous"]
	if !ok {
		t.Fatal("expected anonymous enumeration (Step is keyword)")
	}
}

func TestParseEnumerationWithExplicitValues(t *testing.T) {
	src := `Enumeration
  #CUSTOM_A = 100
  #CUSTOM_B = 200
EndEnumeration`

	tree := ParseFileContent(src, FileTypeInclude)
	e := tree.Enumerations["_anonymous"]
	if len(e.Values) != 2 {
		t.Errorf("expected 2 values, got %d", len(e.Values))
	}
	if e.Values[0] != "#CUSTOM_A" {
		t.Errorf("expected #CUSTOM_A, got %s", e.Values[0])
	}
}
