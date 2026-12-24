package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"github.com/pkg/sftp"
	"github.com/pmezard/go-difflib/difflib"
	"golang.org/x/crypto/ssh"
	"io"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

type Change struct {
	Name, Status  string
	Bytes         int64
	local, remote string
}
type BridgePlan struct {
	Token, Kind, Test, Run string
	Changes                []Change
	Count, Skipped         int
	Bytes                  int64
	vm, pid                string
	base                   map[string]string
	reviewed               string
	client                 *ssh.Client
}
type Report struct {
	Command, Date, Output string
	Code                  int
	Millis                int64
	Truncated             bool
}

func binding(v *VM) string { return hash(v.ID + "\x00" + v.User + "\x00" + v.Pin) }
func status(base, local, remote string) string {
	switch {
	case local == "":
		return "absent"
	case local == remote:
		return ""
	case base == "":
		if remote == "" {
			return "new"
		}
		return "conflict"
	case remote == "":
		return "missing"
	case base == local:
		return "pull"
	case base == remote:
		return "push"
	default:
		return "conflict"
	}
}
func (p *BridgePlan) lookup(name string) *Change {
	for i := range p.Changes {
		if p.Changes[i].Name == name {
			return &p.Changes[i]
		}
	}
	return nil
}
func (a *App) progress(s string) { a.mu.Lock(); a.view.Progress = s; a.mu.Unlock() }

func withFiles(ctx context.Context, c *ssh.Client, fn func(*sftp.Client) error) error {
	s, e := c.NewSession()
	if e != nil {
		return e
	}
	defer s.Close()
	stop := context.AfterFunc(ctx, func() { s.Close() })
	defer stop()
	rd, e := s.StdoutPipe()
	if e != nil {
		return e
	}
	wr, e := s.StdinPipe()
	if e != nil {
		return e
	}
	if e = s.RequestSubsystem("sftp"); e != nil {
		return errors.New("sftp")
	}
	client, e := sftp.NewClientPipe(rd, wr)
	if e != nil {
		return e
	}
	defer client.Close()
	return fn(client)
}
func (a *App) bridge(id, pid, token string, fn func(context.Context, Project, *BridgePlan) error) error {
	ctx, e := a.begin()
	if e != nil {
		return e
	}
	defer a.end()
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	defer a.progress("")
	a.mu.Lock()
	v := a.data.VMs[id]
	p := v.project(pid)
	if a.client == nil || id != a.view.Active || p == nil || p.Local == "" || p.Binding != binding(v) || !path.IsAbs(p.Remote) || !strings.HasPrefix(path.Base(p.Remote), "VMBridge-") {
		a.mu.Unlock()
		return errors.New("bindAgain")
	}
	plan := a.plan
	if token == "" {
		a.plan = nil
		plan = &BridgePlan{Token: uid(), client: a.client, vm: id, pid: pid, base: map[string]string{}}
		for n, h := range a.data.Bases[pid] {
			plan.base[n] = h
		}
	} else if plan == nil || plan.Token != token || plan.vm != id || plan.pid != pid || plan.client != a.client {
		a.mu.Unlock()
		return errors.New("fileChanged")
	}
	copy := *p
	a.mu.Unlock()
	return fn(ctx, copy, plan)
}

// Only inspect paths from the local manifest. Never follow guest symlinks.
func remoteInfo(c *sftp.Client, root, name string, dirs map[string]bool) (fs.FileInfo, error) {
	if !fs.ValidPath(name) || name == "." {
		return nil, errors.New("unsafePath")
	}
	dir := root
	parts := strings.Split(name, "/")
	for i := 0; i < len(parts); i++ {
		if i > 0 {
			dir = path.Join(dir, parts[i-1])
		}
		if dirs[dir] {
			continue
		}
		st, e := c.Lstat(dir)
		if e != nil {
			if i > 0 && os.IsNotExist(e) {
				return nil, nil
			}
			return nil, e
		}
		if !st.IsDir() || st.Mode()&os.ModeSymlink != 0 {
			return nil, errors.New("unsafePath")
		}
		dirs[dir] = true
	}
	st, e := c.Lstat(path.Join(root, name))
	if os.IsNotExist(e) {
		return nil, nil
	}
	if e != nil {
		return nil, e
	}
	if !st.Mode().IsRegular() || st.Size() > 512<<20 {
		return nil, errors.New("unsafePath")
	}
	return st, nil
}
func remoteHash(c *sftp.Client, file string) (string, error) {
	f, e := c.Open(file)
	if e != nil {
		return "", e
	}
	defer f.Close()
	h := sha256.New()
	n, e := io.Copy(h, io.LimitReader(f, (512<<20)+1))
	if e != nil {
		return "", e
	}
	if n > 512<<20 {
		return "", errors.New("tooLarge")
	}
	return digest(h), nil
}

// GNU coreutils can compare file content without downloading unchanged files.
// Non-GNU guests fall back to reading the same reviewed paths over SFTP.
func guestHashes(ctx context.Context, c *sftp.Client, client *ssh.Client, root string, names []string, out map[string]string) error {
	fast := client != nil
	for len(names) > 0 {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		n, size := 0, 0
		for n < len(names) && size+len(names[n])+70 < 7500 {
			size += len(names[n]) + 70
			n++
		}
		if n == 0 {
			n = 1
			fast = false
		}
		batch := names[:n]
		names = names[n:]
		if fast {
			var args []string
			for _, name := range batch {
				args = append(args, quote(name))
			}
			r := execSSH(ctx, client, "cd "+quote(root)+" && /usr/bin/sha256sum -z -- "+strings.Join(args, " "))
			lines := strings.Split(r.Out, "\x00")
			if r.Code == 0 && !r.Truncated && len(lines) == n+1 {
				ok := true
				for i, name := range batch {
					line := lines[i]
					if len(line) < 66 || line[66:] != name || strings.Trim(line[:64], "0123456789abcdef") != "" {
						ok = false
						break
					}
					out[name] = line[:64]
				}
				if ok {
					continue
				}
			}
			fast = false
		}
		for _, name := range batch {
			h, e := remoteHash(c, path.Join(root, name))
			if e != nil {
				return e
			}
			out[name] = h
		}
	}
	return nil
}
func compare(ctx context.Context, c *sftp.Client, pr Project, p *BridgePlan, local *Preview) error {
	remote := map[string]string{}
	dirs := map[string]bool{}
	var names []string
	for _, name := range local.Files {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		st, e := remoteInfo(c, pr.Remote, name, dirs)
		if e != nil {
			return e
		}
		if st != nil {
			names = append(names, name)
		}
	}
	if e := guestHashes(ctx, c, p.client, pr.Remote, names, remote); e != nil {
		return e
	}
	p.Kind, p.Test, p.Run = local.Kind, local.Test, local.Run
	p.Count, p.Skipped = len(local.Files), local.Skipped
	for i, name := range local.Files {
		l, r := local.hashes[name], remote[name]
		kind := status(p.base[name], l, r)
		if kind == "" {
			p.base[name] = l
			continue
		}
		size := local.entries[i].Size()
		if kind == "new" || kind == "push" {
			p.Bytes += size
		}
		p.Changes = append(p.Changes, Change{name, kind, size, l, r})
	}
	for name := range p.base {
		if local.hashes[name] == "" {
			p.Changes = append(p.Changes, Change{Name: name, Status: "absent"})
		}
	}
	sort.Slice(p.Changes, func(i, j int) bool { return p.Changes[i].Name < p.Changes[j].Name })
	return nil
}
func (a *App) ScanBridge(id, pid string) (*BridgePlan, error) {
	var out *BridgePlan
	e := a.bridge(id, pid, "", func(ctx context.Context, pr Project, p *BridgePlan) error {
		a.progress("Windows · SHA-256")
		local, e := inspect(ctx, pr.Local)
		if e != nil {
			return e
		}
		a.progress(fmt.Sprintf("Linux · %d", len(local.Files)))
		e = withFiles(ctx, p.client, func(c *sftp.Client) error { return compare(ctx, c, pr, p, local) })
		if e != nil {
			return e
		}
		a.mu.Lock()
		defer a.mu.Unlock()
		if a.client != p.client || ctx.Err() != nil {
			return errors.New("offline")
		}
		// A manual merge can leave both copies equal to a new version.
		// Remember that common base even if no transfer is necessary.
		if old := a.data.Bases[pid]; !maps.Equal(old, p.base) {
			a.data.Bases[pid] = maps.Clone(p.base)
			if e := a.persist(); e != nil {
				a.data.Bases[pid] = old
				return e
			}
		}
		a.plan = p
		out = p
		return nil
	})
	return out, e
}
func readPair(c *sftp.Client, pr Project, x *Change) ([]byte, []byte, error) {
	if x == nil || x.local == "" || x.Bytes > 96<<10 {
		return nil, nil, errors.New("diffSize")
	}
	root, e := os.OpenRoot(pr.Local)
	if e != nil {
		return nil, nil, e
	}
	defer root.Close()
	b, e := root.ReadFile(filepath.FromSlash(x.Name))
	if e != nil || hash(string(b)) != x.local {
		return nil, nil, errors.New("fileChanged")
	}
	st, e := remoteInfo(c, pr.Remote, x.Name, map[string]bool{})
	if e != nil {
		return nil, nil, e
	}
	var r []byte
	if st != nil {
		if st.Size() > 96<<10 {
			return nil, nil, errors.New("diffSize")
		}
		f, e := c.Open(path.Join(pr.Remote, x.Name))
		if e != nil {
			return nil, nil, e
		}
		defer f.Close()
		r, e = io.ReadAll(io.LimitReader(f, 96<<10+1))
		if e != nil || hash(string(r)) != x.remote {
			return nil, nil, errors.New("fileChanged")
		}
	} else if x.remote != "" {
		return nil, nil, errors.New("fileChanged")
	}
	for _, data := range [][]byte{b, r} {
		if !utf8.Valid(data) || bytes.IndexByte(data, 0) >= 0 || bytes.Count(data, []byte("\n")) > 3000 {
			return nil, nil, errors.New("diffSize")
		}
	}
	return b, r, nil
}
func (a *App) FileDiff(id, pid, token, name string) (string, error) {
	var diff string
	if token == "" {
		return "", errors.New("invalid")
	}
	e := a.bridge(id, pid, token, func(ctx context.Context, pr Project, p *BridgePlan) error {
		p.reviewed = ""
		return withFiles(ctx, p.client, func(c *sftp.Client) error {
			b, r, e := readPair(c, pr, p.lookup(name))
			if e != nil {
				return e
			}
			diff, e = difflib.GetUnifiedDiffString(difflib.UnifiedDiff{A: difflib.SplitLines(string(b)), B: difflib.SplitLines(string(r)), FromFile: "Windows/" + name, ToFile: "Linux/" + name, Context: 3})
			if e == nil {
				p.reviewed = name
			}
			return e
		})
	})
	return diff, e
}

func currentGuest(c *sftp.Client, pr Project, x Change) (fs.FileInfo, error) {
	st, e := remoteInfo(c, pr.Remote, x.Name, map[string]bool{})
	if e != nil {
		return nil, e
	}
	if st == nil && x.remote == "" {
		return nil, nil
	}
	if st == nil || x.remote == "" {
		return nil, errors.New("fileChanged")
	}
	h, e := remoteHash(c, path.Join(pr.Remote, x.Name))
	if e != nil {
		return nil, e
	}
	if h != x.remote {
		return nil, errors.New("fileChanged")
	}
	return st, nil
}
func pushOne(ctx context.Context, c *sftp.Client, pr Project, r *os.Root, x Change) error {
	if x.Status != "new" && x.Status != "push" {
		return errors.New("conflict")
	}
	f, e := r.Open(filepath.FromSlash(x.Name))
	if e != nil {
		return e
	}
	defer f.Close()
	info, e := f.Stat()
	if e != nil || !regular(info) || info.Size() != x.Bytes {
		return errors.New("fileChanged")
	}
	dst := path.Join(pr.Remote, x.Name)
	st, e := currentGuest(c, pr, x)
	if e != nil {
		return e
	}
	if st == nil {
		if e = c.MkdirAll(path.Dir(dst)); e != nil {
			return e
		}
	}
	tmp := path.Join(path.Dir(dst), ".vmbridge-"+uid())
	out, e := c.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL)
	if e != nil {
		return e
	}
	moved := false
	defer func() {
		if !moved {
			c.Remove(tmp)
		}
	}()
	h := sha256.New()
	_, e = io.CopyN(io.MultiWriter(out, h), f, x.Bytes)
	closeErr := out.Close()
	if e != nil {
		return e
	}
	if closeErr != nil {
		return closeErr
	}
	if digest(h) != x.local {
		return errors.New("fileChanged")
	}
	if st != nil {
		if e = c.Chmod(tmp, st.Mode().Perm()); e != nil {
			return e
		}
	}
	if _, e = currentGuest(c, pr, x); e != nil {
		return e
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if st == nil {
		e = c.Rename(tmp, dst)
	} else {
		e = c.PosixRename(tmp, dst)
	}
	moved = e == nil
	return e
}

// Pull only a reviewed, previously tracked text file. The old copy is kept
// beside the destination under a private name excluded from future uploads.
func pullOne(ctx context.Context, c *sftp.Client, pr Project, p *BridgePlan, name string) (string, error) {
	x := p.lookup(name)
	if name == "" || p.reviewed != name || x == nil || x.Status != "pull" || p.base[name] != x.local {
		return "", errors.New("conflict")
	}
	local, guest, e := readPair(c, pr, x)
	if e != nil {
		return "", e
	}
	r, e := os.OpenRoot(pr.Local)
	if e != nil {
		return "", e
	}
	defer r.Close()
	file := filepath.FromSlash(name)
	st, e := r.Lstat(file)
	if e != nil || !regular(st) {
		return "", errors.New("unsafePath")
	}
	backup := filepath.Join(filepath.Dir(file), ".vmbridge-"+uid()+".bak")
	tmp := backup + ".tmp"
	write := func(dst string, b []byte) error {
		f, e := r.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if e != nil {
			return e
		}
		_, e = f.Write(b)
		if e == nil {
			e = f.Sync()
		}
		err := f.Close()
		if e != nil {
			return e
		}
		return err
	}
	if e = write(backup, local); e != nil {
		return "", e
	}
	if e = write(tmp, guest); e != nil {
		return "", e
	}
	defer r.Remove(tmp)
	b, e := r.ReadFile(file)
	if e != nil || !bytes.Equal(b, local) {
		return "", errors.New("fileChanged")
	}
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	if e = r.Rename(tmp, file); e != nil {
		return "", e
	}
	return backup, nil
}
func (a *App) ApplyBridge(id, pid, token, pull string) (string, error) {
	var backup string
	if token == "" {
		return "", errors.New("invalid")
	}
	e := a.bridge(id, pid, token, func(ctx context.Context, pr Project, p *BridgePlan) error {
		a.mu.Lock()
		a.plan = nil
		a.mu.Unlock()
		local, e := inspect(ctx, pr.Local)
		if e != nil {
			return e
		}
		root, e := os.OpenRoot(pr.Local)
		if e != nil {
			return e
		}
		defer root.Close()
		if len(local.hashes) != p.Count {
			return errors.New("fileChanged")
		}
		expected := maps.Clone(p.base)
		for _, x := range p.Changes {
			if x.local == "" {
				delete(expected, x.Name)
			} else {
				expected[x.Name] = x.local
			}
		}
		if !maps.Equal(expected, local.hashes) {
			return errors.New("fileChanged")
		}
		for _, x := range p.Changes {
			if pull == "" && (x.Status == "conflict" || x.Status == "missing") {
				return errors.New("conflict")
			}
		}
		err := withFiles(ctx, p.client, func(c *sftp.Client) error {
			if pull != "" {
				var err error
				backup, err = pullOne(ctx, c, pr, p, pull)
				if err == nil {
					p.base[pull] = p.lookup(pull).remote
				}
				return err
			}
			for _, x := range p.Changes {
				if x.Status != "push" && x.Status != "new" {
					continue
				}
				a.progress("Windows → Linux · " + x.Name)
				if err := pushOne(ctx, c, pr, root, x); err != nil {
					return err
				}
				p.base[x.Name] = x.local
			}
			return nil
		})
		if err != nil {
			return err
		}
		a.mu.Lock()
		defer a.mu.Unlock()
		if a.client != p.client {
			return errors.New("offline")
		}
		item := a.data.VMs[id].project(pid)
		old := *item
		prev := a.data.Bases[pid]
		item.Synced = now()
		item.Count = len(p.base)
		item.Kind = p.Kind
		item.Test = p.Test
		item.Run = p.Run
		a.data.Bases[pid] = p.base
		if e = a.persist(); e != nil {
			*item = old
			a.data.Bases[pid] = prev
		}
		return e
	})
	return backup, e
}

// This endpoint is called only by the command review dialog, never by the model.
func (a *App) RunProject(id, pid, cmd string) (*Report, error) {
	cmd = strings.TrimSpace(cmd)
	if cmd == "" || len(cmd) > 1500 || invisible.MatchString(cmd) || strings.ContainsAny(cmd, "\r\n") || redact(cmd) != cmd {
		return nil, errors.New("badCommand")
	}
	var report *Report
	e := a.bridge(id, pid, "", func(ctx context.Context, pr Project, p *BridgePlan) error {
		a.progress(cmd)
		start := time.Now()
		r := execSSH(ctx, p.client, "cd "+quote(pr.Remote)+" && ( "+cmd+"\n)")
		if ctx.Err() != nil {
			return ctx.Err()
		}
		text := redact(r.Out)
		if r.Err != "" {
			text += "\n[stderr]\n" + redact(r.Err)
		}
		report = &Report{Command: cmd, Date: now(), Output: text, Code: r.Code, Truncated: r.Truncated, Millis: time.Since(start).Milliseconds()}
		a.mu.Lock()
		defer a.mu.Unlock()
		if a.client != p.client {
			return errors.New("offline")
		}
		a.plan = nil
		project := a.data.VMs[id].project(pid)
		project.Last = report
		return a.persist()
	})
	return report, e
}
