package main

import (
	"testing"
)

func TestParseInterfaceSimple(t *testing.T) {
	src := `Interface IDrawable
  Draw(x.i, y.i)
  GetBounds.i()
EndInterface`

	tree := ParseFileContent(src, FileTypeInclude)
	iface, ok := tree.Interfaces["IDrawable"]
	if !ok {
		t.Fatal("expected interface IDrawable")
	}
	if iface.Line != 1 {
		t.Errorf("expected line 1, got %d", iface.Line)
	}
	if iface.EndLine != 4 {
		t.Errorf("expected endLine 4, got %d", iface.EndLine)
	}
	if len(iface.Methods) != 2 {
		t.Errorf("expected 2 methods, got %d", len(iface.Methods))
	}
	if iface.Extends != "" {
		t.Errorf("expected no extends, got '%s'", iface.Extends)
	}
}

func TestParseInterfaceExtends(t *testing.T) {
	src := `Interface IColorDrawable Extends IDrawable
  SetColor(color.i)
EndInterface`

	tree := ParseFileContent(src, FileTypeInclude)
	iface, ok := tree.Interfaces["IColorDrawable"]
	if !ok {
		t.Fatal("expected interface IColorDrawable")
	}
	if iface.Extends != "IDrawable" {
		t.Errorf("expected extends 'IDrawable', got '%s'", iface.Extends)
	}
}

func TestParseInterfaceWithMethods(t *testing.T) {
	src := `Interface ISerializable
  Serialize(*buffer, size.i)
  Deserialize(*data, length.i)
  GetSize.i()
EndInterface`

	tree := ParseFileContent(src, FileTypeInclude)
	iface := tree.Interfaces["ISerializable"]
	if len(iface.Methods) != 3 {
		t.Errorf("expected 3 methods, got %d", len(iface.Methods))
	}
}
