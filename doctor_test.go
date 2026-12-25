package main

import (
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
)

func TestDoctorOffline(t *testing.T) {
	a := &App{}
	a.view.Active = "fixture-vm"

	report, err := a.Doctor("fixture-vm")
	must(t, err)
	if report.Connected {
		t.Fatal("offline report marked connected")
	}
	if len(report.Checks) != 2 {
		t.Fatal(report.Checks)
	}
	if c := report.Checks[0]; c.ID != "windows" || c.State != "ok" || !strings.Contains(c.Detail, "/") {
		t.Fatal(c)
	}
	if c := report.Checks[1]; c.ID != "vm" || c.State != "info" || !strings.Contains(c.Detail, "Connect") {
		t.Fatal(c)
	}
	if a.view.Busy {
		t.Fatal("offline check left operation busy")
	}
}

func TestDoctorBusy(t *testing.T) {
	a := &App{}
	a.view.Busy = true
	if _, err := a.Doctor(""); err == nil || err.Error() != "busy" {
		t.Fatal(err)
	}
	if !a.view.Busy {
		t.Fatal("busy rejection changed operation state")
	}
}

func TestParseDoctorTools(t *testing.T) {
	output := strings.Join([]string{
		"vmbridge\tpython3\tok\tPython 3.12.3",
		"vmbridge\tpip\tok\tpip 24.0 from bundled fixture",
		"vmbridge\tvenv\tok\tvenv and ensurepip import",
		"vmbridge\tjava\tok\topenjdk version \"17.0.10\" 2024-01-16",
		"vmbridge\tmvn\tmissing\t",
		"vmbridge\tsha256sum\tok\t/usr/bin/sha256sum (GNU coreutils) 9.4",
		"vmbridge\tawk\tok\tmawk 1.3.4 20240123",
		"vmbridge\tunknown\tok\tNot A Tool 1.0",
		"not-a-record",
		"vmbridge\tpython3\tok\ttoken=should-not-be-shown",
	}, "\n")
	checks := parseDoctorTools(output)
	if len(checks) != len(doctorTools) {
		t.Fatal(checks)
	}
	want := map[string]DoctorCheck{
		"python3":   {ID: "python3", State: "info", Detail: "Version unavailable."},
		"pip":       {ID: "pip", State: "ok", Detail: "pip 24.0 from bundled fixture"},
		"venv":      {ID: "venv", State: "ok", Detail: "venv and ensurepip import"},
		"java":      {ID: "java", State: "ok", Detail: `openjdk version "17.0.10" 2024-01-16`},
		"mvn":       {ID: "mvn", State: "info", Detail: "Not detected."},
		"sha256sum": {ID: "sha256sum", State: "info", Detail: "Version unavailable."},
		"awk":       {ID: "awk", State: "ok", Detail: "mawk 1.3.4 20240123"},
	}
	for _, check := range checks {
		if check != want[check.ID] {
			t.Fatalf("%s: got %#v, want %#v", check.ID, check, want[check.ID])
		}
	}
	if got := parseDoctorTools(""); len(got) != len(doctorTools) {
		t.Fatal(got)
	} else {
		for _, check := range got {
			if check.State != "info" || check.Detail != "Not detected." {
				t.Fatal(check)
			}
		}
	}
	if got := safeDoctorVersion(strings.Repeat("x", 300)); len(got) > 160 {
		t.Fatalf("unbounded version detail: %d bytes", len(got))
	}
}

func TestDoctorConnected(t *testing.T) {
	var commands atomic.Int32
	password := "loopback-doctor-fixture"
	profile, fingerprint := server(t, password, &commands, func(s ssh.Channel, r *ssh.Request) bool {
		switch r.Type {
		case "subsystem":
			r.Reply(true, nil)
			go func() {
				remote := sftp.NewRequestServer(s, sftp.InMemHandler())
				remote.Serve()
				remote.Close()
				s.Close()
			}()
			return true
		case "exec":
			var request struct{ Command string }
			ssh.Unmarshal(r.Payload, &request)
			if request.Command != doctorProbe {
				return false
			}
			r.Reply(true, nil)
			fmt.Fprintln(s, "vmbridge\tpython3\tok\tPython 3.12.3")
			fmt.Fprintln(s, "vmbridge\tpip\tok\tpip 24.0 from bundled fixture")
			fmt.Fprintln(s, "vmbridge\tvenv\tok\tvenv and ensurepip import")
			fmt.Fprintln(s, "vmbridge\tjava\tmissing\t")
			fmt.Fprintln(s, "vmbridge\tmvn\tmissing\t")
			fmt.Fprintln(s, "vmbridge\tsha256sum\tok\tsha256sum (GNU coreutils) 9.4")
			fmt.Fprintln(s, "vmbridge\tawk\tok\tGNU Awk 5.2.1")
			s.SendRequest("exit-status", false, ssh.Marshal(struct{ N uint32 }{0}))
			s.Close()
			return true
		}
		return false
	})
	address := net.JoinHostPort(profile.Host, strconv.Itoa(profile.Port))
	conn, err := net.Dial("tcp", address)
	must(t, err)
	config := &ssh.ClientConfig{
		User: profile.User,
		Auth: []ssh.AuthMethod{ssh.Password(password)},
		HostKeyCallback: func(_ string, _ net.Addr, key ssh.PublicKey) error {
			if ssh.FingerprintSHA256(key) != fingerprint {
				return errors.New("fixture host key changed")
			}
			return nil
		},
	}
	transport, channels, requests, err := ssh.NewClientConn(conn, address, config)
	must(t, err)
	client := ssh.NewClient(transport, channels, requests)
	defer client.Close()

	a := &App{client: client}
	a.view.Active = "fixture-vm"
	report, err := a.Doctor("fixture-vm")
	must(t, err)
	if !report.Connected {
		t.Fatal("connected report")
	}
	got := map[string]DoctorCheck{}
	for _, check := range report.Checks {
		got[check.ID] = check
	}
	for _, id := range []string{"windows", "ssh", "sftp", "python3", "pip", "venv", "awk"} {
		if got[id].State != "ok" || got[id].Detail == "" {
			t.Fatalf("%s: %#v", id, got[id])
		}
	}
	for _, id := range []string{"java", "mvn"} {
		if got[id].State != "info" || got[id].Detail != "Not detected." {
			t.Fatalf("%s: %#v", id, got[id])
		}
	}
	if strings.Contains(fmt.Sprint(report.Checks), "/usr/bin") || strings.Contains(fmt.Sprint(report.Checks), "Commands:") {
		t.Fatalf("sensitive detail: %#v", report.Checks)
	}
	if commands.Load() != 0 {
		t.Fatal("unexpected generic SSH command")
	}
	if a.view.Busy {
		t.Fatal("connected check left operation busy")
	}
}
