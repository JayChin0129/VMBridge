package main

import (
	"fmt"
	"github.com/pkg/sftp"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFolderUpload(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "project")
	os.MkdirAll(filepath.Join(dir, "src"), 0700)
	os.MkdirAll(filepath.Join(dir, "node_modules"), 0700)
	for _, name := range []string{"src/main.py", ".env", "test.pem", "node_modules/junk"} {
		if e := os.WriteFile(filepath.Join(dir, name), []byte("test"), 0600); e != nil {
			t.Fatal(e)
		}
	}
	p, e := inspect(t.Context(), dir)
	if e != nil || len(p.Files) != 1 || p.Files[0] != "src/main.py" {
		t.Fatal(e, p)
	}
	x, y := net.Pipe()
	defer x.Close()
	defer y.Close()
	server := sftp.NewRequestServer(x, sftp.InMemHandler())
	go server.Serve()
	c, e := sftp.NewClientPipe(y, y)
	if e != nil {
		t.Fatal(e)
	}
	defer c.Close()
	dst, e := transfer(t.Context(), c, p, func(string) {})
	if e != nil {
		t.Fatal(e)
	}
	f, e := c.Open(dst + "/src/main.py")
	if e != nil {
		t.Fatal(e)
	}
	b, e := io.ReadAll(f)
	f.Close()
	if e != nil || string(b) != "test" {
		t.Fatal(e)
	}
	if _, e = transfer(t.Context(), c, p, func(string) {}); e == nil {
		t.Fatal("existing destination accepted")
	}
	p.Remote = "next"
	os.WriteFile(filepath.Join(dir, "src/main.py"), []byte("altered"), 0600)
	if _, e = transfer(t.Context(), c, p, func(string) {}); e == nil {
		t.Fatal("changed file accepted")
	}
}
func TestResume(t *testing.T) {
	file := filepath.Join(t.TempDir(), "workspace.json")
	a, _ := newApp(file)
	a.ctx = t.Context()
	a.view.Active = "vm"
	v := &VM{History: []Task{{ID: "old", Goal: "legacy", Summary: "prior"}, {ID: "unrelated", Goal: "unrelated"}}}
	a.data.VMs["vm"] = v
	pid, e := a.CreateProject("vm", "example")
	if e != nil {
		t.Fatal(e)
	}
	if len(turns(v, "old", pid)) != 0 {
		t.Fatal("cross project history")
	}
	sv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		if !strings.Contains(string(b), "prior") || strings.Contains(string(b), "unrelated") {
			t.Error("context mismatch")
		}
		fmt.Fprintln(w, `{"choices":[{"message":{"content":"continued"}}]}`)
	}))
	defer sv.Close()
	a.data.Model = Model{sv.URL, "fixture", 10}
	a.data.Privacy = Privacy{Mode: "local", History: true}
	if v := a.data.VMs["vm"]; v != nil {
		v.History[0].Provider = provider(a.data.Model)
		v.History[0].HostScope = binding(v)
	}
	if e = a.Chat("vm", "follow-up", "chat", "old", ""); e != nil {
		t.Fatal(e)
	}
	a, e = newApp(file)
	if e != nil {
		t.Fatal(e)
	}
	v = a.data.VMs["vm"]
	if len(turns(v, "old", "")) != 4 || v.History[0].Summary != "continued" || v.project(pid) == nil {
		t.Fatal("resume failed")
	}
}
func TestDeleteLocal(t *testing.T) {
	file := filepath.Join(t.TempDir(), "workspace.json")
	a, _ := newApp(file)
	a.ctx = t.Context()
	a.view.Active = "one"
	v := &VM{Projects: []Project{{ID: "a"}, {ID: "b"}}, History: []Task{{ID: "r", Thread: "q", Project: "a", Summary: "private", Snapshot: "keep"}, {ID: "q", Project: "a", Goal: "private"}, {ID: "z", Project: "a"}, {ID: "other", Project: "b"}}}
	a.data.VMs["one"] = v
	if a.DeleteLocal("two", "a", "") == nil || a.DeleteLocal("one", "", "") == nil || a.DeleteLocal("one", "b", "q") == nil {
		t.Fatal("invalid target")
	}
	a.view.Busy = true
	if a.DeleteLocal("one", "a", "") == nil {
		t.Fatal("busy")
	}
	a.view.Busy = false
	if err := a.DeleteLocal("one", "a", "q"); err != nil {
		t.Fatal(err)
	}
	if len(v.History) != 3 || !v.History[0].Detached || v.History[0].Snapshot != "keep" || len(turns(v, "q", "a")) != 0 || strings.Contains(a.State(), "private") {
		t.Fatal("thread removal")
	}
	if err := a.DeleteLocal("one", "a", ""); err != nil {
		t.Fatal(err)
	}
	a, e := newApp(file)
	if e != nil {
		t.Fatal(e)
	}
	v = a.data.VMs["one"]
	if v.project("a") != nil || v.project("b") == nil || len(v.History) != 2 || v.History[1].ID != "other" {
		t.Fatal("project removal")
	}
	a.view.Active = ""
	a.data.Local.History = []Task{{ID: "offline"}}
	if a.DeleteLocal("", "", "offline") != nil || len(a.data.Local.History) != 0 {
		t.Fatal("offline chat")
	}
}
func TestDropPreview(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "示例项目")
	os.Mkdir(dir, 0700)
	file := filepath.Join(dir, "main.py")
	os.WriteFile(file, []byte("ok"), 0600)
	a, _ := newApp(filepath.Join(t.TempDir(), "workspace.json"))
	a.ctx = t.Context()
	a.data.VMs["vm"] = &VM{Projects: []Project{{ID: "pid"}}}
	a.view.Active = "vm"
	if n, e := a.FolderName(dir); n != "示例项目" || e != nil {
		t.Fatal(n, e)
	}
	if _, e := a.DropProject("vm", "pid", file); e == nil {
		t.Fatal("file accepted")
	}
	if _, e := a.DropProject("other", "pid", dir); e == nil {
		t.Fatal("wrong VM")
	}
	p, e := a.DropProject("vm", "pid", dir)
	if e != nil || len(p.Files) != 1 || p.Files[0] != "main.py" || p.project != "pid" {
		t.Fatal(e)
	}
}
