//ff:func feature=cli type=helper control=sequence level=error
//ff:what TestNewScanCmdBranches — newScanCmd를 직접 호출해 scan 서브커맨드의 전 분기 고정: 시드+중복 스킵 메시지, 중복 없음 메시지, loader 에러, def.Seed 에러, 세션 Save 에러.

package cli

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/park-jun-woo/reins/pkg/gate"
	"github.com/park-jun-woo/reins/pkg/quest"
)

// TestNewScanCmdBranches: every branch of newScanCmd's RunE, exercised by invoking
// the constructed cobra command directly — seeding new items reports the plain
// total; re-seeding duplicates reports the skipped count; a failing loader, a
// def.Seed error, and an unwritable session path each propagate.
func TestNewScanCmdBranches(t *testing.T) {
	exec := func(t *testing.T, def gate.Definition, session string, load sessionLoader, args ...string) (string, error) {
		t.Helper()
		cmd := newScanCmd(def, &session, load)
		var buf bytes.Buffer
		cmd.SetOut(&buf)
		cmd.SetErr(&buf)
		cmd.SetArgs(args)
		err := cmd.Execute()
		return buf.String(), err
	}

	t.Run("seed then skip duplicates", func(t *testing.T) {
		session := filepath.Join(t.TempDir(), "session.json")
		load := func() (*quest.Session, error) { return loadSession(session) }

		got, err := exec(t, stubDef{}, session, load, "a", "b")
		if err != nil {
			t.Fatalf("scan: %v", err)
		}
		if !strings.Contains(got, "seeded 2 item(s); 2 total") {
			t.Fatalf("output = %q, want plain seeded message", got)
		}

		got, err = exec(t, stubDef{}, session, load, "a", "c")
		if err != nil {
			t.Fatalf("re-scan: %v", err)
		}
		if !strings.Contains(got, "seeded 1 item(s) (skipped 1 duplicate(s)); 3 total") {
			t.Fatalf("output = %q, want duplicate-skip message", got)
		}
	})

	t.Run("load error", func(t *testing.T) {
		session := filepath.Join(t.TempDir(), "session.json")
		boom := errors.New("boom")
		_, err := exec(t, stubDef{}, session, func() (*quest.Session, error) { return nil, boom }, "a")
		if !errors.Is(err, boom) {
			t.Fatalf("err = %v, want loader error", err)
		}
	})

	t.Run("seed error", func(t *testing.T) {
		session := filepath.Join(t.TempDir(), "session.json")
		load := func() (*quest.Session, error) { return loadSession(session) }
		if _, err := exec(t, errDef{seedErr: true}, session, load, "a"); err == nil {
			t.Fatal("err = nil, want def.Seed error")
		}
	})

	t.Run("save error", func(t *testing.T) {
		dir := t.TempDir()
		roDir := filepath.Join(dir, "ro")
		if err := os.Mkdir(roDir, 0o555); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		t.Cleanup(func() { os.Chmod(roDir, 0o755) })
		session := filepath.Join(roDir, "session.json")
		load := func() (*quest.Session, error) { return loadSession(session) }
		if _, err := exec(t, stubDef{}, session, load, "a"); err == nil {
			t.Fatal("err = nil, want session Save error")
		}
	})
}
