module github.com/thenktor/discnegative

go 1.27.3

require (
	codeberg.org/unixery/buildinfo v0.3.1
	github.com/20after4/configdir v0.1.1
	github.com/Microsoft/go-winio v0.6.2
	github.com/boxes-ltd/imaging v1.7.5
	github.com/cenkalti/dominantcolor v1.0.3
	github.com/charlievieth/strcase v0.0.6
	github.com/deluan/sanitize v0.0.0-20241120162836-fdfd8fdfaa55
	github.com/egoist/mygo v1.0.0-beta.14
	github.com/godbus/dbus/v5 v5.2.2
	github.com/google/uuid v1.6.0
	github.com/pelletier/go-toml/v2 v2.4.2
	github.com/quarckster/go-mpris-server v1.2.0
	github.com/supersonic-app/go-mpv v0.1.1-0.20250822102843-7a8cde5f5449
	github.com/supersonic-app/go-subsonic v0.0.0-20260416152144-7a5f505a273c
	github.com/zalando/go-keyring v0.2.8
	golang.org/x/term v0.46.0
	golang.org/x/text v0.43.0
)

require (
	github.com/ProtonMail/go-crypto v1.4.1 // indirect
	github.com/cloudflare/circl v1.6.2 // indirect
	github.com/danieljoos/wincred v1.2.3 // indirect
	github.com/ebitengine/purego v0.11.1 // indirect
	github.com/go-text/typesetting v0.3.5 // indirect
	github.com/klauspost/compress v1.18.6 // indirect
	github.com/ulikunitz/xz v0.5.15 // indirect
	go.digitalxero.dev/rpm v0.3.4 // indirect
	golang.org/x/crypto v0.57.0 // indirect
	golang.org/x/image v0.46.0 // indirect
	golang.org/x/net v0.59.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
)

replace github.com/supersonic-app/go-mpv => github.com/thenktor/go-mpv v0.0.0-20261118081215-ed332d8df613

tool github.com/egoist/mygo/cmd/mygo
