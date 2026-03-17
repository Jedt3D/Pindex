package main

import (
	"path/filepath"
	"strings"
)

// BuildDependencies constructs the include dependency graph from parsed code trees
func BuildDependencies(codeTree CodeTree) Dependencies {
	deps := Dependencies{
		Includes:   make(map[string][]string),
		Reverse:    make(map[string][]string),
		Interfaces: make(map[string]DependencyInterfaceInfo),
		Modules:    make(map[string]DependencyModuleInfo),
	}

	for filePath, tree := range codeTree {
		// Build include graph
		if len(tree.Includes) > 0 {
			var includes []string
			for _, inc := range tree.Includes {
				// Normalize include path
				incPath := normalizeIncludePath(filePath, inc.Path)
				includes = append(includes, incPath)

				// Build reverse map
				deps.Reverse[incPath] = appendUnique(deps.Reverse[incPath], filePath)
			}
			deps.Includes[filePath] = includes
		}

		// Collect interfaces
		for name, iface := range tree.Interfaces {
			deps.Interfaces[name] = DependencyInterfaceInfo{
				Extends: iface.Extends,
				Line:    iface.Line,
				File:    filePath,
			}
		}

		// Collect modules
		for key, mod := range tree.Modules {
			// key is "Name_declare" or "Name_impl"
			name := key
			if strings.HasSuffix(key, "_declare") {
				name = strings.TrimSuffix(key, "_declare")
			} else if strings.HasSuffix(key, "_impl") {
				name = strings.TrimSuffix(key, "_impl")
			}

			existing, ok := deps.Modules[name]
			if !ok {
				existing = DependencyModuleInfo{}
			}

			if mod.Kind == "declare" {
				existing.DeclareLine = mod.Line
				existing.DeclareFile = filePath
			} else {
				existing.ImplLine = mod.Line
				existing.ImplFile = filePath
			}
			deps.Modules[name] = existing
		}
	}

	return deps
}

// normalizeIncludePath resolves a relative include path against the including file
func normalizeIncludePath(fromFile, includePath string) string {
	// Normalize path separators
	includePath = filepath.ToSlash(includePath)

	// If include path is relative, resolve against the directory of the including file
	if !filepath.IsAbs(includePath) {
		dir := filepath.Dir(fromFile)
		resolved := filepath.Join(dir, includePath)
		return filepath.ToSlash(filepath.Clean(resolved))
	}

	return filepath.ToSlash(filepath.Clean(includePath))
}

// appendUnique appends s to slice only if not already present
func appendUnique(slice []string, s string) []string {
	for _, existing := range slice {
		if existing == s {
			return slice
		}
	}
	return append(slice, s)
}
