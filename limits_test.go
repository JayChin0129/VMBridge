package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLegacyAndCompression(t *testing.T) {
	file := filepath.Join(t.TempDir(), "ws.json")
	must(t, os.WriteFile(file, []byte(`{"VMs":{"vm":{"ID":"vm","Projects":[{"ID":"pid","Name":"example","Remote":"/VMBridge-example"}]}},"Bases":{"pid":{"main.py":"checksum"}},"Limits":{"Tokens":1000},"Local":{"History":[{"Goal":"legacy"}]}}`), 0600))
	a, e := newApp(file)
	must(t, e)
	must(t, a.persist())
	b, e := os.ReadFile(file)
	must(t, e)
	if strings.Contains(string(b), "legacy") || strings.Contains(a.State(), "Limits") {
		t.Fatal("migration")
	}
	a, e = newApp(file)
	must(t, e)
	if a.data.Local.History[0].Goal != "legacy" || a.data.VMs["vm"].project("pid").Remote != "/VMBridge-example" || a.data.Bases["pid"]["main.py"] != "checksum" {
		t.Fatal("history lost")
	}
	if !needsApproval("ask", true, false) || needsApproval("assist", true, false) || !needsApproval("assist", false, false) || !needsApproval("unknown", true, true) {
		t.Fatal("approval")
	}
	base := []M{{"content": "policy"}, {"content": "goal"}}
	m, n := compact(append(base, M{"content": strings.Repeat("a", 45000)}), base, []string{"critical error"})
	if n > 40000 || m[0]["content"] != "policy" || m[1]["content"] != "goal" || !strings.Contains(m[2]["content"].(string), "critical error") {
		t.Fatal("compression")
	}
}
