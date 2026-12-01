.PHONY: run test lint build build-all site

GOFLAGS_BUILD = -trimpath -ldflags="-s -w"

run:
	go run ./cmd/api

test:
	go test ./...

lint:
	go vet ./...
	@test -z "$$(gofmt -l .)" || (echo "gofmt needed:"; gofmt -l .; exit 1)

build:
	go build $(GOFLAGS_BUILD) -o bin/api ./cmd/api

# Cross-compile for all platforms (pure Go sqlite, so CGO is not needed)
build-all:
	CGO_ENABLED=0 GOOS=darwin  GOARCH=arm64 go build $(GOFLAGS_BUILD) -o bin/api-darwin-arm64 ./cmd/api
	CGO_ENABLED=0 GOOS=darwin  GOARCH=amd64 go build $(GOFLAGS_BUILD) -o bin/api-darwin-amd64 ./cmd/api
	CGO_ENABLED=0 GOOS=linux   GOARCH=amd64 go build $(GOFLAGS_BUILD) -o bin/api-linux-amd64 ./cmd/api
	CGO_ENABLED=0 GOOS=linux   GOARCH=arm64 go build $(GOFLAGS_BUILD) -o bin/api-linux-arm64 ./cmd/api
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build $(GOFLAGS_BUILD) -o bin/api-windows-amd64.exe ./cmd/api
	CGO_ENABLED=0 GOOS=windows GOARCH=arm64 go build $(GOFLAGS_BUILD) -o bin/api-windows-arm64.exe ./cmd/api

# Build the download site and zip it to home-garden-site.zip (cross-compiles all platforms)
site:
	./site/build.sh
