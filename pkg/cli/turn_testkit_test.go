//ff:func feature=cli type=helper control=sequence level=error
//ff:what newTurnRT — 테스트용 턴 런타임 조립 헬퍼. 임시 세션·출력 경로를 만들고 items로 세션을 Save한 뒤 newTurnRuntime(def, opts, s, sp, op, backend)을 부른다. (rt, sessionPath, outPath)를 반환해 골든·수렴·차단기 테스트가 공유한다.

package cli

import (
	"path/filepath"
	"testing"

	"github.com/park-jun-woo/reins/pkg/gate"
	"github.com/park-jun-woo/reins/pkg/llm"
	"github.com/park-jun-woo/reins/pkg/quest"
)

// newTurnRT assembles a turn runtime for tests: it creates temp session/output paths, saves
// items into the session, and calls newTurnRuntime. It returns (rt, sessionPath, outPath),
// shared by the golden, convergence, and breaker tests.
func newTurnRT(t *testing.T, def gate.Definition, opts *LoopOptions, items []*quest.Item, backend llm.Backend) (*turnRuntime, string, string) {
	t.Helper()
	dir := t.TempDir()
	sp := filepath.Join(dir, "session.json")
	op := filepath.Join(dir, "out.jsonl")
	s := &quest.Session{Version: 1, Items: items}
	if err := s.Save(sp); err != nil {
		t.Fatalf("save session: %v", err)
	}
	rt, err := newTurnRuntime(def, opts, s, sp, op, backend)
	if err != nil {
		t.Fatalf("newTurnRuntime: %v", err)
	}
	return rt, sp, op
}
