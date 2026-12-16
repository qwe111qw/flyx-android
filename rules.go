package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

type DomainEntry struct {
	Name    string `json:"name"`
	Domains string `json:"domains"` // comma separated
	Node    string `json:"node"`
}

type RuleSettings struct {
	Source string `json:"source"` // subscription | custom
	Lines  string `json:"lines"`  // custom rule lines (Clash syntax)
	Chains   string `json:"chains"`   // "domain1,domain2 -> socks5://user:pass@host:port" per line
	Nodes    string `json:"nodes"`    // pasted node configs (URI links or Clash lines)
	Mappings string `json:"mappings"` // legacy: "domain1,domain2 -> NODE名" per line
	Domains  []DomainEntry `json:"domains"`
}

// domainMappings converts saved domain entries into runtime mappings.
func (r RuleSettings) domainMappings() []DomainMapping {
	var out []DomainMapping
	for _, e := range r.Domains {
		node := strings.TrimSpace(e.Node)
		if node == "" {
			continue
		}
		var ds []string
		for _, d := range strings.Split(e.Domains, ",") {
			d = strings.TrimSpace(d)
			if d != "" {
				ds = append(ds, d)
			}
		}
		if len(ds) > 0 {
			out = append(out, DomainMapping{Domains: ds, Node: node})
		}
	}
	return out
}

var (
	ruleMu  sync.Mutex
	ruleCfg RuleSettings = RuleSettings{Source: "subscription"}
)

func rulesFile() string {
	dir, _ := os.UserConfigDir()
	_ = os.MkdirAll(filepath.Join(dir, "flyxwin"), 0o755)
	return filepath.Join(dir, "flyxwin", "rules.json")
}

func loadRules() RuleSettings {
	ruleMu.Lock()
	defer ruleMu.Unlock()
	if data, err := os.ReadFile(rulesFile()); err == nil {
		_ = json.Unmarshal(data, &ruleCfg)
	}
	if ruleCfg.Source == "" {
		ruleCfg.Source = "subscription"
	}
	return ruleCfg
}

func saveRules(r RuleSettings) {
	ruleMu.Lock()
	ruleCfg = r
	data, _ := json.MarshalIndent(ruleCfg, "", "  ")
	_ = os.WriteFile(rulesFile(), data, 0o600)
	ruleMu.Unlock()
}

func currentRules() RuleSettings {
	ruleMu.Lock()
	defer ruleMu.Unlock()
	if ruleCfg.Source == "" {
		ruleCfg.Source = "subscription"
	}
	return ruleCfg
}

// replaceClashRules swaps the top-level rules block of a Clash YAML.
func replaceClashRules(yamlText, customLines string, chains []ChainRule) string {
	lines := strings.Split(yamlText, "\n")
	var out []string
	skipping := false
	for _, line := range lines {
		if !strings.HasPrefix(line, " ") && strings.HasPrefix(strings.TrimSpace(line), "rules:") {
			skipping = true
			continue
		}
		if skipping {
			if strings.TrimSpace(line) == "" {
				skipping = false
				continue
			}
			if strings.HasPrefix(line, " ") || strings.HasPrefix(line, "-") || strings.HasPrefix(line, "\t") {
				continue
			}
			skipping = false
		}
		out = append(out, line)
	}
	custom := strings.TrimSpace(customLines)
	if custom == "" {
		custom = "MATCH,PROXY"
	}
	if !strings.Contains(strings.ToUpper(custom), "MATCH,") {
		custom += "\nMATCH,PROXY"
	}
	if len(chains) > 0 {
		custom = insertChainRules(custom, chains)
	}
	out = append(out, "rules:")
	for _, l := range strings.Split(custom, "\n") {
		t := strings.TrimSpace(l)
		if t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		out = append(out, "  - "+strings.TrimPrefix(t, "- "))
	}
	return strings.Join(out, "\n")
}
