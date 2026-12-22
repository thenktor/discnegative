package res

import _ "embed"

// AppIconPNG is used by MyGo for the window, Dock and tray icon.
//
//go:embed appicon-256.png
var AppIconPNG []byte

// AppIcon1024PNG is the source icon used when packaging a macOS app bundle.
//
//go:embed appicon.png
var AppIcon1024PNG []byte

// License texts shown in the About dialog.
//
//go:embed LICENSE
var GPLLicense string

//go:embed licenses/BSDLICENSE
var BSDLicense string

//go:embed licenses/MITLICENSE
var MITLicense string
