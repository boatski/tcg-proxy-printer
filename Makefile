BIN     := tcg-proxy-printer
PKG     := ./cmd/tcg-proxy-printer
VERSION ?= dev
LDFLAGS := -s -w -X main.version=$(VERSION)
export CGO_ENABLED := 0 # static binaries on every platform

.PHONY: build test vet fmt build-all clean

build:
	go build -ldflags '$(LDFLAGS)' -o bin/$(BIN) $(PKG)

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -w .

build-all:
	GOOS=darwin  GOARCH=amd64 go build -ldflags '$(LDFLAGS)' -o dist/$(BIN)-darwin-amd64  $(PKG)
	GOOS=darwin  GOARCH=arm64 go build -ldflags '$(LDFLAGS)' -o dist/$(BIN)-darwin-arm64  $(PKG)
	GOOS=windows GOARCH=amd64 go build -ldflags '$(LDFLAGS)' -o dist/$(BIN)-windows-amd64.exe $(PKG)
	GOOS=linux   GOARCH=amd64 go build -ldflags '$(LDFLAGS)' -o dist/$(BIN)-linux-amd64   $(PKG)
	GOOS=linux   GOARCH=arm64 go build -ldflags '$(LDFLAGS)' -o dist/$(BIN)-linux-arm64   $(PKG)

clean:
	rm -rf bin dist