//go:build gui

package main

import (
	"embed"
	"io/fs"
)

//go:embed web/*
var webFiles embed.FS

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
	stylesheet, err := read("styles.css")
	if err != nil {
		return "", "", "", err
	}
	return index, javascript, stylesheet, nil
}
