package main

import (
	"context"
	"errors"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	"golang.org/x/sys/windows"
	"net"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

var ideNames = map[string]string{"idea": "idea64.exe", "pycharm": "pycharm64.exe", "code": "Code.exe"}

func ideValid(p, name string) bool {
	if name == "" || !strings.EqualFold(filepath.Base(p), name) || !filepath.IsAbs(p) || len(filepath.VolumeName(p)) != 2 {
		return false
	}
	f, e := os.Lstat(p)
	return e == nil && regular(f)
}
func findIDE(kind, configured string) string {
	name := ideNames[kind]
	if name == "" {
		return ""
	}
	if configured != "" {
		if ideValid(configured, name) {
			return configured
		}
		return ""
	}
	for _, dir := range []string{os.Getenv("ProgramFiles"), filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs")} {
		for _, sub := range []string{"Microsoft VS Code", "JetBrains/*/bin", "*/bin"} {
			list, _ := filepath.Glob(filepath.Join(dir, sub, name))
			for _, file := range list {
				if ideValid(file, name) {
					return file
				}
			}
		}
	}
	if p, e := exec.LookPath(name); e == nil && ideValid(p, name) {
		return p
	}
	return ""
}
func (a *App) ChooseIDE(kind string) (string, error) {
	_, e := a.begin()
	if e != nil {
		return "", e
	}
	defer a.end()
	name := ideNames[kind]
	if name == "" {
		return "", errors.New("invalid")
	}
	p, e := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{Title: name, Filters: []runtime.FileFilter{{DisplayName: name, Pattern: name}}})
	if e != nil || p == "" {
		return "", e
	}
	if !ideValid(p, name) {
		return "", errors.New("ideMissing")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.data.IDE == nil {
		a.data.IDE = map[string]string{}
	}
	a.data.IDE[kind] = p
	return p, a.persist()
}
func (a *App) External(id, pid, rel, kind string, approved bool) error {
	if !approved {
		return errors.New("denied")
	}
	return a.workspace(id, pid, func(ctx context.Context, g *guard, p Project) error {
		file := g.root
		if rel != "" {
			if !safeRel(rel) {
				return unsafePath
			}
			sub, e := g.parents(rel, false)
			if e != nil {
				return e
			}
			defer sub.close()
			f, e := g.open(rel)
			if e != nil {
				return e
			}
			defer f.Close()
			file = filepath.Join(g.root, rel)
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if kind == "explorer" {
			cmd := exec.Command(filepath.Join(os.Getenv("SystemRoot"), "explorer.exe"), g.root)
			if rel != "" {
				cmd.Args[1] = "/select," + file
			}
			return cmd.Start()
		}
		if kind == "default" {
			if !slices.Contains(safeExt, strings.ToLower(filepath.Ext(file))) {
				return unsafePath
			}
			target, _ := windows.UTF16PtrFromString(file)
			return windows.ShellExecute(0, nil, target, nil, nil, windows.SW_SHOWNORMAL)
		}
		app := findIDE(kind, a.data.IDE[kind])
		if app == "" || within(g.root, app) {
			return errors.New("ideMissing")
		}
		return exec.Command(app, file).Start()
	})
}
func (a *App) OpenService(id, pid string) error {
	a.mu.Lock()
	p := a.data.VMs[id].project(pid)
	if id == "" || a.view.Active != id || p == nil || p.Binding != binding(a.data.VMs[id]) {
		a.mu.Unlock()
		return errors.New("offline")
	}
	i := p.findProfile(p.Default)
	host := a.data.VMs[id].Host
	if i < 0 || p.Profiles[i].Port == 0 || net.ParseIP(host) == nil {
		a.mu.Unlock()
		return errors.New("invalid")
	}
	u := url.URL{Scheme: "http", Host: net.JoinHostPort(host, strconv.Itoa(p.Profiles[i].Port))}
	a.mu.Unlock()
	runtime.BrowserOpenURL(a.ctx, u.String())
	return nil
}
