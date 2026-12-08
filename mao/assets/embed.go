package assets

import "embed"

//go:embed all:*
var StaticFs embed.FS
