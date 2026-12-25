package main

import (
	"fmt"
	"github.com/danieljoos/wincred"
	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
	"io"
	"net"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// Only dispatch our fixed fixtures. Linux probes are simulated. Source and
// artifact bytes cross the loopback SFTP channel in both directions.
func fixtureRun(t *testing.T, dir string, java bool) (*App, string, string) {
	t.Helper()
	a, e := newApp(filepath.Join(t.TempDir(), "db.json"))
	must(t, e)
	a.ctx = t.Context()
	_, e = a.OpenWorkspace("", dir, "")
	must(t, e)
	handlers := sftp.InMemHandler()
	l, r := net.Pipe()
	go func() { s := sftp.NewRequestServer(l, handlers); s.Serve(); s.Close() }()
	files, e := sftp.NewClientPipe(r, r)
	must(t, e)
	t.Cleanup(func() { files.Close() })
	guest := t.TempDir()
	pw := uid()
	p, fp := serverChannels(t, pw, &atomic.Int32{}, func(s ssh.Channel, r *ssh.Request, in <-chan *ssh.Request) bool {
		if r.Type == "subsystem" {
			r.Reply(true, nil)
			go func() { srv := sftp.NewRequestServer(s, handlers); srv.Serve(); srv.Close(); s.Close() }()
			return true
		}
		if r.Type != "exec" {
			return false
		}
		var x struct{ Command string }
		ssh.Unmarshal(r.Payload, &x)
		if !strings.HasPrefix(x.Command, "cd '/VMBridge-") {
			return false
		}
		parts := strings.SplitN(x.Command, "' && ", 2)
		if len(parts) != 2 {
			return false
		}
		root := strings.TrimPrefix(parts[0], "cd '")
		r.Reply(true, nil)
		go func() {
			defer s.Close()
			code := uint32(0)
			defer func() { s.SendRequest("exit-status", false, ssh.Marshal(struct{ N uint32 }{code})) }()
			copyOne := func(n string) error {
				f, e := files.Open(path.Join(root, n))
				if e != nil {
					return e
				}
				defer f.Close()
				b, e := io.ReadAll(f)
				if e != nil {
					return e
				}
				return os.WriteFile(filepath.Join(guest, n), b, 0600)
			}
			var cmd *exec.Cmd
			switch {
			case strings.Contains(parts[1], "/usr/bin/sha256sum"):
				code = 1
				return
			case strings.HasPrefix(parts[1], "pwd && "), strings.HasSuffix(parts[1], " -m pip check"):
				fmt.Fprintln(s, "fixture probe")
				return
			case !java && parts[1] == "exec 'python3' -u './main.py'":
				for _, n := range []string{"main.py", "analysis.py", "requirements.txt"} {
					if e := copyOne(n); e != nil {
						t.Error(e)
						code = 1
						return
					}
				}
				cmd = exec.Command("python", "-B", "main.py")
			case java && strings.HasPrefix(parts[1], "exec java -jar './VMBridge-"):
				serve := strings.HasSuffix(parts[1], " 'service'")
				parts[1] = strings.TrimSuffix(parts[1], " 'service'")
				n := strings.TrimSuffix(strings.TrimPrefix(parts[1], "exec java -jar './"), "'")
				if !safePart(n) || !strings.HasSuffix(n, ".jar") || copyOne(n) != nil {
					code = 1
					return
				}
				if serve {
					cmd = exec.Command("java", "-jar", n, "service")
					cmd.Dir = guest
					cmd.Stdout = s
					cmd.Stderr = s.Stderr()
					if e := cmd.Start(); e != nil {
						code = 1
						return
					}
					select {
					case req := <-in:
						var signal struct{ Value string }
						if req == nil || req.Type != "signal" || ssh.Unmarshal(req.Payload, &signal) != nil || signal.Value != "TERM" {
							t.Error("missing TERM")
						}
					case <-time.After(12 * time.Second):
						t.Error("service timeout")
					}
					if e := cmd.Process.Kill(); e != nil {
						t.Error(e)
					}
					cmd.Wait()
					code = 143
					return
				}
				cmd = exec.Command("java", "-jar", n)
			default:
				code = 127
				return
			}
			cmd.Dir = guest
			b, e := cmd.CombinedOutput()
			s.Write(b)
			if e != nil {
				code = 1
				return
			}
			if !java {
				b, e := os.ReadFile(filepath.Join(guest, "output", "sales.csv"))
				if e != nil {
					code = 1
					return
				}
				dest := path.Join(root, "output")
				files.Mkdir(dest)
				f, e := files.Create(path.Join(dest, "sales.csv"))
				if e != nil {
					code = 1
					return
				}
				_, e = f.Write(b)
				f.Close()
				if e != nil {
					code = 1
				}
			}
		}()
		return true
	})
	_, e = a.Connect(p, pw, fp)
	must(t, e)
	id := a.view.Active
	v := a.data.VMs[id]
	t.Cleanup(func() {
		a.Disconnect()
		if c, e := wincred.GetGenericCredential(secretKey(v.Profile)); e == nil {
			c.Delete()
		}
	})
	pid := v.Projects[0].ID
	pv, e := a.PickProject(id, pid)
	must(t, e)
	must(t, a.BindFolder(pv.Token, "", !java))
	if java && len(a.data.Bases[pid]) != 0 {
		t.Fatal("source sent in jar mode")
	}
	return a, id, pid
}
func runApproved(t *testing.T, a *App, id, pid, rid string, deny bool) ([]string, *Report, error) {
	t.Helper()
	var prompts []string
	done := make(chan error, 1)
	var report *Report
	go func() { var e error; report, e = a.RunSaved(id, pid, rid); done <- e }()
	timeout := time.After(time.Minute)
	for {
		select {
		case <-timeout:
			a.Stop()
			t.Fatal("run timed out")
		case e := <-done:
			return prompts, report, e
		case <-time.After(10 * time.Millisecond):
			a.mu.Lock()
			p := a.view.Pending
			a.mu.Unlock()
			if p == nil {
				continue
			}
			prompts = append(prompts, p.Name+"\n"+p.Command)
			switch p.Name {
			case "run_python", "check_dependencies", "check_environment", "sync", "run_jar", "windows_build", "upload_jar", "pull_results":
			default:
				a.Stop()
				t.Fatal("unexpected scope", p.Name)
			}
			choice := "once"
			if deny {
				choice = "deny"
			}
			must(t, a.Decide(p.ID, choice))
		}
	}
}
func TestSalesAnalysis(t *testing.T) {
	if _, e := exec.LookPath("python"); e != nil {
		t.Skip("python required")
	}
	dir := filepath.Join(t.TempDir(), "SalesAnalysis")
	must(t, os.MkdirAll(filepath.Join(dir, "output"), 0700))
	for n, s := range map[string]string{"main.py": "from analysis import total\nimport os\nos.makedirs('output',exist_ok=True)\nopen('output/sales.csv','w').write('sum,'+str(total))\nimport sys; sys.stdout.buffer.write('› windows_build'.encode())\nprint('sales',total)\n", "analysis.py": "total=21\n", "requirements.txt": ""} {
		must(t, os.WriteFile(filepath.Join(dir, n), []byte(s), 0600))
	}
	a, id, pid := fixtureRun(t, dir, false)
	tree, e := a.Tree(id, pid)
	must(t, e)
	if tree.Info.Language != "python" || len(tree.Pending) != 0 {
		t.Fatal(tree)
	}
	rid, e := a.SaveProfile(id, pid, RunProfile{Name: "Sales", Language: "python", Entry: "main.py", Interpreter: "python3", Results: "output/"}, true)
	must(t, e)
	prompts, _, e := runApproved(t, a, id, pid, rid, true)
	if e == nil || len(prompts) != 1 {
		t.Fatal("denial ignored")
	}
	for i := 21; i <= 22; i++ {
		if i == 22 {
			must(t, os.WriteFile(filepath.Join(dir, "analysis.py"), []byte("total=22\n"), 0600))
		}
		prompts, report, e := runApproved(t, a, id, pid, rid, false)
		must(t, e)
		if report.Code != 0 || !strings.Contains(report.Output, fmt.Sprint("sales ", i)) {
			t.Fatal(report)
		}
		if a.view.RunProject != pid || strings.Join(a.view.RunSteps, " ") != "sync check_environment check_dependencies run_python collect_artifacts" {
			t.Fatal("run state must come from the executor", a.view.RunSteps)
		}
		if i == 22 && (!strings.HasSuffix(prompts[0], "\nanalysis.py") || strings.Contains(prompts[0], "main.py") || len(prompts) != 3) {
			t.Fatal(prompts)
		}
		if len(a.view.Artifacts) != 1 {
			t.Fatal(a.view.Artifacts)
		}
		item := a.view.Artifacts[0]
		if _, e = a.ArtifactFile(id, pid, item.Name, true, false); e == nil {
			t.Fatal("unapproved pull")
		}
		x, e := a.ArtifactFile(id, pid, item.Name, true, true)
		must(t, e)
		data, e := os.ReadFile(filepath.Join(dir, x.Text))
		must(t, e)
		if string(data) != fmt.Sprint("sum,", i) {
			t.Fatal(string(data))
		}
	}
	stored, e := newApp(a.file)
	must(t, e)
	if stored.data.VMs[id].project(pid).Profiles[0].LastSuccess == "" || a.view.Outbound != nil {
		t.Fatal("offline reuse")
	}
}
func TestMavenRun(t *testing.T) {
	for _, tool := range []string{"mvn.cmd", "javac", "java"} {
		if _, e := exec.LookPath(tool); e != nil {
			t.Skip(tool)
		}
	}
	if os.Getenv("VMBRIDGE_MAVEN") != "1" {
		t.Skip("opt in for cached offline Maven")
	}
	dir := t.TempDir()
	must(t, os.MkdirAll(filepath.Join(dir, "src/main/java"), 0700))
	must(t, os.Mkdir(filepath.Join(dir, ".mvn"), 0700))
	must(t, os.WriteFile(filepath.Join(dir, ".mvn/maven.config"), []byte("-o\n-s\n.mvn/empty.xml\n-gs\n.mvn/empty.xml\n"), 0600))
	must(t, os.WriteFile(filepath.Join(dir, ".mvn/empty.xml"), []byte("<settings/>"), 0600))
	pom := "<project><modelVersion>4.0.0</modelVersion><groupId>org.example</groupId><artifactId>demo</artifactId><version>1</version><properties><maven.compiler.source>8</maven.compiler.source><maven.compiler.target>8</maven.compiler.target></properties><build><plugins>"
	for _, plugin := range []string{"resources:3.3.1", "compiler:3.13.0", "surefire:3.5.2", "jar:3.4.2"} {
		n, v, _ := strings.Cut(plugin, ":")
		pom += "<plugin><artifactId>maven-" + n + "-plugin</artifactId><version>" + v + "</version>"
		if n == "jar" {
			pom += "<configuration><archive><manifest><mainClass>Demo</mainClass></manifest></archive></configuration>"
		}
		pom += "</plugin>"
	}
	must(t, os.WriteFile(filepath.Join(dir, "pom.xml"), []byte(pom+"</plugins></build></project>"), 0600))
	must(t, os.WriteFile(filepath.Join(dir, "src/main/java/Demo.java"), []byte("public class Demo{public static void main(String[] args)throws Exception{System.out.println(\"jar running\");if(args.length>0){try(java.net.ServerSocket server=new java.net.ServerSocket(0,1,java.net.InetAddress.getByName(\"127.0.0.1\"))){System.out.println(\"fixture ready \"+server.getLocalPort());Thread.sleep(20000);}}}}"), 0600))
	a, id, pid := fixtureRun(t, dir, true)
	tree, e := a.Tree(id, pid)
	must(t, e)
	if tree.Info.Language != "maven" {
		t.Fatal(tree.Info)
	}
	rid, e := a.SaveProfile(id, pid, RunProfile{Name: "Maven", Language: "maven", Build: "windows"}, true)
	must(t, e)
	for i := 0; i < 2; i++ {
		if i == 0 {
			profile := a.data.VMs[id].project(pid).Profiles[0]
			profile.Args = "service"
			_, e = a.SaveProfile(id, pid, profile, true)
			must(t, e)
			ready := make(chan bool, 1)
			go func() {
				for k := 0; k < 1000; k++ {
					a.mu.Lock()
					live := a.view.Live
					a.mu.Unlock()
					if _, port, found := strings.Cut(live, "fixture ready "); found {
						conn, err := net.DialTimeout("tcp", "127.0.0.1:"+strings.TrimSpace(port), time.Second)
						if err == nil {
							conn.Close()
						}
						a.Stop()
						ready <- err == nil
						return
					}
					time.Sleep(20 * time.Millisecond)
				}
				ready <- false
			}()
			_, _, e = runApproved(t, a, id, pid, rid, false)
			if e == nil || e.Error() != "stopped" || !<-ready {
				t.Fatal("service stop", e)
			}
			profile.Args = ""
			_, e = a.SaveProfile(id, pid, profile, true)
			must(t, e)
			continue
		}
		_, report, e := runApproved(t, a, id, pid, rid, false)
		if e != nil || report.Code != 0 || !strings.Contains(report.Output, "jar running") {
			t.Fatalf("%v %s", e, report.Output[max(0, len(report.Output)-1500):])
		}
	}
}

func TestVerifiedDraft(t *testing.T) {
	if _, e := exec.LookPath("python"); e != nil {
		t.Skip("Python 3 required")
	}
	dir := t.TempDir()
	for _, name := range []string{"main.py", "analysis.py", "requirements.txt"} {
		data := ""
		if name == "main.py" {
			data = "import os\nos.makedirs('output',exist_ok=True)\nopen('output/sales.csv','w').write('value')"
		}
		must(t, os.WriteFile(filepath.Join(dir, name), []byte(data), 0600))
	}
	a, id, pid := fixtureRun(t, dir, false)
	draft := RunProfile{Name: "adhoc", Language: "python", Interpreter: "python3", Entry: "main.py", AutoPull: true, Results: "output/"}
	if a.SaveVerified(id, pid) == nil {
		t.Fatal("unverified save")
	}
	done := make(chan error, 1)
	go func() { _, e := a.RunDraft(id, pid, draft); done <- e }()
	steps := ""
	for i := 0; i < 1000; i++ {
		select {
		case e := <-done:
			must(t, e)
			if steps != "check_environment pull_results run_python " || len(a.view.Artifacts) != 1 || a.view.Artifacts[0].Local == "" {
				t.Fatal(steps, a.view.Artifacts)
			}
			item := a.data.VMs[id].project(pid)
			original := a.file
			a.file = filepath.Join(t.TempDir(), "missing", "workspace.json")
			if a.SaveVerified(id, pid) == nil || item.Default != "" || len(item.Profiles) != 0 {
				t.Fatal("failed save changed profiles")
			}
			a.file = original
			must(t, a.SaveVerified(id, pid))
			if item.Default == "" || len(item.Profiles) != 1 || item.Profiles[0].LastSuccess == "" || a.SaveVerified(id, pid) == nil {
				t.Fatal("invalid draft state")
			}
			return
		case <-time.After(10 * time.Millisecond):
			a.mu.Lock()
			pending := a.view.Pending
			a.mu.Unlock()
			if pending != nil {
				steps += pending.Name + " "
				must(t, a.Decide(pending.ID, "once"))
			}
		}
	}
	t.Fatal("timeout")
}

// Only run the fixed synthetic script in a clean temporary folder. Never
// resolve Windows' WSL launchers or load a real guest profile.
func TestGuestVariableCheckWithGitShell(t *testing.T) {
	git, err := exec.LookPath("git.exe")
	if err != nil {
		t.Skip("Git for Windows unavailable")
	}
	shell := filepath.Join(filepath.Dir(filepath.Dir(git)), "bin", "sh.exe")
	if _, err := os.Stat(shell); err != nil {
		t.Skip("Git for Windows sh.exe unavailable")
	}
	dir := t.TempDir()
	must(t, os.WriteFile(filepath.Join(dir, "job.sh"), []byte("echo executed\n"), 0600))
	plan, err := makePlan(RunProfile{Name: "test", Language: "custom", Interpreter: "sh", Entry: "job.sh", RequiredEnv: "EXAMPLE_FIRST EXAMPLE_SECOND"}, AdapterInfo{})
	must(t, err)
	line := plan.Steps[len(plan.Steps)-1].Command
	for _, available := range []bool{false, true} {
		cmd := exec.Command(shell, "-c", line)
		cmd.Dir = dir
		cmd.Env = []string{"SystemRoot=" + os.Getenv("SystemRoot"), "PATH=" + filepath.Dir(shell), "HOME=" + dir, "EXAMPLE_FIRST=" + uid()}
		marker := uid()
		if available {
			cmd.Env = append(cmd.Env, "EXAMPLE_SECOND="+marker)
		}
		out, err := cmd.CombinedOutput()
		if available {
			if err != nil || strings.TrimSpace(string(out)) != "executed" || strings.Contains(string(out), marker) {
				t.Error("presence guard failed", err)
			}
		} else if err == nil || cmd.ProcessState.ExitCode() != 78 || strings.TrimSpace(string(out)) != "Missing guest variable: EXAMPLE_SECOND" {
			t.Error("missing reference must stop before running", err)
		}
	}
}
