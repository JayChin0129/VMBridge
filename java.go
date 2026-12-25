package main

import (
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"
)

func safeJar(n string) bool {
	if !jarCandidate(n) || strings.Contains(n, "\\") || !safePart(path.Base(n)) || privateName(path.Base(n)) {
		return false
	}
	module := path.Dir(path.Dir(n))
	return (module == "." || safeRel(module)) && path.Join(module, "target", path.Base(n)) == n
}
func windowsBuild(ctx context.Context, g *guard, r RunProfile, out io.Writer) error {
	javac, e := exec.LookPath("javac.exe")
	if e != nil {
		return errors.New("javac missing")
	}
	mvn, e := exec.LookPath("mvn.cmd")
	if r.Build == "wrapper" {
		wrapper, err := g.open("mvnw.cmd")
		if err != nil {
			return err
		}
		defer wrapper.Close()
		mvn = filepath.Join(g.root, "mvnw.cmd")
	} else if e != nil || within(g.root, mvn) {
		return errors.New("mvn: not found")
	}
	if strings.ContainsAny(mvn, "\"&|<>%!^()\r\n") || !filepath.IsAbs(mvn) || within(g.root, javac) {
		return unsafePath
	}
	sys := filepath.Join(os.Getenv("SystemRoot"), "System32", "cmd.exe")
	ctx, cancel := context.WithTimeout(ctx, 6*time.Minute)
	defer cancel()
	for _, arg := range []string{"", "-v", "-B package"} {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		cmd := exec.CommandContext(ctx, javac, "-version")
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		if arg != "" {
			cmd = exec.CommandContext(ctx, sys)
			cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CmdLine: fmt.Sprintf("\"%s\" /d /s /c \"\"%s\" %s\"", sys, mvn, arg)}
			cmd.Cancel = func() error {
				kill := exec.Command(filepath.Join(filepath.Dir(sys), "taskkill.exe"), "/F", "/T", "/PID", fmt.Sprint(cmd.Process.Pid))
				kill.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
				if kill.Run() != nil {
					return cmd.Process.Kill()
				}
				return nil
			}
		}
		cmd.Dir = g.root
		cmd.Stdout = out
		cmd.Stderr = out
		cmd.WaitDelay = 2 * time.Second
		for _, k := range []string{"PATH", "JAVA_HOME", "SystemRoot", "TEMP", "TMP", "USERPROFILE", "APPDATA", "LOCALAPPDATA", "ComSpec", "PATHEXT", "ProgramFiles", "OS"} {
			cmd.Env = append(cmd.Env, k+"="+os.Getenv(k))
		}
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("JDK / Maven build failed · %w", err)
		}
	}
	return nil
}
func executableJar(f io.ReaderAt, size int64) bool {
	if size <= 0 || size > 128<<20 {
		return false
	}
	z, e := zip.NewReader(f, size)
	if e != nil {
		return false
	}
	m, e := z.Open("META-INF/MANIFEST.MF")
	if e != nil {
		return false
	}
	defer m.Close()
	b, e := io.ReadAll(io.LimitReader(m, 64<<10))
	if e != nil {
		return false
	}
	for _, line := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(strings.ToLower(line), "main-class: ") && len(strings.TrimSpace(line)) > 11 {
			return true
		}
	}
	return false
}
func (g *guard) jar(n string) (*os.File, error) {
	if !safeJar(n) {
		return nil, unsafePath
	}
	parent := &guard{}
	defer parent.close()
	dir := g.root
	for _, part := range strings.Split(path.Dir(n), "/") {
		dir = filepath.Join(dir, part)
		if e := parent.pin(dir); e != nil {
			return nil, e
		}
	}
	full := filepath.Join(g.root, n)
	h, _, e := guardedHandle(full, false, false)
	if e != nil {
		return nil, e
	}
	f := os.NewFile(uintptr(h), full)
	st, e := f.Stat()
	if e != nil || !executableJar(f, st.Size()) {
		f.Close()
		return nil, errors.New("jarChoice")
	}
	return f, nil
}
func jarDirs(g *guard) []string {
	pom, _ := g.read("pom.xml", 512<<10)
	dirs := []string{"target"}
	for _, m := range adapterInfo([]string{"pom.xml"}, pom).Modules {
		if safeRel(m) && len(dirs) < 80 {
			dirs = append(dirs, path.Join(m, "target"))
		}
	}
	return dirs
}
func localJars(g *guard) []string {
	var names []string
	for _, dir := range jarDirs(g) {
		func() {
			sub := &guard{}
			defer sub.close()
			cur := g.root
			for _, part := range strings.Split(dir, "/") {
				cur = filepath.Join(cur, part)
				if sub.pin(cur) != nil {
					return
				}
			}
			entries, _ := os.ReadDir(cur)
			for _, x := range entries {
				if !x.IsDir() && safePart(x.Name()) {
					n := path.Join(dir, x.Name())
					if f, e := g.jar(n); e == nil {
						f.Close()
						names = append(names, n)
					}
				}
			}
		}()
	}
	return names
}
func chooseJar(names []string, entry string) (string, error) {
	if entry != "" && slices.Contains(names, entry) {
		return entry, nil
	}
	if entry == "" && len(names) == 1 {
		return names[0], nil
	}
	return "", fmt.Errorf("JAR · select Main-Class target · %s", strings.Join(names, ", "))
}
func (a *App) uploadJar(ctx context.Context, g *guard, p Project, c *ssh.Client, r RunProfile) (string, error) {
	names := localJars(g)
	if r.Entry != "" && safeJar(r.Entry) {
		names = []string{r.Entry}
	}
	n, e := chooseJar(names, r.Entry)
	if e != nil {
		return "", e
	}
	f, e := g.jar(n)
	if e != nil {
		return "", e
	}
	defer f.Close()
	dst := "VMBridge-" + uid()[:10] + ".jar"
	if e = a.confirmStep(ctx, "upload_jar", n+" → "+path.Join(p.Remote, dst)); e != nil {
		return "", e
	}
	e = withFiles(ctx, c, func(s *sftp.Client) error {
		if _, err := remoteInfo(s, p.Remote, dst, map[string]bool{}); err != nil {
			return err
		}
		d, err := s.OpenFile(path.Join(p.Remote, dst), os.O_WRONLY|os.O_EXCL|os.O_CREATE)
		if err != nil {
			return err
		}
		_, err = io.Copy(d, f)
		ce := d.Close()
		if err == nil {
			err = ce
		}
		return err
	})
	return dst, e
}
func (a *App) guestJar(ctx context.Context, p Project, c *ssh.Client, r RunProfile) (string, error) {
	g, e := lockRoot(p.Local, p.Root)
	if e != nil {
		return "", e
	}
	defer g.close()
	dirs := jarDirs(g)
	if r.Entry != "" {
		dirs = []string{path.Dir(r.Entry)}
	}
	var names []string
	e = withFiles(ctx, c, func(s *sftp.Client) error {
		for _, dir := range dirs {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			full := p.Remote
			for _, part := range strings.Split(dir, "/") {
				full = path.Join(full, part)
				st, e := s.Lstat(full)
				if os.IsNotExist(e) {
					full = ""
					break
				}
				if e != nil || !st.IsDir() || st.Mode()&os.ModeSymlink != 0 {
					return unsafePath
				}
			}
			if full == "" {
				continue
			}
			list, e := s.ReadDir(full)
			if e != nil {
				return e
			}
			for _, x := range list {
				n := path.Join(dir, x.Name())
				if !safePart(x.Name()) || !safeJar(n) || !x.Mode().IsRegular() {
					continue
				}
				f, e := s.Open(path.Join(p.Remote, n))
				if e != nil {
					return e
				}
				ok := executableJar(f, x.Size())
				f.Close()
				if ok {
					names = append(names, n)
				}
			}
		}
		return nil
	})
	if e != nil {
		return "", e
	}
	return chooseJar(names, r.Entry)
}
