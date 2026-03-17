package main

import (
	"testing"
)

func TestParsePrototype(t *testing.T) {
	src := `Prototype.i MyCallback(value.i, *data)`

	tree := ParseFileContent(src, FileTypeInclude)
	p, ok := tree.Prototypes["MyCallback"]
	if !ok {
		t.Fatal("expected prototype MyCallback")
	}
	if p.ReturnType != ".i" {
		t.Errorf("expected return type '.i', got '%s'", p.ReturnType)
	}
	if p.Params != "value.i, *data" {
		t.Errorf("expected params 'value.i, *data', got '%s'", p.Params)
	}
}

func TestParseGlobalSingle(t *testing.T) {
	src := `Global g_Counter.i`

	tree := ParseFileContent(src, FileTypeSource)
	g, ok := tree.Globals["g_Counter"]
	if !ok {
		t.Fatal("expected global g_Counter")
	}
	if g.Type != ".i" {
		t.Errorf("expected type '.i', got '%s'", g.Type)
	}
}

func TestParseGlobalMultiple(t *testing.T) {
	src := `Global a.i, b.s, c.f`

	tree := ParseFileContent(src, FileTypeSource)
	if len(tree.Globals) != 3 {
		t.Errorf("expected 3 globals, got %d", len(tree.Globals))
	}
	if _, ok := tree.Globals["a"]; !ok {
		t.Error("expected global a")
	}
	if _, ok := tree.Globals["b"]; !ok {
		t.Error("expected global b")
	}
	if _, ok := tree.Globals["c"]; !ok {
		t.Error("expected global c")
	}
}

func TestParseXIncludeFile(t *testing.T) {
	src := `XIncludeFile "types.pbi"`

	tree := ParseFileContent(src, FileTypeSource)
	if len(tree.Includes) != 1 {
		t.Fatalf("expected 1 include, got %d", len(tree.Includes))
	}
	inc := tree.Includes[0]
	if inc.Path != "types.pbi" {
		t.Errorf("expected path 'types.pbi', got '%s'", inc.Path)
	}
	if inc.Directive != "XIncludeFile" {
		t.Errorf("expected directive 'XIncludeFile', got '%s'", inc.Directive)
	}
}

func TestParseIncludeFile(t *testing.T) {
	src := `IncludeFile "utils.pbi"`

	tree := ParseFileContent(src, FileTypeSource)
	if len(tree.Includes) != 1 {
		t.Fatalf("expected 1 include, got %d", len(tree.Includes))
	}
	if tree.Includes[0].Directive != "IncludeFile" {
		t.Errorf("expected directive 'IncludeFile', got '%s'", tree.Includes[0].Directive)
	}
}

func TestParseIncludePath(t *testing.T) {
	src := `IncludePath "src/"
XIncludeFile "types.pbi"`

	tree := ParseFileContent(src, FileTypeSource)
	// IncludePath should be recognized but only XIncludeFile added to includes
	if len(tree.Includes) != 1 {
		t.Errorf("expected 1 include, got %d", len(tree.Includes))
	}
}

func TestParseGlobalWithDefault(t *testing.T) {
	src := `Global g_Running.i = #True`

	tree := ParseFileContent(src, FileTypeSource)
	g, ok := tree.Globals["g_Running"]
	if !ok {
		t.Fatal("expected global g_Running")
	}
	if g.Type != ".i" {
		t.Errorf("expected type '.i', got '%s'", g.Type)
	}
}
