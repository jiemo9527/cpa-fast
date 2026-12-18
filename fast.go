package main

import (
	"bytes"
	"encoding/json"
	"regexp"
	"strings"
)

type request struct {
	RequestID, TraceID              string
	RequestedModel, Model, ToFormat string
	Body                            []byte
}

var textModel = regexp.MustCompile(`^gpt-[56](?:\.[0-9]+)?(?:-(?:astra|sol|terra|luna))?$`)

// Match resolved model IDs exactly. New Codex models are opt-in, not automatic.
func fastAllowed(model string) bool {
	switch model {
	case "gpt-6.1-terra", "gpt-5.6-sol", "gpt-6.2-astra", "gpt-6.2-sol", "gpt-6.3-astra":
		return true
	}
	return false
}

// Leave other providers alone. On blocked models remove explicit acceleration
// requests as well, so targeting a base model cannot bypass the alias policy.
func apply(r request) []byte {
	if r.ToFormat != "codex" {
		return nil
	}
	allowed := fastAllowed(r.Model)
	if allowed && r.RequestedModel != r.Model+"-fast" {
		return nil
	}
	b := bytes.TrimSpace(r.Body)
	if len(b) < 2 || b[0] != '{' || !json.Valid(b) {
		return nil
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(b, &fields) != nil {
		return nil
	}
	if !allowed {
		var tier string
		if json.Unmarshal(fields["service_tier"], &tier) != nil {
			return nil
		}
		switch strings.ToLower(strings.TrimSpace(tier)) {
		case "priority", "fast", "ultrafast":
			delete(fields, "service_tier")
			out, err := json.Marshal(fields)
			if err != nil {
				return nil
			}
			return out
		}
		return nil
	}
	if fields["service_tier"] != nil {
		return nil
	}
	out := make([]byte, 0, len(b)+28)
	out = append(out, `{"service_tier":"priority"`...)
	if len(fields) > 0 {
		out = append(out, ',')
	}
	return append(out, b[1:]...)
}
