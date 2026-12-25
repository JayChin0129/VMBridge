package main

import (
	"encoding/xml"
	"io"
	"path"
	"sort"
	"strings"
)

// AdapterInfo describes how a project can be built/run by an adapter.
type AdapterInfo struct {
	Language      string
	JavaVersion   string
	Entries       []string
	Modules       []string
	Spring        bool
	Wrapper       bool
	WinWrapper    bool
	Requirements  bool
	PythonPackage bool
}

// adapterInfo inspects a list of slash separated relative file paths together
// with the content of a root pom.xml and reports what kind of project this is.
// It is pure: it performs no IO.
func adapterInfo(files []string, pom []byte) AdapterInfo {
	norm := normalizeFiles(files)
	info := AdapterInfo{}

	if hasRootFile(norm, "pom.xml") {
		info.Language = "maven"
		p := parsePom(pom)
		info.Modules = pomModules(p)
		info.JavaVersion = pomJavaVersion(p)
		info.Spring = pomIsSpringBoot(p)
		info.Wrapper = hasRootFile(norm, "mvnw")
		info.WinWrapper = hasRootFile(norm, "mvnw.cmd")
		return info
	}

	python := false
	for _, f := range norm {
		if strings.HasSuffix(f, ".py") {
			python = true
			break
		}
	}
	if !python {
		for _, name := range []string{"pyproject.toml", "setup.py", "requirements.txt"} {
			if hasRootFile(norm, name) {
				python = true
				break
			}
		}
	}
	if python {
		info.Language = "python"
		info.Entries = pythonEntries(norm)
		info.Requirements = hasRootFile(norm, "requirements.txt")
		info.PythonPackage = hasRootFile(norm, "setup.py") || hasRootFile(norm, "pyproject.toml")
		return info
	}

	info.Language = "custom"
	return info
}

// jarCandidate reports whether rel (a slash separated relative path) points at
// a jar produced under a target/ directory that could be a runnable build
// artifact. Sources, tests, javadoc, original-* and plain jars are excluded.
func jarCandidate(rel string) bool {
	p := strings.TrimPrefix(strings.ReplaceAll(rel, "\\", "/"), "./")
	if p == "" || strings.HasSuffix(p, "/") {
		return false
	}
	parts := strings.Split(p, "/")
	if len(parts) < 2 {
		return false
	}
	if parts[len(parts)-2] != "target" {
		return false
	}
	name := parts[len(parts)-1]
	if !strings.HasSuffix(name, ".jar") {
		return false
	}
	base := strings.TrimSuffix(name, ".jar")
	if base == "" || strings.HasPrefix(base, "original-") {
		return false
	}
	lower := strings.ToLower(base)
	for _, marker := range []string{"sources", "tests", "javadoc", "plain"} {
		if hasClassifierMarker(lower, marker) {
			return false
		}
	}
	return true
}

// hasClassifierMarker reports whether the lowercased base name carries marker
// as its own dash separated classifier segment, e.g. "app-sources",
// "app-1.0-tests", "app-1.0-javadoc", "app-1.0-plain" or "app-plain". A leading segment like "plain-app" is an artifact name.
func hasClassifierMarker(lowerBase, marker string) bool {
	if lowerBase == marker {
		return true
	}
	if strings.HasSuffix(lowerBase, "-"+marker) {
		return true
	}
	return strings.Contains(lowerBase, "-"+marker+"-")
}

func normalizeFiles(files []string) []string {
	out := make([]string, 0, len(files))
	for _, f := range files {
		p := strings.ReplaceAll(f, "\\", "/")
		p = strings.TrimPrefix(p, "./")
		p = strings.TrimPrefix(p, "/")
		if p == "" {
			continue
		}
		out = append(out, path.Clean(p))
	}
	return out
}

func hasRootFile(files []string, name string) bool {
	for _, f := range files {
		if f == name {
			return true
		}
	}
	return false
}

// pythonEntries returns the selectable python entry scripts: main.py and
// app.py first (when present), then the remaining scripts sorted.
func pythonEntries(files []string) []string {
	preferred := []string{"main.py", "app.py"}
	present := map[string]bool{}
	var rest []string
	for _, f := range files {
		if !strings.HasSuffix(f, ".py") || path.Base(f) == "setup.py" || present[f] {
			continue
		}
		present[f] = true
		if f == preferred[0] || f == preferred[1] {
			continue
		}
		rest = append(rest, f)
	}
	sort.Strings(rest)
	var entries []string
	for _, p := range preferred {
		if present[p] {
			entries = append(entries, p)
		}
	}
	return append(entries, rest...)
}

type pomProject struct {
	XMLName xml.Name      `xml:"project"`
	Parent  pomCoordinate `xml:"parent"`
	Modules []string      `xml:"modules>module"`
	Props   struct {
		Values []pomProp `xml:",any"`
	} `xml:"properties"`
	Starters []pomCoordinate `xml:"dependencies>dependency"`
	Build    pomBuild        `xml:"build"`
	Profiles []pomProfile    `xml:"profiles>profile"`
}

type pomCoordinate struct {
	GroupID    string `xml:"groupId"`
	ArtifactID string `xml:"artifactId"`
}

type pomProp struct {
	XMLName xml.Name
	Value   string `xml:",chardata"`
}

type pomBuild struct {
	Plugins []pomCoordinate `xml:"plugins>plugin"`
}

type pomProfile struct {
	Modules []string `xml:"modules>module"`
}

func parsePom(pom []byte) pomProject {

	// Accept one complete project, with optional XML prolog and comments.
	d := xml.NewDecoder(strings.NewReader(strings.TrimPrefix(string(pom), "\uFEFF")))
	var project pomProject
	for {
		token, err := d.Token()
		if err == io.EOF {
			return project
		}
		if err != nil {
			return pomProject{}
		}
		switch x := token.(type) {
		case xml.StartElement:
			if project.XMLName.Local != "" || d.DecodeElement(&project, &x) != nil {
				return pomProject{}
			}
		case xml.CharData:
			if strings.TrimSpace(string(x)) != "" {
				return pomProject{}
			}
		case xml.Comment, xml.ProcInst:
		default:
			return pomProject{}
		}
	}
}

func pomModules(p pomProject) []string {
	var mods []string
	seen := map[string]bool{}
	add := func(m string) {
		m = strings.TrimSpace(m)
		m = strings.TrimSuffix(strings.ReplaceAll(m, "\\", "/"), "/")
		if m == "" || seen[m] {
			return
		}
		seen[m] = true
		mods = append(mods, m)
	}
	for _, m := range p.Modules {
		add(m)
	}
	for _, prof := range p.Profiles {
		for _, m := range prof.Modules {
			add(m)
		}
	}
	return mods
}

func pomJavaVersion(p pomProject) string {
	props := map[string]string{}
	for _, prop := range p.Props.Values {
		props[strings.TrimSpace(prop.XMLName.Local)] = strings.TrimSpace(prop.Value)
	}
	for _, key := range []string{"maven.compiler.release", "maven.compiler.source", "java.version"} {
		if props[key] == "" {
			continue
		}
		// Resolve complete property references only. Preserve the original
		// expression when a value requires Maven's effective model.
		original, current := props[key], props[key]
		for range 6 {
			if !strings.HasPrefix(current, "${") || !strings.HasSuffix(current, "}") {
				break
			}
			ref := current[2 : len(current)-1]
			if props[ref] == "" || strings.ContainsAny(ref, "{}") {
				return original
			}
			current = props[ref]
		}
		if strings.Contains(current, "${") {
			return original
		}
		return current
	}
	return ""
}

func pomIsSpringBoot(p pomProject) bool {
	if strings.Contains(p.Parent.ArtifactID, "spring-boot-starter-parent") ||
		strings.EqualFold(p.Parent.GroupID, "org.springframework.boot") {
		return true
	}
	for _, item := range p.Starters {
		if strings.TrimSpace(item.GroupID) == "org.springframework.boot" {
			id := strings.TrimSpace(item.ArtifactID)
			const starter = "spring-boot-starter"
			if id == starter || strings.HasPrefix(id, starter+"-") {
				return true
			}
		}
	}
	for _, pl := range p.Build.Plugins {
		if strings.HasPrefix(pl.ArtifactID, "spring-boot-maven-plugin") ||
			strings.EqualFold(pl.GroupID, "org.springframework.boot") {
			return true
		}
	}
	return false
}
