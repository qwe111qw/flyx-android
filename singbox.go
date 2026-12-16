package main

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"

	"github.com/sagernet/sing-box"
	"github.com/sagernet/sing-box/include"
	"github.com/sagernet/sing-box/option"
	sjjson "github.com/sagernet/sing/common/json"
)

var (
	sbMu       sync.Mutex
	sbInstance *box.Box
)

// transformSingbox rewrites a subscription's sing-box JSON so that the local
// mixed inbound listens on 127.0.0.1:7899 and the Clash API on 9090.
func transformSingbox(configJSON string, mixed int) (string, error) {
	var raw map[string]interface{}
	if err := json.Unmarshal([]byte(configJSON), &raw); err != nil {
		return "", err
	}
	raw["inbounds"] = []interface{}{
		map[string]interface{}{
			"type": "mixed", "tag": "mixed-in",
			"listen": "127.0.0.1", "listen_port": mixed,
		},
	}
	// 全局模式直接走默认出站；规则模式保留（或由自定义规则覆盖）route.rules。
	mu.Lock()
	mode := modeName
	mu.Unlock()
	delete(raw, "dns")
	route, _ := raw["route"].(map[string]interface{})
	if route == nil {
		route = map[string]interface{}{}
	}
	_ = mode
	// sing-box 的路由规则始终生效（Chain 域名规则需要在全局模式下也命中）
	if outs, ok := raw["outbounds"].([]interface{}); ok {
		for i, o := range outs {
			m, _ := o.(map[string]interface{})
			if m == nil { continue }
			tag, _ := m["tag"].(string)
			if tag == "" {
				tag = fmt.Sprintf("out%d", i)
				m["tag"] = tag
			}
		}
		for _, o := range outs {
			m, _ := o.(map[string]interface{})
			if m == nil { continue }
			typ, _ := m["type"].(string)
			tag, _ := m["tag"].(string)
			if typ != "direct" && typ != "block" && typ != "dns" && tag != "" {
				route["final"] = tag
				break
			}
		}
	}
	raw["route"] = route
	exp, _ := raw["experimental"].(map[string]interface{})
	if exp == nil {
		exp = map[string]interface{}{}
	}
	exp["clash_api"] = map[string]interface{}{"external_controller": "127.0.0.1:9090"}
	raw["experimental"] = exp
	out, _ := json.Marshal(raw)
	return string(out), nil
}

// startSingbox starts the sing-box kernel from a sing-box JSON config.
func startSingbox(configJSON string) error {
	// Clash YAML 订阅先转换成 sing-box JSON
	if !strings.Contains(configJSON, `"outbounds"`) {
		rc := currentRules()
		custom := ""
		if rc.Source == "custom" {
			custom = rc.Lines
		}
		customNodes, _ := parseNodeLines(rc.Nodes)
		if converted, cerr := clashToSingbox(configJSON, mixedP, custom, parseChains(rc.Chains), customNodes, rc.domainMappings()); cerr == nil {
			configJSON = converted
		} else {
			return cerr
		}
	}
	configJSON, err := transformSingbox(configJSON, mixedP)
	if err != nil {
		return err
	}
	var opts option.Options
	parseCtx := include.Context(context.Background())
	if err := sjjson.UnmarshalContext(parseCtx, []byte(configJSON), &opts); err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(context.Background())
	_ = cancel
	ctx = include.Context(ctx)
	instance, err := box.New(box.Options{Context: ctx, Options: opts})
	if err != nil {
		return err
	}
	if err := instance.Start(); err != nil {
		_ = instance.Close()
		return err
	}
	sbMu.Lock()
	sbInstance = instance
	sbMu.Unlock()
	return nil
}

func stopSingbox() {
	sbMu.Lock()
	defer sbMu.Unlock()
	if sbInstance != nil {
		_ = sbInstance.Close()
		sbInstance = nil
	}
}
