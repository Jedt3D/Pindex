# pindex Quick Start

Get your PureBasic project indexed for AI assistants in under 5 minutes.

## Prerequisites

- **Go 1.21+** installed ([download](https://go.dev/dl/))
- A PureBasic project with `.pb`, `.pbi`, or `.pbf` files

## 1. Install pindex

### Option A: Build from source

```bash
git clone https://github.com/purebasic/pindex.git
cd pindex/src
go build -o ../pindex .
```

Move the binary to a directory in your `PATH`:

```bash
# macOS / Linux
sudo mv pindex /usr/local/bin/

# Or add to your path
export PATH="$PATH:/path/to/pindex"
```

### Option B: Download a pre-built binary

Download the latest release for your platform from the [releases page](https://github.com/purebasic/pindex/releases) and place it in your `PATH`.

## 2. Set up your project

Navigate to your PureBasic project and run:

```bash
cd /path/to/your/project
pindex setup
```

This does three things:
1. Creates a `.pb_index/` directory for index files
2. Adds `.pb_index/` to your `.gitignore`
3. Runs an initial full index of your project

> **Tip:** If your project uses a `.pbp` project file, pindex will automatically discover all referenced source files. Otherwise, it recursively scans for `.pb`, `.pbi`, and `.pbf` files.

## 3. Verify the index

Check that your index was created successfully:

```bash
pindex check
```

You should see:

```
Index is fresh
```

## 4. Explore the output

Open the `.pb_index/` directory to see what was generated:

| File | Purpose |
|---|---|
| `codetree.json` | All symbols (procedures, structures, constants, etc.) organized by file |
| `manifest.json` | Project metadata, file list, and statistics |
| `dependencies.json` | Include relationships and module/interface mappings |
| `meta.json` | Index freshness data (timestamps, hashes) |

These JSON files give AI assistants a complete map of your codebase without needing to parse PureBasic themselves.

## 5. Keep the index up to date

After editing source files, update the index:

```bash
# Re-index a single changed file (fast)
pindex index . --file src/myfile.pb

# Or re-index the entire project
pindex index
```

You can check freshness at any time:

```bash
pindex check
```

> **Tip:** Add `pindex check` to your pre-commit hook or CI pipeline to ensure indexes stay current.

## What's next?

- Read the full [README](../README.md) for detailed command reference and configuration
- Browse the generated `.pb_index/codetree.json` to see how your code is mapped
- Point your AI assistant to `.pb_index/` so it can understand your project structure
