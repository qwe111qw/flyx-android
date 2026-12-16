package main

import (
	"fmt"
	"sync"
	"time"
)

var (
	logMu  sync.Mutex
	logBuf []string
)

func appendLog(line string) {
	logMu.Lock()
	defer logMu.Unlock()
	logBuf = append(logBuf, fmt.Sprintf("[%s] %s", time.Now().Format("15:04:05"), line))
	if len(logBuf) > 400 {
		logBuf = logBuf[len(logBuf)-400:]
	}
}
