package main

import (
	"testing"
)

func TestParseFormFile(t *testing.T) {
	src := `; Form file
Global Window_Main.i

Procedure OpenWindow_Main()
  Window_Main = OpenWindow(#PB_Any, 100, 100, 640, 480, "Main")
  ButtonGadget(#PB_Any, 10, 10, 100, 30, "OK")
EndProcedure`

	tree := ParseFileContent(src, FileTypeForm)
	if _, ok := tree.Globals["Window_Main"]; !ok {
		t.Error("expected global Window_Main")
	}
	if _, ok := tree.Procedures["OpenWindow_Main"]; !ok {
		t.Error("expected procedure OpenWindow_Main")
	}
}

func TestParseFormWithMultipleProcs(t *testing.T) {
	src := `Procedure OpenMainWindow()
EndProcedure

Procedure HandleEvents()
EndProcedure`

	tree := ParseFileContent(src, FileTypeForm)
	if len(tree.Procedures) != 2 {
		t.Errorf("expected 2 procedures, got %d", len(tree.Procedures))
	}
}
