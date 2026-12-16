// Package core exposes the mihomo kernel to Android via gomobile.
package core

import (
	"fmt"
	"os"
	"strings"
	"sync"

	"github.com/metacubex/mihomo/constant"
	"github.com/metacubex/mihomo/hub"
	"github.com/metacubex/mihomo/hub/executor"
)

var (
	mu sync.Mutex
)

// Start parses a Clash/mihomo YAML config and starts the core. If fd >= 0 the
// TUN inbound uses that file descriptor (from Android VpnService).
func Start(configYAML string, fd int, home string) error {
	mu.Lock()
	defer mu.Unlock()
	if home != "" {
		_ = os.MkdirAll(home, 0o700)
		constant.SetHomeDir(home)
	}
	cfg := transform(configYAML, fd)
	if strings.TrimSpace(cfg) == "" {
		return fmt.Errorf("配置为空")
	}
	return hub.Parse([]byte(cfg))
}

// Stop shuts the core down.
func Stop() { executor.Shutdown() }

// Version returns the embedded mihomo version.
func Version() string { return constant.Version }

// transform overrides network keys and injects the TUN file descriptor.
func transform(yaml string, fd int) string {
	drop := map[string]bool{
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
	b.WriteString("mixed-port: 7899\nallow-lan: false\nbind-address: 127.0.0.1\nmode: global\nlog-level: info\nipv6: false\nexternal-controller: 127.0.0.1:9090\n")
	if fd >= 0 {
		fmt.Fprintf(&b, "tun:\n  enable: true\n  stack: gvisor\n  auto-route: false\n  auto-detect-interface: false\n  file-descriptor: %d\n  dns-hijack:\n    - any:53\n", fd)
	}
	b.WriteString(strings.Join(out, "\n"))
	return b.String()
}
