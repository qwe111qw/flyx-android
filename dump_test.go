package main

import (
	"net/http"
	"testing"
	"io"
)

func TestDump(t *testing.T) {
	req, _ := http.NewRequest("GET", "http://141.11.133.74:6677/start651/7c1f82d268bd16f0c7fcaa3fbd41b68c", nil)
	req.Header.Set("User-Agent", "clash-verge/v1.6.0")
	resp, err := http.DefaultClient.Do(req)
	if err != nil { t.Fatal(err) }
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err := startSingbox(string(body)); err != nil { t.Log("startSingbox err:", err) } else { t.Log("STARTED OK"); stopSingbox() }
}
