package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Deliberately do not deserialize client keys, error payloads or prompts.
type usage struct {
	Provider, Model, Alias, AuthID, AuthIndex, ServiceTier, EffectiveServiceTier, ResponseServiceTier string
	RequestedAt                                                                                       time.Time
	TTFT, Latency                                                                                     time.Duration
	Stream, Failed                                                                                    bool
	Detail                                                                                            struct{ OutputTokens, ReasoningTokens int64 }
	ResponseHeaders                                                                                   http.Header
}
type event struct {
	At                                                   time.Time
	Model, Account, Plan, PlanSource, Client, Out, Reply string
	Fast, Failed                                         bool
	Tokens, Reasoning, FirstMS, TotalMS                  int64
	TPS                                                  float64
}

func tier(s string) string {
	switch s {
	case "", "priority", "fast", "auto", "default", "flex", "ultrafast", "scale":
		return s
	}
	return "other"
}
func measure(u usage) (event, bool) {
	m := strings.TrimSuffix(u.Model, "-fast")
	if u.Provider != "codex" || !textModel.MatchString(m) || len(m) > 64 {
		return event{}, false
	}
	e := event{At: u.RequestedAt.UTC(), Model: m, Fast: u.Alias == m+"-fast" || u.Model == m+"-fast", Client: tier(u.ServiceTier), Out: tier(u.EffectiveServiceTier), Reply: tier(u.ResponseServiceTier), Failed: u.Failed, Tokens: u.Detail.OutputTokens, Reasoning: u.Detail.ReasoningTokens, FirstMS: u.TTFT.Milliseconds(), TotalMS: u.Latency.Milliseconds(), Plan: "unknown"}
	id := u.AuthIndex
	if id == "" {
		id = u.AuthID
	}
	if id != "" {
		h := sha256.Sum256([]byte("fast-v2:" + id))
		e.Account = fmt.Sprintf("%x", h[:6])
	}
	plan := strings.ToLower(u.ResponseHeaders.Get("X-Codex-Plan-Type"))
	plans := []string{"plus", "team", "free", "pro", "business", "enterprise", "edu", "go", "prolite"}
	for _, p := range plans {
		if p == plan {
			e.Plan = p
			e.PlanSource = "header"
			break
		}
	}
	if e.PlanSource == "" {
		for _, p := range plans {
			if strings.HasSuffix(strings.ToLower(u.AuthID), "-"+p+".json") {
				e.Plan = p
				e.PlanSource = "filename"
				break
			}
		}
	}
	if !u.Failed && u.Stream && u.TTFT > 0 && u.Latency-u.TTFT >= 500*time.Millisecond && e.Tokens-e.Reasoning >= 32 {
		e.TPS = math.Round(10*float64(e.Tokens-e.Reasoning)/(u.Latency-u.TTFT).Seconds()) / 10
	}
	return e, true
}

var lock sync.Mutex

const file = "/CLIProxyAPI/data/cpa-fast.jsonl"

func record(b []byte) {
	var u usage
	if json.Unmarshal(b, &u) != nil {
		return
	}
	e, ok := measure(u)
	if !ok {
		return
	}
	lock.Lock()
	defer lock.Unlock()
	if s, err := os.Stat(file); err == nil && s.Size() >= 1<<20 {
		if os.Rename(file, file+".1") != nil {
			return
		}
	}
	if os.MkdirAll(filepath.Dir(file), 0700) != nil {
		return
	}
	f, err := os.OpenFile(file, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0600)
	if err != nil {
		return
	}
	defer f.Close()
	_ = json.NewEncoder(f).Encode(e)
}
