package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func localFixture(t *testing.T) (*App, string, string) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "本地项目")
	must(t, os.Mkdir(dir, 0700))
	a, e := newApp(filepath.Join(t.TempDir(), "workspace.json"))
	must(t, e)
	a.ctx = t.Context()
	pid, e := a.OpenWorkspace("", dir, "")
	must(t, e)
	return a, pid, dir
}
func TestWorkspaceBoundary(t *testing.T) {
	a, pid, dir := localFixture(t)
	other := filepath.Join(filepath.Dir(dir), "other")
	must(t, os.Mkdir(other, 0700))
	target := filepath.Join(other, "outside.txt")
	must(t, os.WriteFile(target, []byte("outside"), 0600))
	oid, e := a.OpenWorkspace("", other, "")
	must(t, e)
	for _, n := range []string{"../other/outside.txt", "..\\other\\outside.txt", "/a", "D:/private", target, "a:stream", "PRN.txt", "a./b", "//host/share", "\\\\?\\D:\\folder", "\\\\.\\pipe", "foo .", "NUL", "a\\b", "FILE~1.txt", "LPT1.ini", ".git/config", ".env.dev", "id_ed25519", "credentials.json", "secrets/key.txt", "config.json"} {
		if _, e := a.ReadLocal("", pid, n); e == nil {
			t.Fatalf("read %s", n)
		}
		if _, e := a.ReviewLocal("", pid, n, "create", "", "test"); e == nil {
			t.Fatalf("write %s", n)
		}
	}
	for _, p := range []string{"\\\\server\\share", "\\\\?\\D:\\fake", dir + "\\..\\other", filepath.VolumeName(dir) + "\\", os.Getenv("USERPROFILE"), os.Getenv("APPDATA")} {
		if _, e := lockRoot(p, ""); e == nil {
			t.Fatal("accepted root", p)
		}
	}
	must(t, os.Link(target, filepath.Join(dir, "linked.txt")))
	if _, e = a.ReadLocal("", pid, "linked.txt"); e == nil {
		t.Fatal("read hard link")
	}
	for _, name := range []string{"normal.py", "configuration.yml", ".env.local", "secrets.json", "file.pyc"} {
		text := "test"
		if name == "configuration.yml" {
			text = "token: " + uid()
		}
		must(t, os.WriteFile(filepath.Join(dir, name), []byte(text), 0600))
	}
	pv, e := inspect(t.Context(), dir)
	must(t, e)
	if len(pv.Files) != 1 || pv.Files[0] != "normal.py" {
		t.Fatal(pv.Files)
	}
	rev, e := a.ReviewLocal("", pid, "normal.py", "edit", hash("test"), "edited")
	must(t, e)
	if _, e = a.ApplyLocal("", oid, rev.Token, true); e == nil {
		t.Fatal("cross workspace")
	}
	rev, e = a.ReviewLocal("", pid, "normal.py", "edit", hash("test"), "edited")
	must(t, e)
	if _, e = a.ApplyLocal("", pid, rev.Token, false); e == nil {
		t.Fatal("denied")
	}
	if _, e = a.ApplyLocal("", pid, rev.Token, true); e == nil {
		t.Fatal("stale grant")
	}
	rev, e = a.ReviewLocal("", pid, "normal.py", "edit", hash("test"), "edited")
	must(t, e)
	must(t, os.WriteFile(filepath.Join(dir, "normal.py"), []byte("newer"), 0600))
	if _, e = a.ApplyLocal("", pid, rev.Token, true); e == nil {
		t.Fatal("concurrent edit overwritten")
	}
	text, e := a.ReadLocal("", pid, "NORMAL.py")
	must(t, e)
	if text.Text != "newer" {
		t.Fatal(text)
	}
	rev, e = a.ReviewLocal("", pid, "normal.py", "edit", text.Hash, "edited")
	must(t, e)
	if !strings.Contains(rev.Diff, "+edited") {
		t.Fatal(rev.Diff)
	}
	backup, e := a.ApplyLocal("", pid, rev.Token, true)
	must(t, e)
	b, e := os.ReadFile(filepath.Join(dir, backup))
	must(t, e)
	if string(b) != "newer" {
		t.Fatal("backup")
	}
	for _, op := range []string{"mkdir", "create", "delete"} {
		name := "sub/f.py"
		if op == "mkdir" {
			name = "sub"
		}
		old := ""
		if op == "delete" {
			old = hash("content")
		}
		r, e := a.ReviewLocal("", pid, name, op, old, "content")
		must(t, e)
		_, e = a.ApplyLocal("", pid, r.Token, true)
		must(t, e)
	}
	if _, e := os.Stat(filepath.Join(dir, "sub/f.py")); !os.IsNotExist(e) {
		t.Fatal(e)
	}
	must(t, a.DeleteLocal("", pid, ""))
	if _, e = os.Stat(filepath.Join(dir, "normal.py")); e != nil {
		t.Fatal("removed source")
	}
}
func TestReplacedRoot(t *testing.T) {
	a, pid, dir := localFixture(t)
	must(t, os.Rename(dir, dir+"-old"))
	must(t, os.Mkdir(dir, 0700))
	if _, e := a.Tree("", pid); e == nil {
		t.Fatal("root identity changed")
	}
}
func TestReparseBoundary(t *testing.T) {
	for _, kind := range []string{"Junction", "SymbolicLink"} {
		t.Run(kind, func(t *testing.T) {
			a, pid, dir := localFixture(t)
			other := t.TempDir()
			must(t, os.WriteFile(filepath.Join(other, "outside.txt"), []byte("outside"), 0600))
			link := filepath.Join(dir, "nested")
			must(t, os.Mkdir(link, 0700))
			rev, e := a.ReviewLocal("", pid, "nested/file", "create", "", "hello")
			must(t, e)
			must(t, os.Remove(link))
			if e = createReparse(kind, link, other); e != nil {
				if kind == "SymbolicLink" {
					t.Skip("OS lacks symlink permission")
				}
				t.Fatal(e)
			}
			if _, e = a.ReadLocal("", pid, "nested/outside.txt"); e == nil {
				t.Fatal("traversal")
			}
			if _, e = a.ApplyLocal("", pid, rev.Token, true); e == nil {
				t.Fatal("reparse race")
			}
			if _, e = a.OpenWorkspace("", link, ""); e == nil {
				t.Fatal("selected reparse root")
			}
			if _, e = os.Stat(filepath.Join(other, "file")); !os.IsNotExist(e) {
				t.Fatal(e)
			}
		})
	}
}

func createReparse(kind, link, other string) error {
	if kind == "SymbolicLink" {
		return os.Symlink(other, link)
	}
	// mklink is part of cmd.exe on supported Windows versions. Avoid requiring
	// PowerShell 7 just to create a junction in this Windows-only test.
	cmd := exec.Command("cmd.exe", "/d", "/c", "mklink", "/J", link, other)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("create junction: %w: %s", err, strings.TrimSpace(string(output)))
	}
	return nil
}

func TestSensitiveTail(t *testing.T) {
	_, _, dir := localFixture(t)
	for k, v := range map[string]string{"plain.txt": "hello", "tail.txt": strings.Repeat("a", 1<<20) + "\ntoken=" + uid(), "split.txt": strings.Repeat("a", (64<<10)-3) + "api_key=" + uid(), "data.bin": "x\x00x"} {
		must(t, os.WriteFile(filepath.Join(dir, k), []byte(v), 0600))
	}
	preview, e := inspect(t.Context(), dir)
	must(t, e)
	if len(preview.Files) != 1 || preview.Files[0] != "plain.txt" {
		t.Fatal(preview.Files)
	}
}
func TestWorkspaceLinkRemoval(t *testing.T) {
	a, pid, dir := localFixture(t)
	_, e := a.SaveProfile("", pid, RunProfile{Name: "draft", Language: "python", Entry: "main.py", Interpreter: "python3"}, true)
	must(t, e)
	v := &VM{Profile: Profile{ID: "vm"}}
	a.data.VMs["vm"] = v
	a.linkFolders(v)
	linked := v.Projects[0]
	if linked.ID == pid || linked.Default == "" || linked.Profiles[0].Target != "" {
		t.Fatal("links")
	}
	v.History = []Task{{ID: "protected", Project: linked.ID, Snapshot: "keep"}}
	a.view.Active = "vm"
	must(t, a.DeleteLocal("vm", linked.ID, ""))
	a.linkFolders(v)
	if len(v.Projects) != 0 || len(a.data.Local.Projects) != 0 || len(v.History) != 1 || !v.History[0].Detached {
		t.Fatal("stale link")
	}
	if _, e = os.Stat(dir); e != nil {
		t.Fatal(e)
	}
}
