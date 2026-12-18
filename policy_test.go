package main

import (
	"encoding/json"
	"testing"
)

func TestPriorityPolicy(t *testing.T) {
	for _, m := range []string{"gpt-6.1-terra", "gpt-5.6-sol", "gpt-6.2-astra", "gpt-6.2-sol", "gpt-6.3-astra"} {
		for _, body := range []string{`{}`, `{"service_tier":"default"}`} {
			r := request{RequestedModel: m + "-fast", Model: m, ToFormat: "codex", Body: []byte(body)}
			b := apply(r)
			if body == `{}` && !json.Valid(b) || body != `{}` && b != nil {
				t.Error(m, body)
			}
		}
	}
	for _, m := range []string{"gpt-6.1-sol", "gpt-5.6-terra", "gpt-6-luna", "gpt-5.6-luna", "gpt-7-sol"} {
		for _, name := range []string{m, m + "-fast"} {
			for _, tier := range []string{"priority", "FAST", " ultrafast "} {
				b := apply(request{RequestedModel: name, Model: m, ToFormat: "codex", Body: []byte(`{"service_tier":"` + tier + `","value":9007199254740993}`)})
				var v map[string]json.RawMessage
				if json.Unmarshal(b, &v) != nil || v["service_tier"] != nil || string(v["value"]) != "9007199254740993" {
					t.Error(m, name, tier)
				}
			}
			if apply(request{RequestedModel: name, Model: m, ToFormat: "codex", Body: []byte(`{}`)}) != nil {
				t.Error(m)
			}
		}
	}
}
