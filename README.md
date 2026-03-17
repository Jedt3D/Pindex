# pindex

AI-friendly project indexer for PureBasic. Generates structured JSON indexes of your codebase so AI assistants can understand your project without parsing PureBasic source directly.

## Why pindex?

AI coding assistants struggle with PureBasic — it's a niche language with no LSP, no AST libraries, and limited tooling. **pindex** bridges that gap by scanning your project and producing machine-readable JSON files that map every procedure, structure, constant, enumeration, macro, interface, and module in your codebase.

The result: your AI assistant knows *what* your code defines, *where* it's defined, and *how* files depend on each other — before it reads a single line of source.

## Features

- **Comprehensive parsing** — Procedures, structures, enumerations, constants, macros, interfaces, modules, prototypes, globals, and include directives
- **Dependency tracking** — Maps include relationships and module/interface locations
- **Incremental indexing** — Re-index a single file without rebuilding everything
- **Freshness checking** — Detects when indexes are stale via hash-based comparison
- **Project discovery** — Finds files via `.pbp` project files or directory scanning
- **Zero dependencies** — Built with Go stdlib only, single static binary
- **Cross-platform** — macOS, Linux, and Windows (amd64 and arm64)

## Quick Start

See the [Quick Start Guide](docs/quick-start.md) to get up and running in under 5 minutes.

## Installation

### Pre-built binaries

Download the latest binary for your platform from the [releases page](https://github.com/purebasic/pindex/releases):

| Platform | Binary |
|---|---|
| macOS (Apple Silicon) | `pindex-darwin-arm64` |
| macOS (Intel) | `pindex-darwin-amd64` |
| Linux (x86_64) | `pindex-linux-amd64` |
| Linux (ARM64) | `pindex-linux-arm64` |
| Windows (x86_64) | `pindex-windows-amd64.exe` |
| Windows (ARM64) | `pindex-windows-arm64.exe` |

### Build from source

Requires Go 1.21 or later.

```bash
git clone https://github.com/purebasic/pindex.git
cd pindex/src
go build -o ../pindex .
```

Or build for all platforms:

```bash
make build
```

Binaries are written to `dist/`.

## Usage

### `pindex setup [PATH]`

Initialize a PureBasic project for indexing.

```bash
pindex setup                    # Current directory
pindex setup /path/to/project   # Specific directory
```

This will:
1. Create the `.pb_index/` directory
2. Add `.pb_index/` to `.gitignore`
3. Add usage instructions to `CLAUDE.md`
4. Run an initial full index

### `pindex index [PATH]`

Rebuild the complete project index.

```bash
pindex index                    # Current directory
pindex index /path/to/project   # Specific directory
```

### `pindex index [PATH] --file <FILE>`

Re-index a single file (incremental update).

```bash
pindex index . --file src/main.pb
pindex index . --file utils.pbi
```

Falls back to a full index if existing index files are not found.

### `pindex check [PATH]`

Check whether the index is up to date.

```bash
pindex check
```

- Exit code `0` — index is fresh
- Exit code `1` — index is stale, run `pindex index` to update

### `pindex version`

Print the current version.

```bash
pindex version
pindex -v
```

### `pindex help`

Show usage information.

```bash
pindex help
pindex -h
```

## Output Format

pindex creates a `.pb_index/` directory containing four JSON files:

### `codetree.json`

Maps every symbol in your project, organized by file:

```json
{
  "main.pb": {
    "type": "source",
    "procedures": {
      "Main": {
        "line": 19,
        "endLine": 32,
        "returnType": ".i",
        "params": ""
      }
    },
    "structures": { },
    "enumerations": {
      "_anonymous": {
        "line": 13,
        "values": ["#ITEM_NONE", "#ITEM_FILE", "#ITEM_FOLDER"]
      }
    },
    "constants": { },
    "macros": { },
    "interfaces": { },
    "modules": { },
    "prototypes": { },
    "globals": { },
    "includes": []
  }
}
```

**Supported symbol types:**

| Symbol | Fields |
|---|---|
| Procedures | name, line, endLine, returnType, params |
| Structures | name, line, endLine, fields, extends |
| Enumerations | name, line, values |
| Constants | name, line, value |
| Macros | name, line, endLine, params |
| Interfaces | name, line, endLine, methods, extends |
| Modules | name, line, endLine, kind (declare/impl) |
| Prototypes | name, line, returnType, params |
| Globals | name, line, type |
| Includes | line, path, directive |

### `manifest.json`

Project metadata and file statistics:

```json
{
  "projectName": "myproject",
  "rootDir": "/path/to/myproject",
  "files": [
    {
      "path": "main.pb",
      "type": "source",
      "sizeBytes": 533,
      "modTime": "2026-03-17T12:21:06Z",
      "lineCount": 45,
      "sha256": "a1b2c3..."
    }
  ],
  "stats": {
    "totalFiles": 3,
    "sourceFiles": 1,
    "includeFiles": 2,
    "formFiles": 0,
    "totalLines": 92
  }
}
```

### `dependencies.json`

Include relationships and module/interface locations:

```json
{
  "includes": {
    "main.pb": ["types.pbi", "utils.pbi"]
  },
  "reverse": {
    "types.pbi": ["main.pb", "utils.pbi"]
  },
  "interfaces": {
    "IProcessor": { "extends": "", "line": 19, "file": "types.pbi" }
  },
  "modules": { }
}
```

### `meta.json`

Index freshness metadata used by `pindex check`:

```json
{
  "version": "0.1.0",
  "indexedAt": "2026-03-17T12:25:46Z",
  "projectHash": "fb68f535...",
  "fileCount": 3,
  "duration": "1ms"
}
```

## Supported File Types

| Extension | Type | Description |
|---|---|---|
| `.pb` | Source | Main PureBasic source files |
| `.pbi` | Include | Include/header files |
| `.pbf` | Form | Visual designer form files |
| `.pbp` | Project | PureBasic IDE project files (used for file discovery) |

## Project Structure

```
pindex/
├── src/                     # Go source (single package: main)
│   ├── main.go              # Entry point and command dispatcher
│   ├── cmd_setup.go         # setup command
│   ├── cmd_index.go         # index command
│   ├── cmd_check.go         # check command
│   ├── cmd_serve.go         # serve command (placeholder)
│   ├── parser.go            # Main parser
│   ├── parse_*.go           # Symbol-specific parsers
│   ├── scanner.go           # File discovery
│   ├── indexer.go           # Indexing orchestration
│   ├── project.go           # .pbp project file parsing
│   ├── deps.go              # Dependency graph
│   ├── meta.go              # Freshness tracking
│   ├── writer.go            # Atomic JSON output
│   ├── types.go             # Data structures
│   ├── version.go           # Version constant
│   └── *_test.go            # Tests
├── testdata/                # Test fixtures
├── dist/                    # Built binaries (gitignored)
├── docs/                    # Documentation
│   └── quick-start.md       # Quick start guide
├── Makefile                 # Build targets
├── build.sh                 # Unix build script
├── build.bat                # Windows build script
├── CLAUDE.md                # AI assistant instructions
├── LICENSE                  # MIT License
└── README.md                # This file
```

## Development

```bash
# Run all tests
cd src && go test -v ./...

# Test coverage
cd src && go test -cover ./...

# Lint
cd src && go vet ./...

# Build all platforms
make build

# Clean build artifacts
make clean
```

## Design Decisions

- **Case-insensitive matching** — PureBasic is case-insensitive, so `Procedure`, `PROCEDURE`, and `procedure` are all recognized
- **Line-based parser** — Uses a state machine rather than a full AST, trading completeness for simplicity and speed
- **All CompilerIf branches parsed** — Both platform branches are indexed so AI assistants see the complete picture
- **Colon splitting** — Statements separated by `:` are split, but `::` (module scope operator) is preserved
- **Atomic writes** — JSON files are written to a temp file first, then renamed, preventing corruption on failure

## License

[MIT](LICENSE)
