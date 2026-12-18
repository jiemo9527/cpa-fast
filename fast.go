package main

import (
	"bytes"
	"encoding/json"
	"regexp"
)

type request struct {
	RequestID, TraceID              string
	RequestedModel, Model, ToFormat string
	Body                            []byte
}

var textModel = regexp.MustCompile(`^gpt-[56](?:\.[0-9]+)?(?:-(?:astra|sol|terra|luna))?$`)

// Only a deliberately forked alias on the selected Codex route opts in.
func apply(r request) []byte {
	if r.ToFormat != "codex" || !textModel.MatchString(r.Model) || r.RequestedModel != r.Model+"-fast" {
		return nil
	}
	b := bytes.TrimSpace(r.Body)
	if len(b) < 2 || b[0] != '{' || !json.Valid(b) {
		return nil
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(b, &fields) != nil || fields["service_tier"] != nil {
		return nil
	}
	out := make([]byte, 0, len(b)+28)
	out = append(out, `{"service_tier":"priority"`...)
	if len(fields) > 0 {
		out = append(out, ',')
	}
	return append(out, b[1:]...)
}
