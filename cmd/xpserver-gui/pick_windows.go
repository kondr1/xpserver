package main

import (
	"runtime"
	"syscall"
	"unsafe"
)

var (
	shell32 = syscall.NewLazyDLL("shell32.dll")
	ole32   = syscall.NewLazyDLL("ole32.dll")
	user32  = syscall.NewLazyDLL("user32.dll")
	kernel  = syscall.NewLazyDLL("kernel32.dll")

	browseForFolder   = shell32.NewProc("SHBrowseForFolderW")
	pathFromIDList    = shell32.NewProc("SHGetPathFromIDListW")
	oleInitialize     = ole32.NewProc("OleInitialize")
	oleUninitialize   = ole32.NewProc("OleUninitialize")
	coTaskMemFree     = ole32.NewProc("CoTaskMemFree")
	foregroundWindow  = user32.NewProc("GetForegroundWindow")
	uiLanguages       = kernel.NewProc("GetUserPreferredUILanguages")
	bifReturnOnlyDirs = uint32(0x1)
	bifNewDialogStyle = uint32(0x40)
)

type browseInfo struct {
	owner       uintptr
	root        uintptr
	displayName *uint16
	title       *uint16
	flags       uint32
	callback    uintptr
	param       uintptr
	image       int32
}

// pickFolder shows the system folder dialog; it returns "" when cancelled.
func pickFolder(title string) string {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if hr, _, _ := oleInitialize.Call(0); int32(hr) >= 0 {
		defer oleUninitialize.Call()
	}
	var buf [syscall.MAX_PATH]uint16
	caption, _ := syscall.UTF16PtrFromString(title)
	bi := browseInfo{displayName: &buf[0], title: caption, flags: bifReturnOnlyDirs | bifNewDialogStyle}
	bi.owner, _, _ = foregroundWindow.Call()
	id, _, _ := browseForFolder.Call(uintptr(unsafe.Pointer(&bi)))
	if id == 0 {
		return ""
	}
	defer coTaskMemFree.Call(id)
	if ok, _, _ := pathFromIDList.Call(id, uintptr(unsafe.Pointer(&buf[0]))); ok == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf[:])
}

// systemLocale returns the preferred display language, such as "uz-Latn-UZ".
func systemLocale() string {
	const muiLanguageName = 0x8
	var count uint32
	var buf [256]uint16 // NUL separated names, the preferred one first
	size := uint32(len(buf))
	ok, _, _ := uiLanguages.Call(muiLanguageName, uintptr(unsafe.Pointer(&count)), uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size)))
	if ok == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf[:])
}
