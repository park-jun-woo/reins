//go:build integration

//ff:func feature=cli type=test
//ff:what Verify Next and the shared Tangdown loop through a generated consumer.
package cli

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/park-jun-woo/reins/pkg/quest"
)

func TestGeneratedQuest(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "tsma")
	specs, err := filepath.Abs("../../../tsma/yongol")
	if err != nil {
		t.Fatal(err)
	}
	artifacts := filepath.Join(dir, "artifacts")
	gen := exec.CommandContext(t.Context(), "yongl", "gen", specs, artifacts)
	if log, err := gen.CombinedOutput(); err != nil {
		t.Fatalf("generate: %v %s", err, log)
	}
	build := exec.CommandContext(t.Context(), "go", "build", "-o", bin, "./cmd/tsma")
	build.Dir = filepath.Join(artifacts, "backend")
	build.Env = append(os.Environ(), "GOWORK=off")
	if log, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v %s", err, log)
	}

	root := t.TempDir()
	for name, body := range map[string]string{"go.mod": "module demo\n\ngo 1.22\n", "demo.go": "package demo\nfunc First() int {return 1}\nfunc Second() int {return 2}\n"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Error(w, "offline", 500) }))
	defer server.Close()
	session := filepath.Join(dir, "session.json")
	out := filepath.Join(dir, "out.jsonl")
	run := func(code int, args ...string) string {
		t.Helper()
		cmd := exec.CommandContext(t.Context(), bin, append(args, "--session", session, "--out", out)...)
		cmd.Dir = root
		cmd.Env = append(os.Environ(), "REINS_OLLAMA_URL="+server.URL)
		data, err := cmd.CombinedOutput()
		if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != code {
			t.Fatalf("%v: %v %s", args, err, data)
		}
		return string(data)
	}
	read := func() []byte {
		t.Helper()
		data, err := os.ReadFile(session)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	next := func(want string) string {
		t.Helper()
		before := read()
		prompt := run(0, "next")
		if !strings.Contains(prompt, want) || !bytes.Equal(before, read()) {
			t.Fatalf("next changed session or omitted %q: %s", want, prompt)
		}
		return prompt
	}
	const done = "no TODO items remaining\n"
	if run(0, "next") != done {
		t.Fatal("initial next")
	}
	if _, err := os.Stat(session); !os.IsNotExist(err) {
		t.Fatal("next created a session")
	}
	run(0, "scan", ".")
	run(0, "scan", ".")
	next("Function: First")
	run(0, "submit", "--key", "First")
	feedback := next("PREVIOUS ATTEMPT FAILED")
	failure := run(1, "loop", "--model", "ollama:fixture")
	if !strings.Contains(failure, "each turns[2]: item First: 3 consecutive generation failure") || next("Function: First") != feedback {
		t.Fatalf("outage changed feedback or diagnostics: %s", failure)
	}
	run(0, "submit", "--key", "First")
	run(0, "submit", "--key", "First")
	next("Function: Second")
	run(1, "submit", "--key", "First")
	s, err := quest.Load(session)
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Items) != 2 || s.Items[0].State != quest.DONE || s.Items[0].Tries != 3 || len(s.Items[0].Log) != 6 {
		t.Fatalf("unexpected failed attempts: %s", read())
	}
	// Old sessions may still contain an exhausted TODO. Only loop locks it.
	s.Items[1].Tries = quest.MaxTries
	if err := s.Save(session); err != nil {
		t.Fatal(err)
	}
	next("Function: Second")
	if got := run(0, "loop", "--model", "ollama:fixture", "--max-items", "1"); got != "loop: processed 1 item(s)\n" {
		t.Fatal(got)
	}
	if next(done) != done {
		t.Fatal("unexpected completion prompt")
	}
	run(0, "export")
	run(0, "export")
	records, err := os.ReadFile(out)
	if err != nil || bytes.Count(records, []byte("\n")) != 2 {
		t.Fatalf("export: %v %s", err, records)
	}
}
