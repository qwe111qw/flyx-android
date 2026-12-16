package main

import (
	"encoding/json"
	"testing"

	"github.com/sagernet/sing-box/option"
)

func TestParseMini(t *testing.T) {
	cfg := `{"outbounds":[{"type":"selector","tag":"PROXY","outbounds":["a"],"default":"a"},{"type":"shadowsocks","tag":"a","server":"127.0.0.1","server_port":1,"method":"aes-256-gcm","password":"x"},{"type":"direct","tag":"direct"}],"route":{"final":"PROXY"}}`
	tr, _ := transformSingbox(cfg, 17898)
	t.Log(tr)
	var opts option.Options
	if err := json.Unmarshal([]byte(tr), &opts); err != nil { t.Fatal(err) }
	t.Logf("n=%d first=%s second=%s", len(opts.Outbounds), opts.Outbounds[0].Type, opts.Outbounds[1].Type)
	b, _ := json.Marshal(opts.Outbounds[0].Options)
	t.Logf("first options=%s", string(b))
}
