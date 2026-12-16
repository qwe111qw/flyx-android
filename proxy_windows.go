//go:build windows

package main

import (
	"fmt"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const (
	internetOptionSettingsChanged = 39
	internetOptionRefresh         = 37
)

var wininet = windows.NewLazySystemDLL("wininet.dll")
var internetSetOptionProc = wininet.NewProc("InternetSetOptionW")

// SetSystemProxy toggles the current-user WinINET proxy used by browsers.
func SetSystemProxy(enabled bool, port int) {
	key, _, err := registry.CreateKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Internet Settings`, registry.SET_VALUE)
	if err != nil {
		return
	}
	defer key.Close()
	if enabled {
		_ = key.SetDWordValue("ProxyEnable", 1)
		_ = key.SetStringValue("ProxyServer", fmt.Sprintf("127.0.0.1:%d", port))
		_ = key.SetStringValue("ProxyOverride", "localhost;127.*;<local>")
	} else {
		_ = key.SetDWordValue("ProxyEnable", 0)
	}
	internetSetOptionProc.Call(internetOptionSettingsChanged, 0, 0, 0)
	internetSetOptionProc.Call(internetOptionRefresh, 0, 0, 0)
}
