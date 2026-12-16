// FlyxAgg Desktop (Windows): mihomo core + local web control panel.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"

	"github.com/metacubex/mihomo/constant"
	"github.com/metacubex/mihomo/hub"
	"github.com/metacubex/mihomo/hub/executor"
)

var (
	mu          sync.Mutex
	running     bool
	connected   bool
	currentYAML string
	rawYAML     string
	subURL      string
	mixedP      = 7899
	ctrlAddr    = "127.0.0.1:9090"
	kernelName  = "sing-box"
	modeName    = "global"
)

// transform overrides top-level network keys in a Clash YAML while keeping proxies/rules.
func transform(yaml string, mixed int) string {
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
				key := strings.TrimSpace(trimmed[:idx])
				if drop[key] {
					skipIndent = indent
					continue
				}
			}
		}
		out = append(out, line)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "mixed-port: %d\nallow-lan: false\nbind-address: 127.0.0.1\nmode: %s\nlog-level: info\nipv6: false\nexternal-controller: %s\n", mixed, modeName, ctrlAddr)
	b.WriteString("dns:\n  enable: true\n  ipv6: false\n  nameserver:\n    - 223.5.5.5\n    - 119.29.29.29\n  fallback:\n    - 8.8.8.8\n\n")
	b.WriteString(strings.Join(out, "\n"))
	return b.String()
}

func startWithYAML(yaml string) error {
	mu.Lock()
	kernel := kernelName
	mode := modeName
	mu.Unlock()
	if kernel == "sing-box" {
		stop()
		if err := startSingbox(yaml); err != nil {
			return err
		}
		mu.Lock()
		running = true
		currentYAML = yaml
		mu.Unlock()
		return nil
	}
	mu.Lock()
	defer mu.Unlock()
	if running {
		executor.Shutdown()
		running = false
	}
	home, _ := os.UserConfigDir()
	home = home + string(os.PathSeparator) + "flyxwin"
	_ = os.MkdirAll(home, 0o755)
	constant.SetHomeDir(home)
	_ = mode
	rc := currentRules()
	isYAML := !strings.Contains(yaml, `"outbounds"`)
	chains := parseChains(rc.Chains)
	mappings := rc.domainMappings()
	customNodes, _ := parseNodeLines(rc.Nodes)
	// 域名映射→节点 也按规则插入（节点指向自定义节点名）
	var mappedRules []ChainRule
	customNameSet := map[string]bool{}
	for _, n := range customNodes {
		customNameSet[str(n["name"])] = true
	}
	for _, m := range mappings {
		target := m.Node
		if customNameSet[m.Node] {
			target = m.Node + "⛓"
		}
		mappedRules = append(mappedRules, ChainRule{Domains: m.Domains, Name: target})
	}
	allRuleTargets := append(append([]ChainRule{}, chains...), mappedRules...)
	if isYAML {
		if rc.Source == "custom" {
			yaml = replaceClashRules(yaml, rc.Lines, allRuleTargets)
		} else if len(allRuleTargets) > 0 {
			yaml = insertChainsIntoExistingRules(yaml, allRuleTargets)
		}
		var entries []string
		group := matchGroupFromYAML(yaml)
		for _, c := range chains {
			if e, err := chainProxyYAML(c, group); err == nil {
				entries = append(entries, e)
			}
		}
		customNames := map[string]bool{}
		for _, n := range customNodes {
			customNames[str(n["name"])] = true
			entries = append(entries, proxyMapFlowYAML(n))
		}
		// 为域名映射的目标节点生成链式副本：dialer-proxy 指向当前组
		for _, m := range mappings {
			if !customNames[m.Node] {
				continue
			}
			for _, n := range customNodes {
				if str(n["name"]) != m.Node {
					continue
				}
				cp := map[string]interface{}{}
				for k, v := range n {
					cp[k] = v
				}
				cp["name"] = m.Node + "⛓"
				cp["dialer-proxy"] = group
				entries = append(entries, proxyMapFlowYAML(cp))
			}
		}
		yaml = insertMihomoProxies(yaml, entries)
	}
	cfg := transform(yaml, mixedP)
	if err := hub.Parse([]byte(cfg)); err != nil {
		return err
	}
	_ = os.WriteFile(home+string(os.PathSeparator)+"last.yaml", []byte(cfg), 0o600)
	running = true
	currentYAML = yaml
	return nil
}

func connectCore() error {
	mu.Lock()
	yaml := currentYAML
	up := running
	mu.Unlock()
	if !up {
		if yaml == "" {
			return fmt.Errorf("请先导入订阅")
		}
		if err := startWithYAML(yaml); err != nil {
			return err
		}
	}
	mu.Lock()
	connected = true
	mu.Unlock()
	SetSystemProxy(true, mixedP)
	return nil
}

func stop() {
	mu.Lock()
	if running {
		executor.Shutdown()
		stopSingbox()
		running = false
	}
	connected = false
	currentYAML = ""
	mu.Unlock()
	SetSystemProxy(false, mixedP)
}

func fetch(u string) (string, error) {
	mu.Lock()
	kernel := kernelName
	mu.Unlock()
	_ = kernel
	// 统一用 mihomo（Clash）UA 获取订阅，再由内核适配层转换
	ua := "clash-verge/v1.6.0"
	req, _ := http.NewRequest("GET", u, nil)
	req.Header.Set("User-Agent", ua)
	req.Header.Set("Accept", "*/*")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	text := string(data)
	if !strings.Contains(text, "proxies:") && !strings.Contains(text, `"outbounds"`) {
		return "", fmt.Errorf("订阅返回的不是 Clash/sing-box 配置（HTTP %d, %d 字节）", resp.StatusCode, len(data))
	}
	return text, nil
}

func clashGet(path string) ([]byte, error) {
	resp, err := http.Get("http://" + ctrlAddr + path)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}

type proxyInfo struct {
	Type string   `json:"type"`
	Name string   `json:"name"`
	All  []string `json:"all"`
	Now  string   `json:"now"`
}

// listNodes finds the first selector/url-test group and returns its members.
func listNodes() (string, []string, string) {
	data, err := clashGet("/proxies")
	if err != nil {
		return "", nil, ""
	}
	var all map[string]proxyInfo
	var wrapped struct {
		Proxies map[string]proxyInfo `json:"proxies"`
	}
	if json.Unmarshal(data, &wrapped) == nil && len(wrapped.Proxies) > 0 {
		all = wrapped.Proxies
	} else if json.Unmarshal(data, &all) != nil || len(all) == 0 {
		return "", nil, ""
	}
	group := ""
	mu.Lock()
	curMode := modeName
	curKernel := kernelName
	mu.Unlock()
	// 全局模式下流量走 GLOBAL 组（mihomo）；sing-box 的流量始终走 route.final 的 selector 组
	if curMode == "global" && curKernel != "sing-box" {
		if info, ok := all["GLOBAL"]; ok && len(info.All) > 0 {
			group = "GLOBAL"
		}
	}
	// 1) 规则模式：取 rules 里 MATCH 指向的代理组（真正承载流量的组）
	if group == "" {
	mu.Lock()
	yaml := currentYAML
	mu.Unlock()
	for _, line := range strings.Split(yaml, "\n") {
		t := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "-"))
		if strings.HasPrefix(strings.ToUpper(t), "MATCH,") {
			parts := strings.Split(t, ",")
			if len(parts) >= 2 {
				cand := strings.TrimSpace(parts[1])
				if info, ok := all[cand]; ok && len(info.All) > 0 {
					group = cand
					break
				}
			}
		}
	}
	}
	// 2) 否则找 Selector 组（跳过 GLOBAL）
	if group == "" {
		for name, info := range all {
			if len(info.All) == 0 || name == "GLOBAL" {
				continue
			}
			if strings.Contains(strings.ToLower(info.Type), "selector") {
				group = name
				break
			}
			if group == "" {
				group = name
			}
		}
	}
	if group == "" {
		return "", nil, ""
	}
	info := all[group]
	// 只保留真实代理节点，过滤内建/组/流量提示项
	skip := map[string]bool{"DIRECT": true, "REJECT": true, "REJECT-DROP": true, "PASS": true,
		"COMPATIBLE": true, "GLOBAL": true, "DNS": true, "自动选择": true, "故障转移": true, "节点选择": true}
	var nodes []string
	for _, name := range info.All {
		if skip[name] {
			continue
		}
		if strings.Contains(name, "剩余流量") || strings.Contains(name, "套餐到期") || strings.Contains(name, "官网") {
			continue
		}
		if p, ok := all[name]; ok {
			switch strings.ToLower(p.Type) {
			case "selector", "urltest", "fallback", "relay", "loadbalance", "direct", "reject", "compatible", "pass", "dns":
				continue
			}
		}
		nodes = append(nodes, name)
	}
	if len(nodes) == 0 {
		nodes = info.All
	}
	return group, nodes, info.Now
}

func selectProxyIn(group, name string) error {
	payload, _ := json.Marshal(map[string]string{"name": name})
	req, _ := http.NewRequest("PUT", "http://"+ctrlAddr+"/proxies/"+group, bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return nil
}

func selectProxy(name string) error {
	payload, _ := json.Marshal(map[string]string{"name": name})
	req, _ := http.NewRequest("PUT", "http://"+ctrlAddr+"/proxies/PROXY", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return nil
}

// page 已移至 webui.go


func main() {
	defer func() {
		if r := recover(); r != nil {
			appendLog(fmt.Sprint("panic: ", r))
		}
	}()
	flag.IntVar(&mixedP, "port", 7899, "mixed proxy port")
	flag.StringVar(&subURL, "url", "", "subscription url to load on start")
	tun := flag.Bool("tun", false, "enable TUN (needs wintun + admin)")
	address := flag.String("web", "127.0.0.1:7891", "web panel address")
	nogui := flag.Bool("nogui", false, "run headless web panel")
	flag.Parse()
	_ = tun

	registerRoutes()
	if subURL != "" {
		if yaml, err := fetch(subURL); err == nil {
			_ = startWithYAML(yaml)
		}
	} else {
		// 恢复上次的状态（订阅配置、内核、模式、节点）
		st := loadState()
		if st.YAML != "" {
			mu.Lock()
			if st.Kernel != "" {
				kernelName = st.Kernel
			}
			if st.Mode != "" {
				modeName = st.Mode
			}
			mu.Unlock()
			rawYAML = st.RawYAML
			if rawYAML == "" {
				rawYAML = st.YAML
			}
			if err := startWithYAML(rawYAML); err == nil {
				if st.Node != "" {
					if group, _, _ := listNodes(); group != "" {
						_ = selectProxyIn(group, st.Node)
					}
				}
				// 启动后恢复上一次的连接状态
				if st.Connected {
					_ = connectCore()
					appendLog("已恢复上次的连接")
				}
			}
		}
	}
	listener, lerr := net.Listen("tcp", *address)
	if lerr != nil {
		// 端口被占用时自动用系统分配的随机端口
		listener, lerr = net.Listen("tcp", "127.0.0.1:0")
	}
	if lerr != nil {
		appendLog("监听失败：" + lerr.Error())
		return
	}
	webURL = "http://" + listener.Addr().String() + "/"
	go func() { _ = http.Serve(listener, nil) }()
	appendLog("控制面板：" + webURL)
	if *nogui {
		select {}
	}
	runGUI()
}
