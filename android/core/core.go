// Package core exposes the mihomo kernel to Android via gomobile.
package core

import (
	"encoding/json"
	"strconv"
	"strings"
	"sync"
	"os"
	"fmt"

	"github.com/metacubex/mihomo/constant"
	"github.com/metacubex/mihomo/hub"
	"github.com/metacubex/mihomo/hub/executor"
	"gopkg.in/yaml.v3"
)

var (
	mu sync.Mutex
)

// Start parses a Clash/mihomo YAML config and starts the core. If fd >= 0 the
// TUN inbound uses that file descriptor (from Android VpnService). When node is
// non-empty, all traffic is routed to that node (rule MATCH,node).
func Start(configYAML string, node string, fd int, home string) error {
	mu.Lock()
	defer mu.Unlock()
	if home != "" {
		_ = os.MkdirAll(home, 0o700)
		constant.SetHomeDir(home)
	}
	cfg := transform(configYAML, node, fd)
	if strings.TrimSpace(cfg) == "" {
		return fmt.Errorf("配置为空")
	}
	return hub.Parse([]byte(cfg))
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

// Stop shuts the core down.
func Stop() { executor.Shutdown() }

// Version returns the embedded mihomo version.
func Version() string { return constant.Version }

// transform overrides network keys and injects the TUN file descriptor.
func transform(yaml string, node string, fd int) string {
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
	b.WriteString("mixed-port: 7899\nallow-lan: false\nbind-address: 127.0.0.1\nmode: rule\nlog-level: info\nipv6: false\nexternal-controller: 127.0.0.1:9090\ngeo-auto-update: false\n")
	if strings.TrimSpace(node) != "" {
		// 整条规则作为一个 YAML 双引号字符串，避免节点名里的空格/中文/标点被切分
		b.WriteString("rules:\n  - " + strconv.Quote("MATCH,"+strings.TrimSpace(node)) + "\n")
	}
	if fd >= 0 {
		fmt.Fprintf(&b, "tun:\n  enable: true\n  stack: gvisor\n  auto-route: false\n  auto-detect-interface: false\n  strict-route: false\n  inet4-address:\n    - 10.0.0.2/32\n  mtu: 9000\n  file-descriptor: %d\n  dns-hijack:\n    - any:53\n", fd)
	}
	b.WriteString("dns:\n  enable: true\n  ipv6: false\n  enhanced-mode: fake-ip\n  fake-ip-range: 198.18.0.1/16\n  default-nameserver:\n    - 223.5.5.5\n    - 119.29.29.29\n  nameserver:\n    - 223.5.5.5\n    - 119.29.29.29\n")
	b.WriteString(strings.Join(out, "\n"))
	return b.String()
}
