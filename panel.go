package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"net/http"
	"os"
)

const api = "/v0/management/plugins/cpa-fast/events"
const page = "/v0/resource/plugins/cpa-fast/settings"

//go:embed index.html
var html []byte

type reply struct {
	StatusCode int
	Headers    http.Header
	Body       []byte
}

func handle(b []byte) reply {
	var r struct{ Path, Method string }
	h := http.Header{"Cache-Control": {"no-store"}, "Content-Type": {"application/json"}, "X-Content-Type-Options": {"nosniff"}}
	if json.Unmarshal(b, &r) != nil || r.Method != "GET" {
		return reply{405, h, nil}
	}
	if r.Path == page {
		h.Set("Content-Type", "text/html; charset=utf-8")
		h.Set("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; connect-src 'self'; frame-ancestors 'self'; base-uri 'none'; form-action 'none'")
		return reply{200, h, html}
	}
	if r.Path != api {
		return reply{404, h, nil}
	}
	lock.Lock()
	d, err := os.ReadFile(file)
	lock.Unlock()
	if err != nil && !os.IsNotExist(err) {
		return reply{500, h, nil}
	}
	lines := bytes.Split(d, []byte{'\n'})
	rows := []event{}
	for i := len(lines) - 1; i >= 0 && len(rows) < 200; i-- {
		var row event
		if json.Unmarshal(lines[i], &row) == nil {
			clean(&row)
			rows = append(rows, row)
		}
	}
	data, _ := json.Marshal(rows)
	return reply{200, h, data}
}
