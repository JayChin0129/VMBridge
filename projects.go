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
	ID, Name, Remote, Local, Kind, Test, Run, Synced, Binding string
	Count                                                     int
	Last                                                      *Report
}
type Preview struct {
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
	if !filepath.IsAbs(dir) || strings.HasPrefix(filepath.ToSlash(dir), "//") || filepath.Dir(dir) == dir {
		return nil, errors.New("invalid")
	}
	fi, err := os.Lstat(dir)
	if err != nil || !fi.IsDir() || fi.Mode()&os.ModeSymlink != 0 {
		return nil, errors.New("folderOnly")
	}
	p := &Preview{Token: uid(), Local: dir, Remote: "VMBridge-" + uid()[:12]}
	ignored, e := ignoreFiles(dir)
	if e != nil {
		return nil, e
	}
	err = filepath.WalkDir(dir, func(file string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		info, e := d.Info()
		if e != nil {
			return e
		}
		data, ok := info.Sys().(*syscall.Win32FileAttributeData)
		if file != dir && ignored(file, d.IsDir()) || skip(d.Name()) || d.Type()&os.ModeSymlink != 0 || ok && data.FileAttributes&syscall.FILE_ATTRIBUTE_REPARSE_POINT != 0 {
			p.Skipped++
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return nil
		}
		if !regular(info) {
			p.Skipped++
			return nil
		}
		rel, e := filepath.Rel(dir, file)
		if e != nil || !filepath.IsLocal(rel) {
			return errors.New("invalid")
		}
		p.Bytes += info.Size()
		if len(p.Files) >= 10000 || p.Bytes > 512<<20 {
			return errors.New("tooLarge")
		}
		p.Files = append(p.Files, filepath.ToSlash(rel))
		p.entries = append(p.entries, info)
		return nil
	})
	if err != nil {
		return nil, err
	}
	if len(p.Files) == 0 {
		return nil, errors.New("emptyUpload")
	}
	p.Kind, p.Test, p.Run = detect(dir, p.Files)
	p.hashes, e = localHashes(ctx, p)
	if e != nil {
		return nil, e
	}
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
	ok := a.view.Active == id && a.data.VMs[id].project(project) != nil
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
	p.vm = id
	p.project = project
	a.mu.Lock()
	a.preview = p
	a.mu.Unlock()
	return p, nil
}
func transfer(ctx context.Context, c *sftp.Client, p *Preview, progress func(string)) (string, error) {
	root, e := os.OpenRoot(p.Local)
	if e != nil {
		return "", e
	}
	defer root.Close()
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
			f, err := root.Open(filepath.FromSlash(name))
			if err != nil {
				return err
			}
			defer f.Close()
			info, err := f.Stat()
			prev := p.entries[i]
			if err != nil || !regular(info) || !os.SameFile(info, prev) || info.Size() != prev.Size() || !info.ModTime().Equal(prev.ModTime()) {
				return errors.New("fileChanged")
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
func (a *App) Upload(token string) error {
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
	if p == nil || token != p.Token || c == nil || p.vm != active {
		return errors.New("invalid")
	}
	defer func() { a.mu.Lock(); a.view.Progress = ""; a.mu.Unlock() }()
	var dst string
	e = withFiles(ctx, c, func(client *sftp.Client) error {
		var err error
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
	project.Kind = p.Kind
	project.Test = p.Test
	project.Run = p.Run
	project.Count = len(p.Files)
	project.Last = nil
	project.Synced = now()
	project.Binding = binding(a.data.VMs[p.vm])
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
	a.preview = nil
	a.plan = nil
	a.view.Logs = nil
	a.view.Answer = ""
	a.view.Tokens = 0
	return nil
}
func (a *App) FolderName(dir string) (string, error) {
	if !filepath.IsAbs(dir) || strings.HasPrefix(filepath.ToSlash(dir), "//") || filepath.Dir(dir) == dir {
		return "", errors.New("folderOnly")
	}
	fi, e := os.Lstat(dir)
	if e != nil || !fi.IsDir() || fi.Mode()&os.ModeSymlink != 0 || skip(fi.Name()) {
		return "", errors.New("folderOnly")
	}
	return fi.Name(), nil
}
