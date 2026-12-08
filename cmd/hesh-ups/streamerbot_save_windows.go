package main

import (
	"os"
	"syscall"
	"unsafe"
)

// Tests stub this. Tray uses the Windows Save As dialog.
var saveSBFile = windowsSaveSB

const (
	ofnExplorer         = 0x00080000
	ofnPathMustExist    = 0x00000800
	ofnOverwritePrompt  = 0x00000002
	ofnNoChangeDir      = 0x00000008
	ofnHidereadonly     = 0x00000004
)

type openfilenameW struct {
	lStructSize       uint32
	hwndOwner         uintptr
	hInstance         uintptr
	lpstrFilter       *uint16
	lpstrCustomFilter *uint16
	nMaxCustFilter    uint32
	nFilterIndex      uint32
	lpstrFile         *uint16
	nMaxFile          uint32
	lpstrFileTitle    *uint16
	nMaxFileTitle     uint32
	lpstrInitialDir   *uint16
	lpstrTitle        *uint16
	flags             uint32
	nFileOffset       uint16
	nFileExtension    uint16
	lpstrDefExt       *uint16
	lCustData         uintptr
	lpfnHook          uintptr
	lpTemplateName    *uint16
	pvReserved        uintptr
	dwReserved        uint32
	flagsEx           uint32
}

func windowsSaveSB(filename, body string) (ok, cancelled bool, err error) {
	a, err := syscall.UTF16FromString("Streamer.bot import (*.sb)")
	if err != nil {
		return false, false, err
	}
	b, err := syscall.UTF16FromString("*.sb")
	if err != nil {
		return false, false, err
	}
	filter := append(append(a, b...), 0)
	filterPtr := &filter[0]
	title, err := syscall.UTF16PtrFromString("Save Streamer.bot import")
	if err != nil {
		return false, false, err
	}
	ext, err := syscall.UTF16PtrFromString("sb")
	if err != nil {
		return false, false, err
	}
	buf := make([]uint16, 1024)
	src, err := syscall.UTF16FromString(filename)
	if err != nil {
		return false, false, err
	}
	copy(buf, src)
	var ofn openfilenameW
	ofn.lStructSize = uint32(unsafe.Sizeof(ofn))
	ofn.lpstrFilter = filterPtr
	ofn.nFilterIndex = 1
	ofn.lpstrFile = &buf[0]
	ofn.nMaxFile = uint32(len(buf))
	ofn.lpstrTitle = title
	ofn.lpstrDefExt = ext
	ofn.flags = ofnExplorer | ofnPathMustExist | ofnOverwritePrompt | ofnNoChangeDir | ofnHidereadonly
	r, _, callErr := syscall.NewLazyDLL("comdlg32.dll").NewProc("GetSaveFileNameW").Call(uintptr(unsafe.Pointer(&ofn)))
	if r == 0 {
		// Cancel is not a Windows error. Other failures still look like cancel here.
		_ = callErr
		return false, true, nil
	}
	path := syscall.UTF16ToString(buf)
	if path == "" {
		return false, true, nil
	}
	if err := os.WriteFile(path, []byte(body), 0644); err != nil {
		return false, false, err
	}
	return true, false, nil
}
