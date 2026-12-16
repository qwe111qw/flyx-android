package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

type SavedSub struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

var (
	subsMu sync.Mutex
	subs   []SavedSub
)

func subsFile() string {
	dir, _ := os.UserConfigDir()
	_ = os.MkdirAll(filepath.Join(dir, "flyxwin"), 0o755)
	return filepath.Join(dir, "flyxwin", "subs.json")
}

func loadSubs() []SavedSub {
	subsMu.Lock()
	defer subsMu.Unlock()
	if subs == nil {
		data, err := os.ReadFile(subsFile())
		if err == nil {
			_ = json.Unmarshal(data, &subs)
		}
	}
	out := make([]SavedSub, len(subs))
	copy(out, subs)
	return out
}

func saveSub(name, url string) {
	subsMu.Lock()
	defer subsMu.Unlock()
	updated := false
	for i := range subs {
		if subs[i].URL == url {
			subs[i].Name = name
			updated = true
			break
		}
	}
	if !updated {
		subs = append(subs, SavedSub{Name: name, URL: url})
	}
	data, _ := json.MarshalIndent(subs, "", "  ")
	_ = os.WriteFile(subsFile(), data, 0o600)
}

func deleteSub(url string) {
	subsMu.Lock()
	defer subsMu.Unlock()
	out := subs[:0]
	for _, s := range subs {
		if s.URL != url {
			out = append(out, s)
		}
	}
	subs = out
	data, _ := json.MarshalIndent(subs, "", "  ")
	_ = os.WriteFile(subsFile(), data, 0o600)
}
