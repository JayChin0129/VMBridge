package main

import (
	"embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/sys/windows"
)

//go:embed examples/shipping/*.py
var example embed.FS

// Example creates a private, editable local copy under Documents/VMBridge/examples.
// It works offline; uploading or running the copy still requires normal review.
func (a *App) Example(id string) (string, error) {
	a.ensureOperationContext()
	ctx, err := a.begin()
	if err != nil {
		return "", err
	}
	defer a.end()

	a.mu.Lock()
	allowed := id == "" || id == a.view.Active
	a.mu.Unlock()
	if !allowed {
		return "", errors.New("offline")
	}
	if err = ctx.Err(); err != nil {
		return "", err
	}
	documents, err := windows.KnownFolderPath(windows.FOLDERID_Documents, 0)
	if err != nil {
		return "", fmt.Errorf("documents folder unavailable: %w", err)
	}
	return extractDemo(filepath.Join(documents, "VMBridge", "examples"))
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
