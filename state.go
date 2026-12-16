package main

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type AppState struct {
	Kernel    string `json:"kernel"`
	Mode      string `json:"mode"`
	Node      string `json:"node"`
	YAML      string `json:"yaml"`
	RawYAML   string `json:"rawYaml,omitempty"`
	Connected bool   `json:"connected"`
}

func stateFile() string {
	dir, _ := os.UserConfigDir()
	_ = os.MkdirAll(filepath.Join(dir, "flyxwin"), 0o755)
	return filepath.Join(dir, "flyxwin", "state.json")
}

func saveState() {
	mu.Lock()
	// GLOBAL 模式下 currentYAML 已是转换后的 JSON 或原始 YAML，二者都可重新启动
	st := AppState{Kernel: kernelName, Mode: modeName, YAML: currentYAML, RawYAML: rawYAML, Connected: connected}
	mu.Unlock()
	_, now := selectedNode()
	st.Node = now
	if data, err := json.MarshalIndent(st, "", "  "); err == nil {
		_ = os.WriteFile(stateFile(), data, 0o600)
	}
}

func loadState() AppState {
	var st AppState
	if data, err := os.ReadFile(stateFile()); err == nil {
		_ = json.Unmarshal(data, &st)
	}
	return st
}

// selectedNode returns the current node tag/name chosen in the active group.
func selectedNode() (group string, node string) {
	g, _, now := listNodes()
	return g, now
}
