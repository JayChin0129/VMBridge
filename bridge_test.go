package main

import (
	"fmt"
	"github.com/danieljoos/wincred"
	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

func must(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func TestCompareRules(t *testing.T) {
	for _, r := range [][4]string{
		{"aaa", "aaa", "aaa", ""}, {"a", "b", "a", "push"}, {"a", "a", "b", "pull"}, {"a", "b", "c", "conflict"}, {"a", "b", "b", ""}, {"", "b", "", "new"}, {"a", "a", "", "missing"}, {"a", "", "b", "absent"}, {"", "b", "c", "conflict"}} {
		if status(r[0], r[1], r[2]) != r[3] {
			t.Fatal(r)
		}
	}
}
func TestIgnoreAndDetect(t *testing.T) {
	dir := t.TempDir()
	for name, b := range map[string]string{".gitignore": "*.log\ncache/\n", ".vmbridgeignore": "personal.txt", "personal.txt": "private", "build.log": "ignore", "package.json": `{"scripts":{"test":"should never be executed during detection","build":"test"}}`, "cache/artifact": "", "main.c": ""} {
		file := filepath.Join(dir, name)
		must(t, os.MkdirAll(filepath.Dir(file), 0700))
		must(t, os.WriteFile(file, []byte(b), 0600))
	}
	p, e := inspect(t.Context(), dir)
	must(t, e)
	if len(p.Files) != 2 || p.Test != "npm test" || p.Run != "npm run build" {
		t.Fatal(p.Files, p.Test)
	}
	for input, want := range map[string]string{"go.mod": "go test ./...", "pom.xml": "mvn -B test", "Cargo.toml": "cargo test", "build.gradle": "gradle test", "main.py": "python3 -m pytest -q"} {
		_, test, _ := detect(dir, []string{input})
		if test != want {
			t.Error(input, test)
		}
	}
}

// The fixture serves SFTP over an SSH connection. It never dispatches arbitrary
// commands. Only the repository's isolated example is executed, via Python.
func TestBridgeRoundTrip(t *testing.T) {
	python, e := exec.LookPath("python")
	if e != nil {
		t.Skip("python required for example")
	}
	dir, e := extractDemo(t.TempDir())
	must(t, e)
	var cmds atomic.Int32
	handlers := sftp.InMemHandler()
	guest := t.TempDir()
	pw := uid()
	p, fp := server(t, pw, &cmds, func(s ssh.Channel, r *ssh.Request) bool {
		if r.Type == "subsystem" {
			r.Reply(true, nil)
			go func() { srv := sftp.NewRequestServer(s, handlers); srv.Serve(); srv.Close(); s.Close() }()
			return true
		}
		var x struct{ Command string }
		ssh.Unmarshal(r.Payload, &x)
		if r.Type != "exec" || !strings.HasSuffix(x.Command, " && ( python3 -m unittest discover\n)") {
			return false
		}
		r.Reply(true, nil)
		command := exec.Command(python, "-B", "-m", "unittest", "discover")
		command.Dir = guest
		output, e := command.CombinedOutput()
		code := uint32(0)
		if e != nil {
			code = 1
		}
		s.Stderr().Write(output)
		s.SendRequest("exit-status", false, ssh.Marshal(struct{ N uint32 }{code}))
		s.Close()
		return true
	})
	file := filepath.Join(t.TempDir(), "workspace.json")
	a, e := newApp(file)
	must(t, e)
	a.ctx = t.Context()
	_, e = a.Connect(p, pw, fp)
	must(t, e)
	defer a.Disconnect()
	id := a.view.Active
	v := a.data.VMs[id]
	defer func() {
		if c, e := wincred.GetGenericCredential(secretKey(v.Profile)); e == nil {
			c.Delete()
		}
	}()
	pid, e := a.CreateProject(id, "delivery")
	must(t, e)
	pv, e := a.DropProject(id, pid, dir)
	must(t, e)
	must(t, a.Upload(pv.Token))
	pr := v.project(pid)
	if pr.Test != "python3 -m unittest discover" || pr.Local != dir || len(a.data.Bases[pid]) != 2 {
		t.Fatal(pr)
	}
	if strings.Contains(a.State(), a.data.Bases[pid]["main.py"]) {
		t.Fatal("manifest in UI poll")
	}
	remote := func(fn func(*sftp.Client) error) { t.Helper(); must(t, withFiles(t.Context(), a.client, fn)) }
	materialize := func() {
		remote(func(c *sftp.Client) error {
			for _, n := range []string{"main.py", "test_main.py"} {
				f, e := c.Open(pr.Remote + "/" + n)
				if e != nil {
					return e
				}
				b, e := io.ReadAll(f)
				f.Close()
				if e != nil {
					return e
				}
				if e = os.WriteFile(filepath.Join(guest, n), b, 0600); e != nil {
					return e
				}
			}
			return nil
		})
	}
	materialize()
	r, e := a.RunProject(id, pid, pr.Test)
	must(t, e)
	if r.Code != 1 || !strings.Contains(r.Output, "AssertionError") {
		t.Fatal(r)
	}
	t.Log("example failed at the free shipping threshold as intended")
	scan := func() *BridgePlan { t.Helper(); s, e := a.ScanBridge(id, pid); must(t, e); return s }
	if len(scan().Changes) != 0 {
		t.Fatal("expected no-op")
	}
	name := filepath.Join(dir, "main.py")
	before, e := os.ReadFile(name)
	must(t, e)
	must(t, os.WriteFile(name, append(before, []byte("\n# local edit")...), 0600))
	s := scan()
	if len(s.Changes) != 1 || s.Changes[0].Status != "push" {
		t.Fatal(s.Changes)
	}
	_, e = a.ApplyBridge(id, pid, s.Token, "")
	must(t, e)
	if _, e = a.ApplyBridge(id, pid, s.Token, ""); e == nil {
		t.Fatal("stale token")
	}
	if len(scan().Changes) != 0 {
		t.Fatal("not synced")
	}
	old, e := os.ReadFile(name)
	must(t, e)
	fixed := strings.Replace(string(old), "> 5000", ">= 5000", 1)
	remote(func(c *sftp.Client) error {
		f, e := c.Create(pr.Remote + "/main.py")
		if e != nil {
			return e
		}
		defer f.Close()
		_, e = fmt.Fprint(f, fixed)
		return e
	})
	materialize()
	r, e = a.RunProject(id, pid, pr.Test)
	must(t, e)
	if r.Code != 0 || !strings.Contains(r.Output, "Ran 3 tests") {
		t.Fatal(r)
	}
	t.Log("3 Python checks passed after fixture correction")
	s = scan()
	if len(s.Changes) != 1 || s.Changes[0].Status != "pull" {
		t.Fatal(s.Changes)
	}
	if _, e = a.ApplyBridge(id, pid, s.Token, "main.py"); e == nil {
		t.Fatal("pull without review")
	}
	s = scan()
	diff, e := a.FileDiff(id, pid, s.Token, "main.py")
	must(t, e)
	if !strings.Contains(diff, ">= 5000") {
		t.Fatal(diff)
	}
	backup, e := a.ApplyBridge(id, pid, s.Token, "main.py")
	must(t, e)
	b, e := os.ReadFile(filepath.Join(dir, backup))
	must(t, e)
	if string(b) != string(old) {
		t.Fatal("wrong backup")
	}
	b, e = os.ReadFile(name)
	must(t, e)
	if string(b) != fixed {
		t.Fatal("wrong new copy")
	}
	if len(scan().Changes) != 0 {
		t.Fatal("expected both sides equal")
	}
	next, e := newApp(file)
	must(t, e)
	if next.data.Bases[pid]["main.py"] != hash(fixed) || next.data.VMs[id].project(pid).Last.Code != 0 {
		t.Fatal("persistence")
	}

	newFile := filepath.Join(dir, "added.py")
	must(t, os.WriteFile(newFile, []byte("v1"), 0600))
	s = scan()
	if len(s.Changes) != 1 || s.Changes[0].Status != "new" {
		t.Fatal("new source missing")
	}
	must(t, os.WriteFile(newFile, []byte("v2"), 0600))
	if _, e = a.ApplyBridge(id, pid, s.Token, ""); e == nil {
		t.Fatal("accepted changed source")
	}
	s = scan()
	_, e = a.ApplyBridge(id, pid, s.Token, "")
	must(t, e)
	must(t, os.WriteFile(name, []byte("local edit"), 0600))
	s = scan()
	remote(func(c *sftp.Client) error {
		f, e := c.Create(pr.Remote + "/main.py")
		if e != nil {
			return e
		}
		defer f.Close()
		_, e = fmt.Fprint(f, "guest edit")
		return e
	})
	if _, e = a.ApplyBridge(id, pid, s.Token, ""); e == nil {
		t.Fatal("overwrote concurrent guest edit")
	}
	s = scan()
	if len(s.Changes) != 1 || s.Changes[0].Status != "conflict" {
		t.Fatal(s.Changes)
	}
	if _, e = a.ApplyBridge(id, pid, s.Token, ""); e == nil {
		t.Fatal("pushed a conflict")
	}
	must(t, os.WriteFile(name, []byte("guest edit"), 0600))
	if len(scan().Changes) != 0 {
		t.Fatal("manual merge")
	}
	must(t, os.WriteFile(name, []byte("next local edit"), 0600))
	if scan().Changes[0].Status != "push" {
		t.Fatal("old base retained")
	}
}
