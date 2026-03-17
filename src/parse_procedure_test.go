package main

import (
	"testing"
)

func TestParseProcedureSimple(t *testing.T) {
	src := `Procedure MyFunc(a.i, b.s)
  PrintN("hello")
EndProcedure`

	tree := ParseFileContent(src, FileTypeSource)
	p, ok := tree.Procedures["MyFunc"]
	if !ok {
		t.Fatal("expected procedure MyFunc")
	}
	if p.Line != 1 {
		t.Errorf("expected line 1, got %d", p.Line)
	}
	if p.EndLine != 3 {
		t.Errorf("expected endLine 3, got %d", p.EndLine)
	}
	if p.Params != "a.i, b.s" {
		t.Errorf("expected params 'a.i, b.s', got '%s'", p.Params)
	}
	if p.ReturnType != "" {
		t.Errorf("expected empty return type, got '%s'", p.ReturnType)
	}
}

func TestParseProcedureWithReturnType(t *testing.T) {
	src := `Procedure.i GetValue()
  ProcedureReturn 42
EndProcedure`

	tree := ParseFileContent(src, FileTypeSource)
	p, ok := tree.Procedures["GetValue"]
	if !ok {
		t.Fatal("expected procedure GetValue")
	}
	if p.ReturnType != ".i" {
		t.Errorf("expected return type '.i', got '%s'", p.ReturnType)
	}
	if p.Params != "" {
		t.Errorf("expected empty params, got '%s'", p.Params)
	}
}

func TestParseProcedureCDLL(t *testing.T) {
	src := `ProcedureCDLL.i ExportFunc(handle.i, data.s)
  ProcedureReturn 0
EndProcedure`

	tree := ParseFileContent(src, FileTypeSource)
	p, ok := tree.Procedures["ExportFunc"]
	if !ok {
		t.Fatal("expected procedure ExportFunc")
	}
	if p.ReturnType != ".i" {
		t.Errorf("expected return type '.i', got '%s'", p.ReturnType)
	}
}

func TestParseProcedureCaseInsensitive(t *testing.T) {
	src := `PROCEDURE.s UpperCase(s.s)
  ProcedureReturn UCase(s)
ENDPROCEDURE`

	tree := ParseFileContent(src, FileTypeSource)
	_, ok := tree.Procedures["UpperCase"]
	if !ok {
		t.Fatal("expected procedure UpperCase (case-insensitive)")
	}
}

func TestParseProcedurePointerParam(t *testing.T) {
	src := `Procedure DoWork(*buffer, size.i)
  ; work
EndProcedure`

	tree := ParseFileContent(src, FileTypeSource)
	p, ok := tree.Procedures["DoWork"]
	if !ok {
		t.Fatal("expected procedure DoWork")
	}
	if p.Params != "*buffer, size.i" {
		t.Errorf("expected params '*buffer, size.i', got '%s'", p.Params)
	}
}

func TestMultipleProcedures(t *testing.T) {
	src := `Procedure First()
EndProcedure

Procedure Second()
EndProcedure

Procedure Third()
EndProcedure`

	tree := ParseFileContent(src, FileTypeSource)
	if len(tree.Procedures) != 3 {
		t.Errorf("expected 3 procedures, got %d", len(tree.Procedures))
	}
	for _, name := range []string{"First", "Second", "Third"} {
		if _, ok := tree.Procedures[name]; !ok {
			t.Errorf("expected procedure %s", name)
		}
	}
}
