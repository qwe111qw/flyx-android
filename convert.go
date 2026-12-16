package main

import (
	"encoding/json"
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"
)

type clashDoc struct {
	Proxies []map[string]interface{} `yaml:"proxies"`
	Rules   []string                 `yaml:"rules"`
}

func str(v interface{}) string {
	switch t := v.(type) {
	case string:
		return t
	case fmt.Stringer:
		return t.String()
	case nil:
		return ""
	default:
		return fmt.Sprintf("%v", t)
	}
}

func sub(m map[string]interface{}, key string) map[string]interface{} {
	if v, ok := m[key].(map[string]interface{}); ok {
		return v
	}
	return nil
}

// clashRulesToSingbox converts simple Clash rule lines into sing-box route rules.
func clashRulesToSingbox(customLines string) []interface{} {
	var rules []interface{}
	for _, line := range strings.Split(customLines, "\n") {
		t := strings.TrimSpace(line)
		if t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		t = strings.TrimSpace(strings.TrimPrefix(t, "-"))
		parts := strings.Split(t, ",")
		if len(parts) < 2 {
			continue
		}
		typ := strings.ToUpper(strings.TrimSpace(parts[0]))
		value := ""
		target := ""
		if typ == "MATCH" {
			target = strings.TrimSpace(parts[1])
		} else {
			if len(parts) < 3 {
				continue
			}
			value = strings.TrimSpace(parts[1])
			target = strings.TrimSpace(parts[2])
		}
		out := "PROXY"
		switch strings.ToUpper(target) {
		case "DIRECT":
			out = "direct"
		case "REJECT":
			out = "reject"
		}
		rule := map[string]interface{}{"action": "route", "outbound": out}
		if out == "reject" {
			rule = map[string]interface{}{"action": "reject"}
		}
		switch typ {
		case "DOMAIN":
			rule["domain"] = []string{value}
		case "DOMAIN-SUFFIX":
			rule["domain_suffix"] = []string{value}
		case "DOMAIN-KEYWORD":
			rule["domain_keyword"] = []string{value}
		case "IP-CIDR", "IP-CIDR6":
			if !strings.Contains(value, "/") {
				rule["ip_cidr"] = []string{value + "/32"}
			} else {
				rule["ip_cidr"] = []string{value}
			}
		case "MATCH":
			rule = map[string]interface{}{"action": "route", "outbound": out}
		default:
			continue
		}
		rules = append(rules, rule)
	}
	return rules
}

// clashToSingbox converts a Clash/mihomo YAML subscription into a sing-box JSON config.
func clashToSingbox(yamlText string, mixed int, customRules string, chains []ChainRule, customNodes []map[string]interface{}, mappings []DomainMapping) (string, error) {
	var doc clashDoc
	if err := yaml.Unmarshal([]byte(yamlText), &doc); err != nil {
		return "", fmt.Errorf("解析 Clash YAML 失败: %w", err)
	}
	if customRules == "" {
		customRules = strings.Join(doc.Rules, "\n")
	}
	var nodes []interface{}
	var tags []string
	for _, p := range doc.Proxies {
		typ := str(p["type"])
		name := str(p["name"])
		server := str(p["server"])
		port := 0
		switch t := p["port"].(type) {
		case int:
			port = t
		case float64:
			port = int(t)
		default:
			port = 0
		}
		if name == "" || server == "" || port == 0 {
			continue
		}
		out := map[string]interface{}{
			"tag": name, "server": server, "server_port": port,
		}
		tls := map[string]interface{}{"enabled": true}
		sni := str(p["sni"])
		if sni == "" {
			sni = str(p["servername"])
		}
		if sni != "" {
			tls["server_name"] = sni
		}
		insecure := true
		if v, ok := p["skip-cert-verify"].(bool); ok {
			insecure = v
		}
		tls["insecure"] = insecure
		switch typ {
		case "ss", "shadowsocks":
			out["type"] = "shadowsocks"
			out["method"] = str(p["cipher"])
			out["password"] = str(p["password"])
		case "anytls":
			out["type"] = "anytls"
			out["password"] = str(p["password"])
			out["tls"] = tls
		case "tuic":
			out["type"] = "tuic"
			out["uuid"] = str(p["uuid"])
			out["password"] = str(p["password"])
			if cc := str(p["congestion-controller"]); cc != "" {
				out["congestion_control"] = cc
			}
			out["udp_relay_mode"] = "native"
			if alpn, ok := p["alpn"].([]interface{}); ok && len(alpn) > 0 {
				tls["alpn"] = alpn
			}
			out["tls"] = tls
		case "hysteria2", "hy2":
			out["type"] = "hysteria2"
			out["password"] = str(p["password"])
			out["tls"] = tls
			if obfs := str(p["obfs"]); obfs != "" {
				out["obfs"] = map[string]interface{}{"type": obfs, "password": str(p["obfs-password"])}
			}
		case "vless":
			out["type"] = "vless"
			out["uuid"] = str(p["uuid"])
			if flow := str(p["flow"]); flow != "" {
				out["flow"] = flow
			}
			if ro := sub(p, "reality-opts"); ro != nil {
				tls["reality"] = map[string]interface{}{
					"enabled":    true,
					"public_key": str(ro["public-key"]),
					"short_id":   str(ro["short-id"]),
				}
				fp := str(p["client-fingerprint"])
				if fp == "" {
					fp = "chrome"
				}
				tls["utls"] = map[string]interface{}{"enabled": true, "fingerprint": fp}
				delete(tls, "insecure")
			}
			out["tls"] = tls
			if netw := str(p["network"]); netw == "ws" {
				ws := sub(p, "ws-opts")
				tr := map[string]interface{}{"type": "ws", "path": "/"}
				if ws != nil {
					if path := str(ws["path"]); path != "" {
						tr["path"] = path
					}
					if hdr := sub(ws, "headers"); hdr != nil {
						tr["headers"] = map[string]interface{}{"Host": str(hdr["Host"])}
					}
				}
				out["transport"] = tr
			}
		case "vmess":
			out["type"] = "vmess"
			out["uuid"] = str(p["uuid"])
			out["security"] = str(p["cipher"])
			if alter, ok := p["alterId"].(int); ok && alter > 0 {
				out["alter_id"] = alter
			}
			out["tls"] = tls
		case "trojan":
			out["type"] = "trojan"
			out["password"] = str(p["password"])
			out["tls"] = tls
		case "socks5", "socks":
			out["type"] = "socks"
			if u := str(p["username"]); u != "" {
				out["username"] = u
			}
			if pw := str(p["password"]); pw != "" {
				out["password"] = pw
			}
		case "http":
			out["type"] = "http"
			if u := str(p["username"]); u != "" {
				out["username"] = u
			}
			if pw := str(p["password"]); pw != "" {
				out["password"] = pw
			}
		default:
			continue
		}
		nodes = append(nodes, out)
		tags = append(tags, name)
	}
	if len(nodes) == 0 {
		return "", fmt.Errorf("没有可转换的节点")
	}
	outbounds := []interface{}{
		map[string]interface{}{"type": "selector", "tag": "PROXY", "outbounds": tags, "default": tags[0]},
	}
	outbounds = append(outbounds, nodes...)
	// 链式代理：detour 到当前选择器（PROXY），域名规则命中时走这条出站
	for _, c := range chains {
		pm, err := urlToProxy(c.URI, c.Name)
		if err != nil {
			continue
		}
		cb := map[string]interface{}{"tag": c.Name, "server": pm["server"], "server_port": pm["port"], "detour": "PROXY"}
		switch str(pm["type"]) {
		case "socks5":
			cb["type"] = "socks"
			cb["version"] = "5"
			if u, ok := pm["username"]; ok { cb["username"] = u }
			if pw, ok := pm["password"]; ok { cb["password"] = pw }
		case "http":
			cb["type"] = "http"
			if u, ok := pm["username"]; ok { cb["username"] = u }
			if pw, ok := pm["password"]; ok { cb["password"] = pw }
			if tlsOn, ok := pm["tls"].(bool); ok && tlsOn { cb["tls"] = map[string]interface{}{"enabled": true, "insecure": true} }
		default:
			continue
		}
		outbounds = append(outbounds, cb)
	}
	// 自定义节点（粘贴识别）
	for _, n := range customNodes {
		if ob, ok := toSingboxOutbound(n); ok {
			outbounds = append(outbounds, ob)
		}
	}
	// 域名→指定节点：为已存在的出站（订阅节点/自定义节点/chain）建一份 detour=PROXY 的副本，
	// 实现「当前选中节点 → 指定节点 → 目标」。
	byTag := map[string]map[string]interface{}{}
	for _, ob := range outbounds {
		if mm, ok := ob.(map[string]interface{}); ok {
			if tg, ok := mm["tag"].(string); ok {
				byTag[tg] = mm
			}
		}
	}
	for _, m := range mappings {
		if base, ok := byTag[m.Node]; ok {
			cp := map[string]interface{}{}
			for k, v := range base {
				cp[k] = v
			}
			cp["tag"] = m.Node + "⑂"
			cp["detour"] = "PROXY"
			outbounds = append(outbounds, cp)
			byTag[m.Node+"⑂"] = cp
		}
	}
	outbounds = append(outbounds, map[string]interface{}{"type": "direct", "tag": "direct"})
	route := map[string]interface{}{"final": "PROXY"}
	sbRules := clashRulesToSingbox(customRules)
	for _, c := range chains {
		for _, d := range c.Domains {
			sbRules = append([]interface{}{map[string]interface{}{
				"domain_suffix": []string{d}, "action": "route", "outbound": c.Name,
			}}, sbRules...)
		}
	}
	for _, m := range mappings {
		target := m.Node
		if _, ok := byTag[m.Node+"⑂"]; ok {
			target = m.Node + "⑂"
		}
		for _, d := range m.Domains {
			sbRules = append([]interface{}{map[string]interface{}{
				"domain_suffix": []string{d}, "action": "route", "outbound": target,
			}}, sbRules...)
		}
	}
	if len(sbRules) > 0 {
		route["rules"] = sbRules
	}
	cfg := map[string]interface{}{
		"log":      map[string]interface{}{"level": "info", "timestamp": true},
		"inbounds": []interface{}{map[string]interface{}{"type": "mixed", "tag": "mixed-in", "listen": "127.0.0.1", "listen_port": mixed}},
		"outbounds": outbounds,
		"route":    route,
		"experimental": map[string]interface{}{
			"clash_api": map[string]interface{}{"external_controller": ctrlAddr},
		},
	}
	raw, _ := json.Marshal(cfg)
	return string(raw), nil
}
