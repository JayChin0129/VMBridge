package main

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"

	"golang.org/x/crypto/ssh"
	"golang.org/x/sys/windows"
)

type ServiceInfo struct {
	Address                            string
	LocalPort, ForwardPort, RemotePort int
	Listening, Eligible, Forwarding    bool
}

type serviceState struct {
	client   *ssh.Client
	life     context.Context
	cancel   context.CancelFunc
	starting context.CancelFunc
	tunnel   *reverseForward
	last     time.Time
	sampling bool
	counters cpuCounters
	metrics  MetricsInfo
}

// Call with App.mu held. All state, including previous CPU counters, belongs
// to one connection, even when reconnecting to the same saved VM.
func (a *App) servicesLocked(id string) (*serviceState, error) {
	v := a.data.VMs[id]
	if id == "" || a.view.Active != id || a.client == nil || v == nil || v.ID != id || v.Pin == "" {
		return nil, errors.New("offline")
	}
	if a.services == nil || a.services.client != a.client {
		a.closeServicesLocked()
		ctx, cancel := context.WithCancel(a.ctx)
		a.services = &serviceState{client: a.client, life: ctx, cancel: cancel, metrics: unknownMetrics()}
	}
	return a.services, nil
}

func (a *App) closeServicesLocked() {
	if s := a.services; s != nil {
		a.services = nil
		s.cancel()
		if s.starting != nil {
			s.starting()
		}
		if s.tunnel != nil {
			s.tunnel.stop()
		}
	}
}

// Windows IP Helper returns a listener table. Read no process names or
// command lines. Keep the owner of just the reviewed endpoint in memory to
// avoid silently proxying a replacement service after a restart.
var tcpListeners = windows.NewLazySystemDLL("iphlpapi.dll").NewProc("GetExtendedTcpTable")

type localListener struct {
	address string
	pid     uint32
}

func listenerRows(port int, family uint32) ([]localListener, error) {
	const ownerPIDListener = 3
	var size uint32 = 4096
	for tries := 0; tries < 4 && size <= 16<<20 && size >= 4; tries++ {
		buf := make([]byte, size)
		code, _, _ := tcpListeners.Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size)), 0, uintptr(family), ownerPIDListener, 0)
		if code == uintptr(windows.ERROR_INSUFFICIENT_BUFFER) {
			continue
		}
		if code != 0 {
			return nil, errors.New("directUnknown")
		}
		// MIB_TCPROW_OWNER_PID and MIB_TCP6ROW_OWNER_PID. Addresses and
		// the first two bytes of each port are in network byte order.
		width, addr, portOffset := 24, 4, 8
		if family == windows.AF_INET6 {
			width, addr, portOffset = 56, 0, 20
		}
		count := int(binary.LittleEndian.Uint32(buf))
		if count > (len(buf)-4)/width {
			return nil, errors.New("directUnknown")
		}
		var result []localListener
		for i := 0; i < count; i++ {
			row := buf[4+i*width : 4+(i+1)*width]
			if int(binary.BigEndian.Uint16(row[portOffset:])) != port {
				continue
			}
			n := 4
			if family == windows.AF_INET6 {
				n = 16
			}
			result = append(result, localListener{net.IP(row[addr : addr+n]).String(), binary.LittleEndian.Uint32(row[width-4:])})
		}
		return result, nil
	}
	return nil, errors.New("directUnknown")
}

func localService(port int) (ServiceInfo, localListener, error) {
	info := ServiceInfo{LocalPort: port}
	var owner localListener
	if port < 1 || port > 65535 {
		return info, owner, errors.New("invalid")
	}
	v4, err := listenerRows(port, windows.AF_INET)
	if err != nil {
		return info, owner, err
	}
	v6, _ := listenerRows(port, windows.AF_INET6)
	var addresses []string
	for _, row := range append(v4, v6...) {
		addresses = append(addresses, row.address)
		// Forward only to a confirmed IPv4 socket. A v6 wildcard by
		// itself does not tell us if IPv4 is available.
		if row.address == "127.0.0.1" || row.address == "0.0.0.0" {
			if owner.pid != 0 && owner.pid != row.pid {
				return info, owner, errors.New("portConflict")
			}
			owner = row
		}
	}
	info.Listening = len(addresses) != 0
	info.Address = strings.Join(addresses, ", ")
	info.Eligible = owner.pid != 0
	return info, owner, nil
}

func (a *App) ServiceStatus(id string, localPort int) (ServiceInfo, error) {
	var info ServiceInfo
	if localPort != 0 {
		var err error
		info, _, err = localService(localPort)
		if err != nil {
			return info, err
		}
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if id != a.view.Active {
		return ServiceInfo{}, errors.New("offline")
	}
	if s := a.services; s != nil && s.client == a.client && s.tunnel != nil {
		f := s.tunnel
		info.Forwarding = f.ctx.Err() == nil && f.ready.Load()
		info.RemotePort = f.remote
		info.ForwardPort = f.local
	}
	return info, nil
}

// Explicit, single-port TCP test from the guest. Never guess a Windows
// address or infer authentication success from a completed TCP handshake.
func (a *App) CheckDirect(id string, localPort int) (bool, error) {
	ctx, err := a.begin()
	if err != nil {
		return false, err
	}
	defer a.end()
	a.mu.Lock()
	s, err := a.servicesLocked(id)
	a.mu.Unlock()
	if err != nil {
		return false, err
	}
	info, _, err := localService(localPort)
	if err != nil {
		return false, err
	}
	if !info.Listening {
		return false, errors.New("notListening")
	}
	ip, ok := s.client.LocalAddr().(*net.TCPAddr)
	if !ok || ip.IP.IsLoopback() || ip.IP.IsUnspecified() || ip.IP.IsLinkLocalUnicast() {
		return false, errors.New("directUnknown")
	}
	wildcard := "0.0.0.0"
	if ip.IP.To4() == nil {
		wildcard = "::"
	}
	ok = false
	loopbackOnly := true
	for _, addr := range strings.Split(info.Address, ", ") {
		if addr == ip.IP.String() || addr == wildcard {
			ok = true
		}
		if !net.ParseIP(addr).IsLoopback() {
			loopbackOnly = false
		}
	}
	if loopbackOnly {
		return false, errors.New("localListenerOnly")
	}
	if !ok {
		return false, errors.New("directUnknown")
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	conn, err := s.client.DialContext(ctx, "tcp", net.JoinHostPort(ip.IP.String(), strconv.Itoa(localPort)))
	if err != nil {
		return false, errors.New("directUnknown")
	}
	conn.Close()
	if err := ctx.Err(); err != nil {
		return false, err
	}
	return true, nil
}

type reverseForward struct {
	ctx           context.Context
	cancel        context.CancelFunc
	local, remote int
	owner         localListener
	listener      net.Listener
	ready         atomic.Bool
	stopOnce      sync.Once
	closed        chan struct{}
	drained       chan struct{}
	err           error
}

func (f *reverseForward) stop() {
	f.stopOnce.Do(func() {
		f.cancel()
		// Close sends cancel-tcpip-forward and may wait for the peer.
		// Never hold App.mu over that round trip.
		go func() { f.err = f.listener.Close(); close(f.closed) }()
	})
}

func (f *reverseForward) waitClosed() error {
	timer := time.NewTimer(3 * time.Second)
	defer timer.Stop()
	select {
	case <-f.closed:
		if f.err != nil {
			return errors.New("forwardClosed")
		}
	case <-timer.C:
		return errors.New("forwardClosed")
	}
	select {
	case <-f.drained:
		return nil
	case <-timer.C:
		return errors.New("forwardClosed")
	}
}

func (f *reverseForward) serve() {
	var relays sync.WaitGroup
	defer close(f.drained)
	defer relays.Wait()
	defer f.stop()
	slots := make(chan struct{}, 16)
	for {
		in, err := f.listener.Accept()
		if err != nil {
			return
		}
		peer, ok := in.RemoteAddr().(*net.TCPAddr)
		if !ok || !peer.IP.IsLoopback() || !f.ready.Load() || f.ctx.Err() != nil {
			in.Close()
			continue
		}
		select {
		case slots <- struct{}{}:
			relays.Go(func() { defer func() { <-slots }(); f.relay(in) })
		default:
			in.Close()
		}
	}
}

func (f *reverseForward) sameOwner() bool {
	_, owner, err := localService(f.local)
	return err == nil && owner == f.owner
}

func (f *reverseForward) relay(in net.Conn) {
	defer in.Close()
	if !f.sameOwner() {
		f.stop()
		return
	}
	dialer := net.Dialer{Timeout: 3 * time.Second}
	out, err := dialer.DialContext(f.ctx, "tcp4", fmt.Sprintf("127.0.0.1:%d", f.local))
	if err != nil {
		return
	}
	defer out.Close()
	if !f.sameOwner() {
		f.stop()
		return
	}
	stop := context.AfterFunc(f.ctx, func() { out.Close(); in.Close() })
	defer stop()
	if f.ctx.Err() != nil {
		return
	}
	// Propagate a half-close so clients can still receive the response.
	done := make(chan struct{}, 1)
	go func() {
		io.Copy(out, in)
		out.(*net.TCPConn).CloseWrite()
		done <- struct{}{}
	}()
	io.Copy(in, out)
	if w, ok := in.(interface{ CloseWrite() error }); ok {
		w.CloseWrite()
	}
	select {
	case <-done:
	case <-f.ctx.Done():
	case <-time.After(2 * time.Second):
	}
}

// sshd may override the requested bind address via GatewayPorts. Check
// both Linux address families before allowing any byte through. The guest
// receives only a validated numeric port and no Windows address or login.
func portQuery(port int) string {
	return fmt.Sprintf(`set -- /proc/net/tcp; if [ -e /proc/net/tcp6 ]; then set -- "$@" /proc/net/tcp6; fi; LC_ALL=C awk '$4=="0A" && $2 ~ /:%04X$/ {print $2}' "$@"`, port)
}

func checkGuestBind(ctx context.Context, c *ssh.Client, port int, opened bool) error {
	r := execSSH(ctx, c, portQuery(port))
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if r.Code != 0 || r.Truncated || r.Err != "" {
		return errors.New("forwardUnverified")
	}
	if !opened {
		if r.Out != "" {
			return errors.New("portConflict")
		}
		return nil
	}
	if r.Out != fmt.Sprintf("0100007F:%04X\n", port) {
		return errors.New("forwardUnverified")
	}
	return nil
}

func listenGuest(ctx context.Context, c *ssh.Client, port int) (net.Listener, error) {
	type opened struct {
		ln  net.Listener
		err error
	}
	result := make(chan opened)
	go func() {
		if ctx.Err() != nil {
			return
		}
		ln, err := c.ListenTCP(&net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: port})
		select {
		case result <- opened{ln, err}:
		case <-ctx.Done():
			if ln != nil {
				ln.Close()
			}
		}
	}()
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case r := <-result:
		if r.err != nil {
			return nil, errors.New("forwardDenied")
		}
		return r.ln, nil
	}
}

func (a *App) StartForward(id string, localPort, remotePort int, approved bool) error {
	if !approved {
		return errors.New("denied")
	}
	if remotePort < 1 || remotePort > 65535 {
		return errors.New("invalid")
	}
	ctx, err := a.begin()
	if err != nil {
		return err
	}
	defer a.end()
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	a.mu.Lock()
	s, err := a.servicesLocked(id)
	if err == nil && s.tunnel != nil {
		err = errors.New("portConflict")
	}
	if err == nil {
		s.starting = cancel
		defer func() {
			a.mu.Lock()
			s.starting = nil
			a.mu.Unlock()
		}()
	}
	a.mu.Unlock()
	if err != nil {
		return err
	}
	info, owner, err := localService(localPort)
	if err != nil {
		return err
	}
	if !info.Eligible {
		return errors.New("notListening")
	}
	if err = checkGuestBind(ctx, s.client, remotePort, false); err != nil {
		return err
	}
	ln, err := listenGuest(ctx, s.client, remotePort)
	if err != nil {
		return err
	}
	life, stop := context.WithCancel(s.life)
	f := &reverseForward{ctx: life, cancel: stop, local: localPort, remote: remotePort, owner: owner, listener: ln, closed: make(chan struct{}), drained: make(chan struct{})}
	go func() {
		f.serve()
		a.mu.Lock()
		if s.tunnel == f {
			s.tunnel = nil
		}
		a.mu.Unlock()
	}()
	// Consume incoming channels immediately to avoid blocking SSH, but
	// reject them until the listener, owner and SSH session are checked.
	err = checkGuestBind(ctx, s.client, remotePort, true)
	if err == nil && !f.sameOwner() {
		err = errors.New("notListening")
	}
	a.mu.Lock()
	if err == nil && (ctx.Err() != nil || life.Err() != nil || s != a.services || a.client != s.client || a.view.Active != id) {
		err = errors.New("stopped")
	}
	if err == nil {
		s.tunnel = f
		f.ready.Store(true)
	}
	a.mu.Unlock()
	if err != nil {
		f.stop()
		if e := f.waitClosed(); e != nil {
			return e
		}
	}
	return err
}

// Revocation is allowed even during a project run.
func (a *App) StopForward(id string) error {
	a.mu.Lock()
	s, err := a.servicesLocked(id)
	if err != nil {
		a.mu.Unlock()
		return err
	}
	f := s.tunnel
	if s.starting != nil {
		s.starting()
	}
	if f != nil {
		f.stop()
	}
	a.mu.Unlock()
	if f == nil {
		return nil
	}
	err = f.waitClosed()
	a.mu.Lock()
	if s.tunnel == f {
		s.tunnel = nil
	}
	a.mu.Unlock()
	return err
}

type MetricsInfo struct {
	CPU, RAM, Disk, Load               float64
	UsedMB, TotalMB, Uptime, LatencyMS int64
}

type cpuCounters struct{ total, idle uint64 }

func unknownMetrics() MetricsInfo { return MetricsInfo{-1, -1, -1, -1, -1, -1, -1, -1} }

const metricsQuery = `export LC_ALL=C
awk '/^cpu / {print;exit}' /proc/stat
awk '/^MemTotal:|^MemAvailable:|^MemFree:|^Buffers:|^Cached:/ {print $1,$2}' /proc/meminfo
awk '{print "load",$1}' /proc/loadavg
awk '{print "uptime",$1}' /proc/uptime
df -Pk / | awk 'NR==2 {print "disk",$5}'`

func parseMetrics(out string, previous cpuCounters) (MetricsInfo, cpuCounters) {
	m := unknownMetrics()
	var current cpuCounters
	mem := map[string]int64{}
	for _, line := range strings.Split(out, "\n") {
		parts := strings.Fields(line)
		if len(parts) < 2 {
			continue
		}
		switch parts[0] {
		case "cpu":
			// Linux guest and guest_nice are already included in user/nice.
			if len(parts) < 5 {
				continue
			}
			var c cpuCounters
			for i, v := range parts[1:min(9, len(parts))] {
				x, e := strconv.ParseUint(v, 10, 60)
				if e != nil {
					c = cpuCounters{}
					break
				}
				c.total += x
				if i == 3 || i == 4 {
					c.idle += x
				}
			}
			current = c
		case "MemTotal:", "MemAvailable:", "MemFree:", "Buffers:", "Cached:":
			x, e := strconv.ParseUint(parts[1], 10, 55)
			if e == nil {
				mem[parts[0]] = int64(x)
			}
		case "load", "uptime", "disk":
			v, e := strconv.ParseFloat(strings.TrimSuffix(parts[1], "%"), 64)
			if e != nil || math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
				continue
			}
			switch parts[0] {
			case "disk":
				if v <= 100 {
					m.Disk = v
				}
			case "load":
				m.Load = v
			case "uptime":
				if v < 1<<62 {
					m.Uptime = int64(v)
				}
			}
		}
	}
	if previous.total != 0 && current.total > previous.total && current.idle >= previous.idle {
		total, idle := current.total-previous.total, current.idle-previous.idle
		if idle <= total {
			m.CPU = 100 * float64(total-idle) / float64(total)
		}
	}
	total := mem["MemTotal:"]
	avail, ok := mem["MemAvailable:"]
	if !ok {
		if _, ok = mem["MemFree:"]; ok {
			avail = mem["MemFree:"] + mem["Buffers:"] + mem["Cached:"]
		}
	}
	if ok && total > 0 && total >= avail {
		m.TotalMB = total / 1024
		m.UsedMB = (total - avail) / 1024
		m.RAM = 100 * float64(total-avail) / float64(total)
	}
	return m, current
}

// Separate bounded SSH session. Never grab the agent or terminal channel.
func (a *App) Metrics(id string) (MetricsInfo, error) {
	a.mu.Lock()
	s, err := a.servicesLocked(id)
	if err != nil {
		a.mu.Unlock()
		return unknownMetrics(), err
	}
	if s.sampling || time.Since(s.last) < 5*time.Second {
		m := s.metrics
		a.mu.Unlock()
		return m, nil
	}
	s.sampling = true
	prev := s.counters
	a.mu.Unlock()
	ctx, cancel := context.WithTimeout(s.life, 4*time.Second)
	defer cancel()
	start := time.Now()
	r := execSSH(ctx, s.client, metricsQuery)
	elapsed := time.Since(start).Milliseconds()
	m, c := unknownMetrics(), cpuCounters{}
	if r.Code == 0 && !r.Truncated && ctx.Err() == nil {
		m, c = parseMetrics(r.Out, prev)
		m.LatencyMS = elapsed
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	s.sampling = false
	if a.services != s || a.client != s.client || s.life.Err() != nil {
		return unknownMetrics(), errors.New("offline")
	}
	s.last, s.counters, s.metrics = time.Now(), c, m
	return m, nil
}
