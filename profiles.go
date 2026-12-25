package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
)

type RunProfile struct {
	ID, Name, Language, Entry, Interpreter, Build, Args, Results, RequiredEnv string
	Venv, Install, AutoPull                                                   bool
	Port, Forward                                                             int
	Target, LastSuccess, Installed                                            string
}
type Step struct{ Type, Command string }
type ExecutionPlan struct {
	Steps []Step
	Info  AdapterInfo
}

var interpreterName = regexp.MustCompile("^(/[A-Za-z0-9_.+/-]+/)?python(3([.][0-9]+)?)?$")
var envRef = regexp.MustCompile("^[A-Z_][A-Z_0-9]{0,63}$")
var argName = regexp.MustCompile("^[a-zA-Z0-9_.,=/+@:-]+$")

func (p Project) target() string {
	return hash(strings.Join([]string{p.ID, p.Root, p.Binding, p.Remote}, "\x00"))
}
func (p Project) findProfile(id string) int {
	return slices.IndexFunc(p.Profiles, func(r RunProfile) bool { return r.ID == id })
}
func (r RunProfile) validate() error {
	b, _ := json.Marshal(r)
	if len(b) > 3000 || strings.TrimSpace(r.Name) == "" || redact(string(b)) != string(b) || invisible.MatchString(r.Name+r.Entry+r.Args+r.Results) || r.Port < 0 || r.Port > 65535 || r.Forward < 0 || r.Forward > 65535 {
		return errors.New("invalid")
	}
	refs := strings.Fields(r.RequiredEnv)
	if len(refs) > 8 || strings.ContainsAny(r.RequiredEnv, "\r\n\t") {
		return errors.New("envRefs")
	}
	for _, name := range refs {
		if !envRef.MatchString(name) {
			return errors.New("envRefs")
		}
	}
	for _, a := range strings.Fields(r.Args) {
		if strings.Contains(strings.ToLower(a), "--pass") || strings.Contains(strings.ToLower(a), "--pwd") || !argName.MatchString(a) || strings.Contains(a, "@") || privateName(a) || strings.Contains(strings.ToLower(a), "token") {
			return errors.New("badCommand")
		}
	}
	switch r.Language {
	case "python":
		if !safeRel(r.Entry) || !strings.HasSuffix(r.Entry, ".py") || !interpreterName.MatchString(r.Interpreter) || path.Clean(r.Interpreter) != r.Interpreter || r.Install && !r.Venv {
			return errors.New("pythonEntry")
		}
	case "maven":
		if !slices.Contains([]string{"windows", "wrapper", "linux", "existing"}, r.Build) || r.Entry != "" && (!jarCandidate(r.Entry) || !safeJar(r.Entry)) {
			return errors.New("jarChoice")
		}
	case "custom":
		if !safeRel(r.Entry) || !slices.Contains([]string{"bash", "sh", "node", "python3"}, r.Interpreter) {
			return errors.New("badCommand")
		}
	default:
		return errors.New("invalid")
	}
	_, e := rules(r)
	return e
}
func (a *App) SaveProfile(id, pid string, r RunProfile, def bool) (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	p := a.owner(id).project(pid)
	if a.view.Busy || p == nil || id != a.view.Active || p.Root == "" {
		return "", errors.New("invalid")
	}
	r.Target = p.target()
	r.LastSuccess = ""
	r.Installed = ""
	if e := r.validate(); e != nil {
		return "", e
	}
	old := *p
	p.Profiles = slices.Clone(p.Profiles)
	if r.ID == "" {
		if len(p.Profiles) >= 30 {
			return "", errors.New("tooLarge")
		}
		r.ID = uid()
		p.Profiles = append(p.Profiles, r)
	} else {
		i := p.findProfile(r.ID)
		if i < 0 {
			return "", errors.New("invalid")
		}
		prev := p.Profiles[i]
		check := prev
		check.Name = r.Name
		check.LastSuccess = ""
		check.Installed = ""
		if check == r {
			r.LastSuccess = prev.LastSuccess
			r.Installed = prev.Installed
		}
		p.Profiles[i] = r
	}
	if def || p.Default == "" {
		p.Default = r.ID
	}
	if e := a.persist(); e != nil {
		*p = old
		return "", e
	}
	return r.ID, nil
}
func (a *App) DeleteProfile(id, pid, rid string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	p := a.owner(id).project(pid)
	if a.view.Busy || id != a.view.Active || p == nil {
		return errors.New("invalid")
	}
	i := p.findProfile(rid)
	if i < 0 {
		return errors.New("invalid")
	}
	old := *p
	p.Profiles = slices.Delete(slices.Clone(p.Profiles), i, i+1)
	if p.Default == rid {
		p.Default = ""
		if len(p.Profiles) > 0 {
			p.Default = p.Profiles[0].ID
		}
	}
	if e := a.persist(); e != nil {
		*p = old
		return e
	}
	return nil
}
func makePlan(r RunProfile, info AdapterInfo) (ExecutionPlan, error) {
	plan := ExecutionPlan{Info: info}
	if e := r.validate(); e != nil {
		return plan, e
	}
	// A child shell sees exported names only. Test presence without
	// expanding the value into argv, the review, or the stored profile.
	var preflight strings.Builder
	for _, name := range strings.Fields(r.RequiredEnv) {
		check := "test \"${" + name + ":+present}\" = present || { echo 'Missing guest variable: " + name + "' >&2; exit 78; }"
		preflight.WriteString("command -p sh -c " + quote(check) + " && ")
	}
	add := func(k, s string) {
		if strings.HasPrefix(k, "run_") {
			s = preflight.String() + s
		}
		plan.Steps = append(plan.Steps, Step{k, s})
	}
	args := ""
	for _, arg := range strings.Fields(r.Args) {
		args += " " + quote(arg)
	}
	if r.Forward > 0 {
		add("require_forward", fmt.Sprint(r.Forward))
	}
	if r.Language != "maven" || r.Build == "linux" {
		add("sync", "Windows → Linux")
	}
	switch r.Language {
	case "python":
		py := quote(r.Interpreter)
		add("check_environment", "pwd && command -v "+py+" && "+py+" --version && ("+py+" -m pip --version || echo 'pip unavailable') && ("+py+" -I -c 'import venv' || echo 'venv unavailable') && (test ! -x .venv/bin/python || .venv/bin/python --version)")
		if r.Venv {
			add("venv", "test -x .venv/bin/python || "+py+" -I -m venv .venv")
			py = ".venv/bin/python"
		}
		if r.Install {
			if !info.Requirements && !info.PythonPackage {
				return plan, errors.New("noRequirements")
			}
			suffix := ""
			if info.Requirements {
				suffix += " -r requirements.txt"
			}
			if info.PythonPackage {
				suffix += " ."
			}
			add("dependencies", py+" -I -m pip --require-virtualenv install"+suffix)
		}
		if info.Requirements || r.Install {
			cmd := py + " -m pip check"
			if info.Requirements {
				cmd = py + " -I -c " + quote(pythonRequirements) + " && " + cmd
			}
			add("check_dependencies", cmd)
		}
		add("run_python", "exec "+py+" -u "+quote("./"+r.Entry)+args)
	case "custom":
		add("run_custom", "exec "+r.Interpreter+" "+quote("./"+r.Entry)+args)
	case "maven":
		add("check_environment", "pwd && java -version")
		switch r.Build {
		case "linux":
			add("build", "javac -version && mvn -v && mvn -B package")
		case "windows", "wrapper":
			command := "mvn.cmd"
			if r.Build == "wrapper" {
				command = "mvnw.cmd"
			}
			add("windows_build", "javac -version · "+command+" -v · "+command+" -B package")
			add("upload_jar", r.Entry)
		}
		add("run_jar", "exec java -jar {JAR}"+args)
	}
	if r.Port != 0 {
		add("check_port", fmt.Sprint(r.Port))
	}
	if r.Results != "" {
		add("collect_artifacts", r.Results)
	}
	return plan, nil
}
func (a *App) PlanProfile(id, pid string, r RunProfile) (ExecutionPlan, error) {
	var plan ExecutionPlan
	e := a.workspace(id, pid, func(ctx context.Context, g *guard, p Project) error {
		local, e := scanFolder(ctx, g, false)
		if e != nil {
			return e
		}
		pom, _ := g.read("pom.xml", 512<<10)
		plan, e = makePlan(r, adapterInfo(local.Files, pom))
		return e
	})
	return plan, e
}

func (a *App) confirmStep(ctx context.Context, kind, display string) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if a.approve(ctx, Prompt{uid(), kind, display, false}) != "once" {
		return errors.New("denied")
	}
	return ctx.Err()
}
func (a *App) syncRun(ctx context.Context, p Project, bp *BridgePlan, g *guard, local *Preview) error {
	err := withFiles(ctx, bp.client, func(c *sftp.Client) error { return compare(ctx, c, p, bp, local) })
	if err != nil {
		return err
	}
	var names []string
	for _, x := range bp.Changes {
		if x.Status != "new" && x.Status != "push" {
			return errors.New("conflict")
		}
		names = append(names, x.Name)
	}
	if len(names) > 0 {
		if e := a.confirmStep(ctx, "sync", p.Local+" → "+p.Remote+"\n"+strings.Join(names, "\n")); e != nil {
			return e
		}
		err = withFiles(ctx, bp.client, func(c *sftp.Client) error {
			for _, x := range bp.Changes {
				if ctx.Err() != nil {
					return ctx.Err()
				}
				a.progress("↑ " + x.Name)
				if e := pushOne(ctx, c, p, g, x); e != nil {
					return e
				}
				bp.base[x.Name] = x.local
			}
			return nil
		})
		if err != nil {
			return err
		}
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.client != bp.client || ctx.Err() != nil {
		return errors.New("stopped")
	}
	v := a.data.VMs[bp.vm].project(p.ID)
	v.Synced = now()
	v.Count = len(bp.base)
	a.data.Bases[p.ID] = maps.Clone(bp.base)
	return a.persist()
}

// The tail is bounded in memory even for a long-running service.
type runOutput struct {
	mu   sync.Mutex
	app  *App
	pid  string
	text string
	cut  bool
	done bool
}

func (o *runOutput) Write(b []byte) (int, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.done {
		return len(b), nil
	}
	o.text += string(b)
	if len(o.text) > 32768 {
		o.cut = true
		o.text = o.text[len(o.text)-32768:]
	}
	o.app.mu.Lock()
	if o.app.view.RunProject == o.pid {
		o.app.view.Live = redact(o.text)
	}
	o.app.mu.Unlock()
	return len(b), nil
}
func streamRun(ctx context.Context, c *ssh.Client, cmd string, out *runOutput, timeout time.Duration) int {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	if ctx.Err() != nil {
		return -1
	}
	s, e := c.NewSession()
	if e != nil {
		return -1
	}
	defer s.Close()
	s.Stdout = out
	s.Stderr = out
	stop := context.AfterFunc(ctx, func() { go s.Signal(ssh.SIGTERM); time.AfterFunc(time.Second, func() { s.Close() }) })
	defer stop()
	if ctx.Err() != nil {
		return -1
	}
	e = s.Run(cmd)
	if ctx.Err() != nil {
		fmt.Fprintln(out, "\nStopped or timed out. Verify guest process status.")
		return -1
	}
	if e == nil {
		return 0
	}
	var x *ssh.ExitError
	if errors.As(e, &x) {
		return x.ExitStatus()
	}
	return -1
}
func (a *App) RunSaved(id, pid, rid string) (*Report, error) {
	if rid == "" {
		return nil, errors.New("invalid")
	}
	return a.executeProfile(id, pid, rid, nil)
}
func (a *App) RunDraft(id, pid string, r RunProfile) (*Report, error) {
	return a.executeProfile(id, pid, "", &r)
}
func (a *App) SaveVerified(id, pid string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	r := a.verified
	p := a.data.VMs[id].project(pid)
	if a.view.Busy || id != a.view.Active || p == nil || r == nil || p.target() != r.Target || p.Binding != binding(a.data.VMs[id]) {
		return errors.New("denied")
	}
	next := *r
	i := p.findProfile(next.ID)
	if i < 0 && (next.ID != "" || len(p.Profiles) >= 30) {
		return errors.New("invalid")
	}
	old := *p
	p.Profiles = slices.Clone(p.Profiles)
	if i < 0 {
		next.ID = uid()
		p.Profiles = append(p.Profiles, next)
	} else {
		p.Profiles[i] = next
	}
	p.Default = next.ID
	if e := a.persist(); e != nil {
		*p = old
		return e
	}
	a.verified = nil
	return nil
}
func (a *App) clearRunLocked() {
	a.view.Live = ""
	a.view.PortStatus = ""
	a.view.RunProject = ""
	a.view.RunSteps = nil
	a.view.Artifacts = nil
}

func (a *App) executeProfile(id, pid, rid string, draft *RunProfile) (*Report, error) {
	var report *Report
	err := a.bridge(id, pid, "", func(ctx context.Context, p Project, bp *BridgePlan) (err error) {
		a.mu.Lock()
		a.verified = nil
		a.clearRunLocked()
		a.view.RunProject = pid
		a.view.Logs = nil
		a.mu.Unlock()
		i := p.findProfile(rid)
		var r RunProfile
		if draft != nil {
			r = *draft
			r.Target = p.target()
			r.LastSuccess = ""
			r.Installed = ""
			if r.ID != "" && p.findProfile(r.ID) < 0 {
				return errors.New("invalid")
			}
		} else if i >= 0 {
			r = p.Profiles[i]
		} else {
			return errors.New("invalid")
		}
		if r.Target != p.target() {
			return errors.New("bindAgain")
		}
		g, e := lockRoot(p.Local, p.Root)
		if e != nil {
			return e
		}
		defer g.close()
		local, e := scanFolder(ctx, g, r.Language != "maven" || r.Build == "linux")
		if e != nil {
			return e
		}
		pom, _ := g.read("pom.xml", 512<<10)
		plan, e := makePlan(r, adapterInfo(local.Files, pom))
		if e != nil {
			return e
		}
		if r.Language == "maven" && r.Build != "existing" && !slices.Contains(local.Files, "pom.xml") {
			return errors.New("pom.xml not found")
		}
		if r.Language != "maven" && local.hashes[r.Entry] == "" {
			return errors.New("pythonEntry")
		}
		out := &runOutput{app: a, pid: pid}
		start := time.Now()
		report = &Report{Date: now(), Command: r.Name, Code: -1}
		defer func() {
			if err != nil {
				report.Code = -1
				fmt.Fprintln(out, "\n"+err.Error())
			}
			out.mu.Lock()
			out.done = true
			report.Output = redact(out.text)
			report.Truncated = out.cut
			out.mu.Unlock()
			report.Millis = time.Since(start).Milliseconds()
			a.mu.Lock()
			defer a.mu.Unlock()
			if a.client != bp.client || ctx.Err() != nil {
				err = errors.New("stopped")
				return
			}
			item := a.data.VMs[id].project(pid)
			if !a.data.Privacy.NoHistory {
				item.Last = report
			}
			if err == nil && report.Code == 0 && !a.data.Privacy.NoHistory {
				r.LastSuccess = now()
			}
			if draft == nil {
				item.Profiles[i] = r
			} else if err == nil && report.Code == 0 {
				a.verified = &r
			}
			if save := a.persist(); save != nil {
				a.verified = nil
				err = save
			}
		}()
		before := map[string]Artifact{}
		jar := ""
		dependencyStamp := hash(local.hashes["requirements.txt"] + local.hashes["pyproject.toml"] + local.hashes["setup.py"] + r.Interpreter)
		for _, step := range plan.Steps {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			// Check the port concurrently with the process. It has no post-exit phase.
			if step.Type == "check_port" {
				continue
			}
			if step.Type == "dependencies" && r.Installed == dependencyStamp && !plan.Info.PythonPackage {
				fmt.Fprintln(out, "\nrequirements.txt unchanged")
				continue
			}
			a.mu.Lock()
			if a.client != bp.client || ctx.Err() != nil || a.view.RunProject != pid {
				a.mu.Unlock()
				return errors.New("stopped")
			}
			a.view.Progress = step.Type
			a.view.RunSteps = append(a.view.RunSteps, step.Type)
			a.mu.Unlock()
			cmd := step.Command
			fmt.Fprintln(out, "\n› "+step.Type)
			switch step.Type {
			case "require_forward":
				info, e := a.ServiceStatus(id, 0)
				if e != nil || !info.Forwarding || info.RemotePort != r.Forward {
					return errors.New("forwardClosed")
				}
				continue
			case "sync":
				if e = a.syncRun(ctx, p, bp, g, local); e != nil {
					return e
				}
				continue
			case "windows_build":
				if e = a.confirmStep(ctx, step.Type, p.Local+"\n"+cmd); e != nil {
					return e
				}
				if e = windowsBuild(ctx, g, r, out); e != nil {
					return e
				}
				continue
			case "upload_jar":
				jar, e = a.uploadJar(ctx, g, p, bp.client, r)
				if e != nil {
					return e
				}
				continue
			case "run_jar":
				if jar == "" {
					jar, e = a.guestJar(ctx, p, bp.client, r)
					if e != nil {
						return e
					}
				}
				cmd = strings.Replace(cmd, "{JAR}", quote("./"+jar), 1)
			case "venv":
				if execSSH(ctx, bp.client, "cd "+quote(p.Remote)+" && test -x .venv/bin/python").Code == 0 {
					continue
				}
				r.Installed = ""
			case "collect_artifacts":
				return a.collect(ctx, bp.client, p, g, r, before)
			}
			running := strings.HasPrefix(step.Type, "run_")
			if running && r.AutoPull {
				if e = a.confirmStep(ctx, "pull_results", p.Remote+" · "+r.Results+" → "+p.Local+"/VMBridge-results/"); e != nil {
					return e
				}
			}
			if running && r.Results != "" {
				before, e = artifactSet(ctx, bp.client, p, r)
				if e != nil {
					return e
				}
			}
			if step.Type != "check_dependencies" {
				display := cmd
				if step.Type == "check_environment" {
					for _, check := range plan.Steps {
						if check.Type == "check_dependencies" {
							display += "\n\n+ check_dependencies\n" + check.Command
						}
					}
				}
				if e = a.confirmStep(ctx, step.Type, p.Name+" · "+p.Remote+"\n"+display); e != nil {
					return e
				}
			}
			if running || step.Type == "build" || step.Type == "dependencies" {
				fmt.Fprintln(out, cmd)
			}
			timeout := 90 * time.Second
			if running || step.Type == "dependencies" || step.Type == "build" {
				timeout = 8 * time.Minute
			}
			if running && r.Port > 0 {
				monitor, stop := context.WithCancel(ctx)
				done := make(chan struct{})
				go func() { defer close(done); a.monitorPort(monitor, bp.client, r.Port) }()
				report.Code = streamRun(ctx, bp.client, "cd "+quote(p.Remote)+" && "+cmd, out, timeout)
				stop()
				<-done
				a.mu.Lock()
				a.view.PortStatus = ""
				a.mu.Unlock()
			} else {
				report.Code = streamRun(ctx, bp.client, "cd "+quote(p.Remote)+" && "+cmd, out, timeout)
			}
			fmt.Fprintf(out, "\nexit %d\n", report.Code)
			if report.Code != 0 {
				if step.Type == "check_dependencies" {
					r.Installed = ""
				}
				return nil
			}
			if step.Type == "dependencies" {
				r.Installed = dependencyStamp
			}
		}
		return nil
	})
	return report, err
}
func (a *App) monitorPort(ctx context.Context, c *ssh.Client, port int) {
	tick := time.NewTicker(2 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			res := execSSH(ctx, c, portQuery(port))
			if ctx.Err() != nil {
				return
			}
			status := "unknown"
			if res.Code == 0 {
				status = "waiting"
				if res.Out != "" {
					status = "listening"
				}
			}
			a.mu.Lock()
			if a.client == c {
				a.view.PortStatus = fmt.Sprintf("%d · %s", port, status)
			}
			a.mu.Unlock()
		}
	}
}

// Parse simple direct requirements offline. Do not invoke the resolver here.
// Includes, indexes and VCS references remain the explicit install step's job.
const pythonRequirements = `import sys
from importlib import metadata
from pip._vendor.packaging.requirements import Requirement, InvalidRequirement
bad = False
with open("requirements.txt", encoding="utf-8-sig") as requirements:
    for number, line in enumerate(requirements, 1):
        line = line.split("#", 1)[0].strip()
        if not line:
            continue
        try:
            req = Requirement(line)
        except InvalidRequirement:
            print("Not checked: requirements.txt line", number)
            continue
        if req.marker and not req.marker.evaluate():
            continue
        try:
            version = metadata.version(req.name)
            if req.specifier and version not in req.specifier:
                print("Version mismatch:", req.name, version, req.specifier)
                bad = True
        except metadata.PackageNotFoundError:
            print("Missing distribution:", req.name)
            bad = True
sys.exit(1 if bad else 0)`
