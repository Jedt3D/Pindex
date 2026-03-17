.PHONY: build test clean lint

build:
	@mkdir -p dist
	cd src && GOOS=darwin  GOARCH=arm64 go build -o ../dist/pindex-darwin-arm64 .
	cd src && GOOS=darwin  GOARCH=amd64 go build -o ../dist/pindex-darwin-amd64 .
	cd src && GOOS=linux   GOARCH=amd64 go build -o ../dist/pindex-linux-amd64 .
	cd src && GOOS=linux   GOARCH=arm64 go build -o ../dist/pindex-linux-arm64 .
	cd src && GOOS=windows GOARCH=amd64 go build -o ../dist/pindex-windows-amd64.exe .
	cd src && GOOS=windows GOARCH=arm64 go build -o ../dist/pindex-windows-arm64.exe .
	@ls -lh dist/

test:
	cd src && go test -v ./...

cover:
	cd src && go test -coverprofile=coverage.out ./... && go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: src/coverage.html"

lint:
	cd src && go vet ./...

clean:
	rm -rf dist
	rm -f src/coverage.out src/coverage.html
