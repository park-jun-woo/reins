//ff:func feature=cli type=command control=sequence level=error
//ff:what TestNewLoopCmdGateError — newLoopCmd의 RunE가 게이트 문서 배선(wireGate) 실패(Options.Gate.Path 부재)를 그대로 전파해 루프를 시작하지 않는지 검증한다.

package cli

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/park-jun-woo/reins/pkg/llm"
	"github.com/park-jun-woo/reins/pkg/quest"
)

// TestNewLoopCmdGateError: a wireGate failure (the Options.Gate file is missing) inside
// newLoopCmd's RunE propagates before any turn runs.
func TestNewLoopCmdGateError(t *testing.T) {
	dir := t.TempDir()
	session := filepath.Join(dir, "session.json")
	out := filepath.Join(dir, "out.jsonl")

	backend := llm.CallFunc(func(string, string) (string, error) { return "good", nil })
	opts := &LoopOptions{LLM: backend}
	gateOpts := &GateOptions{Path: filepath.Join(dir, "missing-gate.md")}
	cmd := newLoopCmd(stubDef{}, opts, gateOpts, &session, &out, func() (*quest.Session, error) {
		s := quest.New()
		s.Items = append(s.Items, &quest.Item{Key: "a", State: quest.TODO})
		return s, nil
	})
	var buf bytes.Buffer
	cmd.SetOut(&buf)
	cmd.SetErr(&buf)
	cmd.SetArgs(nil)
	if err := cmd.Execute(); err == nil || !strings.Contains(err.Error(), "gate: read") {
		t.Fatalf("loop = %v, want the wireGate read error to propagate", err)
	}
}
