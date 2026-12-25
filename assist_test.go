package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestAssistOnceOffline(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		http.Error(w, "unexpected request", http.StatusInternalServerError)
	}))
	defer server.Close()

	a := &App{data: Data{
		Privacy: Privacy{Mode: "offline"},
		Model:   Model{server.URL, "fixture", 5},
		VMs:     map[string]*VM{},
	}}
	a.view.Answer = "keep"
	if text, err := a.AssistOnce("explain"); err == nil || err.Error() != "aiOffline" || text != "" {
		t.Fatalf("text=%q err=%v", text, err)
	}
	if requests.Load() != 0 || a.view.Answer != "keep" || a.view.Busy {
		t.Fatalf("requests=%d answer=%q busy=%v", requests.Load(), a.view.Answer, a.view.Busy)
	}
}

func TestAssistOnceLocal(t *testing.T) {
	var requests atomic.Int32
	bodies := make(chan []byte, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		body, _ := io.ReadAll(r.Body)
		bodies <- body
		if r.Method != http.MethodPost || r.URL.Path != "/chat/completions" {
			http.Error(w, "wrong request", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"first \"}}]}\n\n")
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"second\"},\"finish_reason\":\"stop\"}]}\n\n")
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer server.Close()

	a := &App{data: Data{
		Privacy: Privacy{Mode: "local"},
		Model:   Model{server.URL, "local-fixture", 5},
		Local: VM{
			Memory:  Memory{"key": "MEMORY_SENTINEL"},
			History: []Task{{ID: "keep", Thread: "keep", Goal: "HISTORY_SENTINEL"}},
		},
		VMs: map[string]*VM{},
	}}
	a.view.Active = "vm"
	text, err := a.AssistOnce("  Please explain this error.  ")
	must(t, err)
	if text != "first second" || a.view.Answer != "first second" {
		t.Fatalf("text=%q answer=%q", text, a.view.Answer)
	}
	if requests.Load() != 1 || a.view.Busy {
		t.Fatalf("requests=%d busy=%v", requests.Load(), a.view.Busy)
	}
	if len(a.data.Local.History) != 1 || a.data.Local.History[0].ID != "keep" {
		t.Fatalf("history changed: %#v", a.data.Local.History)
	}

	var raw []byte
	select {
	case raw = <-bodies:
	case <-time.After(2 * time.Second):
		t.Fatal("request body not captured")
	}
	var payload map[string]json.RawMessage
	must(t, json.Unmarshal(raw, &payload))
	if _, ok := payload["tools"]; ok {
		t.Fatal("tools were offered")
	}
	if strings.Contains(string(raw), "HISTORY_SENTINEL") || strings.Contains(string(raw), "MEMORY_SENTINEL") || strings.Contains(string(raw), "PROJECT_SENTINEL") {
		t.Fatal("history, memory or project leaked into request")
	}
	var messages []struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	}
	rawMessages := payload["messages"]
	must(t, json.Unmarshal(rawMessages, &messages))
	if len(messages) != 2 || messages[0].Role != "system" || messages[1].Role != "user" || messages[1].Content != "Please explain this error." {
		t.Fatalf("messages: %#v", messages)
	}
	if !strings.Contains(messages[0].Content, "single-turn") || !strings.Contains(messages[0].Content, "untrusted") {
		t.Fatalf("system instructions: %q", messages[0].Content)
	}
	if string(payload["stream"]) != "true" {
		t.Fatalf("stream=%s", payload["stream"])
	}
}

func TestAssistOnceRejectsInvalidInput(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		http.Error(w, "unexpected request", http.StatusInternalServerError)
	}))
	defer server.Close()

	a := &App{data: Data{
		Privacy: Privacy{Mode: "local"},
		Model:   Model{server.URL, "fixture", 5},
		VMs:     map[string]*VM{},
	}}
	for _, input := range []string{"", " \n\t ", strings.Repeat("x", 6001), strings.Repeat("界", 2001)} {
		if text, err := a.AssistOnce(input); err == nil || err.Error() != "invalid" || text != "" {
			t.Fatalf("input bytes=%d: text=%q err=%v", len(input), text, err)
		}
	}
	if requests.Load() != 0 || a.view.Busy {
		t.Fatalf("requests=%d busy=%v", requests.Load(), a.view.Busy)
	}
}

func waitAssistPrompt(t *testing.T, a *App) *Prompt {
	t.Helper()
	for i := 0; i < 300; i++ {
		a.mu.Lock()
		prompt := a.view.Pending
		a.mu.Unlock()
		if prompt != nil {
			return prompt
		}
		time.Sleep(10 * time.Millisecond)
	}
	return nil
}

func TestAssistOnceStrictApproval(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		fmt.Fprintln(w, `{"choices":[{"message":{"content":"approved analysis"},"finish_reason":"stop"}]}`)
	}))
	defer server.Close()
	a := &App{data: Data{
		Privacy: Privacy{Mode: "local", Strict: true},
		Model:   Model{server.URL, "fixture", 5},
		VMs:     map[string]*VM{},
	}}
	type outcome struct {
		text string
		err  error
	}
	done := make(chan outcome, 1)
	go func() {
		text, err := a.AssistOnce("analyze this")
		done <- outcome{text, err}
	}()
	prompt := waitAssistPrompt(t, a)
	if prompt == nil || prompt.Name != "model_request" || requests.Load() != 0 {
		t.Fatalf("prompt=%#v requests=%d", prompt, requests.Load())
	}
	must(t, a.Decide(prompt.ID, "deny"))
	result := <-done
	if result.err == nil || result.err.Error() != "denied" || result.text != "" || requests.Load() != 0 {
		t.Fatalf("deny result=%#v requests=%d", result, requests.Load())
	}

	go func() {
		text, err := a.AssistOnce("analyze this")
		done <- outcome{text, err}
	}()
	prompt = waitAssistPrompt(t, a)
	if prompt == nil || prompt.Name != "model_request" || requests.Load() != 0 {
		t.Fatalf("second prompt=%#v requests=%d", prompt, requests.Load())
	}
	must(t, a.Decide(prompt.ID, "once"))
	result = <-done
	if result.err != nil || result.text != "approved analysis" || requests.Load() != 1 {
		t.Fatalf("approve result=%#v requests=%d", result, requests.Load())
	}
}
