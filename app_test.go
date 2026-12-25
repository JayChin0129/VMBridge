package main

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"github.com/danieljoos/wincred"
	"golang.org/x/crypto/ssh"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestDiscovery(t *testing.T) {
	if len(paths("Total running VMs: 1\r\nD:\\VM files\\dev.vmx\r\n")) != 1 {
		t.Fatal("path")
	}
	if os.Getenv("VMBRIDGE_LIVE") == "1" {
		fs, msg := workstation{}.Discover(t.Context())
		if len(fs) == 0 || !fs[0].Reachable {
			t.Fatal(msg)
		}
		t.Log("Running guest and SSH port verified")
		a, _ := newApp(filepath.Join(t.TempDir(), "live.json"))
		a.ctx = t.Context()
		fp, e := a.Connect(Profile{Host: fs[0].Host, Port: 22, User: "probe"}, "", "")
		if e != nil || !strings.HasPrefix(fp, "SHA256:") || a.client != nil {
			t.Fatal("expected host verification before auth", e)
		}
		t.Log("Guest host key received and rejected before authentication")
	}
}
func TestPermissions(t *testing.T) {
	if _, _, e := plan("execute_command", `{"command":"echo \u202eabc"}`, nil); e == nil {
		t.Fatal("bidi controls accepted")
	}
	for _, x := range []string{"uptime; whoami", "uptime\nid", "df -h #", "$(pwd)", "sudo apt update"} {
		b, _ := json.Marshal(M{"command": x})
		if _, ok, e := plan("execute_command", string(b), nil); e != nil || ok {
			t.Fatal(x)
		}
	}
	if _, _, e := plan("read_file", `{"path":"test","count":9999}`, nil); e == nil {
		t.Fatal("unbounded read")
	}
	if _, _, e := plan("get_system_info", `{"command":"x"}`, nil); e == nil {
		t.Fatal("extra fields")
	}
	if q := quote("a'b"); q != "'a'\\''b'" {
		t.Fatal(q)
	}
	if validate(Model{"http://example.org", "x", 10}) == nil {
		t.Fatal("plaintext")
	}
}
func TestContext(t *testing.T) {
	m := Memory{"Kafka": "3.2", "private": "unused", "updated": now()}
	f := relevant(m, "检查 Kafka")
	if f["private"] != "" || f["Kafka"] != "3.2" {
		t.Fatal(f)
	}
	w := capped{limit: 8192}
	b := strings.Repeat("diagnostic line\n", 8192)
	w.Write([]byte(b))
	if !w.cut || w.Len() != 8192 {
		t.Fatal(w.Len())
	}
	t.Logf("stdout: %d -> %d bytes", len(b), w.Len())
	if strings.Contains(redact("password=example\n-----BEGIN OPENSSH PRIVATE KEY-----\nexample"), "example") {
		t.Fatal("redaction")
	}
}
func TestStream(t *testing.T) {
	r, e := parseReply(strings.NewReader(`data: {"choices":[{"delta":{"tool_calls":[{"index":0,"id":"1","function":{"name":"execute_command","arguments":"{"}}]}}]}
data: {"choices":[{"delta":{"tool_calls":[{"index":0,"function":{"arguments":"\"command\":\"uptime\"}"}}]}}]}
data: {"usage":{"total_tokens":73},"choices":[]}
data: [DONE]
`), Reply{}, func(string) {})
	if e != nil || r.Usage != 73 || r.Calls[0].Fn.Arguments != `{"command":"uptime"}` {
		t.Fatal(e, r)
	}
}
func TestFallback(t *testing.T) {
	sv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var b M
		json.NewDecoder(r.Body).Decode(&b)
		if b["tools"] != nil {
			w.WriteHeader(400)
			return
		}
		fmt.Fprintln(w, `{"choices":[{"message":{"content":"only text"}}]}`)
	}))
	defer sv.Close()
	r, e := request(t.Context(), Model{sv.URL, "test", 8}, "", []M{{"role": "system"}, {"role": "user"}}, true, func(string) {})
	if e != nil || !r.ChatOnly || r.Text != "only text" {
		t.Fatal(e, r)
	}
}
func server(t *testing.T, password string, commands *atomic.Int32, handler ...func(ssh.Channel, *ssh.Request) bool) (Profile, string) {
	return serverChannels(t, password, commands, func(ch ssh.Channel, req *ssh.Request, in <-chan *ssh.Request) bool {
		return len(handler) > 0 && handler[0](ch, req)
	})
}
func serverChannels(t *testing.T, password string, commands *atomic.Int32, handler func(ssh.Channel, *ssh.Request, <-chan *ssh.Request) bool) (Profile, string) {
	_, key, _ := ed25519.GenerateKey(rand.Reader)
	signer, _ := ssh.NewSignerFromKey(key)
	cfg := &ssh.ServerConfig{PasswordCallback: func(_ ssh.ConnMetadata, b []byte) (*ssh.Permissions, error) {
		if string(b) == password {
			return nil, nil
		}
		return nil, fmt.Errorf("wrong")
	}}
	cfg.AddHostKey(signer)
	l, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { l.Close() })
	go func() {
		for {
			c, e := l.Accept()
			if e != nil {
				return
			}
			go func() {
				defer c.Close()
				_, chs, req, e := ssh.NewServerConn(c, cfg)
				if e != nil {
					return
				}
				go ssh.DiscardRequests(req)
				for ch := range chs {
					s, requests, _ := ch.Accept()
					for r := range requests {
						if handler(s, r, requests) {
							break
						}
						if r.Type != "exec" {
							r.Reply(false, nil)
							continue
						}
						var x struct{ Command string }
						ssh.Unmarshal(r.Payload, &x)
						r.Reply(true, nil)
						if x.Command == probe {
							fmt.Fprint(s, "arch=x86_64\nos=fixture\n")
						} else {
							commands.Add(1)
							fmt.Fprint(s, "load=0.41")
							fmt.Fprint(s.Stderr(), "fixture-warning")
						}
						s.SendRequest("exit-status", false, ssh.Marshal(struct{ N uint32 }{0}))
						s.Close()
						break
					}
				}
			}()
		}
	}()
	return Profile{Host: "127.0.0.1", Name: "test", Port: l.Addr().(*net.TCPAddr).Port, User: "fixture"}, ssh.FingerprintSHA256(signer.PublicKey())
}
func TestLoopback(t *testing.T) {
	var cmds atomic.Int32
	pw := uid()
	p, fp := server(t, pw, &cmds)
	file := filepath.Join(t.TempDir(), "workspace.json")
	a, _ := newApp(file)
	a.ctx = context.Background()
	if f, e := a.Connect(p, pw, ""); f != fp || e != nil {
		t.Fatal(e, f)
	}
	if f, e := a.Connect(p, pw, fp); e != nil || f != "" {
		t.Fatal(e)
	}
	id := a.data.Last
	p = a.data.VMs[id].Profile
	defer func() {
		if c, e := wincred.GetGenericCredential(secretKey(p)); e == nil {
			c.Delete()
		}
	}()
	a.Disconnect()
	b, _ := os.ReadFile(file)
	if strings.Contains(string(b), pw) {
		t.Fatal("credential persisted")
	}
	a, _ = newApp(file)
	a.ctx = context.Background()
	defer a.Disconnect()
	if a.data.VMs[id].Memory["os"] != "fixture" {
		t.Fatal("memory")
	}
	changed, other := server(t, pw, &cmds)
	changed.ID = id
	if f, e := a.Connect(changed, "", ""); f != other || e != nil || a.client != nil {
		t.Fatal("changed host accepted")
	}
	if f, e := a.Connect(p, "", ""); e != nil || f != "" {
		t.Fatal(e)
	}
	var unsafe atomic.Bool
	sv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		if strings.Contains(string(b), "load=0.41") {
			fmt.Fprintln(w, `data: {"choices":[{"delta":{"content":"verified"},"finish_reason":"stop"}],"usage":{"total_tokens":20}}`)
			return
		}
		cmd := "uptime"
		if unsafe.Load() {
			cmd = "printf example"
		}
		fmt.Fprintf(w, `data: {"choices":[{"delta":{"tool_calls":[{"id":"id","function":{"name":"execute_command","arguments":"{\"command\":\"%s\"}"}}]},"finish_reason":"tool_calls"}]}
`, cmd)
	}))
	defer sv.Close()
	a.data.Model = Model{sv.URL, "fixture", 10}
	a.data.Privacy = Privacy{Mode: "local", History: true}
	if e := a.Ask(id, "check", "assist"); e != nil || a.view.Answer != "verified" || cmds.Load() != 1 {
		t.Fatal(e, a.view.Answer)
	}
	if e := a.Ask(id, "no", "chat"); e == nil || cmds.Load() != 1 {
		t.Fatal("chat tool")
	}
	unsafe.Store(true)
	for _, choice := range []string{"deny", "stop", "once"} {
		done := make(chan error, 1)
		go func() { done <- a.Ask(id, "check", "assist") }()
		var prompt *Prompt
		for i := 0; i < 200; i++ {
			a.mu.Lock()
			prompt = a.view.Pending
			a.mu.Unlock()
			if prompt != nil {
				break
			}
			time.Sleep(time.Millisecond * 10)
		}
		if prompt == nil {
			t.Fatal("approval missing")
		}
		if e := a.Decide("stale", "once"); e == nil {
			t.Fatal("stale approval")
		}
		if choice == "stop" {
			a.Stop()
		} else {
			a.Decide(prompt.ID, choice)
		}
		e := <-done
		if choice == "once" {
			if e != nil || cmds.Load() != 2 {
				t.Fatal(e)
			}
		} else if e == nil || cmds.Load() != 1 {
			t.Fatal("unexpected execution")
		}
	}
}
