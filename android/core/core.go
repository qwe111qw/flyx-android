// Package core exposes the mihomo kernel to Android via gomobile.
package core

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/metacubex/mihomo/constant"
	"github.com/metacubex/mihomo/hub"
	"github.com/metacubex/mihomo/hub/executor"
	"gopkg.in/yaml.v3"
)

var (
	mu sync.Mutex
)

// Start parses a Clash/mihomo YAML config and starts the core. mihomo always
// listens on a local mixed port (127.0.0.1:7899) plus a local fake-ip DNS
// server (127.0.0.1:1053). If fd >= 0, fd is an Android VpnService TUN file
// descriptor (ownership transferred to Go); a tun2socks (gVisor netstack)
// layer is started on it and forwards all TCP/UDP packets to the local SOCKS
// port, with port-53 traffic hijacked to the local DNS server. When node is
// non-empty, all traffic is routed to that node (rule MATCH,node).
func Start(configYAML string, node string, fd int, home string) error {
	mu.Lock()
	defer mu.Unlock()
	if home != "" {
		_ = os.MkdirAll(home, 0o700)
		constant.SetHomeDir(home)
	}
	// Drop a previously started forwarding layer before rebuilding mihomo.
	stopTunLocked()
	cfg := transform(configYAML, node)
	if strings.TrimSpace(cfg) == "" {
		closeFD(fd)
		return fmt.Errorf("配置为空")
	}
	if err := hub.Parse([]byte(cfg)); err != nil {
		stopTunLocked()
		closeFD(fd)
		return err
	}
	if fd < 0 {
		return nil
	}
	if !waitTCP(socksAddr, 5*time.Second) {
		executor.Shutdown()
		closeFD(fd)
		return fmt.Errorf("mihomo 本地 SOCKS 未就绪 (%s)", socksAddr)
	}
	if !waitTCP(dnsAddr, 3*time.Second) {
		executor.Shutdown()
		closeFD(fd)
		return fmt.Errorf("mihomo 本地 DNS 未就绪 (%s)", dnsAddr)
	}
	if err := startTunLocked(fd, tunMTU, socksAddr, dnsAddr); err != nil {
		executor.Shutdown()
		return err
	}
	return nil
}

// ParseNodes returns the proxy names and types from a Clash YAML (JSON array).
func ParseNodes(configYAML string) string {
	var doc struct {
		Proxies []map[string]interface{} `yaml:"proxies"`
	}
	_ = yaml.Unmarshal([]byte(configYAML), &doc)
	type node struct {
		Name   string `json:"name"`
		Type   string `json:"type"`
		Server string `json:"server"`
		Port   int    `json:"port"`
	}
	out := make([]node, 0, len(doc.Proxies))
	for _, p := range doc.Proxies {
		n := node{Name: str(p["name"]), Type: str(p["type"]), Server: str(p["server"])}
		switch t := p["port"].(type) {
		case int:
			n.Port = t
		case float64:
			n.Port = int(t)
		}
		out = append(out, n)
	}
	b, _ := json.Marshal(out)
	return string(b)
}

func str(v interface{}) string {
	if v == nil {
		return ""
	}
	return fmt.Sprintf("%v", v)
}

// Stop shuts the forwarding layer and the core down.
func Stop() {
	mu.Lock()
	defer mu.Unlock()
	stopTunLocked()
	executor.Shutdown()
}

// Version returns the embedded mihomo version.
func Version() string { return constant.Version }

// transform overrides network keys and adds the fixed local listeners.
func transform(yaml string, node string) string {
	drop := map[string]bool{
		"rules": true, "proxy-groups": true, "rule-providers": true,
		"mixed-port": true, "port": true, "socks-port": true, "redir-port": true,
		"tproxy-port": true, "allow-lan": true, "bind-address": true, "mode": true,
		"log-level": true, "tun": true, "dns": true, "external-controller": true,
		"secret": true, "ipv6": true,
	}
	var out []string
	skipIndent := -1
	for _, line := range strings.Split(yaml, "\n") {
		indent := len(line) - len(strings.TrimLeft(line, " "))
		trimmed := strings.TrimSpace(line)
		if skipIndent >= 0 {
			if trimmed == "" || indent > skipIndent {
				continue
			}
			skipIndent = -1
		}
		if indent == 0 {
			if idx := strings.Index(trimmed, ":"); idx > 0 {
				if drop[strings.TrimSpace(trimmed[:idx])] {
					skipIndent = indent
					continue
				}
			}
		}
		out = append(out, line)
	}
	var b strings.Builder
	// tun2socks talks to this local SOCKS5 port; mihomo itself never opens a TUN.
	b.WriteString("mixed-port: 7899\nallow-lan: false\nbind-address: 127.0.0.1\nmode: rule\nlog-level: info\nipv6: false\nexternal-controller: 127.0.0.1:9090\ngeo-auto-update: false\n")
	if strings.TrimSpace(node) != "" {
		// 整条规则作为一个 YAML 双引号字符串，避免节点名里的空格/中文/标点被切分
		b.WriteString("rules:\n  - " + strconv.Quote("MATCH,"+strings.TrimSpace(node)) + "\n")
	}
	// DNS is served locally for tun2socks' port-53 hijack: fake-ip addresses are
	// mapped back to domains by mihomo for every SOCKS inbound connection.
	b.WriteString("dns:\n  enable: true\n  listen: 127.0.0.1:1053\n  ipv6: false\n  enhanced-mode: fake-ip\n  fake-ip-range: 198.18.0.1/16\n  default-nameserver:\n    - 223.5.5.5\n    - 119.29.29.29\n  nameserver:\n    - 223.5.5.5\n    - 119.29.29.29\n")
	b.WriteString(strings.Join(out, "\n"))
	return b.String()
}
