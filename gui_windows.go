//go:build windows

package main

import (
	"os"
	"os/exec"

	webview2 "github.com/jchv/go-webview2"
)

func runGUI() {
	// 禁用 WebView2 的 GPU 加速，界面统一走 CPU 软件渲染，避免占用显卡与 GPU 进程。
	_ = os.Setenv("WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS",
		"--disable-gpu --disable-gpu-compositing --disable-accelerated-2d-canvas --disable-features=CalculateNativeWinOcclusion")
	w := webview2.NewWithOptions(webview2.WebViewOptions{
		Debug:     false,
		AutoFocus: true,
		WindowOptions: webview2.WindowOptions{
			Title:  "FlyxAgg Desktop",
			Width:  1180,
			Height: 760,
			Center: true,
		},
	})
	if w == nil {
		// WebView2 不可用时退回系统浏览器打开控制面板
		_ = exec.Command("rundll32", "url.dll,FileProtocolHandler", webURL).Start()
		return
	}
	defer w.Destroy()
	w.Navigate(webURL)
	w.Run()
}
