//go:build gui

package main

import (
	"embed"
	"io/fs"
)

//go:embed web/index.html web/i18n.js web/app.js web/styles.css
var webFiles embed.FS

//go:embed web/logo.png
var appLogo string

func loadWebAssets() (string, string, string, error) {
	assets, err := fs.Sub(webFiles, "web")
	if err != nil {
		return "", "", "", err
	}
	read := func(name string) (string, error) {
		content, err := fs.ReadFile(assets, name)
		return string(content), err
	}
	index, err := read("index.html")
	if err != nil {
		return "", "", "", err
	}
	javascript, err := read("app.js")
	if err != nil {
		return "", "", "", err
	}
	i18n, err := read("i18n.js")
	if err != nil {
		return "", "", "", err
	}
	javascript = i18n + "\n" + javascript
	stylesheet, err := read("styles.css")
	if err != nil {
		return "", "", "", err
	}
	return index, javascript, stylesheet, nil
}
