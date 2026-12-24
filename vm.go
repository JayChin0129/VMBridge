package main

import (
	"context"
	"errors"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

type Found struct {
	ID, Name, Host, Path, Issue string
	Reachable                   bool
}
type Provider interface {
	Discover(context.Context) ([]Found, string)
}
type workstation struct{}

func vmrun() string {
	dirs := []string{}
	for _, flags := range []uint32{registry.WOW64_32KEY, registry.WOW64_64KEY} {
		k, e := registry.OpenKey(registry.LOCAL_MACHINE, `SOFTWARE\VMware, Inc.\VMware Workstation`, registry.QUERY_VALUE|flags)
		if e == nil {
			s, _, _ := k.GetStringValue("InstallPath")
			k.Close()
			if filepath.IsAbs(s) {
				dirs = append(dirs, s)
			}
		}
	}
	for _, n := range []string{"ProgramFiles(x86)", "ProgramFiles"} {
		dirs = append(dirs, filepath.Join(os.Getenv(n), "VMware", "VMware Workstation"))
	}
	for _, d := range dirs {
		p := filepath.Join(d, "vmrun.exe")
		if _, e := os.Stat(p); e == nil {
			return p
		}
	}
	return ""
}
func run(ctx context.Context, d time.Duration, args ...string) (string, error) {
	ctx, c := context.WithTimeout(ctx, d)
	defer c()
	cmd := exec.CommandContext(ctx, vmrun(), append([]string{"-T", "ws"}, args...)...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	b, e := cmd.Output()
	return strings.TrimSpace(string(b)), e
}
func paths(s string) []string {
	var out []string
	for _, p := range strings.Split(s, "\n") {
		p = strings.TrimSpace(p)
		if filepath.IsAbs(p) && strings.EqualFold(filepath.Ext(p), ".vmx") {
			out = append(out, p)
		}
	}
	return out
}
func (workstation) Discover(ctx context.Context) ([]Found, string) {
	if vmrun() == "" {
		return nil, "noVMware"
	}
	s, e := run(ctx, 8*time.Second, "list")
	if e != nil {
		return nil, "listFailed"
	}
	var out []Found
	for _, p := range paths(s) {
		f := Found{ID: hash(strings.ToLower(filepath.Clean(p))), Name: strings.TrimSuffix(filepath.Base(p), filepath.Ext(p)), Path: p}
		ip, e := run(ctx, 6*time.Second, "getGuestIPAddress", p)
		if e != nil || net.ParseIP(ip) == nil {
			f.Issue = "noIP"
			if state, err := run(ctx, 4*time.Second, "checkToolsState", p); err == nil && state != "running" {
				f.Issue = "noTools"
			}
		} else {
			f.Host = ip
			conn, err := net.DialTimeout("tcp", net.JoinHostPort(ip, "22"), 1200*time.Millisecond)
			if err == nil {
				conn.Close()
				f.Reachable = true
			} else {
				f.Issue = "port22"
			}
		}
		out = append(out, f)
	}
	if len(out) == 0 {
		return nil, "noRunning"
	}
	return out, ""
}
func (a *App) Scan() error {
	ctx, e := a.begin()
	if e != nil {
		return e
	}
	defer a.end()
	var p Provider = workstation{}
	fs, msg := p.Discover(ctx)
	a.mu.Lock()
	defer a.mu.Unlock()
	a.view.Found = fs
	a.view.Diagnostic = msg
	return nil
}
func (a *App) path(id string) string {
	for _, f := range a.view.Found {
		if f.ID == id {
			return f.Path
		}
	}
	return ""
}
func checkpoint(ctx context.Context, p, host, name string, restore bool) error {
	s, e := run(ctx, 10*time.Second, "list")
	if e != nil {
		return errors.New("listFailed")
	}
	ok := false
	for _, path := range paths(s) {
		if path == p {
			ok = true
		}
	}
	if !ok || name == "" {
		return errors.New("noRunning")
	}
	ip, ipErr := run(ctx, 6*time.Second, "getGuestIPAddress", p)
	if ipErr != nil || ip != host {
		return errors.New("noIP")
	}
	s, e = run(ctx, 15*time.Second, "listSnapshots", p)
	if e != nil {
		return errors.New("snapshotFailed")
	}
	n := 0
	for _, v := range strings.Split(s, "\n") {
		if strings.TrimSpace(v) == name {
			n++
		}
	}
	verb := "snapshot"
	if restore {
		if n != 1 {
			return errors.New("snapshotFailed")
		}
		verb = "revertToSnapshot"
	} else {
		dir, _ := windows.UTF16PtrFromString(filepath.Dir(p))
		var free uint64
		if windows.GetDiskFreeSpaceEx(dir, &free, nil, nil) != nil || free < 5<<30 {
			return errors.New("disk")
		}
		if n != 0 {
			return errors.New("snapshotFailed")
		}
	}
	_, e = run(ctx, 5*time.Minute, verb, p, name)
	if e != nil {
		return errors.New("snapshotFailed")
	}
	return nil
}
func (a *App) Restore(id, task, confirmation string) error {
	ctx, e := a.begin()
	if e != nil {
		return e
	}
	defer a.end()
	a.mu.Lock()
	v := a.data.VMs[id]
	p := a.path(id)
	if v == nil || p == "" || a.view.Active != id {
		a.mu.Unlock()
		return errors.New("offline")
	}
	name := ""
	for _, t := range v.History {
		if t.ID == task {
			name = t.Snapshot
		}
	}
	if name == "" || confirmation != name {
		a.mu.Unlock()
		return errors.New("denied")
	}
	a.closeLocked()
	a.mu.Unlock()
	e = checkpoint(ctx, p, v.Host, name, true)
	a.mu.Lock()
	defer a.mu.Unlock()
	delete(v.Memory, "updated")
	if err := a.persist(); err != nil {
		return err
	}
	return e
}
