# Building DiscNegative from source

The user interface uses [MyGo](https://mygo.run/). This migration currently
targets **macOS**; packaging for the other previously supported systems has
not been ported yet.

## macOS prerequisites

- Go 1.27.3 or newer
- Xcode Command Line Tools (`xcode-select --install`)
- libmpv and its development headers
- a Subsonic/OpenSubsonic server for testing

With Homebrew:

```sh
brew install go mpv
```

With MacPorts:

```sh
sudo port install go mpv +libmpv
```

The MyGo CLI is pinned as a Go tool in `go.mod`; a separate Fyne or MyGo
installation is not needed. DiscNegative still uses libmpv through cgo, so
the Makefile sets `CGO_ENABLED=1` for MyGo builds.

## Build and run

```sh
make build       # writes bin/discnegative
make dev         # builds and runs a development app with MyGo's reload loop
```

A plain build without the Makefile also works:

```sh
CGO_ENABLED=1 go build -tags mygo_nowebview .
```

## Create a macOS app bundle

```sh
make package_macos
```

MyGo writes the app and disk image to `build/darwin-arm64/`. The app bundle
is `build/darwin-arm64/DiscNegative.app`. The version comes from `git
describe --tags`; `make print-version` prints the value used by the build.

The bundle initially uses the system libmpv. To copy the Homebrew or
MacPorts dependencies into the bundle and create a zip archive:

```sh
brew install dylibbundler # Homebrew only
make bundledeps_macos_homebrew
# or: make bundledeps_macos_macports
make zip_macos
```

The zip is written to `package/darwin/DiscNegative.zip`.

## Checks

```sh
go test ./...
go build ./...
make lint        # when golangci-lint is installed
```
