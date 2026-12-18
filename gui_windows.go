//go:build gui && windows

package main

import (
	"syscall"
	"unsafe"

	"github.com/jchv/go-webview2"
)

func newDesktopWindow(profileDir string) webview2.WebView {
	view := webview2.NewWithOptions(webview2.WebViewOptions{
		Debug:     false,
		DataPath:  profileDir,
		AutoFocus: true,
		WindowOptions: webview2.WindowOptions{
			Title:  "Infra AI Manager",
			Width:  1280,
			Height: 820,
			Center: true,
		},
	})
	if view != nil {
		view.SetSize(1280, 820, webview2.HintMin)
	}
	return view
}

func showDesktopError(message string) {
	user32 := syscall.NewLazyDLL("user32.dll")
	messageBox := user32.NewProc("MessageBoxW")
	text, _ := syscall.UTF16PtrFromString(message)
	title, _ := syscall.UTF16PtrFromString("Infra AI Manager")
	_, _, _ = messageBox.Call(0, uintptr(unsafe.Pointer(text)), uintptr(unsafe.Pointer(title)), 0x10|0x0)
}
