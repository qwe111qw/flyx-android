package main

import (
	"net/http"
	"io"
	"strings"
	"testing"
)

func TestChainCopy(t *testing.T) {
	req, _ := http.NewRequest("GET", "http://141.11.133.74:6677/start651/7c1f82d268bd16f0c7fcaa3fbd41b68c", nil)
	req.Header.Set("User-Agent", "clash-verge/v1.6.0")
	resp, err := http.DefaultClient.Do(req)
	if err != nil { t.Fatal(err) }
	body, _ := io.ReadAll(resp.Body); resp.Body.Close()
	nodes, _ := parseNodeLines("socks5://u:p@1.2.3.4:1080#MyS5")
	out, err := clashToSingbox(string(body), 7899, "", nil, nodes, []DomainMapping{{Domains: []string{"chatgpt.com"}, Node: "MyS5"}})
	if err != nil { t.Fatal(err) }
	t.Log("has chain copy:", strings.Contains(out, "MyS5⑂"), "detour:", strings.Contains(out, `"detour":"PROXY"`))
	idx := strings.Index(out, "MyS5⑂")
	if idx > 0 { t.Log(out[idx-80:idx+120]) }
}
