//go:build gui && windows

package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

type browseInfo struct {
	owner, root uintptr
	displayName *uint16
	title       *uint16
	flags       uint32
	callback    uintptr
	parameter   uintptr
	image       int32
}

type openFilename struct {
	size            uint32
	owner           uintptr
	instance        uintptr
	filter          *uint16
	customFilter    *uint16
	maxCustomFilter uint32
	filterIndex     uint32
	file            *uint16
	maxFile         uint32
	fileTitle       *uint16
	maxFileTitle    uint32
	initialDir      *uint16
	title           *uint16
	flags           uint32
	fileOffset      uint16
	fileExtension   uint16
	defaultExt      *uint16
	customData      uintptr
	hook            uintptr
	templateName    *uint16
	reserved        uintptr
	reservedWord    uint32
	flagsEx         uint32
}

// Called on the desktop UI thread. Dialogs return paths without reading selected files.
func chooseLocalPath(owner unsafe.Pointer, kind string) (string, error) {
	buffer := make([]uint16, 32768)
	if kind == "folder" {
		ole32 := syscall.NewLazyDLL("ole32.dll")
		result, _, _ := ole32.NewProc("OleInitialize").Call(0)
		if int32(result) < 0 {
			return "", fmt.Errorf("Folder picker initialization failed with 0x%x", result)
		}
		defer ole32.NewProc("OleUninitialize").Call()
		title, _ := syscall.UTF16PtrFromString(desktopMessage("Choose a folder"))
		info := browseInfo{owner: uintptr(owner), displayName: &buffer[0], title: title, flags: 0x1 | 0x40}
		shell32 := syscall.NewLazyDLL("shell32.dll")
		pidl, _, _ := shell32.NewProc("SHBrowseForFolderW").Call(uintptr(unsafe.Pointer(&info)))
		if pidl == 0 {
			return "", nil
		}
		defer ole32.NewProc("CoTaskMemFree").Call(pidl)
		ok, _, _ := shell32.NewProc("SHGetPathFromIDListEx").Call(pidl, uintptr(unsafe.Pointer(&buffer[0])), uintptr(len(buffer)), 0)
		if ok == 0 {
			return "", fmt.Errorf("Failed to read selected folder path")
		}
		return syscall.UTF16ToString(buffer), nil
	}
	title, _ := syscall.UTF16PtrFromString(desktopMessage("Choose a file"))
	info := openFilename{owner: uintptr(owner), file: &buffer[0], maxFile: uint32(len(buffer)), title: title, flags: 0x8 | 0x800 | 0x1000 | 0x80000 | 0x4}
	info.size = uint32(unsafe.Sizeof(info))
	comdlg32 := syscall.NewLazyDLL("comdlg32.dll")
	ok, _, _ := comdlg32.NewProc("GetOpenFileNameW").Call(uintptr(unsafe.Pointer(&info)))
	if ok == 0 {
		code, _, _ := comdlg32.NewProc("CommDlgExtendedError").Call()
		if code != 0 {
			return "", fmt.Errorf("File selection failed with 0x%x", code)
		}
		return "", nil
	}
	return syscall.UTF16ToString(buffer), nil
}
