package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// proxyClient returns an HTTP client that goes through the local mixed port.
func proxyClient() *http.Client {
	u, _ := url.Parse(fmt.Sprintf("http://127.0.0.1:%d", mixedP))
	return &http.Client{
		Timeout:   12 * time.Second,
		Transport: &http.Transport{Proxy: http.ProxyURL(u)},
	}
}

func checkExitIP() (string, error) {
	client := proxyClient()
	for _, endpoint := range []string{
		"https://api-ipv4.ip.sb/ip",
		"https://ipv4.icanhazip.com",
		"https://v4.ident.me",
	} {
		resp, err := client.Get(endpoint)
		if err != nil {
			continue
		}
		data, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		text := strings.TrimSpace(string(data))
		if text != "" && len(text) < 64 {
			return text, nil
		}
	}
	return "", fmt.Errorf("出口 IP 检测失败（代理未生效或节点不可用）")
}
