//go:build !windows

package main

import "os"

func runGUI() {
	// GUI only exists on Windows; fall back to the web panel.
	println("non-Windows build: use -nogui and open the web panel")
	os.Exit(1)
}
