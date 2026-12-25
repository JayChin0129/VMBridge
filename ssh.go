package main

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	"golang.org/x/crypto/ssh"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Result struct {
	Out, Err  string
	Code      int
	Truncated bool
}
type capped struct {
	strings.Builder
	limit int
	cut   bool
}

func (w *capped) Write(b []byte) (int, error) {
	n := len(b)
	if n > w.limit {
		w.cut = true
		b = b[:w.limit]
	}
	w.limit -= len(b)
	w.Builder.Write(b)
	return n, nil
}
func execSSH(ctx context.Context, c *ssh.Client, cmd string) Result {
	if ctx.Err() != nil {
		return Result{Code: -1, Err: "stopped"}
	}
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	done := make(chan Result, 1)
	started := make(chan *ssh.Session, 1)
	go func() {
		s, e := c.NewSession()
		if e != nil {
			done <- Result{Err: "SSH channel failed", Code: -1}
			return
		}
		defer s.Close()
		started <- s
		if ctx.Err() != nil {
			return
		}
		o, r := &capped{limit: 8192}, &capped{limit: 2048}
		s.Stdout = o
		s.Stderr = r
		code := 0
		if e = s.Run(cmd); e != nil {
			code = -1
			var x *ssh.ExitError
			if errors.As(e, &x) {
				code = x.ExitStatus()
			} else {
				r.Write([]byte("\nSSH transport failed"))
			}
		}
		done <- Result{o.String(), r.String(), code, o.cut || r.cut}
	}()
	select {
	case res := <-done:
		return res
	case <-ctx.Done():
		select {
		case s := <-started:
			go func() { s.Signal(ssh.SIGINT); s.Close() }()
		default:
		}
		return Result{Err: "Cancelled or timed out. Verify remote process status.", Code: -1}
	}
}

const probe = `printf 'arch=%s\nshell=%s\nhome=%s\n' "$(uname -m)" "$SHELL" "$HOME"
sed -n 's/^PRETTY_NAME=/os=/p' /etc/os-release
for x in python3 node java docker git; do if command -v "$x" >/dev/null; then printf '%s=%s\n' "$x" "$("$x" --version 2>&1 | head -n 1)"; else echo "$x=unknown"; fi; done`

func (a *App) refresh(ctx context.Context, c *ssh.Client, v *VM) error {
	r := execSSH(ctx, c, probe)
	if r.Code != 0 || ctx.Err() != nil {
		return errors.New("probeFailed")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.client != c {
		return errors.New("offline")
	}
	if v.Memory == nil {
		v.Memory = Memory{}
	}
	for _, line := range strings.Split(r.Out, "\n") {
		k, val, ok := strings.Cut(line, "=")
		if ok && strings.Contains("|arch|shell|home|os|python3|node|java|docker|git|", "|"+k+"|") {
			v.Memory[k] = redact(val)
		}
	}
	v.Memory["updated"] = now()
	return a.persist()
}
func (a *App) Refresh() error {
	ctx, e := a.begin()
	if e != nil {
		return e
	}
	defer a.end()
	a.mu.Lock()
	c, v := a.client, a.data.VMs[a.view.Active]
	a.mu.Unlock()
	if c == nil {
		return errors.New("offline")
	}
	return a.refresh(ctx, c, v)
}
func (a *App) closeLocked() {
	a.closeServicesLocked()
	a.clearRunLocked()
	a.view.Outbound = nil
	a.edit = nil
	a.preview = nil
	a.plan = nil
	if a.client != nil {
		a.client.Close()
	}
	a.client = nil
	a.term = nil
	a.view.Active = ""
	a.view.Status = ""
	a.view.Logs = nil
	a.view.Answer = ""
	a.view.Pending = nil
	a.view.Tokens = 0
}
func (a *App) Disconnect() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.cancel != nil {
		a.cancel()
	}
	a.closeLocked()
}
func (a *App) Connect(p Profile, password, approved string) (string, error) {
	ctx, e := a.begin()
	if e != nil {
		return "", e
	}
	defer a.end()
	a.mu.Lock()
	old := a.data.VMs[p.ID]
	p.Pin = ""
	if old != nil {
		p.Pin = old.Pin
	} else if p.ID == "" {
		p.ID = "manual-" + uid()
	} else if a.path(p.ID) == "" {
		a.mu.Unlock()
		return "", errors.New("offline")
	}
	a.closeLocked()
	a.view.Answer = ""
	a.view.Logs = nil
	a.view.Tokens = 0
	a.mu.Unlock()
	if p.User == "" || p.Host == "" || p.Port < 1 || p.Port > 65535 {
		return "", errors.New("invalid")
	}
	if p.Name == "" {
		p.Name = p.Host
	}
	address := net.JoinHostPort(p.Host, strconv.Itoa(p.Port))
	dial := net.Dialer{Timeout: 5 * time.Second}
	conn, e := dial.DialContext(ctx, "tcp", address)
	if e != nil {
		return "", errors.New("port")
	}
	defer func() {
		if conn != nil {
			conn.Close()
		}
	}()
	conn.SetDeadline(time.Now().Add(15 * time.Second))
	expected := p.Pin
	if approved != "" {
		expected = approved
	}
	finger := ""
	trusted := false
	cfg := &ssh.ClientConfig{User: p.User, HostKeyCallback: func(_ string, _ net.Addr, k ssh.PublicKey) error {
		fp := ssh.FingerprintSHA256(k)
		if fp != expected {
			finger = fp
			return errors.New("untrusted")
		}
		trusted = true
		return nil
	}}
	original := password
	if password == "" && p.Pin != "" {
		password = secret(secretKey(p))
	}
	if p.Key != "" {
		if !filepath.IsAbs(p.Key) || strings.HasPrefix(filepath.ToSlash(p.Key), "//") {
			return "", errors.New("privateKey")
		}
		info, err := os.Stat(p.Key)
		if err != nil || !info.Mode().IsRegular() || info.Size() > 1<<20 {
			return "", errors.New("privateKey")
		}
		b, err := os.ReadFile(p.Key)
		if err != nil {
			return "", errors.New("privateKey")
		}
		signer, err := ssh.ParsePrivateKey(b)
		if err != nil && password != "" {
			signer, err = ssh.ParsePrivateKeyWithPassphrase(b, []byte(password))
		}
		if err != nil {
			return "", errors.New("privateKey")
		}
		cfg.Auth = []ssh.AuthMethod{ssh.PublicKeys(signer)}
	} else if password != "" {
		cfg.Auth = []ssh.AuthMethod{ssh.Password(password)}
	}
	if approved != "" && approved != p.Pin && original == "" && password != "" {
		return "", errors.New("reenter")
	}
	raw := conn
	stopDial := context.AfterFunc(ctx, func() { raw.Close() })
	sc, ch, req, e := ssh.NewClientConn(conn, address, cfg)
	stopDial()
	if e != nil {
		if finger != "" {
			return finger, nil
		}
		if trusted {
			return "", errors.New("auth")
		}
		return "", errors.New("handshake")
	}
	conn.SetDeadline(time.Time{})
	conn = nil
	client := ssh.NewClient(sc, ch, req)
	if ctx.Err() != nil {
		client.Close()
		return "", ctx.Err()
	}
	if approved != "" {
		p.Pin = approved
	}
	a.mu.Lock()
	if original != "" {
		if e = storeSecret(secretKey(p), original); e != nil {
			a.mu.Unlock()
			client.Close()
			return "", e
		}
	}
	fresh := old == nil
	if fresh {
		old = &VM{Memory: Memory{}}
		a.data.VMs[p.ID] = old
	}
	oldScope := binding(old)
	old.Profile = p
	if !fresh && oldScope != binding(old) {
		if old.PastMemory == nil {
			old.PastMemory = map[string]Memory{}
		}
		old.PastMemory[oldScope] = old.Memory
		old.Memory = old.PastMemory[binding(old)]
		delete(old.PastMemory, binding(old))
	}
	a.linkFolders(old)
	a.data.Last = p.ID
	if e = a.persist(); e != nil {
		a.mu.Unlock()
		client.Close()
		return "", e
	}
	a.client = client
	a.view.Active = p.ID
	a.mu.Unlock()
	go a.watch(client)
	if fresh {
		if err := a.refresh(ctx, client, old); err != nil {
			return "", err
		}
	}
	return "", nil
}
func (a *App) watch(c *ssh.Client) {
	defer func() {
		a.mu.Lock()
		defer a.mu.Unlock()
		if a.client == c {
			if a.cancel != nil {
				a.cancel()
			}
			a.closeLocked()
			a.view.Status = "lost"
		}
	}()
	done := make(chan struct{})
	go func() { c.Wait(); close(done) }()
	tick := time.NewTicker(20 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-done:
			return
		case <-tick.C:
			timeout := time.AfterFunc(10*time.Second, func() { c.Close() })
			_, _, e := c.SendRequest("keepalive@openssh.com", true, nil)
			timeout.Stop()
			if e != nil {
				return
			}
		}
	}
}

type pty struct {
	s   *ssh.Session
	in  io.WriteCloser
	ctx context.Context
	id  string
	mu  sync.Mutex
}

func (t *pty) Write(b []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	runtime.EventsEmit(t.ctx, "pty", t.id, base64.StdEncoding.EncodeToString(b))
	return len(b), nil
}
func (a *App) Terminal(id string, cols, rows int) error {
	a.mu.Lock()
	c := a.client
	t := a.term
	if c == nil || id != a.view.Active {
		a.mu.Unlock()
		return errors.New("offline")
	}
	if t != nil {
		a.mu.Unlock()
		return t.s.WindowChange(rows, cols)
	}
	a.mu.Unlock()
	s, e := c.NewSession()
	if e != nil {
		return e
	}
	in, e := s.StdinPipe()
	if e != nil {
		s.Close()
		return e
	}
	t = &pty{s: s, in: in, ctx: a.ctx, id: id}
	s.Stdout = t
	s.Stderr = t
	if e = s.RequestPty("xterm-256color", rows, cols, ssh.TerminalModes{ssh.ECHO: 1}); e != nil {
		s.Close()
		return e
	}
	a.mu.Lock()
	if a.client != c || a.term != nil {
		a.mu.Unlock()
		s.Close()
		return nil
	}
	a.term = t
	a.mu.Unlock()
	go func() {
		if e := s.Shell(); e == nil {
			s.Wait()
		} else {
			fmt.Fprint(t, "Shell unavailable")
		}
		s.Close()
		a.mu.Lock()
		if a.term == t {
			a.term = nil
			fmt.Fprint(t, "\r\n[Session ended]")
		}
		a.mu.Unlock()
	}()
	return nil
}
func (a *App) Input(id, b string) error {
	a.mu.Lock()
	t := a.term
	a.mu.Unlock()
	if t == nil || id != t.id {
		return errors.New("offline")
	}
	_, e := io.WriteString(t.in, b)
	return e
}
