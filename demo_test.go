package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestExampleRejectsBeforeDocuments(t *testing.T) {
	a := &App{}
	a.view.Active = "fixture-vm"
	if _, err := a.Example("other"); err == nil || err.Error() != "offline" {
		t.Fatal(err)
	}
	if a.view.Busy {
		t.Fatal("rejected example left operation busy")
	}
	a.view.Busy = true
	if _, err := a.Example("fixture-vm"); err == nil || err.Error() != "busy" {
		t.Fatal(err)
	}
}

func TestExtractDemoPrivateCopies(t *testing.T) {
	parent := filepath.Join(t.TempDir(), "VMBridge", "examples")
	first, err := extractDemo(parent)
	must(t, err)
	second, err := extractDemo(parent)
	must(t, err)
	if first == second {
		t.Fatal("examples reused one directory")
	}
	for _, dir := range []string{first, second} {
		for _, name := range []string{"main.py", "test_main.py"} {
			got, err := os.ReadFile(filepath.Join(dir, name))
			must(t, err)
			want, err := example.ReadFile("examples/shipping/" + name)
			must(t, err)
			if !bytes.Equal(got, want) {
				t.Fatalf("%s: copied content differs", name)
			}
			info, err := os.Stat(filepath.Join(dir, name))
			must(t, err)
			if !info.Mode().IsRegular() {
				t.Fatalf("%s: not a regular file", name)
			}
		}
	}
}
