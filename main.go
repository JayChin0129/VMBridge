package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/danieljoos/wincred"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	"golang.org/x/crypto/ssh"
	"os"
	"path/filepath"
	"sync"
	"time"
)

//go:embed all:ui/dist
var assets embed.FS

type M = map[string]any
type Memory map[string]string
type Model struct {
	URL, Name string
	Timeout   int
}
type Profile struct {
	ID, Name, Host, User, Key, Pin string
	Port                           int
}
type Task struct {
	Title, Provider, HostScope        string
	Detached                          bool
	Thread, Project                   string
	ID, Goal, Summary, Date, Snapshot string
	Actions                           []string
	Tokens                            int
}
type VM struct {
	PastMemory map[string]Memory `json:",omitempty"`
	Profile
	Memory   Memory
	History  []Task
	Projects []Project
}
type Data struct {
	IDE     map[string]string
	Bases   map[string]map[string]string
	Privacy Privacy
	Local   VM
	VMs     map[string]*VM
	Last    string
	Model   Model
}
type Prompt struct {
	ID, Name, Command string
	CanSnapshot       bool
}
type View struct {
	Live, PortStatus, RunProject       string
	RunSteps                           []string
	Artifacts                          []Artifact
	Outbound                           *Outbound
	Round, Calls, Bytes                int
	Progress                           string
	Found                              []Found
	Diagnostic, Active, Status, Answer string
	Logs                               []string
	Pending                            *Prompt
	Busy                               bool
	Tokens                             int
}
type App struct {
	verified *RunProfile
	edit     *EditReview
	services *serviceState
	plan     *BridgePlan
	mu       sync.Mutex
	ctx      context.Context
	file     string
	data     Data
	view     View
	client   *ssh.Client
	term     *pty
	cancel   context.CancelFunc
	decision chan string
	preview  *Preview
}

func uid() string          { return rand.Text() }
func hash(s string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(s))) }
func now() string          { return time.Now().UTC().Format(time.RFC3339) }
func newApp(file string) (*App, error) {
	a := &App{file: file, data: Data{Privacy: Privacy{Mode: "offline"}, VMs: map[string]*VM{}, Model: Model{"https://api.openai.com/v1", "gpt-4.1-mini", 90}}}
	b, e := readWorkspace(file)
	if e == nil {
		if json.Unmarshal(b, &a.data) != nil || a.data.VMs == nil {
			return nil, errors.New("Invalid workspace JSON")
		}
	} else if !os.IsNotExist(e) {
		return nil, e
	}
	if a.data.Bases == nil {
		a.data.Bases = map[string]map[string]string{}
	}
	return a, nil
}
func (a *App) persist() error {
	return saveWorkspace(a.file, a.data)
}
func (a *App) State() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	data := a.data
	data.Bases = nil
	data.VMs = make(map[string]*VM, len(a.data.VMs))
	for k, v := range a.data.VMs {
		if v != nil {
			copy := *v
			copy.PastMemory = nil
			data.VMs[k] = &copy
		}
	}
	b, _ := json.Marshal(M{"data": data, "view": a.view})
	return string(b)
}
func (a *App) begin() (context.Context, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.view.Busy {
		return nil, errors.New("busy")
	}
	ctx, c := context.WithCancel(a.ctx)
	a.cancel = c
	a.view.Busy = true
	return ctx, nil
}
func (a *App) end() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.cancel()
	a.cancel = nil
	a.view.Busy = false
	a.view.Pending = nil
}
func (a *App) Stop() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.cancel != nil {
		a.cancel()
	}
}
func (a *App) EditMemory(id string, m Memory) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	v := a.data.VMs[id]
	if v == nil || a.view.Active != id || a.view.Busy {
		return errors.New("busy")
	}
	b, _ := json.Marshal(m)
	if len(b) > 32768 {
		return errors.New("32 KB limit")
	}
	v.Memory = m
	return a.persist()
}
func secretKey(p Profile) string {
	return "VMBridge/ssh/" + hash(fmt.Sprint(p.ID, "|", p.User, "|", p.Pin, "|", p.Key))
}
func modelKey(m Model) string { return "VMBridge/model/" + hash(m.URL) }
func secret(k string) string {
	c, e := wincred.GetGenericCredential(k)
	if e != nil {
		return ""
	}
	return string(c.CredentialBlob)
}
func storeSecret(k, s string) error {
	c := wincred.NewGenericCredential(k)
	c.CredentialBlob = []byte(s)
	return c.Write()
}
func (a *App) SaveAI(m Model, p Privacy, key string, remove bool) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.view.Busy {
		return errors.New("busy")
	}
	if e := checkModel(p, m); e != nil {
		return e
	}
	if remove {
		if c, e := wincred.GetGenericCredential(modelKey(m)); e == nil {
			if e = c.Delete(); e != nil {
				return e
			}
		}
	} else if key != "" {
		if e := storeSecret(modelKey(m), key); e != nil {
			return e
		}
	}
	a.view.Outbound = nil
	old, oldPolicy := a.data.Model, a.data.Privacy
	a.data.Model = m
	a.data.Privacy = p
	if e := a.persist(); e != nil {
		a.data.Model = old
		a.data.Privacy = oldPolicy
		return e
	}
	a.view.Logs = nil
	a.view.Answer = ""
	return nil
}
func main() {
	d, e := os.UserConfigDir()
	if e != nil {
		panic(e)
	}
	d = filepath.Join(d, "VMBridge")
	if e = os.MkdirAll(d, 0700); e != nil {
		panic(e)
	}
	a, e := newApp(filepath.Join(d, "workspace.json"))
	if e != nil {
		panic(e)
	}
	e = wails.Run(&options.App{
		DragAndDrop: &options.DragAndDrop{EnableFileDrop: true},
		Title:       "VMBridge", Width: 1190, Height: 800, MinWidth: 840, MinHeight: 620,
		SingleInstanceLock: &options.SingleInstanceLock{
			UniqueId: "f6738ff4-21a7-4377-a997-c55105f333c7",
			OnSecondInstanceLaunch: func(options.SecondInstanceData) {
				if a.ctx != nil {
					runtime.WindowUnminimise(a.ctx)
					runtime.WindowShow(a.ctx)
				}
			},
		},
		AssetServer: &assetserver.Options{Assets: assets},
		OnStartup:   func(ctx context.Context) { a.ctx = ctx },
		OnShutdown:  func(context.Context) { a.Stop(); a.Disconnect() },
		Bind:        []interface{}{NewPublicAPI(a)},
	})
	if e != nil {
		panic(e)
	}
}
