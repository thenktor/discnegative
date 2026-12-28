# Building DiscNegative from source

The user interface uses [MyGo](https://mygo.run/). Packaging is configured for
**macOS, Linux and Windows**. Every platform still needs its own native build
and runtime validation.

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

The `version` in `mygo.json` is only the placeholder `0.0.0`. Make targets
override it with the version derived from `git describe --tags`. A direct
`go tool mygo build` without `-version` therefore packages the placeholder
and must not be used for releases.

## Linux prerequisites

Use Go 1.27.3 or newer and a Linux distribution with GTK 4.14 or newer. On
Debian/Ubuntu, install the native build dependencies with:

```sh
sudo apt update
sudo apt install libmpv-dev libgtk-4-dev rpm xvfb xauth
```

Run the tests and create the Linux packages on a native Linux machine:

```sh
xvfb-run -a make test_linux
make package_linux
```

MyGo writes the executable, desktop files, install archive, Debian package,
RPM package and PKGBUILD to `build/linux-amd64/`. The package metadata names
`libmpv2` on Debian, `mpv-libs` on RPM-based systems and `mpv` on Arch Linux.
Other distributions can use the install archive and install libmpv with their
own package names.

Linux, macOS and Windows use MyGo `NowPlaying` for desktop media integration.
The MyGo API does not expose the legacy lyrics, rating, shuffle, loop and
volume-set properties on Linux. FreeBSD and NetBSD are not supported by MyGo.

## Windows prerequisites

Use Go 1.27.3 or newer and MSYS2 with the UCRT64 toolchain. In the UCRT64
shell, install the compiler, MPV and Make:

```sh
pacman -S mingw-w64-ucrt-x86_64-gcc mingw-w64-ucrt-x86_64-mpv make
```

Then run the tests and create the Windows executable and NSIS installer:

```sh
export CC=x86_64-w64-mingw32-gcc
export C_INCLUDE_PATH=/ucrt64/include
export LIBRARY_PATH=/ucrt64/lib
export PATH="/ucrt64/bin:$PATH"
make test_windows
make package_windows
```

MyGo writes the application and installer to `build/windows-amd64/`. NSIS is
downloaded on first use when it is not already installed. Builds are unsigned
unless a certificate or signing command is configured in `mygo.json`; unsigned
installers can trigger a SmartScreen warning.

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

Run `make test_linux` and `make test_windows` natively on their respective
systems as well; a macOS build does not validate those platforms.
