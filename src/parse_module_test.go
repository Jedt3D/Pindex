package main

import (
	"testing"
)

func TestParseDeclareModule(t *testing.T) {
	src := `DeclareModule MyMod
  Declare.i DoWork(x.i)
EndDeclareModule`

	tree := ParseFileContent(src, FileTypeInclude)
	mod, ok := tree.Modules["MyMod_declare"]
	if !ok {
		t.Fatal("expected module MyMod_declare")
	}
	if mod.Kind != "declare" {
		t.Errorf("expected kind 'declare', got '%s'", mod.Kind)
	}
	if mod.Line != 1 {
		t.Errorf("expected line 1, got %d", mod.Line)
	}
	if mod.EndLine != 3 {
		t.Errorf("expected endLine 3, got %d", mod.EndLine)
	}
}

func TestParseModuleImpl(t *testing.T) {
	src := `Module MyMod
  Procedure.i DoWork(x.i)
    ProcedureReturn x * 2
  EndProcedure
EndModule`

	tree := ParseFileContent(src, FileTypeInclude)
	mod, ok := tree.Modules["MyMod_impl"]
	if !ok {
		t.Fatal("expected module MyMod_impl")
	}
	if mod.Kind != "impl" {
		t.Errorf("expected kind 'impl', got '%s'", mod.Kind)
	}
	if mod.EndLine != 5 {
		t.Errorf("expected endLine 5, got %d", mod.EndLine)
	}
}

func TestParseDeclareAndImplModule(t *testing.T) {
	src := `DeclareModule Utils
  Declare.s Format(val.i)
EndDeclareModule

Module Utils
  Procedure.s Format(val.i)
    ProcedureReturn Str(val)
  EndProcedure
EndModule`

	tree := ParseFileContent(src, FileTypeInclude)

	if _, ok := tree.Modules["Utils_declare"]; !ok {
		t.Fatal("expected Utils_declare")
	}
	if _, ok := tree.Modules["Utils_impl"]; !ok {
		t.Fatal("expected Utils_impl")
	}
}
