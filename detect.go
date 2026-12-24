package main

import (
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

func ignoreFiles(dir string) (func(string, bool) bool, error) {
	var filters []*ignore.GitIgnore
	for _, name := range []string{".gitignore", ".vmbridgeignore"} {
		file := filepath.Join(dir, name)
		st, e := os.Lstat(file)
		if os.IsNotExist(e) {
			continue
		}
		if e != nil || !regular(st) || st.Size() > 256<<10 {
			return nil, errors.New("ignoreFailed")
		}
		b, e := os.ReadFile(file)
		if e != nil {
			return nil, e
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
		f, e := os.Open(filepath.Join(dir, "package.json"))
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
func localHashes(ctx context.Context, p *Preview) (map[string]string, error) {
	r, e := os.OpenRoot(p.Local)
	if e != nil {
		return nil, e
	}
	defer r.Close()
	out := map[string]string{}
	for i, n := range p.Files {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		f, e := r.Open(filepath.FromSlash(n))
		if e != nil {
			return nil, e
		}
		st, e := f.Stat()
		if e != nil || !regular(st) || !os.SameFile(st, p.entries[i]) || st.Size() != p.entries[i].Size() {
			f.Close()
			return nil, errors.New("fileChanged")
		}
		h := sha256.New()
		_, e = io.CopyN(h, f, st.Size())
		f.Close()
		if e != nil {
			return nil, e
		}
		out[n] = digest(h)
	}
	return out, nil
}
