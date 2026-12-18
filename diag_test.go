package main

import (
	"bytes"
	"encoding/json"
	"testing"
	"time"
)

func TestDiagnostics(t *testing.T) {
	u := usage{Provider: "codex", Model: "gpt-6.3-astra", Alias: "gpt-6.3-astra-fast", AuthID: "private@example.com-free.json", AuthIndex: "private", EffectiveServiceTier: "priority", ResponseServiceTier: "default", Stream: true, Latency: 3 * time.Second, TTFT: time.Second}
	u.Detail.OutputTokens = 120
	u.Detail.ReasoningTokens = 20
	e, ok := measure(u)
	if !ok || e.TPS != 50 || e.Plan != "free" || e.Out != "priority" || e.Reply != "default" || !e.Fast || e.Account == "" {
		t.Fatal(e)
	}
	b, _ := json.Marshal(e)
	if bytes.Contains(b, []byte("private")) {
		t.Fatal("privacy")
	}
	u.ResponseHeaders = map[string][]string{"X-Codex-Plan-Type": {"plus"}}
	u.Alias = u.Model
	u.TTFT = 0
	u.EffectiveServiceTier = ""
	e, _ = measure(u)
	if e.TPS != 0 || e.Fast || e.Plan != "plus" || e.Out != "" {
		t.Fatal(e)
	}
	u.Provider = "claude"
	if _, ok = measure(u); ok {
		t.Fatal("unrelated")
	}
}
func TestUnroundedLimits(t *testing.T) {
	for _, tc := range []struct {
		window time.Duration
		tokens int64
		want   float64
	}{{999200 * time.Microsecond, 80, 0}, {1004900 * time.Microsecond, 201, 0}, {1005 * time.Millisecond, 201, 200}, {1005*time.Millisecond - time.Nanosecond, 201, 0}, {time.Second, 200, 200}, {time.Second, 63, 0}, {time.Second, 64, 64}} {
		u := usage{Provider: "codex", Model: "gpt-6.1-sol", Stream: true, TTFT: 1000900 * time.Microsecond}
		u.Latency = u.TTFT + tc.window
		u.Detail.OutputTokens = tc.tokens
		if e, _ := measure(u); e.TPS != tc.want {
			t.Errorf("%v: %.1f, want %.1f", tc, e.TPS, tc.want)
		}
	}
}
