package main

import (
	"testing"
)

func TestParseConstantSimple(t *testing.T) {
	src := `#MAX_SIZE = 1024`

	tree := ParseFileContent(src, FileTypeInclude)
	c, ok := tree.Constants["#MAX_SIZE"]
	if !ok {
		t.Fatal("expected constant #MAX_SIZE")
	}
	if c.Value != "1024" {
		t.Errorf("expected value '1024', got '%s'", c.Value)
	}
	if c.Line != 1 {
		t.Errorf("expected line 1, got %d", c.Line)
	}
}

func TestParseConstantHex(t *testing.T) {
	src := `#COLOR = $FF00FF`

	tree := ParseFileContent(src, FileTypeInclude)
	c, ok := tree.Constants["#COLOR"]
	if !ok {
		t.Fatal("expected constant #COLOR")
	}
	if c.Value != "$FF00FF" {
		t.Errorf("expected value '$FF00FF', got '%s'", c.Value)
	}
}

func TestParseConstantString(t *testing.T) {
	src := `#APP_NAME = "MyApp"`

	tree := ParseFileContent(src, FileTypeInclude)
	c, ok := tree.Constants["#APP_NAME"]
	if !ok {
		t.Fatal("expected constant #APP_NAME")
	}
	if c.Value != `"MyApp"` {
		t.Errorf("expected value '\"MyApp\"', got '%s'", c.Value)
	}
}

func TestParseConstantExpression(t *testing.T) {
	src := `#BUFFER_SIZE = 1024 * 64`

	tree := ParseFileContent(src, FileTypeInclude)
	c, ok := tree.Constants["#BUFFER_SIZE"]
	if !ok {
		t.Fatal("expected constant #BUFFER_SIZE")
	}
	if c.Value != "1024 * 64" {
		t.Errorf("expected value '1024 * 64', got '%s'", c.Value)
	}
}
