package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"os"
	"path"
	"slices"
	"strings"
	"unicode/utf8"
)

type Artifact struct {
	Name, Remote, Hash, Local string
	Bytes                     int64
	pid, target               string
}
type ArtifactPreview struct{ Text, Image string }

var safeExt = []string{".txt", ".log", ".csv", ".json", ".md", ".png", ".jpg", ".jpeg", ".tsv", ".xml"}

func rules(r RunProfile) ([]string, error) {
	fields := strings.FieldsFunc(r.Results, func(ch rune) bool { return ch == ',' || ch == '\n' })
	if len(fields) > 8 || r.AutoPull && len(fields) == 0 {
		return nil, errors.New("badRules")
	}
	for i, s := range fields {
		s = strings.TrimSpace(s)
		fields[i] = s
		if strings.HasSuffix(s, "/") && safeRel(strings.TrimSuffix(s, "/")) {
			continue
		}
		if !r.AutoPull && (strings.HasPrefix(s, "*.") && slices.Contains(safeExt, s[1:]) || safeRel(s) && slices.Contains(safeExt, path.Ext(s))) {
			continue
		}
		return nil, errors.New("badRules")
	}
	return fields, nil
}
func artifactBytes(c *sftp.Client, p Project, name string) ([]byte, error) {
	if !safeRel(name) || !slices.Contains(safeExt, strings.ToLower(path.Ext(name))) {
		return nil, unsafePath
	}
	st, e := remoteInfo(c, p.Remote, name, map[string]bool{})
	if e != nil || st == nil || st.Size() > 8<<20 {
		return nil, unsafePath
	}
	f, e := c.Open(path.Join(p.Remote, name))
	if e != nil {
		return nil, e
	}
	defer f.Close()
	b, e := io.ReadAll(io.LimitReader(f, 8<<20+1))
	if e != nil || int64(len(b)) != st.Size() || suspectFile(b) {
		return nil, unsafePath
	}
	return b, nil
}
func artifactSet(ctx context.Context, c *ssh.Client, p Project, r RunProfile) (map[string]Artifact, error) {
	patterns, e := rules(r)
	if e != nil {
		return nil, e
	}
	out := map[string]Artifact{}
	total := int64(0)
	e = withFiles(ctx, c, func(s *sftp.Client) error {
		visited := 0
		var list func(string, string, int) error
		list = func(dir, pattern string, depth int) error {
			if depth > 10 || ctx.Err() != nil {
				return errors.New("tooLarge")
			}
			full := p.Remote
			for _, part := range strings.Split(dir, "/") {
				full = path.Join(full, part)
				st, e := s.Lstat(full)
				if os.IsNotExist(e) {
					return nil
				}
				if e != nil || !st.IsDir() || st.Mode()&os.ModeSymlink != 0 {
					return unsafePath
				}
			}
			entries, e := s.ReadDir(full)
			if e != nil {
				return e
			}
			for _, x := range entries {
				visited++
				if visited > 4000 || len(out) >= 200 {
					return errors.New("tooLarge")
				}
				if ctx.Err() != nil {
					return ctx.Err()
				}
				if !safePart(x.Name()) || skip(x.Name()) || x.Mode()&os.ModeSymlink != 0 {
					continue
				}
				n := path.Join(dir, x.Name())
				if x.IsDir() && pattern == "" {
					if e = list(n, "", depth+1); e != nil {
						return e
					}
					continue
				}
				if ok, _ := path.Match(pattern, x.Name()); pattern != "" && !ok {
					continue
				}
				if !x.Mode().IsRegular() || !slices.Contains(safeExt, strings.ToLower(path.Ext(n))) || x.Size() > 8<<20 {
					continue
				}
				total += x.Size()
				if total > 32<<20 {
					return errors.New("tooLarge")
				}
				b, e := artifactBytes(s, p, n)
				if e != nil {
					return e
				}
				out[n] = Artifact{Name: n, Remote: path.Join(p.Remote, n), Bytes: x.Size(), Hash: hash(string(b)), pid: p.ID, target: p.target()}
			}
			return nil
		}
		for _, pat := range patterns {
			dir, pattern := path.Split(pat)
			if err := list(strings.TrimSuffix(dir, "/"), pattern, 0); err != nil {
				return err
			}
		}
		return nil
	})
	return out, e
}
func (a *App) collect(ctx context.Context, c *ssh.Client, p Project, g *guard, r RunProfile, before map[string]Artifact) error {
	after, e := artifactSet(ctx, c, p, r)
	if e != nil {
		return e
	}
	var changes []Artifact
	for n, item := range after {
		if before[n].Hash != item.Hash {
			changes = append(changes, item)
		}
	}
	slices.SortFunc(changes, func(x, y Artifact) int { return strings.Compare(x.Name, y.Name) })
	if r.AutoPull && len(changes) > 0 {
		batch := uid()[:10]
		for i, x := range changes {
			_, dst, e := retrieve(ctx, c, p, g, x, batch)
			if e != nil {
				return e
			}
			changes[i].Local = dst
		}
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.client != c || ctx.Err() != nil {
		return errors.New("stopped")
	}
	a.view.Artifacts = changes
	return nil
}
func retrieve(ctx context.Context, c *ssh.Client, p Project, g *guard, x Artifact, batch string) ([]byte, string, error) {
	var data []byte
	err := withFiles(ctx, c, func(s *sftp.Client) error { var e error; data, e = artifactBytes(s, p, x.Name); return e })
	if err != nil || hash(string(data)) != x.Hash {
		return nil, "", errors.New("fileChanged")
	}
	if batch == "" {
		return data, "", nil
	}
	if ctx.Err() != nil {
		return nil, "", ctx.Err()
	}
	dst := "VMBridge-results/" + batch + "/" + x.Name
	_, err = g.replace(dst, "", data, false, true)
	return nil, dst, err
}
func (a *App) ArtifactFile(id, pid, name string, pull, approved bool) (ArtifactPreview, error) {
	var out ArtifactPreview
	err := a.bridge(id, pid, "", func(ctx context.Context, p Project, bp *BridgePlan) error {
		a.mu.Lock()
		items := slices.Clone(a.view.Artifacts)
		a.mu.Unlock()
		for i, x := range items {
			if x.Name != name || x.pid != pid || x.target != p.target() {
				continue
			}
			batch := ""
			if pull {
				if !approved {
					return errors.New("denied")
				}
				batch = uid()[:10]
			}
			g, e := lockRoot(p.Local, p.Root)
			if e != nil {
				return e
			}
			defer g.close()
			b, dst, e := retrieve(ctx, bp.client, p, g, x, batch)
			if e != nil {
				return e
			}
			if pull {
				a.mu.Lock()
				defer a.mu.Unlock()
				if ctx.Err() != nil || a.client != bp.client {
					return errors.New("stopped")
				}
				items[i].Local = dst
				a.view.Artifacts = items
				out.Text = dst
				return nil
			}
			cfg, typ, e := image.DecodeConfig(bytes.NewReader(b))
			if e == nil && (typ == "png" || typ == "jpeg") && cfg.Width <= 4096 && cfg.Height <= 4096 {
				out.Image = "data:image/" + typ + ";base64," + base64.StdEncoding.EncodeToString(b)
				return nil
			}
			if !utf8.Valid(b) || bytes.IndexByte(b, 0) >= 0 {
				return unsafePath
			}
			out.Text = clip(string(b), 32000)
			return nil
		}
		return errors.New("invalid")
	})
	return out, err
}
