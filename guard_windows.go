package main

import (
	"errors"
	"fmt"
	"golang.org/x/sys/windows"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unsafe"
)

var unsafePath = errors.New("unsafePath")

// Keep non-delete-sharing handles on every path component for the lifetime of
// an operation. Open reparse points themselves and reject them, never the target.
type guard struct {
	handles  []windows.Handle
	root     string
	identity string
}

func (g *guard) close() {
	for i := len(g.handles) - 1; i >= 0; i-- {
		windows.CloseHandle(g.handles[i])
	}
	g.handles = nil
}

var deviceName = regexp.MustCompile("(?i)^(con|prn|aux|nul|clock[$]|conin[$]|conout[$]|com[0-9¹²³]|lpt[0-9¹²³]) *([.]|$)")

func safePart(s string) bool {
	if deviceName.MatchString(s) {
		return false
	}
	return s != "" && len(s) <= 255 && strings.TrimRight(s, ". ") == s && !strings.ContainsAny(s, "/\\:<>|?*\"~\r\n\t") && !invisible.MatchString(s) && filepath.IsLocal(s)
}
func safeRel(s string) bool {
	if !fs.ValidPath(s) || s == "." || len(s) > 1024 {
		return false
	}
	for _, part := range strings.Split(s, "/") {
		if !safePart(part) || skip(part) {
			return false
		}
	}
	return true
}
func guardedHandle(p string, dir, modify bool) (windows.Handle, windows.ByHandleFileInformation, error) {
	var st windows.ByHandleFileInformation
	u, e := windows.UTF16PtrFromString(p)
	if e != nil {
		return 0, st, unsafePath
	}
	access, share := uint32(windows.GENERIC_READ), uint32(windows.FILE_SHARE_READ)
	if dir {
		access = windows.FILE_READ_ATTRIBUTES
		share |= windows.FILE_SHARE_WRITE
	}
	if modify {
		access |= windows.DELETE
	}
	h, e := windows.CreateFile(u, access, share, nil, windows.OPEN_EXISTING, windows.FILE_FLAG_BACKUP_SEMANTICS|windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if e != nil {
		return 0, st, &os.PathError{Op: "open", Path: filepath.Base(p), Err: e}
	}
	var buf [32768]uint16
	n, err := windows.GetFinalPathNameByHandle(h, &buf[0], uint32(len(buf)), 0)
	if err != nil || n == 0 || n >= uint32(len(buf)) || !strings.EqualFold(windows.UTF16ToString(buf[:n]), "\\\\?\\"+p) ||
		windows.GetFileInformationByHandle(h, &st) != nil || st.FileAttributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 ||
		(st.FileAttributes&windows.FILE_ATTRIBUTE_DIRECTORY != 0) != dir || !dir && st.NumberOfLinks != 1 {
		windows.CloseHandle(h)
		return 0, st, unsafePath
	}
	return h, st, nil
}
func (g *guard) pin(p string) error {
	h, s, e := guardedHandle(p, true, false)
	if e != nil {
		return e
	}
	g.handles = append(g.handles, h)
	g.identity = fmt.Sprintf("%x:%x:%x:%x", s.VolumeSerialNumber, s.FileIndexHigh, s.FileIndexLow, s.CreationTime.Nanoseconds())
	return nil
}
func within(dir, p string) bool {
	d := strings.ToLower(filepath.Clean(dir))
	p = strings.ToLower(filepath.Clean(p))
	return d == p || strings.HasPrefix(p, d+"\\")
}
func lockRoot(dir, expect string) (*guard, error) {
	if len(dir) <= 3 || !filepath.IsAbs(dir) || len(filepath.VolumeName(dir)) != 2 || filepath.Clean(dir) != dir || !strings.HasPrefix(dir[2:], "\\") {
		return nil, unsafePath
	}
	d, _ := windows.UTF16PtrFromString(dir[:3])
	if windows.GetDriveType(d) != windows.DRIVE_FIXED {
		return nil, unsafePath
	}
	home, _ := os.UserHomeDir()
	for _, priv := range []string{home, os.Getenv("SystemRoot"), os.Getenv("ProgramData"), os.Getenv("ProgramFiles"), os.Getenv("APPDATA"), os.Getenv("LOCALAPPDATA")} {
		if priv != "" && (within(dir, priv) || (!strings.EqualFold(home, priv) && within(priv, dir) && !within(os.TempDir(), dir))) {
			return nil, unsafePath
		}
	}
	g := &guard{root: dir}
	cur := dir[:3]
	for _, part := range strings.Split(dir[3:], "\\") {
		cur = filepath.Join(cur, part)
		if !safePart(part) || strings.HasPrefix(part, ".") || privateName(part) {
			g.close()
			return nil, unsafePath
		}
		if e := g.pin(cur); e != nil {
			g.close()
			return nil, e
		}
	}
	if expect != "" && expect != g.identity {
		g.close()
		return nil, errors.New("rootChanged")
	}
	return g, nil
}
func (g *guard) parents(rel string, create bool) (*guard, error) {
	if !safeRel(rel) {
		return nil, unsafePath
	}
	sub := &guard{}
	cur := g.root
	parts := strings.Split(rel, "/")
	for _, s := range parts[:len(parts)-1] {
		cur = filepath.Join(cur, s)
		e := sub.pin(cur)
		if create && os.IsNotExist(e) {
			if e = os.Mkdir(cur, 0700); e == nil {
				e = sub.pin(cur)
			}
		}
		if e != nil {
			sub.close()
			return nil, e
		}
	}
	return sub, nil
}
func (g *guard) open(rel string) (*os.File, error) {
	var e error
	if rel != ".gitignore" && rel != ".vmbridgeignore" {
		sub, err := g.parents(rel, false)
		if err != nil {
			return nil, err
		}
		defer sub.close()
	}
	full := filepath.Join(g.root, rel)
	h, _, e := guardedHandle(full, false, false)
	if e != nil {
		return nil, e
	}
	return os.NewFile(uintptr(h), full), nil
}
func (g *guard) read(rel string, max int64) ([]byte, error) {
	f, e := g.open(rel)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	b, e := io.ReadAll(io.LimitReader(f, max+1))
	if int64(len(b)) > max {
		return nil, errors.New("diffSize")
	}
	return b, e
}
func privateName(s string) bool {
	s = strings.ToLower(s)
	switch s {
	case "authorized_keys", "known_hosts", "local storage", "webstorage", "key4.db", "cert9.db", "cookies", "login data", "local state", "user data", "web data", "history", "system32", "microsoftedge", "ntuser.dat", "system volume information", "vault", "protect", "git-credentials", "netrc", "kubeconfig", "wallet", "browser", "firefox", "chrome", "access_tokens.db", "auth.json", "settings.xml", "application.properties", "application.yaml", "application.yml", "config.ini", "config.json", "secrets", "aws", "gcloud":
		return true
	}
	for _, p := range []string{"password", "passwd", "api_key", "api-key", "apikey", "credential", "private_key", "secret", "appsettings", "database.yml", "service-account", "service_account", "access_token", "id_rsa", "id_ed25519", "id_ecdsa", "id_dsa"} {
		if strings.Contains(s, p) {
			return true
		}
	}
	switch filepath.Ext(s) {
	case ".env", ".db", ".sqlite", ".sqlite3", ".der", ".ovpn", ".lnk", ".url", ".scf", ".rdp":
		return true
	}
	return false
}

// Rename the exact handle that was read. Neither the backup nor a concurrent
// replacement at the destination can be overwritten.
func renameHeld(h windows.Handle, dst string) error {
	u, e := windows.UTF16FromString(dst)
	if e != nil {
		return e
	}
	type header struct {
		Flags uint32
		Root  windows.Handle
		Size  uint32
		Name  uint16
	}
	n := int(unsafe.Offsetof(header{}.Name)) + len(u)*2
	buf := make([]byte, n)
	hdr := (*header)(unsafe.Pointer(&buf[0]))
	hdr.Size = uint32(len(u)-1) * 2
	copy(unsafe.Slice(&hdr.Name, len(u)), u)
	return windows.SetFileInformationByHandle(h, windows.FileRenameInfo, &buf[0], uint32(n))
}
func (g *guard) replace(rel, expected string, b []byte, remove, makeParents bool) (string, error) {
	sub, e := g.parents(rel, makeParents)
	if e != nil {
		return "", e
	}
	defer sub.close()
	dst := filepath.Join(g.root, rel)
	backup := ""
	if expected != "" {
		h, _, err := guardedHandle(dst, false, true)
		if err != nil {
			return "", err
		}
		f := os.NewFile(uintptr(h), dst)
		defer f.Close()
		data, err := io.ReadAll(io.LimitReader(f, 96<<10+1))
		if err != nil || len(data) > 96<<10 || hash(string(data)) != expected {
			return "", errors.New("fileChanged")
		}
		backup = filepath.Join(filepath.Dir(rel), ".vmbridge-"+uid()+".bak")
		if e = renameHeld(h, filepath.Join(g.root, backup)); e != nil {
			return "", e
		}
		if remove {
			return backup, nil
		}
	} else if remove {
		return "", unsafePath
	}
	f, e := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0600)
	if e == nil {
		_, e = f.Write(b)
		if e == nil {
			e = f.Sync()
		}
		if err := f.Close(); e == nil {
			e = err
		}
	}
	if e != nil && backup != "" {
		return backup, fmt.Errorf("write failed · backup %s", backup)
	}
	return backup, e
}
