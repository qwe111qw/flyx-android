package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

var webURL = "http://127.0.0.1:7891/"

type panelSub struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

func panelLogin(base, username, password string) ([]panelSub, int, error) {
	base = strings.TrimRight(strings.TrimSpace(base), "/")
	if !strings.HasPrefix(base, "http") {
		base = "http://" + base
	}
	loginBody, _ := json.Marshal(map[string]string{"username": username, "password": password})
	req, _ := http.NewRequest("POST", base+"/api/v1/user/login", strings.NewReader(string(loginBody)))
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, 0, err
	}
	data, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	var env struct {
		Code int             `json:"code"`
		Msg  string          `json:"msg"`
		Data json.RawMessage `json:"data"`
	}
	_ = json.Unmarshal(data, &env)
	var payload struct{ Token string `json:"token"` }
	_ = json.Unmarshal(env.Data, &payload)
	if payload.Token == "" {
		msg := env.Msg
		if msg == "" {
			msg = "登录失败"
		}
		return nil, 0, fmt.Errorf("%s", msg)
	}
	token := payload.Token
	req2, _ := http.NewRequest("POST", base+"/api/v1/user/aggregate", strings.NewReader("{}"))
	req2.Header.Set("Content-Type", "application/json")
	req2.Header.Set("Authorization", token)
	resp2, err := http.DefaultClient.Do(req2)
	if err != nil {
		return nil, 0, err
	}
	data2, _ := io.ReadAll(resp2.Body)
	resp2.Body.Close()
	var env2 struct {
		Data struct {
			Groups []interface{} `json:"groups"`
			Subs   []struct {
				Name  string `json:"name"`
				Path  string `json:"path"`
				Token string `json:"token"`
			} `json:"subscriptions"`
		} `json:"data"`
	}
	_ = json.Unmarshal(data2, &env2)
	var subs []panelSub
	for _, s := range env2.Data.Subs {
		subs = append(subs, panelSub{Name: s.Name, URL: base + s.Path})
	}
	return subs, len(env2.Data.Groups), nil
}

func registerRoutes() {
	http.HandleFunc("/api/clear", func(w http.ResponseWriter, r *http.Request) {
		stop()
		dir, _ := os.UserConfigDir()
		base := filepath.Join(dir, "flyxwin")
		_ = os.Remove(filepath.Join(base, "subs.json"))
		_ = os.Remove(filepath.Join(base, "state.json"))
		_ = os.Remove(filepath.Join(base, "rules.json"))
		_ = os.RemoveAll(filepath.Join(base, "mihomo"))
		mu.Lock()
		currentYAML = ""
		rawYAML = ""
		running = false
		connected = false
		mu.Unlock()
		var mu2 sync.Mutex
		_ = mu2
		ruleMu.Lock()
		ruleCfg = RuleSettings{Source: "subscription"}
		ruleMu.Unlock()
		subsMu.Lock()
		subs = nil
		subsMu.Unlock()
		_, _ = w.Write([]byte("旧数据已清理"))
	})
	http.HandleFunc("/api/rules/parse", func(w http.ResponseWriter, r *http.Request) {
		var body struct{ Nodes string }
		_ = json.NewDecoder(r.Body).Decode(&body)
		nodes, err := parseNodeLines(body.Nodes)
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		var out []map[string]interface{}
		for _, n := range nodes {
			out = append(out, map[string]interface{}{"name": str(n["name"]), "type": str(n["type"]), "server": str(n["server"]), "port": n["port"]})
		}
		_ = json.NewEncoder(w).Encode(out)
	})
	http.HandleFunc("/api/sysinfo", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(sysInfo())
	})
	http.HandleFunc("/api/panel/login", func(w http.ResponseWriter, r *http.Request) {
		var body struct{ Base, Username, Password string }
		_ = json.NewDecoder(r.Body).Decode(&body)
		subs, groups, err := panelLogin(body.Base, body.Username, body.Password)
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"subscriptions": subs, "groups": groups})
	})
	http.HandleFunc("/api/connections", func(w http.ResponseWriter, r *http.Request) {
		data, err := clashGet("/connections")
		if err != nil {
			_ = json.NewEncoder(w).Encode([]interface{}{})
			return
		}
		var raw struct {
			Connections []struct {
				Metadata map[string]interface{} `json:"metadata"`
				Upload   int64                  `json:"upload"`
				Download int64                  `json:"download"`
				Start    string                 `json:"start"`
				Chains   []string               `json:"chains"`
				Rule     string                 `json:"rule"`
			} `json:"connections"`
		}
		_ = json.Unmarshal(data, &raw)
		var out []map[string]interface{}
		for _, c := range raw.Connections {
			host := ""
			if h, ok := c.Metadata["host"].(string); ok {
				host = h
			}
			if host == "" {
				if d, ok := c.Metadata["destinationIP"].(string); ok {
					host = d
				}
			}
			netw := ""
			if n, ok := c.Metadata["network"].(string); ok {
				netw = n
			}
			typ := ""
			if t, ok := c.Metadata["type"].(string); ok {
				typ = t
			}
			out = append(out, map[string]interface{}{
				"host": host, "network": netw, "type": typ,
				"upload": c.Upload, "download": c.Download,
				"rule": c.Rule, "chains": c.Chains, "start": c.Start,
			})
		}
		_ = json.NewEncoder(w).Encode(out)
	})
	http.HandleFunc("/api/autostart", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			var body struct{ Enable bool `json:"enable"` }
			_ = json.NewDecoder(r.Body).Decode(&body)
			if err := SetAutostart(body.Enable); err != nil {
				http.Error(w, err.Error(), 500)
				return
			}
			_, _ = w.Write([]byte("ok"))
			return
		}
		_, _ = w.Write([]byte(fmt.Sprintf("%v", IsAutostart())))
	})
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write([]byte(page))
	})
	http.HandleFunc("/api/rules", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			var body struct {
				Source, Lines, Chains, Nodes, Mappings string
				Domains []DomainEntry
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			if body.Source == "" {
				body.Source = "subscription"
			}
			saveRules(RuleSettings{Source: body.Source, Lines: body.Lines, Chains: body.Chains, Nodes: body.Nodes, Mappings: body.Mappings, Domains: body.Domains})
			mu.Lock()
			raw := rawYAML
			mu.Unlock()
			if raw != "" {
				if err := startWithYAML(raw); err != nil {
					http.Error(w, err.Error(), 400)
					return
				}
			}
			_, _ = w.Write([]byte("规则已保存并应用"))
			return
		}
		rc := currentRules()
		var nodeNames []string
		if cn, err := parseNodeLines(rc.Nodes); err == nil {
			for _, n := range cn {
				nodeNames = append(nodeNames, str(n["name"]))
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"source": rc.Source, "lines": rc.Lines, "chains": rc.Chains,
			"nodes": rc.Nodes, "mappings": rc.Mappings,
			"domains": rc.Domains, "customNodes": nodeNames,
		})
	})
	http.HandleFunc("/api/status", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		up, conn := running, connected
		k, m, yamlLen := kernelName, modeName, len(currentYAML)
		mu.Unlock()
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"running": up, "connected": conn, "kernel": k, "mode": m,
			"yamlBytes": yamlLen, "proxyPort": mixedP,
		})
	})
	http.HandleFunc("/api/import", func(w http.ResponseWriter, r *http.Request) {
		var body struct{ URL, Yaml string }
		_ = json.NewDecoder(r.Body).Decode(&body)
		yaml := body.Yaml
		var err error
		if body.URL != "" {
			yaml, err = fetch(body.URL)
		}
		if err == nil && strings.TrimSpace(yaml) == "" {
			err = fmt.Errorf("没有订阅地址或配置内容")
		}
		if err == nil {
			rawYAML = yaml
			err = startWithYAML(yaml)
		}
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		saveState()
		_, _ = w.Write([]byte("导入成功，请选择节点后连接"))
	})
	http.HandleFunc("/api/connect", func(w http.ResponseWriter, r *http.Request) {
		if err := connectCore(); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		saveState()
		_, _ = w.Write([]byte("已连接"))
	})
	http.HandleFunc("/api/disconnect", func(w http.ResponseWriter, r *http.Request) {
		SetSystemProxy(false, mixedP)
		mu.Lock()
		connected = false
		mu.Unlock()
		saveState()
		_, _ = w.Write([]byte("已断开"))
		_ = &r
	})
	http.HandleFunc("/api/nodes", func(w http.ResponseWriter, r *http.Request) {
		group, nodes, now := listNodes()
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"group": group, "nodes": nodes, "now": now})
	})
	http.HandleFunc("/api/select", func(w http.ResponseWriter, r *http.Request) {
		var body struct{ Name string }
		_ = json.NewDecoder(r.Body).Decode(&body)
		group, _, _ := listNodes()
		if group == "" {
			http.Error(w, "没有可用的节点组", 400)
			return
		}
		if err := selectProxyIn(group, body.Name); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		saveState()
		_, _ = w.Write([]byte("已切换"))
	})
	http.HandleFunc("/api/delay", func(w http.ResponseWriter, r *http.Request) {
		name := r.URL.Query().Get("name")
		path := "/proxies/" + strings.ReplaceAll(strings.ReplaceAll(name, " ", "%20"), "/", "%2F") +
			"/delay?timeout=5000&url=http://www.gstatic.com/generate_204"
		data, err := clashGet(path)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(data)
	})
	http.HandleFunc("/api/subs", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			_ = json.NewEncoder(w).Encode(loadSubs())
		case http.MethodPost:
			var body struct{ Name, URL string }
			_ = json.NewDecoder(r.Body).Decode(&body)
			saveSub(body.Name, body.URL)
			_, _ = w.Write([]byte("已保存"))
		case http.MethodDelete:
			url := r.URL.Query().Get("url")
			deleteSub(url)
			_, _ = w.Write([]byte("已删除"))
		}
	})
	http.HandleFunc("/api/ip", func(w http.ResponseWriter, r *http.Request) {
		ip, err := checkExitIP()
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		_, _ = w.Write([]byte(ip))
	})
	http.HandleFunc("/api/dns", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(dnsReport()))
	})
	http.HandleFunc("/api/mode", func(w http.ResponseWriter, r *http.Request) {
		var body struct{ Mode, Kernel string }
		_ = json.NewDecoder(r.Body).Decode(&body)
		mu.Lock()
		if body.Mode != "" {
			modeName = body.Mode
		}
		if body.Kernel != "" {
			kernelName = body.Kernel
		}
		m := modeName
		k := kernelName
		yaml := currentYAML
		mu.Unlock()
		// 在线切换规则模式（mihomo）
		if k == "mihomo" && m != "" {
			// 切换前记下当前选中的节点
			oldGroup, _, oldNow := listNodes()
			req, _ := http.NewRequest("PATCH", "http://"+ctrlAddr+"/configs", strings.NewReader(`{"mode":"`+m+`"}`))
			req.Header.Set("Content-Type", "application/json")
			if resp, err := http.DefaultClient.Do(req); err == nil {
				resp.Body.Close()
			}
			// 同步到新模式对应的组，避免选中节点与实际组不一致
			target := "GLOBAL"
			if m == "rule" {
				target = oldGroup
				if target == "GLOBAL" || target == "" {
					target = matchGroup()
				}
			}
			if oldNow != "" && target != "" && target != oldGroup {
				_ = selectProxyIn(target, oldNow)
			}
		}
		_ = yaml
		saveState()
		_, _ = w.Write([]byte(m + " / " + k))
	})
	http.HandleFunc("/api/traffic", func(w http.ResponseWriter, r *http.Request) {
		resp, err := clashGet("/connections")
		if err != nil {
			_, _ = w.Write([]byte(`{"downloadTotal":0,"uploadTotal":0,"connections":[]}`))
			return
		}
		var out struct {
			DownloadTotal int64 `json:"downloadTotal"`
			UploadTotal   int64 `json:"uploadTotal"`
			Connections   []interface{} `json:"connections"`
		}
		_ = json.Unmarshal(resp, &out)
		_ = json.NewEncoder(w).Encode(out)
	})
	http.HandleFunc("/api/logs", func(w http.ResponseWriter, r *http.Request) {
		logMu.Lock()
		lines := append([]string(nil), logBuf...)
		logMu.Unlock()
		_ = json.NewEncoder(w).Encode(lines)
	})
}

var _ = io.Discard

// matchGroup returns the group referenced by the MATCH rule in the current YAML.
func matchGroup() string {
	mu.Lock()
	yaml := currentYAML
	mu.Unlock()
	for _, line := range strings.Split(yaml, "\n") {
		t := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "-"))
		if strings.HasPrefix(strings.ToUpper(t), "MATCH,") {
			parts := strings.Split(t, ",")
			if len(parts) >= 2 {
				return strings.TrimSpace(parts[1])
			}
		}
	}
	return ""
}

func checkExitIP6() (string, error) {
	client := proxyClient()
	for _, endpoint := range []string{
		"https://api-ipv6.ip.sb/ip",
		"https://ipv6.icanhazip.com",
		"https://v6.ident.me",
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
	return "", fmt.Errorf("IPv6 出口检测失败")
}

func init() {
	http.HandleFunc("/api/ip6", func(w http.ResponseWriter, r *http.Request) {
		ip, err := checkExitIP6()
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		_, _ = w.Write([]byte(ip))
	})
}
