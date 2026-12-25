package main

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"github.com/pkg/sftp"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

type Project struct {
	Profiles                                                  []RunProfile
	Default                                                   string
	Root                                                      string
	ID, Name, Remote, Local, Kind, Test, Run, Synced, Binding string
	Count                                                     int
	Last                                                      *Report
}
type Preview struct {
	root                                  string
	Dirs                                  []string
	clientID                              string
	Token, Local, Remote, Kind, Test, Run string
	hashes                                map[string]string
	Files                                 []string
	Bytes                                 int64
	Skipped                               int
	vm, project                           string
	entries                               []fs.FileInfo
}

func (v *VM) project(id string) *Project {
	if v != nil && id != "" {
		for i := range v.Projects {
			if v.Projects[i].ID == id {
				return &v.Projects[i]
			}
		}
	}
	return nil
}
func (a *App) CreateProject(id, name string) (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	v := a.data.VMs[id]
	name = strings.TrimSpace(name)
	if a.view.Busy || id != a.view.Active || v == nil || name == "" || len(name) > 150 || invisible.MatchString(name) {
		return "", errors.New("invalid")
	}
	for _, p := range v.Projects {
		if strings.EqualFold(name, p.Name) {
			return "", errors.New("duplicate")
		}
	}
	p := Project{ID: uid(), Name: name}
	v.Projects = append(v.Projects, p)
	if e := a.persist(); e != nil {
		v.Projects = v.Projects[:len(v.Projects)-1]
		return "", e
	}
	return p.ID, nil
}
func skip(name string) bool {
	s := strings.ToLower(name)
	if privateName(s) || strings.HasPrefix(s, "env.") || strings.HasSuffix(s, ".pyc") || s == "target" || s == "dist" || s == "__pypackages__" {
		return true
	}
	switch s {
	case "node_modules", "__pycache__", "venv", "id_rsa", "id_ed25519", "id_ecdsa", "id_dsa", "credentials", "credentials.json", "secrets.json", "desktop.ini", "thumbs.db":
		return true
	}
	switch filepath.Ext(s) {
	case ".key", ".pem", ".pfx", ".p12", ".ppk", ".jks", ".kdbx":
		return true
	}
	return strings.HasPrefix(s, ".") || invisible.MatchString(s)
}
func regular(info fs.FileInfo) bool {
	data, ok := info.Sys().(*syscall.Win32FileAttributeData)
	return info.Mode().IsRegular() && (!ok || data.FileAttributes&syscall.FILE_ATTRIBUTE_REPARSE_POINT == 0)
}
func inspect(ctx context.Context, dir string) (*Preview, error) {
	g, e := lockRoot(dir, "")
	if e != nil {
		return nil, e
	}
	defer g.close()
	return scanFolder(ctx, g, true)
}
func scanFolder(ctx context.Context, g *guard, syncOnly bool) (*Preview, error) {
	dir := g.root
	p := &Preview{Token: uid(), Local: dir, root: g.identity, Remote: "VMBridge-" + uid()[:12]}
	ignored, e := ignoreFiles(g)
	if e != nil {
		return nil, e
	}
	var walk func(string, int) error
	walk = func(rel string, depth int) error {
		if depth > 64 || p.Skipped+len(p.Files) > 30000 {
			return errors.New("tooLarge")
		}
		here := filepath.Join(dir, rel)
		if rel != "" {
			sub := &guard{}
			if err := sub.pin(here); err != nil {
				return err
			}
			defer sub.close()
		}
		list, err := os.ReadDir(here)
		if err != nil {
			return err
		}
		for _, d := range list {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			n := filepath.ToSlash(filepath.Join(rel, d.Name()))
			if !safeRel(n) || d.Type()&os.ModeSymlink != 0 || syncOnly && (strings.EqualFold(d.Name(), "VMBridge-results") || ignored(filepath.Join(dir, n), d.IsDir())) {
				p.Skipped++
				continue
			}
			st, err := d.Info()
			if err != nil {
				return err
			}
			if a, ok := st.Sys().(*syscall.Win32FileAttributeData); ok && a.FileAttributes&syscall.FILE_ATTRIBUTE_REPARSE_POINT != 0 {
				p.Skipped++
				continue
			}
			if d.IsDir() {
				if !syncOnly {
					p.Dirs = append(p.Dirs, n)
				}
				if err = walk(n, depth+1); err != nil {
					return err
				}
				continue
			}
			if !regular(st) {
				p.Skipped++
				continue
			}
			if len(p.Files) >= 10000 || syncOnly && p.Bytes+st.Size() > 512<<20 {
				return errors.New("tooLarge")
			}
			f, err := g.open(n)
			if errors.Is(err, unsafePath) {
				p.Skipped++
				continue
			}
			if err != nil {
				return err
			}
			info, err := f.Stat()
			f.Close()
			if err != nil {
				return err
			}
			p.Files = append(p.Files, n)
			p.entries = append(p.entries, info)
			p.Bytes += info.Size()
		}
		return nil
	}
	if e = walk("", 0); e != nil {
		return nil, e
	}
	if syncOnly {
		p.hashes, e = localHashes(ctx, p, g)
		if e != nil {
			return nil, e
		}
		if len(p.Files) == 0 {
			return nil, errors.New("emptyUpload")
		}
	}
	p.Kind, p.Test, p.Run = detect(dir, p.Files)
	return p, nil
}
func (a *App) PickProject(id, project string) (*Preview, error) { return a.prepare(id, project, "") }
func (a *App) DropProject(id, project, dir string) (*Preview, error) {
	if dir == "" {
		return nil, errors.New("folderOnly")
	}
	return a.prepare(id, project, dir)
}
func (a *App) prepare(id, project, dir string) (*Preview, error) {
	ctx, e := a.begin()
	if e != nil {
		return nil, e
	}
	defer a.end()
	a.mu.Lock()
	item := a.data.VMs[id].project(project)
	ok := a.view.Active == id && item != nil
	var expected, clientID string
	if ok {
		expected = item.Root
		clientID = binding(a.data.VMs[id])
		if dir == "" && expected != "" {
			dir = item.Local
		}
	}
	a.preview = nil
	a.mu.Unlock()
	if !ok {
		return nil, errors.New("offline")
	}
	if dir == "" {
		dir, e = runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{Title: "VMBridge · Windows project"})
		if e != nil || dir == "" {
			return nil, e
		}
	}
	p, e := inspect(ctx, dir)
	if e != nil {
		return nil, e
	}
	if expected != "" && p.root != expected {
		return nil, errors.New("rootChanged")
	}
	p.clientID = clientID
	p.vm = id
	p.project = project
	a.mu.Lock()
	a.preview = p
	a.mu.Unlock()
	return p, nil
}
func transfer(ctx context.Context, c *sftp.Client, p *Preview, progress func(string)) (string, error) {
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	root, e := lockRoot(p.Local, p.root)
	if e != nil {
		return "", e
	}
	defer root.close()
	home, e := c.Getwd()
	if e != nil {
		return "", e
	}
	dst := path.Join(home, p.Remote)
	if e = c.Mkdir(dst); e != nil {
		return "", e
	}
	made := map[string]bool{dst: true}
	for i, name := range p.Files {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		progress(fmt.Sprintf("%d / %d · %s", i+1, len(p.Files), name))
		target := path.Join(dst, name)
		parent := path.Dir(target)
		if !made[parent] {
			if e = c.MkdirAll(parent); e != nil {
				return "", e
			}
			made[parent] = true
		}
		e = func() error {
			f, err := root.open(name)
			if err != nil {
				return err
			}
			defer f.Close()
			info, err := f.Stat()
			prev := p.entries[i]
			if err != nil || !regular(info) || !os.SameFile(info, prev) || info.Size() != prev.Size() || !info.ModTime().Equal(prev.ModTime()) {
				return errors.New("fileChanged")
			}
			if err = verifySource(f, p.hashes[name]); err != nil {
				return err
			}
			out, err := c.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY)
			if err != nil {
				return err
			}
			h := sha256.New()
			_, err = io.CopyN(io.MultiWriter(out, h), f, info.Size())
			if err == nil && digest(h) != p.hashes[name] {
				err = errors.New("fileChanged")
			}
			closeErr := out.Close()
			if err != nil {
				return err
			}
			return closeErr
		}()
		if e != nil {
			return "", e
		}
	}
	return dst, nil
}
func (a *App) Upload(token string) error { return a.BindFolder(token, "", true) }
func (a *App) BindFolder(token, parent string, upload bool) error {
	if parent != "" && !safeRel(parent) {
		return unsafePath
	}
	ctx, e := a.begin()
	if e != nil {
		return e
	}
	defer a.end()
	ctx, cancel := context.WithTimeout(ctx, 15*time.Minute)
	defer cancel()
	a.mu.Lock()
	p := a.preview
	a.preview = nil
	c := a.client
	active := a.view.Active
	a.mu.Unlock()
	if p == nil || token != p.Token || c == nil || p.vm != active || a.data.VMs[active] == nil || p.clientID != binding(a.data.VMs[active]) {
		return errors.New("invalid")
	}
	defer func() { a.mu.Lock(); a.view.Progress = ""; a.mu.Unlock() }()
	var dst string
	e = withFiles(ctx, c, func(client *sftp.Client) error {
		var err error
		if parent != "" {
			home, e := client.Getwd()
			if e != nil {
				return e
			}
			cur := home
			for _, part := range strings.Split(parent, "/") {
				cur = path.Join(cur, part)
				st, e := client.Lstat(cur)
				if e != nil || !st.IsDir() || st.Mode()&os.ModeSymlink != 0 {
					return unsafePath
				}
			}
			p.Remote = path.Join(parent, p.Remote)
		}
		if !upload {
			p.Files = nil
			p.hashes = map[string]string{}
		}
		dst, err = transfer(ctx, client, p, a.progress)
		return err
	})
	if e != nil {
		return e
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	project := a.data.VMs[p.vm].project(p.project)
	if ctx.Err() != nil || a.client != c || project == nil {
		return errors.New("offline")
	}
	old := *project
	before := a.data.Bases[project.ID]
	project.Remote = dst
	project.Local = p.Local
	project.Root = p.root
	project.Kind = p.Kind
	project.Test = p.Test
	project.Run = p.Run
	project.Count = len(p.Files)
	project.Last = nil
	project.Synced = now()
	project.Binding = binding(a.data.VMs[p.vm])
	if old.Remote == "" {
		project.Profiles = append([]RunProfile(nil), project.Profiles...)
		for i := range project.Profiles {
			project.Profiles[i].Target = project.target()
		}
	}
	if old.Remote != "" && old.Remote != project.Remote {
		project.Default = ""
	}
	a.data.Bases[project.ID] = p.hashes
	a.plan = nil
	if e = a.persist(); e != nil {
		*project = old
		a.data.Bases[project.ID] = before
	}
	return e
}

// DeleteLocal removes either one thread or one project and its threads.
// Snapshot handles survive so the user can still restore them independently.
func (a *App) DeleteLocal(id, pid, thread string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.view.Busy {
		return errors.New("busy")
	}
	if a.view.Active != id || pid == "" && thread == "" {
		return errors.New("invalid")
	}
	v := a.data.VMs[id]
	if id == "" {
		v = &a.data.Local
	}
	if v == nil || pid != "" && v.project(pid) == nil {
		return errors.New("invalid")
	}
	before := *v
	if thread == "" && v.project(pid).Root != "" {
		return a.removeRoot(v.project(pid).Root)
	}
	if thread == "" {
		v.Projects = nil
		for _, p := range before.Projects {
			if p.ID != pid {
				v.Projects = append(v.Projects, p)
			}
		}
	}
	var retained []Task
	found := thread == ""
	for _, x := range before.History {
		if x.Detached || x.Project != pid || thread != "" && threadID(x) != thread {
			retained = append(retained, x)
			continue
		}
		found = true
		if x.Snapshot != "" {
			retained = append(retained, Task{ID: x.ID, Snapshot: x.Snapshot, Date: x.Date, Detached: true})
		}
	}
	if !found {
		return errors.New("invalid")
	}
	v.History = retained
	base := a.data.Bases[pid]
	if thread == "" {
		delete(a.data.Bases, pid)
	}
	if e := a.persist(); e != nil {
		*v = before
		if thread == "" {
			a.data.Bases[pid] = base
		}
		return e
	}
	a.clearReview()
	a.view.Logs = nil
	a.view.Answer = ""
	a.view.Tokens = 0
	return nil
}
func (a *App) FolderName(dir string) (string, error) {
	g, e := lockRoot(dir, "")
	if e != nil {
		return "", errors.New("folderOnly")
	}
	defer g.close()
	return filepath.Base(dir), nil
}
