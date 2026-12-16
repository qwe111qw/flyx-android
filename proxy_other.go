//go:build !windows

package main

// SetSystemProxy is a no-op on non-Windows hosts.
func SetSystemProxy(enabled bool, port int) {}
