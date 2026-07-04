//ff:func feature=cli type=command control=sequence level=error
//ff:what TestNewLoopCmdItemError — newLoopCmd의 RunE가 턴 틱의 하드 에러(def.Render 실패로 조립 단계가 깨짐)를 그대로 전파해 루프를 중단하는지 검증한다.

package cli

import (
	"bytes"
	"path/filepath"
	"testing"

	"github.com/park-jun-woo/reins/pkg/llm"
	"github.com/park-jun-woo/reins/pkg/quest"
)

// TestNewLoopCmdItemError: a hard turn-tick error (a def.Render failure breaking the
// compose stage) inside newLoopCmd's RunE propagates and aborts the loop.
func TestNewLoopCmdItemError(t *testing.T) {
	dir := t.TempDir()
	session := filepath.Join(dir, "session.json")
	out := filepath.Join(dir, "out.jsonl")

	// Seed one TODO item directly.
	s := quest.New()
	s.Items = append(s.Items, &quest.Item{Key: "a", State: quest.TODO})
	if err := s.Save(session); err != nil {
		t.Fatalf("save: %v", err)
	}

	backend := llm.CallFunc(func(string, string) (string, error) { return "good", nil })
	opts := &LoopOptions{LLM: backend}
	cmd := newLoopCmd(errDef{renderErr: true}, opts, nil, &session, &out,
		func() (*quest.Session, error) { return loadSession(session) })
	var buf bytes.Buffer
	cmd.SetOut(&buf)
	cmd.SetErr(&buf)
	cmd.SetArgs(nil)
	if err := cmd.Execute(); err == nil {
		t.Fatal("loop = nil error, want the turn-tick (Render) error to propagate")
	}
}
