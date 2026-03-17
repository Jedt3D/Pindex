package main

import (
	"testing"
)

func TestBuildDependenciesForward(t *testing.T) {
	ct := make(CodeTree)
	ct["main.pb"] = &FileCodeTree{
		Includes: []IncludeRef{
			{Line: 1, Path: "types.pbi", Directive: "XIncludeFile"},
			{Line: 2, Path: "utils.pbi", Directive: "XIncludeFile"},
		},
	}
	ct["utils.pbi"] = &FileCodeTree{
		Includes: []IncludeRef{
			{Line: 1, Path: "types.pbi", Directive: "XIncludeFile"},
		},
	}

	deps := BuildDependencies(ct)

	if len(deps.Includes["main.pb"]) != 2 {
		t.Errorf("expected 2 includes for main.pb, got %d", len(deps.Includes["main.pb"]))
	}
	if len(deps.Includes["utils.pbi"]) != 1 {
		t.Errorf("expected 1 include for utils.pbi, got %d", len(deps.Includes["utils.pbi"]))
	}
}

func TestBuildDependenciesReverse(t *testing.T) {
	ct := make(CodeTree)
	ct["main.pb"] = &FileCodeTree{
		Includes: []IncludeRef{
			{Line: 1, Path: "types.pbi", Directive: "XIncludeFile"},
		},
	}
	ct["utils.pbi"] = &FileCodeTree{
		Includes: []IncludeRef{
			{Line: 1, Path: "types.pbi", Directive: "XIncludeFile"},
		},
	}

	deps := BuildDependencies(ct)

	rev := deps.Reverse["types.pbi"]
	if len(rev) != 2 {
		t.Errorf("expected 2 reverse deps for types.pbi, got %d", len(rev))
	}
}

func TestBuildDependenciesInterfaces(t *testing.T) {
	ct := make(CodeTree)
	ct["types.pbi"] = &FileCodeTree{
		Interfaces: map[string]InterfaceInfo{
			"IDrawable": {Line: 5, EndLine: 10, Extends: "IObject"},
		},
	}

	deps := BuildDependencies(ct)

	iface, ok := deps.Interfaces["IDrawable"]
	if !ok {
		t.Fatal("expected interface IDrawable in deps")
	}
	if iface.Extends != "IObject" {
		t.Errorf("expected extends 'IObject', got '%s'", iface.Extends)
	}
	if iface.File != "types.pbi" {
		t.Errorf("expected file 'types.pbi', got '%s'", iface.File)
	}
}

func TestBuildDependenciesModules(t *testing.T) {
	ct := make(CodeTree)
	ct["mod.pbi"] = &FileCodeTree{
		Modules: map[string]ModuleInfo{
			"Utils_declare": {Line: 1, EndLine: 5, Kind: "declare"},
			"Utils_impl":    {Line: 7, EndLine: 15, Kind: "impl"},
		},
	}

	deps := BuildDependencies(ct)

	mod, ok := deps.Modules["Utils"]
	if !ok {
		t.Fatal("expected module Utils in deps")
	}
	if mod.DeclareLine != 1 {
		t.Errorf("expected declareLine 1, got %d", mod.DeclareLine)
	}
	if mod.ImplLine != 7 {
		t.Errorf("expected implLine 7, got %d", mod.ImplLine)
	}
}
