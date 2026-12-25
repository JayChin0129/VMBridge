package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestModelTextOnlyConnectivityCheck(t *testing.T) {
	var requests atomic.Int32
	bodies := make(chan []byte, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		raw, _ := io.ReadAll(r.Body)
		bodies <- raw
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"OK\"},\"finish_reason\":\"stop\"}]}\n\n")
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer server.Close()

	a := &App{data: Data{
		Privacy: Privacy{Mode: "local"},
		Model:   Model{server.URL, "local-fixture", 5},
		VMs:     map[string]*VM{},
	}}
	a.ctx = context.Background()
	result, err := a.TestModel()
	must(t, err)
	if result != "chatOK" || requests.Load() != 1 || a.view.Busy {
		t.Fatalf("result=%q requests=%d busy=%v", result, requests.Load(), a.view.Busy)
	}
	var payload map[string]json.RawMessage
	must(t, json.Unmarshal(<-bodies, &payload))
	if _, offered := payload["tools"]; offered {
		t.Fatal("connectivity check offered model tools")
	}
	if string(payload["stream"]) != "true" {
		t.Fatalf("stream=%s", payload["stream"])
	}
}
