package main

import (
	"fmt"
	"github.com/danieljoos/wincred"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestLimits(t *testing.T) {
	a, _ := newApp(filepath.Join(t.TempDir(), "limits.json"))
	if a.SaveLimits(Limits{}) == nil {
		t.Fatal("invalid")
	}
	l := Limits{8, 4, 12000, 140}
	if a.SaveLimits(l) != nil {
		t.Fatal("save")
	}
	b, _ := newApp(a.file)
	if b.data.Limits != l {
		t.Fatal("reload")
	}
	if !needsApproval("ask", true, false, false) || needsApproval("assist", true, false, false) || !needsApproval("assist", false, false, false) || !needsApproval("full", true, false, false) || needsApproval("full", false, false, true) {
		t.Fatal("approval scope")
	}
	base := []M{{"content": "policy"}, {"content": "goal"}}
	m, n := compact(append(base, M{"content": strings.Repeat("a", 45000)}), base, []string{"critical error"})
	if n > 40000 || m[0]["content"] != "policy" || m[1]["content"] != "goal" || !strings.Contains(m[2]["content"].(string), "critical error") {
		t.Fatal("compression")
	}
}
func TestContinueBudget(t *testing.T) {
	var cmds atomic.Int32
	pw := uid()
	p, fp := server(t, pw, &cmds)
	a, _ := newApp(filepath.Join(t.TempDir(), "db.json"))
	a.ctx = t.Context()
	if _, e := a.Connect(p, pw, fp); e != nil {
		t.Fatal(e)
	}
	defer a.Disconnect()
	id := a.data.Last
	defer func() {
		if c, e := wincred.GetGenericCredential(secretKey(a.data.VMs[id].Profile)); e == nil {
			c.Delete()
		}
	}()
	var resumed atomic.Bool
	sv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		if resumed.Load() && !strings.Contains(string(b), "load=0.41") {
			t.Error("lost results")
		}
		fmt.Fprintln(w, `{"choices":[{"message":{"tool_calls":[{"id":"1","function":{"name":"execute_command","arguments":"{\"command\":\"uptime\"}"}}]}}]}`)
	}))
	defer sv.Close()
	a.data.Model = Model{sv.URL, "test", 10}
	a.data.Limits.Calls = 1
	done := make(chan error, 1)
	wait := func() string {
		for i := 0; i < 200; i++ {
			a.mu.Lock()
			p := a.view.Pending
			a.mu.Unlock()
			if p != nil {
				return p.ID
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatal("missing approval")
		return ""
	}
	go func() { done <- a.Chat(id, "check", "full", "", "") }()
	a.Decide(wait(), "full")
	if e := <-done; e == nil || e.Error() != "callLimit" || cmds.Load() != 1 {
		t.Fatal(e)
	}
	x := a.data.VMs[id].History[0]
	resumed.Store(true)
	go func() { done <- a.Resume(id, "full", x.ID, "", x.ID) }()
	a.Decide(wait(), "deny")
	if e := <-done; e == nil || e.Error() != "denied" || cmds.Load() != 1 {
		t.Fatal("stale grant", e)
	}
}
