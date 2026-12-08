package main

import (
	"fmt"
	"os"
	"runtime"
	"syscall"
	"unsafe"
)

// Tests stub this. Tray uses the Windows Save As dialog.
var saveSBFile = windowsSaveSB

const (
	ofnExplorer        = 0x00080000
	ofnPathMustExist   = 0x00000800
	ofnOverwritePrompt = 0x00000002
	ofnNoChangeDir     = 0x00000008
	ofnHidereadonly    = 0x00000004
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
	title, err := syscall.UTF16PtrFromString("Save Streamer.bot import")
	if err != nil {
		return false, false, err
	}
	ext, err := syscall.UTF16PtrFromString("sb")
	if err != nil {
		return false, false, err
	}
	buf := make([]uint16, 32768)
	src, err := syscall.UTF16FromString(filename)
	if err != nil {
		return false, false, err
	}
	if len(src) >= len(buf) {
		return false, false, fmt.Errorf("name too long")
	}
	copy(buf, src)
	hwnd, _, _ := syscall.NewLazyDLL("user32.dll").NewProc("GetForegroundWindow").Call()
	var ofn openfilenameW
	ofn.lStructSize = uint32(unsafe.Sizeof(ofn))
	ofn.hwndOwner = hwnd
	ofn.lpstrFilter = &filter[0]
	ofn.nFilterIndex = 1
	ofn.lpstrFile = &buf[0]
	ofn.nMaxFile = uint32(len(buf))
	ofn.lpstrTitle = title
	ofn.lpstrDefExt = ext
	ofn.flags = ofnExplorer | ofnPathMustExist | ofnOverwritePrompt | ofnNoChangeDir | ofnHidereadonly
	r, _, _ := syscall.NewLazyDLL("comdlg32.dll").NewProc("GetSaveFileNameW").Call(uintptr(unsafe.Pointer(&ofn)))
	runtime.KeepAlive(filter)
	runtime.KeepAlive(buf)
	if r == 0 {
		extErr, _, _ := syscall.NewLazyDLL("comdlg32.dll").NewProc("CommDlgExtendedError").Call()
		if extErr == 0 {
			return false, true, nil
		}
		return false, false, fmt.Errorf("save as failed (%d)", extErr)
	}
	path := syscall.UTF16ToString(buf)
	if path == "" {
		return false, true, nil
	}
	st, statErr := os.Stat(path)
	if statErr == nil && st.IsDir() {
		return false, false, fmt.Errorf("not a file")
	}
	if err := os.WriteFile(path, []byte(body), 0644); err != nil {
		return false, false, err
	}
	return true, false, nil
}
