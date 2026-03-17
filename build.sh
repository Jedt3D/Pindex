#!/bin/bash
set -e

cd "$(dirname "$0")/src"

VERSION=$(grep 'Version =' version.go | sed 's/.*"\(.*\)"/\1/')
echo "Building pindex v${VERSION}..."

# Run tests first
echo "Running tests..."
go test ./...

# Cross-compile for all platforms
mkdir -p ../dist
echo "Building cross-platform binaries..."

GOOS=darwin  GOARCH=arm64 go build -o ../dist/pindex-darwin-arm64 .
GOOS=darwin  GOARCH=amd64 go build -o ../dist/pindex-darwin-amd64 .
GOOS=linux   GOARCH=amd64 go build -o ../dist/pindex-linux-amd64 .
GOOS=linux   GOARCH=arm64 go build -o ../dist/pindex-linux-arm64 .
GOOS=windows GOARCH=amd64 go build -o ../dist/pindex-windows-amd64.exe .
GOOS=windows GOARCH=arm64 go build -o ../dist/pindex-windows-arm64.exe .

echo "Build complete: pindex v${VERSION}"
ls -lh ../dist/
