package main

import (
	"os"
	"runtime"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/mem"
	"github.com/shirou/gopsutil/v3/process"
)

type SysInfo struct {
	CPUPercent float64 `json:"cpuPercent"`
	MemPercent float64 `json:"memPercent"`
	MemUsedMB  float64 `json:"memUsedMB"`
	MemTotalMB float64 `json:"memTotalMB"`
	ProcMemMB  float64 `json:"procMemMB"`
	Goroutines int     `json:"goroutines"`
}

func sysInfo() SysInfo {
	info := SysInfo{Goroutines: runtime.NumGoroutine()}
	if p, err := cpu.Percent(0, false); err == nil && len(p) > 0 {
		info.CPUPercent = p[0]
	}
	if vm, err := mem.VirtualMemory(); err == nil {
		info.MemPercent = vm.UsedPercent
		info.MemUsedMB = float64(vm.Used) / 1048576
		info.MemTotalMB = float64(vm.Total) / 1048576
	}
	if proc, err := process.NewProcess(int32(os.Getpid())); err == nil {
		if mi, err := proc.MemoryInfo(); err == nil {
			info.ProcMemMB = float64(mi.RSS) / 1048576
		}
	}
	return info
}
