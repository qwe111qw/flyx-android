//go:build windows

package main

import (
	"os"
	"golang.org/x/sys/windows/registry"
)

const runKey = `Software\Microsoft\Windows\CurrentVersion\Run`
const runName = "FlyxAggDesktop"

func IsAutostart() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.QUERY_VALUE)
	if err != nil { return false }
	defer k.Close()
	_, _, err = k.GetStringValue(runName)
	return err == nil
}

func SetAutostart(enable bool) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, runKey, registry.SET_VALUE)
	if err != nil { return err }
	defer k.Close()
	if enable {
		exe, err := os.Executable()
		if err != nil { return err }
		return k.SetStringValue(runName, `"`+exe+`"`)
	}
	_ = k.DeleteValue(runName)
	return nil
}
