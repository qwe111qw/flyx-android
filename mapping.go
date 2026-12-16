package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// DomainMapping is one "domain(s) -> node name" rule.
type DomainMapping struct {
	Domains []string
	Node    string
}

func parseMappings(text string) []DomainMapping {
	var out []DomainMapping
	for _, line := range strings.Split(text, "\n") {
		l := strings.TrimSpace(line)
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		parts := strings.SplitN(l, "->", 2)
		if len(parts) != 2 {
			continue
		}
		node := strings.TrimSpace(parts[1])
		if node == "" {
			continue
		}
		var domains []string
		for _, d := range strings.Split(parts[0], ",") {
			d = strings.TrimSpace(d)
			if d != "" {
				domains = append(domains, d)
			}
		}
		if len(domains) > 0 {
			out = append(out, DomainMapping{Domains: domains, Node: node})
		}
	}
	return out
}

func qget(q url.Values, keys ...string) string {
	for _, k := range keys {
		if v := q.Get(k); v != "" {
			return v
		}
	}
	return ""
}

// parseNodeLines parses pasted node configs (URI links or Clash proxy lines) into
// Clash/mihomo proxy maps (name, type, server, port, ...).
func parseNodeLines(text string) ([]map[string]interface{}, error) {
	var nodes []map[string]interface{}
	n := 0
	for _, raw := range strings.Split(text, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		n++
		if strings.Contains(line, "://") {
			p, err := uriToClashProxy(line, n)
			if err != nil {
				return nil, err
			}
			nodes = append(nodes, p)
			continue
		}
		// Clash 片段：{name: x, type: ss, ...} 或 "- {name: ...}"
		trimmed := strings.TrimPrefix(strings.TrimPrefix(line, "- "), "-")
		trimmed = strings.TrimSpace(trimmed)
		var m map[string]interface{}
		if err := yaml.Unmarshal([]byte(trimmed), &m); err != nil || m == nil || m["server"] == nil || m["type"] == nil {
			return nil, fmt.Errorf("无法识别的节点配置: %s", line)
		}
		if str(m["name"]) == "" {
			m["name"] = fmt.Sprintf("NODE%d", n)
		}
		nodes = append(nodes, m)
	}
	if len(nodes) == 0 {
		return nil, fmt.Errorf("没有可识别的节点配置")
	}
	return nodes, nil
}

func uriToClashProxy(raw string, idx int) (map[string]interface{}, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" {
		return nil, fmt.Errorf("无法解析节点链接: %s", raw)
	}
	name := u.Fragment
	if name == "" {
		name = fmt.Sprintf("NODE%d", idx)
	}
	if dec, err := url.QueryUnescape(name); err == nil {
		name = dec
	}
	q := u.Query()
	switch strings.ToLower(u.Scheme) {
	case "socks5", "socks":
		host, port := splitHostPort(u.Host)
		m := map[string]interface{}{"name": name, "type": "socks5", "server": host, "port": port}
		if u.User != nil {
			m["username"] = u.User.Username()
			if pw, ok := u.User.Password(); ok {
				m["password"] = pw
			}
		}
		return m, nil
	case "http", "https":
		host, port := splitHostPort(u.Host)
		if port == 0 {
			port = 80
			if strings.EqualFold(u.Scheme, "https") {
				port = 443
			}
		}
		m := map[string]interface{}{"name": name, "type": "http", "server": host, "port": port}
		if u.User != nil {
			m["username"] = u.User.Username()
			if pw, ok := u.User.Password(); ok {
				m["password"] = pw
			}
		}
		if strings.EqualFold(u.Scheme, "https") {
			m["tls"] = true
		}
		return m, nil
	case "ss":
		body := strings.TrimPrefix(raw, "ss://")
		if i := strings.Index(body, "#"); i >= 0 {
			body = body[:i]
		}
		at := strings.LastIndex(body, "@")
		if at < 0 {
			return nil, fmt.Errorf("ss 链接格式错误")
		}
		credB64 := body[:at]
		if dec, err := base64.StdEncoding.DecodeString(credB64); err == nil && strings.Contains(string(dec), ":") {
			credB64 = string(dec)
		} else if dec, err := base64.RawURLEncoding.DecodeString(credB64); err == nil && strings.Contains(string(dec), ":") {
			credB64 = string(dec)
		} else if dec, _ := url.QueryUnescape(credB64); strings.Contains(dec, ":") {
			credB64 = dec
		}
		c := strings.Index(credB64, ":")
		if c <= 0 {
			return nil, fmt.Errorf("ss 凭据无法解析")
		}
		method, password := credB64[:c], credB64[c+1:]
		host, port := splitHostPort(body[at+1:])
		return map[string]interface{}{"name": name, "type": "ss", "server": host, "port": port, "cipher": method, "password": password}, nil
	case "vless":
		host, port := splitHostPort(u.Host)
		m := map[string]interface{}{"name": name, "type": "vless", "server": host, "port": port, "uuid": u.User.Username()}
		if flow := q.Get("flow"); flow != "" {
			m["flow"] = flow
		}
		if sn := qget(q, "sni", "peer"); sn != "" {
			m["servername"] = sn
		}
		netw := qget(q, "type", "network")
		if netw == "" {
			netw = "tcp"
		}
		m["network"] = netw
		if netw == "ws" {
			m["ws-opts"] = map[string]interface{}{"path": qget(q, "path"), "headers": map[string]interface{}{"Host": qget(q, "host")}}
		}
		m["tls"] = true
		if pbk := q.Get("pbk"); pbk != "" {
			m["reality-opts"] = map[string]interface{}{"public-key": pbk, "short-id": q.Get("sid")}
			m["client-fingerprint"] = qget(q, "fp", "fingerprint")
			if str(m["client-fingerprint"]) == "" {
				m["client-fingerprint"] = "chrome"
			}
			delete(m, "tls")
			if qget(q, "sni", "peer") != "" {
				m["servername"] = qget(q, "sni", "peer")
			}
			m["reality"] = true
		}
		return m, nil
	case "trojan":
		host, port := splitHostPort(u.Host)
		m := map[string]interface{}{"name": name, "type": "trojan", "server": host, "port": port, "password": u.User.Username()}
		if sn := qget(q, "sni", "peer"); sn != "" {
			m["sni"] = sn
		}
		m["skip-cert-verify"] = true
		return m, nil
	case "hysteria2", "hy2":
		host, port := splitHostPort(u.Host)
		pw := u.User.Username()
		if p, ok := u.User.Password(); ok && p != "" {
			pw = pw + ":" + p
		}
		m := map[string]interface{}{"name": name, "type": "hysteria2", "server": host, "port": port, "password": pw}
		if sn := q.Get("sni"); sn != "" {
			m["sni"] = sn
		}
		if obfs := q.Get("obfs"); obfs != "" {
			m["obfs"] = obfs
			m["obfs-password"] = q.Get("obfs-password")
		}
		m["skip-cert-verify"] = true
		return m, nil
	case "tuic":
		host, port := splitHostPort(u.Host)
		uuid := u.User.Username()
		pw, _ := u.User.Password()
		m := map[string]interface{}{"name": name, "type": "tuic", "server": host, "port": port, "uuid": uuid, "password": pw}
		if alpn := q.Get("alpn"); alpn != "" {
			m["alpn"] = strings.Split(alpn, ",")
		}
		if sn := q.Get("sni"); sn != "" {
			m["sni"] = sn
		}
		m["skip-cert-verify"] = true
		return m, nil
	case "anytls":
		host, port := splitHostPort(u.Host)
		m := map[string]interface{}{"name": name, "type": "anytls", "server": host, "port": port, "password": u.User.Username()}
		if sn := q.Get("sni"); sn != "" {
			m["sni"] = sn
		}
		m["skip-cert-verify"] = true
		return m, nil
	case "vmess":
		body := strings.TrimPrefix(raw, "vmess://")
		dec, err := base64.StdEncoding.DecodeString(body)
		if err != nil {
			return nil, fmt.Errorf("vmess 链接解码失败")
		}
		var v map[string]interface{}
		if err := json.Unmarshal(dec, &v); err != nil {
			return nil, fmt.Errorf("vmess 配置解析失败")
		}
		m := map[string]interface{}{"name": name, "type": "vmess", "server": str(v["add"]), "uuid": str(v["id"]),
			"alterId": v["aid"], "cipher": str(v["scy"]), "network": str(v["net"]), "tls": str(v["tls"]) == "tls"}
		if p := str(v["port"]); p != "" {
			if pn, err := strconv.Atoi(p); err == nil {
				m["port"] = pn
			}
		}
		if h := str(v["host"]); h != "" {
			m["ws-opts"] = map[string]interface{}{"path": str(v["path"]), "headers": map[string]interface{}{"Host": h}}
		}
		if s := str(v["sni"]); s != "" {
			m["servername"] = s
		}
		if str(v["ps"]) != "" {
			m["name"] = str(v["ps"])
		}
		return m, nil
	default:
		return nil, fmt.Errorf("暂不支持该节点协议: %s", u.Scheme)
	}
}

func proxyMapFlowYAML(m map[string]interface{}) string {
	var parts []string
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	for i := 0; i < len(keys); i++ {
		for j := i + 1; j < len(keys); j++ {
			if keys[j] < keys[i] {
				keys[i], keys[j] = keys[j], keys[i]
			}
		}
	}
	for _, k := range keys {
		switch v := m[k].(type) {
		case string:
			parts = append(parts, fmt.Sprintf("%s: %q", k, v))
		case []interface{}:
			var items []string
			for _, it := range v {
				items = append(items, fmt.Sprintf("%q", str(it)))
			}
			parts = append(parts, fmt.Sprintf("%s: [%s]", k, strings.Join(items, ", ")))
		case map[string]interface{}:
			b, _ := yaml.Marshal(v)
			parts = append(parts, fmt.Sprintf("%s: %s", k, strings.ReplaceAll(strings.TrimSpace(string(b)), "\n", " ")))
		default:
			parts = append(parts, fmt.Sprintf("%s: %v", k, v))
		}
	}
	return "  - {" + strings.Join(parts, ", ") + "}"
}

// toSingboxOutbound converts a Clash proxy map to a sing-box outbound map.
func toSingboxOutbound(m map[string]interface{}) (map[string]interface{}, bool) {
	typ := str(m["type"])
	name := str(m["name"])
	server := str(m["server"])
	port := m["port"]
	out := map[string]interface{}{"tag": name, "server": server, "server_port": port}
	tlsOn := false
	sni := str(m["sni"])
	if sni == "" {
		sni = str(m["servername"])
	}
	insecure := true
	if v, ok := m["skip-cert-verify"].(bool); ok {
		insecure = v
	}
	tlsMap := map[string]interface{}{"enabled": true}
	if sni != "" {
		tlsMap["server_name"] = sni
	}
	switch typ {
	case "ss", "shadowsocks":
		out["type"] = "shadowsocks"
		out["method"] = str(m["cipher"])
		out["password"] = str(m["password"])
	case "socks5", "socks":
		out["type"] = "socks"
		out["version"] = "5"
		if u := str(m["username"]); u != "" {
			out["username"] = u
		}
		if p := str(m["password"]); p != "" {
			out["password"] = p
		}
	case "http":
		out["type"] = "http"
		if u := str(m["username"]); u != "" {
			out["username"] = u
		}
		if p := str(m["password"]); p != "" {
			out["password"] = p
		}
		if v, ok := m["tls"].(bool); ok && v {
			tlsMap["insecure"] = insecure
			out["tls"] = tlsMap
		}
	case "anytls":
		out["type"] = "anytls"
		out["password"] = str(m["password"])
		tlsMap["insecure"] = insecure
		out["tls"] = tlsMap
	case "tuic":
		out["type"] = "tuic"
		out["uuid"] = str(m["uuid"])
		out["password"] = str(m["password"])
		out["udp_relay_mode"] = "native"
		tlsMap["insecure"] = insecure
		if alpn, ok := m["alpn"].([]interface{}); ok && len(alpn) > 0 {
			tlsMap["alpn"] = alpn
		}
		out["tls"] = tlsMap
	case "hysteria2", "hy2":
		out["type"] = "hysteria2"
		out["password"] = str(m["password"])
		tlsMap["insecure"] = insecure
		out["tls"] = tlsMap
		if obfs := str(m["obfs"]); obfs != "" {
			out["obfs"] = map[string]interface{}{"type": obfs, "password": str(m["obfs-password"])}
		}
	case "vless":
		out["type"] = "vless"
		out["uuid"] = str(m["uuid"])
		if flow := str(m["flow"]); flow != "" {
			out["flow"] = flow
		}
		if ro, ok := m["reality-opts"].(map[string]interface{}); ok {
			tlsMap["reality"] = map[string]interface{}{
				"enabled":    true,
				"public_key": str(ro["public-key"]),
				"short_id":   str(ro["short-id"]),
			}
			fp := str(m["client-fingerprint"])
			if fp == "" {
				fp = "chrome"
			}
			tlsMap["utls"] = map[string]interface{}{"enabled": true, "fingerprint": fp}
			delete(tlsMap, "insecure")
		} else {
			tlsMap["insecure"] = insecure
		}
		out["tls"] = tlsMap
		if str(m["network"]) == "ws" {
			tr := map[string]interface{}{"type": "ws", "path": "/"}
			if ws, ok := m["ws-opts"].(map[string]interface{}); ok {
				if p := str(ws["path"]); p != "" {
					tr["path"] = p
				}
				if h, ok := ws["headers"].(map[string]interface{}); ok {
					tr["headers"] = map[string]interface{}{"Host": str(h["Host"])}
				}
			}
			out["transport"] = tr
		}
	case "vmess":
		out["type"] = "vmess"
		out["uuid"] = str(m["uuid"])
		out["security"] = str(m["cipher"])
		if tlsOn {
			out["tls"] = tlsMap
		}
		// tls bool
		if v, ok := m["tls"].(bool); ok {
			tlsOn = v
		}
		_ = tlsOn
	case "trojan":
		out["type"] = "trojan"
		out["password"] = str(m["password"])
		tlsMap["insecure"] = insecure
		out["tls"] = tlsMap
	default:
		return nil, false
	}
	return out, true
}
