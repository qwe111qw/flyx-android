package main

import (
	"testing"
)

func TestMiniSelector(t *testing.T) {
	cfg := `{"log":{"level":"info"},"inbounds":[{"type":"mixed","tag":"mix","listen":"127.0.0.1","listen_port":17899}],"outbounds":[{"type":"selector","tag":"PROXY","outbounds":["a"],"default":"a"},{"type":"shadowsocks","tag":"a","server":"127.0.0.1","server_port":1,"method":"aes-256-gcm","password":"x"},{"type":"direct","tag":"direct"}],"route":{"final":"PROXY"}}`
	if err := startSingbox(cfg); err != nil {
		t.Log("ERR:", err)
	} else {
		t.Log("OK")
		stopSingbox()
	}
}
