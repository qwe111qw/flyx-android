//go:build !windows

package main

func IsAutostart() bool          { return false }
func SetAutostart(enable bool) error { return nil }
