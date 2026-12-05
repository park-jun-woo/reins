//ff:func feature=cli type=helper control=sequence level=error
//ff:what TestNewSubmitCmdBranches — newSubmitCmd를 직접 호출해 submit 서브커맨드의 전 분기 고정: 통과 제출, --key 누락, loader 에러, 미존재 키, 비TODO 상태, --in 파일 부재, 게이트 Prepare 에러, 게이트 문서 배선(wireGate) 에러.

package cli

import (
	"bytes"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/park-jun-woo/reins/pkg/gate"
	"github.com/park-jun-woo/reins/pkg/quest"
)

// TestNewSubmitCmdBranches: every branch of newSubmitCmd's RunE, exercised by
// invoking the constructed cobra command directly — a passing submission locks the
// item; a missing --key, a failing loader, an unknown key, a non-TODO item, an
// unreadable --in file, and a gate Prepare error each surface as errors.
func TestNewSubmitCmdBranches(t *testing.T) {
	exec := func(t *testing.T, def gate.Definition, load sessionLoader, in string, args ...string) (string, error) {
		t.Helper()
		dir := t.TempDir()
		session := filepath.Join(dir, "session.json")
		out := filepath.Join(dir, "out.jsonl")
		cmd := newSubmitCmd(def, nil, nil, &session, &out, load)
		var buf bytes.Buffer
		cmd.SetOut(&buf)
		cmd.SetErr(&buf)
		cmd.SetIn(strings.NewReader(in))
		cmd.SetArgs(args)
		err := cmd.Execute()
		return buf.String(), err
	}
	withTODO := func() sessionLoader {
		return func() (*quest.Session, error) {
			s := quest.New()
			s.Items = append(s.Items, &quest.Item{Key: "a", State: quest.TODO})
			return s, nil
		}
	}

	t.Run("pass locks", func(t *testing.T) {
		got, err := exec(t, stubDef{}, withTODO(), "good", "--key", "a")
		if err != nil {
			t.Fatalf("submit: %v", err)
		}
		if !strings.Contains(got, "a -> PASS") || !strings.Contains(got, "state PASS") {
			t.Fatalf("output = %q", got)
		}
	})

	t.Run("missing key", func(t *testing.T) {
		_, err := exec(t, stubDef{}, withTODO(), "good")
		if err == nil || !strings.Contains(err.Error(), "--key is required") {
			t.Fatalf("err = %v, want --key required error", err)
		}
	})

	t.Run("load error", func(t *testing.T) {
		boom := errors.New("boom")
		_, err := exec(t, stubDef{}, func() (*quest.Session, error) { return nil, boom }, "good", "--key", "a")
		if !errors.Is(err, boom) {
			t.Fatalf("err = %v, want loader error", err)
		}
	})

	t.Run("unknown key", func(t *testing.T) {
		if _, err := exec(t, stubDef{}, withTODO(), "good", "--key", "nope"); err == nil {
			t.Fatal("err = nil, want Find error for unknown key")
		}
	})

	t.Run("not TODO", func(t *testing.T) {
		load := func() (*quest.Session, error) {
			s := quest.New()
			s.Items = append(s.Items, &quest.Item{Key: "a", State: quest.PASS})
			return s, nil
		}
		_, err := exec(t, stubDef{}, load, "good", "--key", "a")
		if err == nil || !strings.Contains(err.Error(), "not TODO") {
			t.Fatalf("err = %v, want not-TODO error", err)
		}
	})

	t.Run("read submission error", func(t *testing.T) {
		missing := filepath.Join(t.TempDir(), "missing.txt")
		if _, err := exec(t, stubDef{}, withTODO(), "", "--key", "a", "--in", missing); err == nil {
			t.Fatal("err = nil, want readSubmission error")
		}
	})

	t.Run("evaluate error", func(t *testing.T) {
		if _, err := exec(t, errDef{prepareErr: true}, withTODO(), "good", "--key", "a"); err == nil {
			t.Fatal("err = nil, want evaluateAndApply (Prepare) error")
		}
	})

	t.Run("gate wiring error", func(t *testing.T) {
		dir := t.TempDir()
		session := filepath.Join(dir, "session.json")
		out := filepath.Join(dir, "out.jsonl")
		gateOpts := &GateOptions{Path: filepath.Join(dir, "missing-gate.md")}
		cmd := newSubmitCmd(stubDef{}, nil, gateOpts, &session, &out, withTODO())
		var buf bytes.Buffer
		cmd.SetOut(&buf)
		cmd.SetErr(&buf)
		cmd.SetIn(strings.NewReader("good"))
		cmd.SetArgs([]string{"--key", "a"})
		if err := cmd.Execute(); err == nil || !strings.Contains(err.Error(), "gate: read") {
			t.Fatalf("err = %v, want the wireGate read error", err)
		}
	})
}
