# pindex — AI-Friendly PureBasic Project Indexer

## Build & Test
```bash
cd src && go build -o ../dist/pindex .  # Build (or: make build for all platforms)
cd src && go test -v ./...           # Run all tests
cd src && go test -cover ./...       # Coverage
cd src && go vet ./...               # Lint
```

## Project Structure
- All Go source is in `src/` (single package `main`)
- Zero external dependencies (stdlib only)
- Test data in `testdata/`

## Key Design Decisions
- Case-insensitive keyword matching (PureBasic is case-insensitive)
- Line-based parser with state machine (not AST)
- Parse ALL CompilerIf branches (AI needs both platforms)
- Colon statement splitting but NOT `::` (module scope operator)
- Atomic JSON writes (temp + rename)
