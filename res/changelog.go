package res

import _ "embed"

// Changelog is shown by the What's New dialog after an app update.
//
//go:embed changelog.md
var Changelog string
