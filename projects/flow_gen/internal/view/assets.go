package view

import "embed"

//go:embed assets/app.css templates/*.html
var assetFS embed.FS
