package webui

import (
	"embed"
	"io/fs"
)

//go:embed index.html icon.svg
var assets embed.FS

func Files() fs.FS { return assets }

func Asset(name string) ([]byte, error) { return assets.ReadFile(name) }
