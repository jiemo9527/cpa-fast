package main

import (
	"encoding/json"
	"testing"
)

func TestTraceBridge(t *testing.T) {
	remember("case2", "trace2")
	b, _ := json.Marshal(chunk{RequestID: "case2", Model: "gpt-6.3-astra", Body: []byte(`{"type":"response.output_text.delta"}`)})
	observe(b)
	if lookupTrace("trace2") != "text" || lookupTrace("") != "" {
		t.Fatal("execution UUID differs from stream UUID")
	}
}
func TestKinds(t *testing.T) {
	for body, want := range map[string]string{`data: {"choices":[{"delta":{"content":"hello"}}]}`: "text", `{"type":"response.output_text.delta","delta":"hello"}`: "text", `{"choices":[{"delta":{"tool_calls":[{}]}}]}`: "tool", `{"type":"response.output_item.added","item":{"type":"function_call"}}`: "tool", `{"choices":[{"finish_reason":"tool_calls"}]}`: "tool", `{"type":"response.created"}`: ""} {
		if got := kind([]byte(body)); got != want {
			t.Fatal(body, got)
		}
	}
	for _, body := range []string{`{"choices":[{"delta":{"content":"hi"}}]}`, `{"choices":[{"finish_reason":"tool_calls"}]}`, `{"choices":[{"delta":{"content":"bye"}}]}`} {
		b, _ := json.Marshal(chunk{RequestID: "case1", Model: "gpt-6.3-astra-fast", Body: []byte(body)})
		observe(b)
	}
	if lookupKind("case1") != "tool" {
		t.Fatal("mixed output should be excluded")
	}
}
func TestHistory(t *testing.T) {
	for _, v := range []event{{Tokens: 300, FirstMS: 1000, TotalMS: 1650, TPS: 459}, {Tokens: 600, FirstMS: 1000, TotalMS: 3000, TPS: 300}, {Tokens: 308, FirstMS: 1000, TotalMS: 5000, TPS: 77, Kind: "tool"}, {Tokens: 200, FirstMS: 1000, TotalMS: 4000, TPS: 66.7}} {
		clean(&v)
		if v.TPS != 0 {
			t.Fatal(v)
		}
	}
}
