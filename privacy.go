package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"golang.org/x/sys/windows"
	"net"
	"net/url"
	"os"
	"regexp"
	"strings"
	"unsafe"
)

type Privacy struct {
	Mode                               string
	Strict, NoHistory, History, Memory bool
}
type Outbound struct {
	URL, Payload string
	Bytes        int
	Blocked      []string
}

var filters = []struct {
	category string
	re       *regexp.Regexp
}{
	{"private key", regexp.MustCompile("(?is)-----BEGIN [^-]*PRIVATE KEY-----.*?(?:-----END [^-]*PRIVATE KEY-----|$)")},
	{"URL credentials", regexp.MustCompile("(?i)[a-z][a-z0-9+.-]*://[^\\s/@]+@|[^\\s:@/]+:[^\\s@]+@tcp\\(")},
	{"cloud token", regexp.MustCompile("(?i)(?:AKIA|ASIA)[0-9A-Z]{16}|gh[pousr]_[a-z0-9]{12,}|github_pat_[a-z0-9_]+|AIza[a-z0-9_-]{24,}|sk-[a-z0-9_-]{10,}|eyJ[a-z0-9_-]+\\.[a-z0-9_-]+\\.[a-z0-9_-]+")},
	{"credential", regexp.MustCompile("(?i)(?:bearer\\s+|(?:password|passwd|pwd|token|secret|api[_-]?key|authorization|cookie|aws_access_key_id|aws_secret_access_key|database_url)[\"']?\\s*[:=]\\s*|--(?:password|token|secret|api-key)\\s+)[^\\r\\n]+")},
}

func filter(s string, seen map[string]bool) string {
	for _, r := range filters {
		if r.re.MatchString(s) {
			if seen != nil {
				seen[r.category] = true
			}
			s = r.re.ReplaceAllString(s, "[redacted]")
		}
	}
	return s
}
func redact(s string) string { return filter(s, nil) }
func suspectFile(b []byte) bool {
	return redact(string(b)) != string(b)
}
func provider(m Model) string { return hash(m.URL + "\x00" + m.Name) }
func checkModel(p Privacy, m Model) error {
	if p.Mode != "local" && p.Mode != "cloud" {
		return errors.New("aiOffline")
	}
	if e := validate(m); e != nil {
		return e
	}
	u, _ := url.Parse(m.URL)
	if p.Mode == "local" && !net.ParseIP(u.Hostname()).IsLoopback() && u.Hostname() != "localhost" {
		return errors.New("loopbackOnly")
	}
	return nil
}
func (a *App) SavePrivacy(p Privacy) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.view.Busy {
		return errors.New("busy")
	}
	if p.Mode != "offline" {
		if e := checkModel(p, a.data.Model); e != nil {
			return e
		}
	}
	old := a.data.Privacy
	a.data.Privacy = p
	if e := a.persist(); e != nil {
		a.data.Privacy = old
		return e
	}
	a.view.Outbound = nil
	a.clearRunLocked()
	a.view.Logs = nil
	a.view.Answer = ""
	return nil
}
func (a *App) RenameThread(id, pid, thread, title string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	v := a.owner(id)
	title = strings.TrimSpace(title)
	if a.view.Busy || id != a.view.Active || v == nil || title == "" || len(title) > 140 || invisible.MatchString(title) || redact(title) != title {
		return errors.New("invalid")
	}
	for i, x := range v.History {
		if !x.Detached && threadID(x) == thread && x.Project == pid {
			v.History[i].Title = title
		}
	}
	return a.persist()
}
func (a *App) ClearHistory(id, pid string, all bool) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.view.Busy || id != a.view.Active || !all && a.owner(id).project(pid) == nil {
		return errors.New("invalid")
	}
	clear := func(v *VM) {
		var keep []Task
		for _, x := range v.History {
			if !all && x.Project != pid || x.Detached {
				keep = append(keep, x)
			} else if x.Snapshot != "" {
				keep = append(keep, Task{ID: x.ID, Snapshot: x.Snapshot, Date: x.Date, Detached: true})
			}
		}
		v.History = keep
		for i, p := range v.Projects {
			if all || p.ID == pid {
				v.Projects[i].Last = nil
				for j := range v.Projects[i].Profiles {
					v.Projects[i].Profiles[j].LastSuccess = ""
				}
			}
		}
	}
	if all {
		clear(&a.data.Local)
		for _, v := range a.data.VMs {
			clear(v)
		}
	} else {
		clear(a.owner(id))
	}
	a.clearRunLocked()
	a.view.Logs = nil
	a.view.Answer = ""
	a.view.Outbound = nil
	return a.persist()
}

type auditKey struct{}
type audit struct {
	hasToolData bool
	app         *App
	policy      Privacy
	blocked     map[string]bool
}

func (a *App) auditContext(ctx context.Context, p Privacy) context.Context {
	a.mu.Lock()
	a.view.Outbound = nil
	a.view.Bytes = 0
	a.mu.Unlock()
	return context.WithValue(ctx, auditKey{}, &audit{app: a, policy: p, blocked: map[string]bool{}})
}
func (au *audit) review(ctx context.Context, m Model, b []byte, toolOutput bool) error {
	if au == nil {
		return ctx.Err()
	}
	if e := checkModel(au.policy, m); e != nil {
		return e
	}
	a := au.app
	out := &Outbound{URL: strings.TrimRight(m.URL, "/") + "/chat/completions", Payload: string(b), Bytes: len(b)}
	for _, r := range filters {
		if au.blocked[r.category] {
			out.Blocked = append(out.Blocked, r.category)
		}
	}
	a.mu.Lock()
	a.view.Outbound = out
	a.mu.Unlock()
	if au.policy.Strict || au.policy.Mode == "cloud" && (au.hasToolData || toolOutput) {
		if a.approve(ctx, Prompt{uid(), "model_request", fmt.Sprintf("%s · %d B\n%s", out.URL, len(b), b), false}) != "once" {
			return errors.New("denied")
		}
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	a.mu.Lock()
	a.view.Bytes += len(b)
	a.mu.Unlock()
	return nil
}

// DPAPI is tied to the current Windows user. Only switch formats at an atomic
// save. A damaged or foreign envelope never falls back to an empty database.
type protectedData struct{ DPAPI []byte }

func protect(b []byte, decrypt bool) ([]byte, error) {
	if len(b) == 0 {
		return nil, errors.New("invalid workspace")
	}
	in := windows.DataBlob{Size: uint32(len(b)), Data: &b[0]}
	var out windows.DataBlob
	var e error
	if decrypt {
		e = windows.CryptUnprotectData(&in, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &out)
	} else {
		e = windows.CryptProtectData(&in, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &out)
	}
	if e != nil {
		return nil, errors.New("Windows DPAPI unavailable for this workspace")
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(out.Data)))
	return append([]byte(nil), unsafe.Slice(out.Data, out.Size)...), nil
}
func readWorkspace(file string) ([]byte, error) {
	b, e := os.ReadFile(file)
	if e != nil {
		return nil, e
	}
	var envelope protectedData
	if json.Unmarshal(b, &envelope) != nil {
		return nil, errors.New("invalid workspace JSON")
	}
	if envelope.DPAPI != nil {
		return protect(envelope.DPAPI, true)
	}
	var legacy struct{ VMs map[string]json.RawMessage }
	if json.Unmarshal(b, &legacy) != nil || legacy.VMs == nil {
		return nil, errors.New("invalid workspace JSON")
	}
	return b, nil
}
func saveWorkspace(file string, data Data) error {
	b, e := json.Marshal(data)
	if e != nil {
		return e
	}
	enc, e := protect(b, false)
	if e != nil {
		return e
	}
	encoded, e := json.Marshal(protectedData{enc})
	if e != nil {
		return e
	}
	temp := file + "." + uid() + ".tmp"
	f, e := os.OpenFile(temp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if e != nil {
		return e
	}
	defer os.Remove(temp)
	_, e = f.Write(encoded)
	if e == nil {
		e = f.Sync()
	}
	if err := f.Close(); e == nil {
		e = err
	}
	if e != nil {
		return e
	}
	if _, e = readWorkspace(temp); e != nil {
		return e
	}
	return os.Rename(temp, file)
}
