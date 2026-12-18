package main

import "testing"

func TestPassThrough(t *testing.T) {
	m := "gpt-6.3-astra"
	alias := m + "-fast"
	b := []byte(`{"input":"ok"}`)
	for _, r := range []struct {
		RequestedModel, Model, ToFormat string
		Body                            []byte
	}{{m, m, "codex", b}, {alias, m, "claude", b}, {alias, "gpt-6.2-sol", "codex", b}, {"gpt-image-2-fast", "gpt-image-2", "codex", b}, {alias, m, "codex", []byte(`{"service_tier":"default"}`)}, {alias, m, "codex", []byte(`{"service_tier":"priority"}`)}, {alias, m, "codex", []byte(`{bad`)}, {alias, m, "codex", nil}} {
		if apply(request{RequestedModel: r.RequestedModel, Model: r.Model, ToFormat: r.ToFormat, Body: r.Body}) != nil {
			t.Errorf("unexpected rewrite: %v", r)
		}
	}
}
