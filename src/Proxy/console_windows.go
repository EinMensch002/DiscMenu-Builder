//go:build windows

package main

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

// setupConsole stellt das Fenster auf UTF-8 (Umlaute, Pfeile) und setzt den Fenstertitel.
func setupConsole() {
	k := windows.NewLazySystemDLL("kernel32.dll")
	k.NewProc("SetConsoleOutputCP").Call(65001)
	k.NewProc("SetConsoleCP").Call(65001)
	if t, err := windows.UTF16PtrFromString("DiscMenu-Proxy"); err == nil {
		k.NewProc("SetConsoleTitleW").Call(uintptr(unsafe.Pointer(t)))
	}
}
