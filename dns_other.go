//go:build !windows

package main

func dnsReport() string { return "DNS 检测仅在 Windows 可用" }
