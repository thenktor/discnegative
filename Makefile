NAME := $(shell basename $(shell go list -m))
SRCS := $(wildcard *.go) $(shell find backend ui res -type f) go.mod go.sum mygo.json
ICONS := res/appicon.png res/appicon-256.png

.DEFAULT_GOAL := build

BUILDINFO := codeberg.org/unixery/buildinfo

# Version information is derived from git and embedded in the binary.
ifeq ($(shell git rev-parse --is-inside-work-tree 2>/dev/null),true)
GIT_SHA := $(shell git rev-parse --short HEAD)
GIT_TAG := $(shell git describe --tags 2>/dev/null)
GIT_DIRTY := $(if $(strip $(shell git status --porcelain)),true,false)
else
GIT_SHA := n/a
GIT_TAG := n/a
GIT_DIRTY := n/a
endif
ifeq ($(strip $(GIT_TAG)),)
GIT_TAG := v0.0.0
endif
ifeq ($(GIT_DIRTY),true)
GIT_SHA := $(GIT_SHA)-dirty
endif

APP_VERSION := $(firstword $(subst -, ,$(patsubst v%,%,$(GIT_TAG))))
ifeq ($(strip $(APP_VERSION)),)
APP_VERSION := 0.0.0
endif
ifeq ($(APP_VERSION),n/a)
APP_VERSION := 0.0.0
endif

GO_LDFLAGS := -X '$(BUILDINFO).GitSha=$(GIT_SHA)' -X '$(BUILDINFO).GitTag=$(GIT_TAG)' -s -w
TAGS := mygo_nowebview
MACOS_APP := build/darwin-arm64/DiscNegative.app

# Rebuild when the commit or tag changes, without rebuilding for unrelated
# working-tree timestamp changes.
GIT_STATE := bin/.git-state
.PHONY: git-state
git-state:

$(GIT_STATE): git-state
	@mkdir -p bin
	@echo "$(GIT_SHA) $(GIT_TAG)" > $(GIT_STATE).tmp
	@if cmp -s $(GIT_STATE).tmp $(GIT_STATE) 2>/dev/null; then \
		rm -f $(GIT_STATE).tmp; \
	else \
		mv $(GIT_STATE).tmp $(GIT_STATE); \
	fi

.PHONY: print-version
print-version:
	@echo "$(APP_VERSION)"

.PHONY: build
build: bin/$(NAME)

bin/$(NAME): $(SRCS) $(ICONS) $(GIT_STATE)
	@mkdir -p bin/
	@echo "Building..."
	go build -trimpath -tags $(TAGS) -ldflags "$(GO_LDFLAGS)" -o bin/$(NAME)

.PHONY: dev
dev:
	CGO_ENABLED=1 GOFLAGS="$(GOFLAGS) -tags=$(TAGS)" go tool mygo dev

# MyGo defaults to CGO_ENABLED=0. DiscNegative still uses libmpv through
# cgo, so both development and packaged builds explicitly enable it.
$(MACOS_APP): $(SRCS) $(ICONS) $(GIT_STATE)
	@echo "Packaging for macOS (version $(APP_VERSION))..."
	@rm -rf build/darwin-arm64
	CGO_ENABLED=1 MACOSX_DEPLOYMENT_TARGET=13.0 GOFLAGS="$(GOFLAGS) -tags=$(TAGS)" MYGO_LDFLAGS="$(GO_LDFLAGS)" \
		go tool mygo build -platform darwin/arm64 -version "$(APP_VERSION)"
	@touch $(MACOS_APP)

.PHONY: package_macos
package_macos: $(MACOS_APP)

.PHONY: zip_macos
zip_macos: package/darwin/DiscNegative.zip

package/darwin/DiscNegative.zip: $(MACOS_APP)
	@mkdir -p package/darwin
	@rm -f package/darwin/DiscNegative.zip
	@cd build/darwin-arm64 && zip --symlinks -r $(CURDIR)/package/darwin/DiscNegative.zip DiscNegative.app/

.PHONY: package_linux
package_linux:
	@echo "Packaging for Linux/amd64 (version $(APP_VERSION))..."
	CGO_ENABLED=1 GOFLAGS="$(GOFLAGS) -tags=$(TAGS)" MYGO_LDFLAGS="$(GO_LDFLAGS)" \
		go tool mygo build -platform linux/amd64 -version "$(APP_VERSION)"

.PHONY: package_windows
package_windows:
	@echo "Packaging for Windows/amd64 (version $(APP_VERSION))..."
	CGO_ENABLED=1 GOFLAGS="$(GOFLAGS) -tags=$(TAGS)" MYGO_LDFLAGS="$(GO_LDFLAGS)" \
		go tool mygo build -platform windows/amd64 -version "$(APP_VERSION)"

.PHONY: test_linux
test_linux:
	CGO_ENABLED=1 go tool mygo vet .
	CGO_ENABLED=1 go test -tags $(TAGS) ./...

.PHONY: test_windows
test_windows:
	CGO_ENABLED=1 go tool mygo vet .
	CGO_ENABLED=1 go test -tags $(TAGS) ./...

.PHONY: bundledeps_macos_homebrew
bundledeps_macos_homebrew: $(MACOS_APP)
	dylibbundler -od -b -x $(MACOS_APP)/Contents/MacOS/DiscNegative -d $(MACOS_APP)/Contents/Frameworks/ -p @executable_path/../Frameworks/
	codesign --force --deep --preserve-metadata=entitlements,requirements,flags,runtime --sign - "$(MACOS_APP)"

.PHONY: bundledeps_macos_macports
bundledeps_macos_macports: $(MACOS_APP)
	dylibbundler -od -b -x $(MACOS_APP)/Contents/MacOS/DiscNegative -d $(MACOS_APP)/Contents/Frameworks/ -p @executable_path/../Frameworks/
	codesign --force --deep --preserve-metadata=entitlements,requirements,flags,runtime --sign - "$(MACOS_APP)"

res/appicon.png: res/appicon.svg
	magick -background none "res/appicon.svg[1024x1024]" -define png:compression-level=9 "res/appicon.png" 2>/dev/null

res/appicon-256.png: res/appicon.svg
	magick -background none "res/appicon.svg[1024x1024]" -define png:compression-level=9 "res/appicon-256.png" 2>/dev/null

.PHONY: lint
lint:
	golangci-lint run

.PHONY: clean
clean:
	go clean
	rm -rf bin/ build/ package/ .mygo/
	rm -rf DiscNegative.app DiscNegative.zip DiscNegative.tar.xz
