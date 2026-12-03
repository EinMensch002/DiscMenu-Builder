//go:build !windows

package main

import "fmt"

// setupConsole setzt den Titel des Terminalfensters (Linux-Terminals verstehen diese Steuerfolge).
func setupConsole() { fmt.Print("\033]0;DiscMenu-Proxy\007") }
