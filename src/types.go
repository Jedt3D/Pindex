package main

import "time"

// FileType classifies PureBasic files
type FileType string

const (
	FileTypeSource  FileType = "source"  // .pb
	FileTypeInclude FileType = "include" // .pbi
	FileTypeForm    FileType = "form"    // .pbf
	FileTypeProject FileType = "project" // .pbp
)

// FileInfo holds metadata about a single file
type FileInfo struct {
	Path      string   `json:"path"`
	Type      FileType `json:"type"`
	SizeBytes int64    `json:"sizeBytes"`
	ModTime   string   `json:"modTime"`
	LineCount int      `json:"lineCount"`
	SHA256    string   `json:"sha256,omitempty"`
}

// ProcedureInfo describes a parsed Procedure
type ProcedureInfo struct {
	Line       int    `json:"line"`
	EndLine    int    `json:"endLine"`
	ReturnType string `json:"returnType"`
	Params     string `json:"params"`
}

// StructureInfo describes a parsed Structure
type StructureInfo struct {
	Line    int      `json:"line"`
	EndLine int      `json:"endLine"`
	Fields  []string `json:"fields"`
	Extends string   `json:"extends"`
}

// EnumerationInfo describes a parsed Enumeration
type EnumerationInfo struct {
	Line   int      `json:"line"`
	Values []string `json:"values"`
}

// ConstantInfo describes a parsed #Constant
type ConstantInfo struct {
	Line  int    `json:"line"`
	Value string `json:"value"`
}

// MacroInfo describes a parsed Macro
type MacroInfo struct {
	Line    int    `json:"line"`
	EndLine int    `json:"endLine"`
	Params  string `json:"params"`
}

// InterfaceInfo describes a parsed Interface
type InterfaceInfo struct {
	Line    int      `json:"line"`
	EndLine int      `json:"endLine"`
	Methods []string `json:"methods"`
	Extends string   `json:"extends"`
}

// ModuleInfo describes a parsed Module
type ModuleInfo struct {
	Line    int    `json:"line"`
	EndLine int    `json:"endLine"`
	Kind    string `json:"kind"` // "declare" or "impl"
}

// PrototypeInfo describes a parsed Prototype
type PrototypeInfo struct {
	Line       int    `json:"line"`
	ReturnType string `json:"returnType"`
	Params     string `json:"params"`
}

// GlobalInfo describes a parsed Global variable
type GlobalInfo struct {
	Line int    `json:"line"`
	Type string `json:"type"`
}

// IncludeRef describes an include directive
type IncludeRef struct {
	Line      int    `json:"line"`
	Path      string `json:"path"`
	Directive string `json:"directive"`
}

// FileCodeTree holds all parsed symbols for one file
type FileCodeTree struct {
	Type         FileType                  `json:"type"`
	Procedures   map[string]ProcedureInfo  `json:"procedures"`
	Structures   map[string]StructureInfo  `json:"structures"`
	Enumerations map[string]EnumerationInfo `json:"enumerations"`
	Constants    map[string]ConstantInfo   `json:"constants"`
	Macros       map[string]MacroInfo      `json:"macros"`
	Interfaces   map[string]InterfaceInfo  `json:"interfaces"`
	Modules      map[string]ModuleInfo     `json:"modules"`
	Prototypes   map[string]PrototypeInfo  `json:"prototypes"`
	Globals      map[string]GlobalInfo     `json:"globals"`
	Includes     []IncludeRef              `json:"includes"`
}

// NewFileCodeTree creates an empty FileCodeTree
func NewFileCodeTree(ft FileType) *FileCodeTree {
	return &FileCodeTree{
		Type:         ft,
		Procedures:   make(map[string]ProcedureInfo),
		Structures:   make(map[string]StructureInfo),
		Enumerations: make(map[string]EnumerationInfo),
		Constants:    make(map[string]ConstantInfo),
		Macros:       make(map[string]MacroInfo),
		Interfaces:   make(map[string]InterfaceInfo),
		Modules:      make(map[string]ModuleInfo),
		Prototypes:   make(map[string]PrototypeInfo),
		Globals:      make(map[string]GlobalInfo),
		Includes:     []IncludeRef{},
	}
}

// CodeTree is the top-level codetree.json structure
type CodeTree map[string]*FileCodeTree

// ManifestStats holds aggregate project stats
type ManifestStats struct {
	TotalFiles   int `json:"totalFiles"`
	SourceFiles  int `json:"sourceFiles"`
	IncludeFiles int `json:"includeFiles"`
	FormFiles    int `json:"formFiles"`
	TotalLines   int `json:"totalLines"`
}

// Manifest is the manifest.json structure
type Manifest struct {
	ProjectName string        `json:"projectName"`
	RootDir     string        `json:"rootDir"`
	Files       []FileInfo    `json:"files"`
	Stats       ManifestStats `json:"stats"`
}

// DependencyModuleInfo tracks module declaration/implementation
type DependencyModuleInfo struct {
	DeclareLine int    `json:"declareLine"`
	DeclareFile string `json:"declareFile"`
	ImplLine    int    `json:"implLine"`
	ImplFile    string `json:"implFile"`
}

// DependencyInterfaceInfo tracks interface location
type DependencyInterfaceInfo struct {
	Extends string `json:"extends"`
	Line    int    `json:"line"`
	File    string `json:"file"`
}

// Dependencies is the dependencies.json structure
type Dependencies struct {
	Includes   map[string][]string                `json:"includes"`
	Reverse    map[string][]string                `json:"reverse"`
	Interfaces map[string]DependencyInterfaceInfo `json:"interfaces"`
	Modules    map[string]DependencyModuleInfo    `json:"modules"`
}

// MetaFileInfo tracks per-file freshness info
type MetaFileInfo struct {
	MTime string `json:"mtime"`
	Size  int64  `json:"size"`
}

// Meta is the meta.json structure
type Meta struct {
	Version     string                  `json:"version"`
	IndexedAt   string                  `json:"indexedAt"`
	ProjectHash string                  `json:"projectHash"`
	FileCount   int                     `json:"fileCount"`
	Duration    string                  `json:"duration"`
	Files       map[string]MetaFileInfo `json:"files"`
}

// ProjectConfig holds discovered project configuration
type ProjectConfig struct {
	Name    string
	RootDir string
	PBPFile string   // path to .pbp file, if found
	Files   []string // discovered PB source files (relative paths)
}

// ParseState tracks state during line-by-line parsing
type ParseState struct {
	CurrentFile string
	LineNum     int
	InProcedure string
	InStructure string
	InEnum      string
	InMacro     string
	InInterface string
	InModule    string
	ModuleKind  string // "declare" or "impl"
	Tree        *FileCodeTree

	// For collecting multi-line element data
	StructFields    []string
	EnumValues      []string
	InterfaceMethods []string
}

// IndexResult holds the complete index output
type IndexResult struct {
	CodeTree     CodeTree
	Manifest     Manifest
	Dependencies Dependencies
	Meta         Meta
	StartTime    time.Time
}
