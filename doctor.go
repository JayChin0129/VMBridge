package main

import (
	"context"
	"runtime"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/pkg/sftp"
)

type DoctorCheck struct {
	ID, State, Detail string
}

type DoctorReport struct {
	Connected bool
	Checks    []DoctorCheck
}

var doctorTools = []string{"python3", "pip", "venv", "java", "mvn", "sha256sum", "awk"}

// This command is fixed and read-only. It never includes user input, paths or
// the output of a failed command. Only the first line of a version is captured.
const doctorProbe = `for tool in python3 pip venv java mvn sha256sum awk; do
	case "$tool" in
		pip) raw=$(python3 -m pip --version 2>&1); rc=$?; raw=${raw%% from *} ;;
		venv) raw=$(python3 -I -c 'import venv, ensurepip; print("venv and ensurepip import")' 2>&1); rc=$? ;;
		java|mvn)
			if ! command -v "$tool" >/dev/null 2>&1; then
				printf 'vmbridge\t%s\tmissing\t\n' "$tool"
				continue
			fi
			raw=$("$tool" -version 2>&1); rc=$?
			;;
		awk)
			if ! command -v "$tool" >/dev/null 2>&1; then
				printf 'vmbridge\t%s\tmissing\t\n' "$tool"
				continue
			fi
			raw=$("$tool" -W version 2>&1); rc=$?
			if [ "$rc" -ne 0 ]; then raw=$("$tool" --version 2>&1); rc=$?; fi
			;;
		*)
			if ! command -v "$tool" >/dev/null 2>&1; then
				printf 'vmbridge\t%s\tmissing\t\n' "$tool"
				continue
			fi
			raw=$("$tool" --version 2>&1); rc=$?
			;;
	esac
	first=$(printf '%s\n' "$raw" | head -n 1)
	if [ "$rc" -ne 0 ]; then
		if [ "$tool" = venv ]; then
			printf 'vmbridge\t%s\tmissing\t\n' "$tool"
		else
			printf 'vmbridge\t%s\tinfo\t\n' "$tool"
		fi
	else
		printf 'vmbridge\t%s\tok\t%s\n' "$tool" "$first"
	fi
done`

// ensureOperationContext lets local, test and offline calls use begin without
// changing the existing operation lifecycle. Wails still replaces it on startup.
func (a *App) ensureOperationContext() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.ctx == nil {
		a.ctx = context.Background()
	}
}

// Doctor reports fixed capability probes for the active SSH connection. Probe
// failures are represented as checks; only operation-lock errors are returned.
func (a *App) Doctor(id string) (DoctorReport, error) {
	var report DoctorReport
	a.ensureOperationContext()
	ctx, err := a.begin()
	if err != nil {
		return report, err
	}
	defer a.end()

	report.Checks = append(report.Checks, DoctorCheck{
		ID:     "windows",
		State:  "ok",
		Detail: runtime.GOOS + "/" + runtime.GOARCH,
	})

	a.mu.Lock()
	connected := id == a.view.Active && a.client != nil
	client := a.client
	a.mu.Unlock()
	if !connected {
		report.Checks = append(report.Checks, DoctorCheck{
			ID:     "vm",
			State:  "info",
			Detail: "Not connected. Connect a VM and check again.",
		})
		return report, nil
	}

	report.Connected = true
	report.Checks = append(report.Checks, DoctorCheck{
		ID: "ssh", State: "ok", Detail: "SSH connection available.",
	})

	sftpErr := withFiles(ctx, client, func(s *sftp.Client) error {
		_, err := s.Getwd()
		return err
	})
	switch {
	case ctx.Err() != nil:
		report.Checks = append(report.Checks, DoctorCheck{
			ID: "sftp", State: "fail", Detail: "SFTP check cancelled or timed out.",
		})
	case sftpErr != nil:
		report.Checks = append(report.Checks, DoctorCheck{
			ID: "sftp", State: "fail", Detail: "SFTP unavailable. Check that the guest SFTP subsystem is enabled.",
		})
	default:
		report.Checks = append(report.Checks, DoctorCheck{
			ID: "sftp", State: "ok", Detail: "SFTP available.",
		})
	}

	if ctx.Err() != nil {
		report.Checks = append(report.Checks, unknownDoctorTools("Check cancelled or timed out.")...)
		return report, nil
	}
	result := execSSH(ctx, client, doctorProbe)
	if ctx.Err() != nil {
		report.Checks = append(report.Checks, unknownDoctorTools("Check cancelled or timed out.")...)
	} else if result.Code != 0 || result.Truncated {
		report.Checks = append(report.Checks, unknownDoctorTools("Tool check unavailable.")...)
	} else {
		report.Checks = append(report.Checks, parseDoctorTools(result.Out)...)
	}
	return report, nil
}

func unknownDoctorTools(detail string) []DoctorCheck {
	checks := make([]DoctorCheck, 0, len(doctorTools))
	for _, name := range doctorTools {
		checks = append(checks, DoctorCheck{ID: name, State: "info", Detail: detail})
	}
	return checks
}

// parseDoctorTools converts the fixed probe's tab-separated records into one
// bounded check per tool. Unknown records and non-version text are ignored.
func parseDoctorTools(output string) []DoctorCheck {
	present := map[string]bool{}
	versions := map[string]string{}
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSuffix(line, "\r")
		fields := strings.SplitN(line, "\t", 4)
		if len(fields) != 4 || fields[0] != "vmbridge" || !slices.Contains(doctorTools, fields[1]) {
			continue
		}
		name, state := fields[1], fields[2]
		switch state {
		case "ok":
			present[name] = true
			versions[name] = safeDoctorVersion(fields[3])
		case "info":
			present[name] = true
			versions[name] = ""
		case "missing":
			delete(present, name)
			delete(versions, name)
		}
	}

	checks := make([]DoctorCheck, 0, len(doctorTools))
	for _, name := range doctorTools {
		switch {
		case !present[name]:
			checks = append(checks, DoctorCheck{ID: name, State: "info", Detail: "Not detected."})
		case versions[name] == "":
			checks = append(checks, DoctorCheck{ID: name, State: "info", Detail: "Version unavailable."})
		default:
			checks = append(checks, DoctorCheck{ID: name, State: "ok", Detail: versions[name]})
		}
	}
	return checks
}

// safeDoctorVersion keeps a short version-like first line and rejects path
// separators, control characters and unexpected punctuation. It never returns
// a raw tool error or command output.
func safeDoctorVersion(value string) string {
	value = strings.TrimSuffix(strings.SplitN(value, "\n", 2)[0], "\r")
	var b strings.Builder
	for _, r := range value {
		allowed := unicode.IsLetter(r) || unicode.IsDigit(r) || strings.ContainsRune(" ._+-(),:\"'", r)
		if !allowed {
			return ""
		}
		if b.Len()+utf8.RuneLen(r) > 160 {
			break
		}
		b.WriteRune(r)
	}
	return strings.TrimSpace(b.String())
}
