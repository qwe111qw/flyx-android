package main

import (
	"encoding/base64"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

// ChainRule routes matching domains to `node` while dialing the node through the
// currently selected proxy (dialer-proxy / detour).
type ChainRule struct {
	Domains []string
	URI     string
	Name    string
}

// parseChains parses lines like: "example.com,foo.com -> socks5://user:pass@host:port".
func parseChains(text string) []ChainRule {
	var out []ChainRule
	for _, line := range strings.Split(text, "\n") {
		l := strings.TrimSpace(line)
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		parts := strings.SplitN(l, "->", 2)
		if len(parts) != 2 {
			continue
		}
		var domains []string
		for _, d := range strings.Split(parts[0], ",") {
			d = strings.TrimSpace(d)
			if d != "" {
				domains = append(domains, d)
			}
		}
		uri := strings.TrimSpace(parts[1])
		if len(domains) == 0 || uri == "" {
			continue
		}
		out = append(out, ChainRule{Domains: domains, URI: uri, Name: fmt.Sprintf("CHAIN%d", len(out)+1)})
	}
	return out
}

func splitHostPort(s string) (string, int) {
	if i := strings.LastIndex(s, ":"); i > 0 {
		port, _ := strconv.Atoi(s[i+1:])
		return s[:i], port
	}
	return s, 0
}

// urlToProxy converts a pasted proxy/node URI into a mihomo proxy map.
func urlToProxy(uri, name string) (map[string]interface{}, error) {
	u, err := url.Parse(uri)
	if err != nil || u.Scheme == "" {
		return nil, fmt.Errorf("无法解析代理地址: %s", uri)
	}
	m := map[string]interface{}{"name": name}
	switch u.Scheme {
	case "socks5", "socks":
		host, port := splitHostPort(u.Host)
		if port == 0 || host == "" {
			return nil, fmt.Errorf("socks5 地址缺少端口: %s", uri)
		}
		m["type"] = "socks5"
		m["server"] = host
		m["port"] = port
		if u.User != nil {
			m["username"] = u.User.Username()
			if pw, ok := u.User.Password(); ok {
				m["password"] = pw
			}
		}
	case "http", "https":
		host, port := splitHostPort(u.Host)
		if port == 0 {
			port = 80
			if u.Scheme == "https" {
				port = 443
			}
		}
		m["type"] = "http"
		m["server"] = host
		m["port"] = port
		if u.User != nil {
			m["username"] = u.User.Username()
			if pw, ok := u.User.Password(); ok {
				m["password"] = pw
			}
		}
		if u.Scheme == "https" {
			m["tls"] = true
		}
	case "ss":
		body := strings.TrimPrefix(uri, "ss://")
		if i := strings.Index(body, "#"); i >= 0 {
			body = body[:i]
		}
		var method, password string
		if at := strings.LastIndex(body, "@"); at >= 0 {
			userInfo, _ := base64.StdEncoding.DecodeString(body[:at])
			cred := string(userInfo)
			if cred == "" {
				cred, _ = url.QueryUnescape(body[:at])
			}
			if c := strings.Index(cred, ":"); c > 0 {
				method, password = cred[:c], cred[c+1:]
			}
			host, port := splitHostPort(body[at+1:])
			m["type"] = "ss"
			m["server"] = host
			m["port"] = port
			m["cipher"] = method
			m["password"] = password
		}
	default:
		return nil, fmt.Errorf("暂不支持该代理协议: %s", u.Scheme)
	}
	return m, nil
}

// chainProxyYAML returns a flow-style mihomo proxy entry for a chain rule.
func chainProxyYAML(c ChainRule, dialer string) (string, error) {
	p, err := urlToProxy(c.URI, c.Name)
	if err != nil {
		return "", err
	}
	p["dialer-proxy"] = dialer
	var parts []string
	order := []string{"name", "type", "server", "port", "username", "password", "cipher", "tls", "dialer-proxy"}
	for _, k := range order {
		v, ok := p[k]
		if !ok {
			continue
		}
		switch t := v.(type) {
		case string:
			parts = append(parts, fmt.Sprintf("%s: %q", k, t))
		default:
			parts = append(parts, fmt.Sprintf("%s: %v", k, t))
		}
	}
	return "  - {" + strings.Join(parts, ", ") + "}", nil
}

// insertMihomoProxies adds chain proxy entries to the end of the proxies block.
func insertMihomoProxies(yamlText string, entries []string) string {
	if len(entries) == 0 {
		return yamlText
	}
	lines := strings.Split(yamlText, "\n")
	start := -1
	for i, l := range lines {
		if strings.HasPrefix(l, "proxies:") {
			start = i
			break
		}
	}
	if start < 0 {
		return yamlText + "\nproxies:\n" + strings.Join(entries, "\n")
	}
	end := len(lines)
	for i := start + 1; i < len(lines); i++ {
		if lines[i] != "" && !strings.HasPrefix(lines[i], " ") && !strings.HasPrefix(lines[i], "-") {
			end = i
			break
		}
	}
	out := append([]string{}, lines[:end]...)
	out = append(out, entries...)
	out = append(out, lines[end:]...)
	return strings.Join(out, "\n")
}

// matchGroupFromYAML scans rule lines for the MATCH target.
func matchGroupFromYAML(y string) string {
	for _, line := range strings.Split(y, "\n") {
		t := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "-"))
		if strings.HasPrefix(strings.ToUpper(t), "MATCH,") {
			parts := strings.Split(t, ",")
			if len(parts) >= 2 {
				return strings.TrimSpace(parts[1])
			}
		}
	}
	return "PROXY"
}

// insertChainRules adds DOMAIN-SUFFIX,<domain>,<CHAINn> rules before the MATCH line.
func insertChainRules(rulesText string, chains []ChainRule) string {
	var chainLines []string
	for _, c := range chains {
		for _, d := range c.Domains {
			chainLines = append(chainLines, "DOMAIN-SUFFIX,"+d+","+c.Name)
		}
	}
	if len(chainLines) == 0 {
		return rulesText
	}
	lines := strings.Split(strings.TrimSpace(rulesText), "\n")
	out := []string{}
	placed := false
	for _, l := range lines {
		up := strings.ToUpper(strings.TrimSpace(strings.TrimPrefix(l, "-")))
		if strings.HasPrefix(up, "MATCH,") && !placed {
			out = append(out, chainLines...)
			placed = true
		}
		out = append(out, l)
	}
	if !placed {
		out = append(out, chainLines...)
	}
	return strings.Join(out, "\n")
}

// insertChainsIntoExistingRules inserts chain rules into a YAML's existing rules block.
func insertChainsIntoExistingRules(yamlText string, chains []ChainRule) string {
	lines := strings.Split(yamlText, "\n")
	var out []string
	inserted := false
	for _, l := range lines {
		t := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(l), "-"))
		if !inserted && strings.HasPrefix(strings.ToUpper(t), "MATCH,") {
			for _, c := range chains {
				for _, d := range c.Domains {
					out = append(out, "  - DOMAIN-SUFFIX,"+d+","+c.Name)
				}
			}
			inserted = true
		}
		out = append(out, l)
	}
	if !inserted {
		for _, c := range chains {
			for _, d := range c.Domains {
				out = append(out, "  - DOMAIN-SUFFIX,"+d+","+c.Name)
			}
		}
	}
	return strings.Join(out, "\n")
}
