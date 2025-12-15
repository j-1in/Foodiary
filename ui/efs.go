package ui

import (
	"embed"
)

// Special comment directive to tell Go to store the files from ui/static folder
// in an embedded filesystem referenced by global variable `Files`
//
//go:embed "static" "html"
var Files embed.FS
