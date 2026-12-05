//ff:func feature=cli type=helper control=sequence level=error
//ff:what TestNewNextCmdBranches — newNextCmd를 직접 호출해 next 서브커맨드의 전 분기 고정: TODO 렌더 출력, TODO 없음 메시지, loader 에러, def.Render 에러, 게이트 문서 배선(wireGate) 에러.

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

// TestNewNextCmdBranches: every branch of newNextCmd's RunE, exercised by invoking
// the constructed cobra command directly — a TODO item renders via def.Render; an
// empty session prints "no TODO items remaining"; a failing loader propagates; a
// def.Render error propagates.
func TestNewNextCmdBranches(t *testing.T) {
	exec := func(t *testing.T, def gate.Definition, load sessionLoader) (string, error) {
		t.Helper()
		sp, op := "session.json", "out.jsonl"
		cmd := newNextCmd(def, nil, nil, &sp, &op, load)
		var buf bytes.Buffer
		cmd.SetOut(&buf)
		cmd.SetErr(&buf)
		cmd.SetArgs(nil)
		err := cmd.Execute()
		return buf.String(), err
	}
	withItems := func(items ...*quest.Item) sessionLoader {
		return func() (*quest.Session, error) {
			s := quest.New()
			s.Items = append(s.Items, items...)
			return s, nil
		}
	}

	t.Run("renders TODO", func(t *testing.T) {
		got, err := exec(t, stubDef{}, withItems(&quest.Item{Key: "a", State: quest.TODO}))
		if err != nil {
			t.Fatalf("execute: %v", err)
		}
		if !strings.Contains(got, "render:a") {
			t.Fatalf("output = %q, want render:a", got)
		}
	})

	t.Run("no TODO", func(t *testing.T) {
		got, err := exec(t, stubDef{}, withItems())
		if err != nil {
			t.Fatalf("execute: %v", err)
		}
		if !strings.Contains(got, "no TODO items remaining") {
			t.Fatalf("output = %q, want no-TODO message", got)
		}
	})

	t.Run("load error", func(t *testing.T) {
		boom := errors.New("boom")
		_, err := exec(t, stubDef{}, func() (*quest.Session, error) { return nil, boom })
		if !errors.Is(err, boom) {
			t.Fatalf("err = %v, want loader error", err)
		}
	})

	t.Run("render error", func(t *testing.T) {
		_, err := exec(t, errDef{renderErr: true}, withItems(&quest.Item{Key: "a", State: quest.TODO}))
		if err == nil {
			t.Fatal("err = nil, want def.Render error")
		}
	})

	t.Run("gate wiring error", func(t *testing.T) {
		sp, op := "session.json", "out.jsonl"
		gateOpts := &GateOptions{Path: filepath.Join(t.TempDir(), "missing-gate.md")}
		cmd := newNextCmd(stubDef{}, nil, gateOpts, &sp, &op, withItems(&quest.Item{Key: "a", State: quest.TODO}))
		var buf bytes.Buffer
		cmd.SetOut(&buf)
		cmd.SetErr(&buf)
		cmd.SetArgs(nil)
		if err := cmd.Execute(); err == nil || !strings.Contains(err.Error(), "gate: read") {
			t.Fatalf("err = %v, want the wireGate read error", err)
		}
	})
}
