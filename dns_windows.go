//go:build windows

package main

import (
	"os/exec"
	"regexp"
	"strings"
)

var ipRe = regexp.MustCompile(`^(?:\d{1,3}\.){3}\d{1,3}$`)

// systemDNS lists the DNS servers configured on Windows adapters (IPv4 only).
func systemDNS() []string {
	out, err := exec.Command("ipconfig", "/all").Output()
	if err != nil {
		return nil
	}
	var lines []string
	for _, l := range strings.Split(string(out), "\n") {
		lines = append(lines, strings.TrimRight(l, "\r"))
	}
	seen := map[string]bool{}
	var servers []string
	for i := 0; i < len(lines); i++ {
		low := strings.ToLower(lines[i])
		if !(strings.Contains(low, "dns 服务器") || strings.Contains(low, "dns servers") || strings.Contains(low, "dns服务器")) {
			continue
		}
		// take the value after the colon on the same line, plus following indented IP lines
		collect := func(line string) {
			idx := strings.LastIndex(line, ":")
			if idx < 0 {
				idx = strings.LastIndex(line, "：")
			}
			if idx >= 0 {
				ip := strings.TrimSpace(line[idx+1:])
				if strings.Contains(ip, "%") {
					ip = ip[:strings.Index(ip, "%")]
				}
				if ipRe.MatchString(ip) && !seen[ip] {
					seen[ip] = true
					servers = append(servers, ip)
				}
			}
		}
		collect(lines[i])
		for j := i + 1; j < len(lines); j++ {
			l := lines[j]
			if strings.TrimSpace(l) == "" {
				break
			}
			lowJ := strings.ToLower(l)
			if strings.Contains(lowJ, "掩码") || strings.Contains(lowJ, "mask") ||
				strings.Contains(lowJ, "网关") || strings.Contains(lowJ, "gateway") {
				break
			}
			if !(strings.HasPrefix(l, " ") || strings.HasPrefix(l, "\t")) {
				break
			}
			candidate := strings.TrimSpace(strings.TrimLeft(l, " \t"))
			candidate = strings.TrimRight(candidate, ". ")
			if strings.Contains(candidate, "%") {
				candidate = candidate[:strings.Index(candidate, "%")]
			}
			if ipRe.MatchString(candidate) && !seen[candidate] {
				seen[candidate] = true
				servers = append(servers, candidate)
			} else {
				break
			}
		}
	}
	return servers
}

func dnsReport() string {
	servers := systemDNS()
	if len(servers) == 0 {
		return "未读取到系统 DNS 配置"
	}
	msg := "系统 DNS：" + strings.Join(servers, ", ")
	for _, s := range servers {
		if strings.HasPrefix(s, "172.") || strings.HasPrefix(s, "192.168.") || strings.HasPrefix(s, "10.") {
			msg += "（内网/运营商 DNS，建议使用 DoH 或 TUN 模式）"
			break
		}
	}
	return msg
}
