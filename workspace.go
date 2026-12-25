package main

import (
	"context"
	"errors"
	"github.com/pmezard/go-difflib/difflib"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

func (a *App) owner(id string) *VM {
	if id == "" {
		return &a.data.Local
	}
	return a.data.VMs[id]
}

// Local records exist independently. The active guest gets its own project ID,
// binding, history, profile set and sync baseline.
func (a *App) linkFolders(v *VM) {
	if v == nil || v == &a.data.Local {
		return
	}
	for _, w := range a.data.Local.Projects {
		found := false
		for i := range v.Projects {
			p := &v.Projects[i]
			if p.Root == "" && strings.EqualFold(p.Local, w.Local) {
				p.Root = w.Root
			}
			if p.Root == w.Root && w.Root != "" {
				found = true
				break
			}
		}
		if !found {
			linked := Project{ID: uid(), Name: w.Name, Kind: w.Kind, Root: w.Root, Local: w.Local}
			for _, profile := range w.Profiles {
				def := profile.ID == w.Default
				profile.ID = uid()
				profile.Target = ""
				profile.Installed = ""
				profile.LastSuccess = ""
				if def {
					linked.Default = profile.ID
				}
				linked.Profiles = append(linked.Profiles, profile)
			}
			v.Projects = append(v.Projects, linked)
		}
	}
}
func (a *App) OpenWorkspace(id, dir, name string) (string, error) {
	ctx, e := a.begin()
	if e != nil {
		return "", e
	}
	defer a.end()
	if dir == "" {
		dir, e = runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{Title: "VMBridge · Windows"})
		if e != nil || dir == "" {
			return "", e
		}
	}
	g, e := lockRoot(dir, "")
	if e != nil {
		return "", e
	}
	defer g.close()
	name = strings.TrimSpace(name)
	if name == "" {
		name = filepath.Base(dir)
	}
	if len(name) > 160 || invisible.MatchString(name) || redact(name) != name {
		return "", errors.New("invalid")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	v := a.owner(id)
	if v == nil || id != a.view.Active || ctx.Err() != nil {
		return "", errors.New("offline")
	}
	for _, w := range a.data.Local.Projects {
		if w.Root == g.identity {
			a.linkFolders(v)
			for _, p := range v.Projects {
				if p.Root == g.identity {
					return p.ID, a.persist()
				}
			}
		}
		if within(w.Local, dir) || within(dir, w.Local) {
			return "", errors.New("overlap")
		}
	}
	var files []string
	list, e := os.ReadDir(dir)
	if e != nil {
		return "", e
	}
	for _, d := range list {
		if !d.IsDir() && safeRel(d.Name()) {
			files = append(files, d.Name())
		}
	}
	kind, _, _ := detect(dir, files)
	localOld, vOld := a.data.Local.Projects, v.Projects
	a.data.Local.Projects = append(localOld, Project{ID: uid(), Local: dir, Name: name, Root: g.identity, Kind: kind})
	a.linkFolders(v)
	if e = a.persist(); e != nil {
		v.Projects = vOld
		a.data.Local.Projects = localOld
		return "", e
	}
	a.preview = nil
	a.plan = nil
	a.edit = nil
	for _, p := range v.Projects {
		if p.Root == g.identity {
			return p.ID, nil
		}
	}
	return "", errors.New("invalid")
}
func (a *App) workspace(id, pid string, fn func(context.Context, *guard, Project) error) error {
	ctx, e := a.begin()
	if e != nil {
		return e
	}
	defer a.end()
	a.mu.Lock()
	p := a.owner(id).project(pid)
	if id != a.view.Active || p == nil || p.Root == "" {
		a.mu.Unlock()
		return errors.New("bindAgain")
	}
	pr := *p
	a.mu.Unlock()
	g, e := lockRoot(pr.Local, pr.Root)
	if e != nil {
		return e
	}
	defer g.close()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return fn(ctx, g, pr)
}

type LocalTree struct {
	Files, Dirs, Pending, Jars []string
	Skipped                    int
	Info                       AdapterInfo
}

func (a *App) Tree(id, pid string) (LocalTree, error) {
	var out LocalTree
	e := a.workspace(id, pid, func(ctx context.Context, g *guard, p Project) error {
		all, e := scanFolder(ctx, g, false)
		if e != nil {
			return e
		}
		out.Files, out.Dirs = all.Files, all.Dirs
		var pom []byte
		if all.Kind == "Java · Maven" {
			pom, _ = g.read("pom.xml", 512<<10)
		}
		out.Info = adapterInfo(all.Files, pom)
		if out.Info.Language == "maven" {
			out.Jars = localJars(g)
		}
		scan, e := scanFolder(ctx, g, true)
		if e != nil && e.Error() != "emptyUpload" {
			return e
		}
		if scan != nil {
			out.Skipped = scan.Skipped
			for _, n := range scan.Files {
				if a.data.Bases[pid][n] != scan.hashes[n] {
					out.Pending = append(out.Pending, n)
				}
			}
		}
		return nil
	})
	return out, e
}

type LocalFile struct{ Text, Hash string }

func (a *App) ReadLocal(id, pid, name string) (LocalFile, error) {
	var out LocalFile
	e := a.workspace(id, pid, func(_ context.Context, g *guard, _ Project) error {
		if !safeRel(name) {
			return unsafePath
		}
		b, e := g.read(name, 96<<10)
		if e != nil {
			return e
		}
		if !utf8.Valid(b) || strings.IndexByte(string(b), 0) >= 0 || suspectFile(b) {
			return unsafePath
		}
		out = LocalFile{string(b), hash(string(b))}
		return nil
	})
	return out, e
}

type EditReview struct {
	Token, Diff                        string
	id, pid, root, name, old, body, op string
}

func (a *App) ReviewLocal(id, pid, name, op, expected, body string) (*EditReview, error) {
	var rev *EditReview
	err := a.workspace(id, pid, func(ctx context.Context, g *guard, p Project) error {
		if !safeRel(name) || len(body) > 96<<10 || strings.Count(body, "\n") > 3000 || suspectFile([]byte(body)) || strings.ContainsRune(body, 0) {
			return unsafePath
		}
		var before string
		switch op {
		case "delete", "edit":
			b, e := g.read(name, 96<<10)
			if e != nil || hash(string(b)) != expected || !utf8.Valid(b) || suspectFile(b) || strings.Count(string(b), "\n") > 3000 {
				return errors.New("fileChanged")
			}
			before = string(b)
			if op == "delete" {
				body = ""
			}
		case "create", "mkdir":
			if expected != "" {
				return unsafePath
			}
			sub, e := g.parents(name, false)
			if e != nil {
				return e
			}
			defer sub.close()
			if _, e = os.Lstat(filepath.Join(g.root, name)); !os.IsNotExist(e) {
				return errors.New("conflict")
			}
		default:
			return unsafePath
		}
		diff, e := difflib.GetUnifiedDiffString(difflib.UnifiedDiff{A: difflib.SplitLines(before), B: difflib.SplitLines(body), FromFile: name, ToFile: name, Context: 3})
		if e != nil {
			return e
		}
		rev = &EditReview{uid(), op + " · " + name + "\n" + diff, id, pid, p.Root, name, expected, body, op}
		a.mu.Lock()
		defer a.mu.Unlock()
		if ctx.Err() != nil {
			return ctx.Err()
		}
		a.edit = rev
		return nil
	})
	return rev, err
}
func (a *App) ApplyLocal(id, pid, token string, approved bool) (string, error) {
	var backup string
	e := a.workspace(id, pid, func(ctx context.Context, g *guard, p Project) error {
		a.mu.Lock()
		r := a.edit
		a.edit = nil
		a.plan = nil
		a.preview = nil
		a.mu.Unlock()
		if !approved || r == nil || r.id != id || r.pid != pid || r.root != p.Root || token != r.Token || ctx.Err() != nil {
			return errors.New("denied")
		}
		if r.op == "mkdir" {
			sub, e := g.parents(r.name, false)
			if e != nil {
				return e
			}
			defer sub.close()
			return os.Mkdir(filepath.Join(g.root, r.name), 0700)
		}
		var e error
		backup, e = g.replace(r.name, r.old, []byte(r.body), r.op == "delete", false)
		return e
	})
	return backup, e
}

func (a *App) clearReview() {
	a.preview = nil
	a.plan = nil
	a.edit = nil
	a.verified = nil
	a.view.Outbound = nil
	a.clearRunLocked()
	a.view.Logs = nil
	a.view.Answer = ""
}

// A workspace record and its per-guest links are removed as a single save.
// Retain detached snapshot handles. Never unlink any local or guest file.
func (a *App) removeRoot(identity string) error {
	old := map[*VM]VM{}
	bases := maps.Clone(a.data.Bases)
	remove := func(v *VM) {
		old[v] = *v
		removed := map[string]bool{}
		var projects []Project
		for _, p := range v.Projects {
			if p.Root == identity {
				removed[p.ID] = true
				delete(a.data.Bases, p.ID)
			} else {
				projects = append(projects, p)
			}
		}
		var history []Task
		for _, x := range v.History {
			if !removed[x.Project] || x.Detached {
				history = append(history, x)
			} else if x.Snapshot != "" {
				history = append(history, Task{ID: x.ID, Date: x.Date, Snapshot: x.Snapshot, Detached: true})
			}
		}
		v.Projects = projects
		v.History = history
	}
	remove(&a.data.Local)
	for _, v := range a.data.VMs {
		remove(v)
	}
	if e := a.persist(); e != nil {
		for v, state := range old {
			*v = state
		}
		a.data.Bases = bases
		return e
	}
	a.clearReview()
	return nil
}
