package main

import (
	"embed"
	"errors"
	"os"
	"path/filepath"
)

//go:embed examples/shipping/*.py
var example embed.FS

// Create a private, editable local copy. Upload still requires the normal review.
func (a *App) Example(id string) (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.view.Busy || a.client == nil || id != a.view.Active {
		return "", errors.New("offline")
	}
	return extractDemo(filepath.Join(filepath.Dir(a.file), "examples"))
}

func extractDemo(parent string) (string, error) {
	if e := os.MkdirAll(parent, 0700); e != nil {
		return "", e
	}
	dir, e := os.MkdirTemp(parent, "shipping-")
	if e != nil {
		return "", e
	}
	for _, name := range []string{"main.py", "test_main.py"} {
		b, e := example.ReadFile("examples/shipping/" + name)
		if e != nil {
			return "", e
		}
		if e = os.WriteFile(filepath.Join(dir, name), b, 0600); e != nil {
			return "", e
		}
	}
	return dir, nil
}
