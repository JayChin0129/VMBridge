package main

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"fmt"
	"io"
	"net"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"
)

const fixtureMetrics = "cpu 120 10 20 140 10 0 0 0 80 2\nMemTotal: 8192\nMemAvailable: 2048\nload 0.52\nuptime 12345.80\ndisk 45%\n"

func TestMetricsDelta(t *testing.T) {
	m, c := parseMetrics(fixtureMetrics, cpuCounters{})
	if m.CPU != -1 || c.total != 300 || c.idle != 150 || m.RAM != 75 || m.UsedMB != 6 || m.TotalMB != 8 || m.Load != 0.52 || m.Disk != 45 || m.Uptime != 12345 {
		t.Fatal(m, c)
	}
	m, c = parseMetrics("cpu 140 10 25 200 25 0 0 0 100 3\nMemTotal: 10240\nMemFree: 1024\nBuffers: 1024\nCached: 2048\n", c)
	if m.CPU != 25 || m.RAM != 60 || m.UsedMB != 6 || m.TotalMB != 10 {
		t.Fatal(m, c)
	}
	m, _ = parseMetrics("cpu 1 1 1 1\nload NaN\nuptime +Inf\ndisk 999%\n", c)
	if m != unknownMetrics() {
		t.Fatal("malformed sample or counter reset", m)
	}
}

// A real SSH transport with a deliberately narrow Linux fixture. The only
// commands it accepts are the fixed metric and bind queries. tcpip-forward
// opens an actual temporary loopback socket on the Windows test host.
type forwardFixture struct {
	mu          sync.Mutex
	ssh         *ssh.ServerConn
	port        int
	ln          net.Listener
	unsafeBind  atomic.Bool
	holdBind    atomic.Bool
	waiting     chan struct{}
	metricCount atomic.Int32
}

type testForwardRequest struct {
	Address string
	Port    uint32
}

func (f *forwardFixture) closeListener() {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.ln != nil {
		f.ln.Close()
		f.ln = nil
	}
}
func (f *forwardFixture) serving() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.ln != nil
}
func (f *forwardFixture) handleRequests(req <-chan *ssh.Request) {
	defer f.closeListener()
	for r := range req {
		var bind testForwardRequest
		if ssh.Unmarshal(r.Payload, &bind) != nil || bind.Address != "127.0.0.1" || int(bind.Port) != f.port {
			r.Reply(false, nil)
			continue
		}
		switch r.Type {
		case "tcpip-forward":
			ln, e := net.Listen("tcp4", fmt.Sprintf("127.0.0.1:%d", f.port))
			if e != nil {
				r.Reply(false, nil)
				continue
			}
			f.mu.Lock()
			f.ln = ln
			f.mu.Unlock()
			r.Reply(true, nil)
			go func() {
				for {
					conn, e := ln.Accept()
					if e != nil {
						return
					}
					go f.serveConnection(conn)
				}
			}()
		case "cancel-tcpip-forward":
			f.closeListener()
			r.Reply(true, nil)
		default:
			r.Reply(false, nil)
		}
	}
}
func (f *forwardFixture) open(port int, origin string) (ssh.Channel, error) {
	ch, requests, err := f.ssh.OpenChannel("forwarded-tcpip", ssh.Marshal(struct {
		Address    string
		Port       uint32
		Origin     string
		OriginPort uint32
	}{"127.0.0.1", uint32(port), origin, 7777}))
	if err == nil {
		go ssh.DiscardRequests(requests)
	}
	return ch, err
}
func (f *forwardFixture) serveConnection(c net.Conn) {
	defer c.Close()
	ch, err := f.open(f.port, "127.0.0.1")
	if err != nil {
		return
	}
	defer ch.Close()
	go func() { io.Copy(ch, c); ch.CloseWrite() }()
	io.Copy(c, ch)
}

func (f *forwardFixture) command(ch ssh.NewChannel) {
	if ch.ChannelType() != "session" {
		ch.Reject(ssh.Prohibited, "fixture")
		return
	}
	s, requests, e := ch.Accept()
	if e != nil {
		return
	}
	defer s.Close()
	for r := range requests {
		var cmd struct{ Command string }
		if r.Type != "exec" || ssh.Unmarshal(r.Payload, &cmd) != nil {
			r.Reply(false, nil)
			continue
		}
		switch cmd.Command {
		case metricsQuery:
			r.Reply(true, nil)
			f.metricCount.Add(1)
			io.WriteString(s, fixtureMetrics)
		case portQuery(f.port):
			r.Reply(true, nil)
			guest, _, err := localService(f.port)
			if err != nil {
				return
			}
			if guest.Listening {
				if f.holdBind.Load() {
					close(f.waiting)
					select {
					case <-requests:
					case <-time.After(3 * time.Second):
					}
					return
				}
				addr := "0100007F"
				if f.unsafeBind.Load() {
					addr = "00000000"
				}
				fmt.Fprintf(s, "%s:%04X\n", addr, f.port)
			}
		default:
			r.Reply(false, nil)
			return
		}
		s.SendRequest("exit-status", false, ssh.Marshal(struct{ Code uint32 }{0}))
		return
	}
}
func testLoopback(t *testing.T) (net.Listener, int) {
	t.Helper()
	ln, e := net.Listen("tcp4", "127.0.0.1:0")
	must(t, e)
	t.Cleanup(func() { ln.Close() })
	return ln, ln.Addr().(*net.TCPAddr).Port
}
func newForwardFixture(t *testing.T) (*App, *forwardFixture) {
	t.Helper()
	_, priv, e := ed25519.GenerateKey(rand.Reader)
	must(t, e)
	signer, e := ssh.NewSignerFromKey(priv)
	must(t, e)
	cfg := &ssh.ServerConfig{NoClientAuth: true}
	cfg.AddHostKey(signer)
	ln, _ := testLoopback(t)
	reserved, port := testLoopback(t)
	f := &forwardFixture{port: port, waiting: make(chan struct{})}
	ready := make(chan error, 1)
	go func() {
		conn, e := ln.Accept()
		if e != nil {
			ready <- e
			return
		}
		server, channels, requests, e := ssh.NewServerConn(conn, cfg)
		if e != nil {
			conn.Close()
			ready <- e
			return
		}
		f.ssh = server
		ready <- nil
		go f.handleRequests(requests)
		for ch := range channels {
			go f.command(ch)
		}
	}()
	c, e := ssh.Dial("tcp4", ln.Addr().String(), &ssh.ClientConfig{User: "fixture", HostKeyCallback: ssh.FixedHostKey(signer.PublicKey()), Timeout: 3 * time.Second})
	must(t, e)
	must(t, <-ready)
	reserved.Close()
	a := &App{ctx: t.Context(), client: c, data: Data{VMs: map[string]*VM{"guest": {Profile: Profile{ID: "guest", Pin: ssh.FingerprintSHA256(signer.PublicKey())}}}}, view: View{Active: "guest"}}
	go a.watch(c)
	t.Cleanup(func() { a.Disconnect(); f.ssh.Close(); f.closeListener() })
	return a, f
}

func TestServiceBridge(t *testing.T) {
	ln, local := testLoopback(t)
	var accepted atomic.Int32
	go func() {
		for {
			c, e := ln.Accept()
			if e != nil {
				return
			}
			accepted.Add(1)
			go func() { defer c.Close(); io.Copy(c, c) }()
		}
	}()
	a, f := newForwardFixture(t)
	info, e := a.ServiceStatus("guest", local)
	must(t, e)
	if !info.Listening || info.Address != "127.0.0.1" || !info.Eligible || info.Forwarding {
		t.Fatal(info)
	}
	if a.StartForward("guest", local, f.port, false) == nil || a.StartForward("other", local, f.port, true) == nil || a.StartForward("guest", 0, f.port, true) == nil || f.serving() {
		t.Fatal("approval/identity/port")
	}
	f.unsafeBind.Store(true)
	if e := a.StartForward("guest", local, f.port, true); e == nil || e.Error() != "forwardUnverified" || f.serving() || accepted.Load() != 0 {
		t.Fatal("wildcard listener accepted", e)
	}
	f.unsafeBind.Store(false)
	must(t, a.StartForward("guest", local, f.port, true))
	info, e = a.ServiceStatus("guest", 0)
	must(t, e)
	if !info.Forwarding || info.ForwardPort != local || info.RemotePort != f.port {
		t.Fatal(info)
	}
	if e := a.StartForward("guest", local, f.port, true); e == nil || e.Error() != "portConflict" {
		t.Fatal("port conflict undetected", e)
	}
	if e := a.StopForward("other"); e == nil {
		t.Fatal("different VM stopped forward")
	}
	if ch, e := f.open(f.port-1, "127.0.0.1"); e == nil {
		ch.Close()
		t.Fatal("unapproved port accepted")
	}
	ch, e := f.open(f.port, "192.0.2.5")
	must(t, e)
	closed := make(chan bool, 1)
	go func() { _, e := ch.Read(make([]byte, 1)); closed <- e != nil }()
	select {
	case ok := <-closed:
		if !ok || accepted.Load() != 0 {
			t.Fatal("non-loopback origin accepted")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("non-loopback probe not closed")
	}
	ch.Close()
	testEcho := func() net.Conn {
		t.Helper()
		conn, e := net.DialTimeout("tcp4", fmt.Sprintf("127.0.0.1:%d", f.port), time.Second)
		must(t, e)
		t.Cleanup(func() { conn.Close() })
		must(t, conn.SetDeadline(time.Now().Add(3*time.Second)))
		_, e = io.WriteString(conn, "echo")
		must(t, e)
		b := make([]byte, 4)
		_, e = io.ReadFull(conn, b)
		must(t, e)
		if string(b) != "echo" {
			t.Fatal("wrong bytes")
		}
		return conn
	}
	checkRevoked := func(conn net.Conn) {
		t.Helper()
		_, e := conn.Read(make([]byte, 1))
		if e == nil || strings.Contains(e.Error(), "timeout") {
			t.Fatal("active relay not revoked", e)
		}
	}
	conn := testEcho()
	must(t, a.StopForward("guest"))
	checkRevoked(conn)
	if f.serving() || accepted.Load() != 1 {
		t.Fatal("listener cleanup or extra unauthorized connection")
	}
	must(t, a.StartForward("guest", local, f.port, true))
	conn = testEcho()
	f.ssh.Close()
	checkRevoked(conn)
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	for {
		a.mu.Lock()
		clean := a.client == nil && a.services == nil
		a.mu.Unlock()
		if clean && !f.serving() {
			break
		}
		if ctx.Err() != nil {
			t.Fatal("disconnect did not release tunnel")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestServiceConflictAndCancel(t *testing.T) {
	_, local := testLoopback(t)
	a, f := newForwardFixture(t)
	other, err := net.Listen("tcp4", fmt.Sprintf("127.0.0.1:%d", f.port))
	must(t, err)
	defer other.Close()
	if err := a.StartForward("guest", local, f.port, true); err == nil || err.Error() != "portConflict" || f.serving() {
		t.Fatal("independent listener not detected", err)
	}
	must(t, other.Close())
	f.holdBind.Store(true)
	done := make(chan error, 1)
	go func() { done <- a.StartForward("guest", local, f.port, true) }()
	select {
	case <-f.waiting:
	case <-time.After(2 * time.Second):
		t.Fatal("not waiting for bind confirmation")
	}
	must(t, a.StopForward("guest"))
	select {
	case err := <-done:
		if err == nil || f.serving() {
			t.Fatal("listener survived cancellation", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("cancellation stalled")
	}
	f.holdBind.Store(false)
	must(t, a.StartForward("guest", local, f.port, true))
	a.Disconnect()
	if _, e := a.ServiceStatus("guest", local); e == nil {
		t.Fatal("stale guest after manual disconnect")
	}
}

func TestMetricsSession(t *testing.T) {
	a, f := newForwardFixture(t)
	if _, e := a.Metrics("other"); e == nil {
		t.Fatal("identity")
	}
	ctx, e := a.begin()
	must(t, e)
	defer a.end()
	for i := 0; i < 2; i++ {
		m, e := a.Metrics("guest")
		must(t, e)
		if m.CPU != -1 || m.RAM != 75 || m.Disk != 45 || m.LatencyMS < 0 || ctx.Err() != nil {
			t.Fatal(m)
		}
	}
	if f.metricCount.Load() != 1 {
		t.Fatal("sampling too often")
	}
	a.Disconnect()
	if _, e := a.Metrics("guest"); e == nil {
		t.Fatal("stale session")
	}
}
