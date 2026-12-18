package main

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestPanelBoundary(t *testing.T) {
	for _, tc := range []struct {
		method, path string
		status       int
	}{{"GET", page, 200}, {"GET", page + "/events", 404}, {"POST", api, 405}} {
		b, _ := json.Marshal(map[string]string{"Method": tc.method, "Path": tc.path})
		r := handle(b)
		if r.StatusCode != tc.status || r.Headers.Get("Cache-Control") != "no-store" {
			t.Fatal(tc)
		}
		if tc.path == page && (bytes.Contains(r.Body, []byte("type=password")) || !bytes.Contains(r.Body, []byte("enc::v2::"))) {
			t.Fatal("use the saved panel session, never ask for a second password")
		}
	}
}
func TestShortStream(t *testing.T) {
	u := usage{Provider: "codex", Model: "gpt-6.2-sol", Stream: true, Latency: 200000000, TTFT: 199000000}
	u.Detail.OutputTokens = 90
	e, _ := measure(u)
	if e.TPS != 0 {
		t.Fatal("unreliable short sample")
	}
}
