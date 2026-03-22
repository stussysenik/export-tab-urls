BINARY_NAME := export-tab-urls
VERSION     := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS     := -s -w -X main.version=$(VERSION)

.PHONY: build build-all test vet clean install uninstall ext-chrome ext-firefox

## Build

build:
	go build -ldflags "$(LDFLAGS)" -o bin/$(BINARY_NAME) .

build-darwin-arm64:
	GOOS=darwin GOARCH=arm64 go build -ldflags "$(LDFLAGS)" -o bin/$(BINARY_NAME)-darwin-arm64 .

build-darwin-amd64:
	GOOS=darwin GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o bin/$(BINARY_NAME)-darwin-amd64 .

build-linux-amd64:
	GOOS=linux GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o bin/$(BINARY_NAME)-linux-amd64 .

build-windows-amd64:
	GOOS=windows GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o bin/$(BINARY_NAME)-windows-amd64.exe .

build-all: build-darwin-arm64 build-darwin-amd64 build-linux-amd64 build-windows-amd64

## Quality

test:
	go test ./... -v -race

vet:
	go vet ./...

## Extension packaging

ext-chrome:
	mkdir -p dist/chrome
	cp extension/manifest.json extension/background.js extension/popup.html extension/popup.js dist/chrome/
	[ -f extension/popup.css ] && cp extension/popup.css dist/chrome/ || true
	cp -r extension/icons dist/chrome/ 2>/dev/null || true
	cd dist/chrome && zip -r ../$(BINARY_NAME)-chrome.zip .

ext-firefox:
	mkdir -p dist/firefox
	command -v jq >/dev/null && jq -s '.[0] * .[1]' extension/manifest.json extension/manifest.firefox.json > dist/firefox/manifest.json || cp extension/manifest.firefox.json dist/firefox/manifest.json
	cp extension/background.js extension/popup.html extension/popup.js dist/firefox/
	[ -f extension/popup.css ] && cp extension/popup.css dist/firefox/ || true
	cp -r extension/icons dist/firefox/ 2>/dev/null || true
	cd dist/firefox && zip -r ../$(BINARY_NAME)-firefox.zip .

## Install/Uninstall native messaging host

install: build
	./bin/$(BINARY_NAME) install --browser all

uninstall:
	./bin/$(BINARY_NAME) uninstall --browser all

## Release

release: build-all ext-chrome ext-firefox
	@echo "Release artifacts in dist/ and bin/"

## Clean

clean:
	rm -rf bin/ dist/
