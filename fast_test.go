package main

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestAlias(t *testing.T) {
	base := "gpt-6.3-astra"
	body := []byte(`{"model":"gpt-6.3-astra-fast","input":[{"service_tier":"nested"}],"n":9007199254740993}`)
	r := request{RequestedModel: base + "-fast", Model: base, ToFormat: "codex", Body: body}
	var got map[string]json.RawMessage
	if json.Unmarshal(apply(r), &got) != nil || string(got["service_tier"]) != `"priority"` || string(got["n"]) != "9007199254740993" || !bytes.Contains(got["input"], []byte("nested")) {
		t.Fatal("alias did not request priority or corrupted payload")
	}
}
