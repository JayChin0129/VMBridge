package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	ignore "github.com/sabhiram/go-gitignore"
	hashpkg "hash"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func ignoreFiles(g *guard) (func(string, bool) bool, error) {
	dir := g.root
	var filters []*ignore.GitIgnore
	for _, name := range []string{".gitignore", ".vmbridgeignore"} {
		b, e := g.read(name, 256<<10)
		if os.IsNotExist(e) {
			continue
		}
		if e != nil {
			return nil, errors.New("ignoreFailed")
		}
		filters = append(filters, ignore.CompileIgnoreLines(strings.Split(strings.ReplaceAll(string(b), "\r", ""), "\n")...))
	}
	return func(full string, isDir bool) bool {
		rel, _ := filepath.Rel(dir, full)
		name := filepath.ToSlash(rel)
		if isDir {
			name += "/"
		}
		for _, f := range filters {
			if f.MatchesPath(name) {
				return true
			}
		}
		return false
	}, nil
}

// Command suggestions come from a fixed list. Project script contents are never
// interpolated into the command line or run by the scanner.
func detect(dir string, files []string) (kind, test, run string) {
	has := map[string]bool{}
	py, unit := false, false
	for _, n := range files {
		has[n] = true
		if strings.HasSuffix(n, ".py") {
			py = true
			if strings.HasPrefix(n, "test_") || strings.HasPrefix(n, "tests/test_") {
				unit = true
			}
		}
	}
	switch {
	case has["package.json"]:
		var pkg struct{ Scripts map[string]string }
		g, e := lockRoot(dir, "")
		if e != nil {
			return "Node.js", "", ""
		}
		defer g.close()
		f, e := g.open("package.json")
		if e == nil {
			defer f.Close()
			json.NewDecoder(io.LimitReader(f, 1<<20)).Decode(&pkg)
		}
		if pkg.Scripts["test"] != "" {
			test = "npm test"
		}
		if pkg.Scripts["build"] != "" {
			run = "npm run build"
		} else if pkg.Scripts["start"] != "" {
			run = "npm start"
		} else if has["index.js"] {
			run = "node index.js"
		}
		return "Node.js", test, run
	case has["pom.xml"]:
		return "Java · Maven", "mvn -B test", "mvn -B package"
	case has["build.gradle"] || has["build.gradle.kts"]:
		return "Java · Gradle", "gradle test", "gradle build"
	case has["go.mod"]:
		return "Go", "go test ./...", "go build ./..."
	case has["Cargo.toml"]:
		return "Rust", "cargo test", "cargo build"
	case py || has["pyproject.toml"] || has["requirements.txt"]:
		test = "python3 -m pytest -q"
		if unit && !has["pyproject.toml"] && !has["pytest.ini"] && !has["requirements.txt"] {
			test = "python3 -m unittest discover"
			if has["tests/test_main.py"] {
				test += " -s tests"
			}
		}
		if has["main.py"] {
			run = "python3 main.py"
		} else if has["app.py"] {
			run = "python3 app.py"
		}
		return "Python", test, run
	case has["Makefile"]:
		return "Make", "make test", "make"
	}
	return "Custom", "", ""
}
func digest(h hashpkg.Hash) string { return hex.EncodeToString(h.Sum(nil)) }
func localHashes(ctx context.Context, p *Preview, g *guard) (map[string]string, error) {
	out := map[string]string{}
	j := 0
	for i, n := range p.Files {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		f, e := g.open(n)
		if e != nil {
			return nil, e
		}
		st, e := f.Stat()
		if e != nil || !os.SameFile(st, p.entries[i]) || st.Size() != p.entries[i].Size() {
			f.Close()
			return nil, errors.New("fileChanged")
		}
		h := sha256.New()
		blocked, err := scanSource(ctx, f, h, st.Size())
		f.Close()
		if err != nil {
			return nil, err
		}
		if blocked {
			p.Skipped++
			p.Bytes -= st.Size()
			continue
		}
		p.Files[j] = n
		p.entries[j] = st
		j++
		out[n] = digest(h)
	}
	p.Files = p.Files[:j]
	p.entries = p.entries[:j]
	return out, nil
}
func verifySource(f *os.File, want string) error {
	h := sha256.New()
	if _, e := io.Copy(h, io.LimitReader(f, (512<<20)+1)); e != nil || digest(h) != want {
		return errors.New("fileChanged")
	}
	_, e := f.Seek(0, 0)
	return e
}

// Scan the same stream used to compute the manifest digest. Keep overlap for
// credential markers split between blocks. Binary payloads require a separate
// path (reviewed JAR upload or artifact retrieval).
func scanSource(ctx context.Context, f io.Reader, h io.Writer, size int64) (bool, error) {
	buf := make([]byte, 64<<10+512)
	carry := 0
	for size > 0 {
		if ctx.Err() != nil {
			return false, ctx.Err()
		}
		n, e := io.ReadFull(f, buf[carry:carry+int(min(size, 64<<10))])
		if e != nil {
			return false, e
		}
		data := buf[:carry+n]
		if bytes.IndexByte(data, 0) >= 0 || suspectFile(data) {
			return true, nil
		}
		if _, e = h.Write(data[carry:]); e != nil {
			return false, e
		}
		size -= int64(n)
		carry = min(len(data), 512)
		copy(buf[:carry], data[len(data)-carry:])
	}
	return false, nil
}
