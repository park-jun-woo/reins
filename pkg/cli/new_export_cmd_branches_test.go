//ff:func feature=cli type=helper control=sequence level=error
//ff:what TestNewExportCmdBranches — newExportCmd를 직접 호출해 export 서브커맨드의 전 분기 고정: 정상 내보내기(성공 메시지), loader 에러, sink 생성 에러(부모 슬롯이 일반 파일), Emit 에러(out이 디렉터리).

package cli

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/park-jun-woo/reins/pkg/quest"
)

// TestNewExportCmdBranches: every branch of newExportCmd's RunE, exercised by
// invoking the constructed cobra command directly — the happy path prints the
// exported count; a failing loader surfaces the load error; a regular file
// occupying the out path's parent slot surfaces the sink-construction error; an
// out path that is itself a directory surfaces the Emit (exportAndSave) error.
func TestNewExportCmdBranches(t *testing.T) {
	exec := func(t *testing.T, session, out string, load sessionLoader) (string, error) {
		t.Helper()
		cmd := newExportCmd(&session, &out, load)
		var buf bytes.Buffer
		cmd.SetOut(&buf)
		cmd.SetErr(&buf)
		cmd.SetArgs(nil)
		err := cmd.Execute()
		return buf.String(), err
	}
	terminalLoader := func() sessionLoader {
		return func() (*quest.Session, error) {
			return &quest.Session{Version: 1, Items: []*quest.Item{{Key: "a", State: quest.PASS}}}, nil
		}
	}

	t.Run("happy", func(t *testing.T) {
		dir := t.TempDir()
		session := filepath.Join(dir, "session.json")
		out := filepath.Join(dir, "out.jsonl")
		got, err := exec(t, session, out, terminalLoader())
		if err != nil {
			t.Fatalf("execute: %v", err)
		}
		if !strings.Contains(got, "exported 1 new record(s)") {
			t.Fatalf("output = %q", got)
		}
	})

	t.Run("load error", func(t *testing.T) {
		dir := t.TempDir()
		session := filepath.Join(dir, "session.json")
		out := filepath.Join(dir, "out.jsonl")
		boom := errors.New("boom")
		_, err := exec(t, session, out, func() (*quest.Session, error) { return nil, boom })
		if !errors.Is(err, boom) {
			t.Fatalf("err = %v, want loader error", err)
		}
	})

	t.Run("sink open error", func(t *testing.T) {
		dir := t.TempDir()
		session := filepath.Join(dir, "session.json")
		blocker := filepath.Join(dir, "blocker")
		if err := os.WriteFile(blocker, []byte("x"), 0o644); err != nil {
			t.Fatalf("write: %v", err)
		}
		out := filepath.Join(blocker, "sub", "out.jsonl")
		if _, err := exec(t, session, out, terminalLoader()); err == nil {
			t.Fatal("err = nil, want sink-construction error")
		}
	})

	t.Run("emit error", func(t *testing.T) {
		dir := t.TempDir()
		session := filepath.Join(dir, "session.json")
		outDir := filepath.Join(dir, "outdir")
		if err := os.Mkdir(outDir, 0o755); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		if _, err := exec(t, session, outDir, terminalLoader()); err == nil {
			t.Fatal("err = nil, want exportAndSave (Emit) error")
		}
	})
}
