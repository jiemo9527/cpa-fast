package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"sync"
)

// Keep only bounded, transient request IDs and classifications. Never retain payloads.
type chunk struct {
	RequestID, Model string
	Body             []byte
}

var kinds = struct {
	sync.Mutex
	m    map[string]string
	ids  [2048]string
	next int
}{m: make(map[string]string)}

// CPA assigns different UUIDs to stream and usage; bridge via the inbound trace.
var traces = struct {
	sync.Mutex
	ids  [2048]string
	next int
	m    map[string]string
}{m: make(map[string]string)}

func remember(id, trace string) {
	if id == "" || trace == "" || len(id) > 128 || len(trace) > 128 {
		return
	}
	traces.Lock()
	defer traces.Unlock()
	if _, ok := traces.m[trace]; !ok {
		delete(traces.m, traces.ids[traces.next])
		traces.ids[traces.next] = trace
		traces.next = (traces.next + 1) % len(traces.ids)
	}
	traces.m[trace] = id
}
func lookupTrace(trace string) string {
	traces.Lock()
	id := traces.m[trace]
	traces.Unlock()
	return lookupKind(id)
}
func lookupKind(id string) string { kinds.Lock(); defer kinds.Unlock(); return kinds.m[id] }
func observe(raw []byte) {
	var c chunk
	if json.Unmarshal(raw, &c) != nil || c.RequestID == "" || len(c.RequestID) > 128 || !textModel.MatchString(strings.TrimSuffix(c.Model, "-fast")) {
		return
	}
	k := kind(c.Body)
	if k == "" {
		return
	}
	kinds.Lock()
	defer kinds.Unlock()
	prev := kinds.m[c.RequestID]
	if prev == "tool" || prev == k {
		return
	}
	if prev == "" {
		delete(kinds.m, kinds.ids[kinds.next])
		kinds.ids[kinds.next] = c.RequestID
		kinds.next = (kinds.next + 1) % len(kinds.ids)
	}
	kinds.m[c.RequestID] = k
}
func kind(body []byte) string {
	result := ""
	for len(body) > 0 {
		line, rest, _ := bytes.Cut(body, []byte("\n"))
		body = rest
		line = bytes.TrimSpace(bytes.TrimPrefix(bytes.TrimSpace(line), []byte("data:")))
		if len(line) == 0 || line[0] != '{' {
			continue
		}
		var v struct {
			Type    string
			Item    struct{ Type string }
			Choices []struct {
				Finish string `json:"finish_reason"`
				Delta  struct {
					Content  string
					Calls    []json.RawMessage `json:"tool_calls"`
					Function json.RawMessage   `json:"function_call"`
				}
			}
		}
		if json.Unmarshal(line, &v) != nil {
			continue
		}
		if strings.Contains(v.Type, "function_call") || strings.Contains(v.Type, "tool_call") || strings.Contains(v.Item.Type, "_call") {
			return "tool"
		}
		if v.Type == "response.output_text.delta" {
			result = "text"
		}
		for _, c := range v.Choices {
			if c.Finish == "tool_calls" || c.Finish == "function_call" || len(c.Delta.Calls) > 0 || (len(c.Delta.Function) > 0 && string(c.Delta.Function) != "null") {
				return "tool"
			}
			if c.Delta.Content != "" {
				result = "text"
			}
		}
	}
	return result
}

// Legacy rows do not have a trustworthy output kind. Filter only on read.
func clean(e *event) {
	if e.Kind == "" {
		e.Kind = "legacy"
	}
	if e.Failed || e.Kind != "text" || e.FirstMS <= 0 || e.TotalMS-e.FirstMS < 1000 || e.Tokens-e.Reasoning < 64 || e.TPS > 200 || e.TPS <= 0 {
		e.TPS = 0
	}
}
