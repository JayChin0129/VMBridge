package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestPrivacyModes(t *testing.T) {
	a, pid, dir := localFixture(t)
	var sent atomic.Int32
	bodies := make(chan string, 8)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		bodies <- string(b)
		sent.Add(1)
		fmt.Fprintln(w, "{\"choices\":[{\"message\":{\"content\":\"answer\"}}]}")
	}))
	defer server.Close()
	a.data.Model = Model{server.URL, "A", 8}
	if _, e := a.TestModel(); e == nil {
		t.Fatal("offline probe")
	}
	if e := a.Chat("", "hello", "chat", "", pid); e == nil || sent.Load() != 0 {
		t.Fatal("offline model")
	}
	if checkModel(Privacy{Mode: "local"}, Model{"https://example.invalid", "x", 10}) == nil {
		t.Fatal("cloud in local mode")
	}
	redirect := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, server.URL, http.StatusTemporaryRedirect)
	}))
	defer redirect.Close()
	a.data.Model.URL = redirect.URL
	must(t, a.SavePrivacy(Privacy{Mode: "local", History: true}))
	if e := a.Chat("", "redirect", "chat", "", pid); e == nil || sent.Load() != 0 {
		t.Fatal("redirect followed")
	}
	a.data.Model.URL = server.URL
	secret := uid()
	prompt := "old-message\nAuthorization: Bearer " + secret + "\npostgres://user:" + secret + "@db/x\naws_secret_access_key=" + secret + "\n-----BEGIN OPENSSH PRIVATE KEY-----\n" + secret
	must(t, a.Chat("", prompt, "chat", "", pid))
	raw := <-bodies
	out := a.view.Outbound
	if strings.Contains(raw, secret) || strings.Contains(raw, filepath.Base(filepath.Dir(dir))) || raw != out.Payload || len(raw) != out.Bytes || len(out.Blocked) < 3 {
		t.Fatal("incorrect audit")
	}
	thread := a.data.Local.History[0].ID
	must(t, a.Chat("", "followup", "chat", thread, pid))
	if !strings.Contains(<-bodies, "old-message") {
		t.Fatal("history unavailable")
	}
	a.data.Model.Name = "B"
	must(t, a.Chat("", "other", "chat", thread, pid))
	if strings.Contains(<-bodies, "old-message") {
		t.Fatal("provider crossed")
	}
	must(t, a.SavePrivacy(Privacy{Mode: "local", Strict: true, NoHistory: true}))
	done := make(chan error, 1)
	for _, choice := range []string{"deny", "once"} {
		go func() { done <- a.Chat("", "private", "chat", "", pid) }()
		var prompt *Prompt
		for i := 0; i < 100; i++ {
			a.mu.Lock()
			prompt = a.view.Pending
			a.mu.Unlock()
			if prompt != nil {
				break
			}
			time.Sleep(10 * time.Millisecond)
		}
		if prompt == nil || prompt.Name != "model_request" || sent.Load() != 3 {
			t.Fatal("approval timing")
		}
		must(t, a.Decide(prompt.ID, choice))
		e := <-done
		if choice == "deny" && e == nil || choice == "once" && e != nil {
			t.Fatal(choice, e)
		}
	}
	if sent.Load() != 4 {
		t.Fatal("approval count")
	}
	a, e := newApp(a.file)
	must(t, e)
	if len(a.data.Local.History) != 4 {
		t.Fatal("saved private history")
	}
	must(t, a.ClearHistory("", pid, false))
	if len(a.data.Local.History) != 0 {
		t.Fatal("clear history")
	}
}
func TestDPAPIFailureClosed(t *testing.T) {
	file := filepath.Join(t.TempDir(), "workspace.json")
	data := []byte("{\"DPAPI\":\"AQID\"}")
	must(t, os.WriteFile(file, data, 0600))
	if _, e := newApp(file); e == nil {
		t.Fatal("corruption accepted")
	}
	b, e := os.ReadFile(file)
	must(t, e)
	if string(b) != string(data) {
		t.Fatal("destroyed original")
	}
}
func TestProfileRules(t *testing.T) {
	r := RunProfile{Name: "test", Language: "python", Interpreter: "python3", Entry: "main.py"}
	must(t, r.validate())
	for _, field := range []string{"--password demo", "--token=example", "; rm", "$(id)", "https://u:p@host"} {
		x := r
		x.Args = field
		if x.validate() == nil {
			t.Fatal("unsafe args")
		}
	}
	for _, field := range []string{"../tmp/", "/tmp/", "a:b/", "key.pem", "x/../y/", ".ssh/", "*", "**/", "a\\b/"} {
		x := r
		x.Results = field
		if x.validate() == nil {
			t.Fatal("unsafe rule", field)
		}
	}
	r.Install = true
	if r.validate() == nil {
		t.Fatal("system install")
	}
	r.Install = false
	r.Language = "custom"
	r.Interpreter = "powershell"
	if r.validate() == nil {
		t.Fatal("local shell")
	}
}

func TestCompressedOutputConfirmation(t *testing.T) {
	a, _, _ := localFixture(t)
	var sent atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { sent.Store(true) }))
	defer srv.Close()
	ctx := a.auditContext(t.Context(), Privacy{Mode: "cloud"})
	ctx.Value(auditKey{}).(*audit).hasToolData = true
	base := []M{{"role": "system", "content": "policy"}, {"role": "user", "content": "goal"}}
	messages, _ := compact(append(base, M{"role": "tool", "content": strings.Repeat("x", 45000)}), base, []string{"fixture"})
	done := make(chan error, 1)
	go func() {
		_, e := request(ctx, Model{srv.URL, "fixture", 10}, "", messages, true, func(string) {})
		done <- e
	}()
	for i := 0; i < 200; i++ {
		a.mu.Lock()
		pending := a.view.Pending
		a.mu.Unlock()
		if pending != nil {
			must(t, a.Decide(pending.ID, "deny"))
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if e := <-done; e == nil || e.Error() != "denied" || sent.Load() {
		t.Fatal("compressed output escaped")
	}
}
func TestAccountContext(t *testing.T) {
	a, _, _ := localFixture(t)
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		if strings.Contains(string(b), "old-info") {
			t.Error("stale account context")
		}
		fmt.Fprintln(w, "{\"choices\":[{\"message\":{\"content\":\"ok\"}}]}")
	}))
	defer s.Close()
	a.data.Model = Model{s.URL, "test", 10}
	a.data.Privacy = Privacy{Mode: "local", History: true, Memory: true}
	v := &VM{Profile: Profile{ID: "v", User: "one", Pin: "fixture"}}
	v.History = []Task{{ID: "thread", Project: "p", Provider: provider(a.data.Model), HostScope: binding(v), Summary: "old-info"}}
	v.Projects = []Project{{ID: "p", Name: "test", Remote: "/old-info", Binding: binding(v)}}
	v.User = "two"
	a.view.Active = "v"
	a.data.VMs["v"] = v
	must(t, a.Chat("v", "followup", "chat", "thread", "p"))
}

func TestGuestVariableNames(t *testing.T) {
	profile := RunProfile{Name: "Monthly", Language: "python", Interpreter: "python3", Entry: "main.py", RequiredEnv: "DB_USER DB_PASSWORD"}
	plan, e := makePlan(profile, AdapterInfo{})
	must(t, e)
	for _, s := range plan.Steps {
		if s.Type == "run_python" {
			if !strings.Contains(s.Command, "DB_PASSWORD:+present") || !strings.HasSuffix(s.Command, "exec 'python3' -u './main.py'") {
				t.Fatal("missing presence check")
			}
		} else if strings.Contains(s.Command, "DB_PASSWORD") {
			t.Fatal("name sent outside run")
		}
	}
	for _, ref := range []string{"DB_USER=placeholder", "x;exit", "DB_USER\nMORE", "$HOME", "9NAME", "A B C D E F G H I"} {
		profile.RequiredEnv = ref
		if _, e = makePlan(profile, AdapterInfo{}); e == nil {
			t.Fatal("invalid name accepted")
		}
	}
}
