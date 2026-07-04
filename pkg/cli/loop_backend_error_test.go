//ff:func feature=cli type=command control=sequence level=error
//ff:what TestLoopBackendError — 지속 backend 에러가 이제 loop를 에러로 중단시킴을 단언(구 BUG-002 계약 반전, 결정 2). 생성 에러는 try를 소비하지 않으므로 연속 실패의 종료는 루프 차단기가 담당하고, 운영 장애는 다음 아이템으로 삼키지 않고 전파한다.

package cli

import (
	"testing"

	"github.com/park-jun-woo/reins/pkg/llm"
)

// TestLoopBackendError: a persistent backend error now aborts the loop (the BUG-002
// contract is intentionally reversed, decision 2). Generation errors consume no try, so
// the circuit breaker provides termination and an operational outage propagates rather
// than being swallowed and carried to the next item.
func TestLoopBackendError(t *testing.T) {
	dir := t.TempDir()
	session := dir + "/session.json"
	out := dir + "/out.jsonl"

	backend := llm.CallFunc(func(system, user string) (string, error) {
		return "", errBackend
	})
	opts := Options{Loop: &LoopOptions{LLM: backend}}

	if _, err := newLoopRoot(t, opts, session, out, "scan", "a"); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if _, err := newLoopRoot(t, opts, session, out, "loop"); err == nil {
		t.Fatal("loop = nil, want the persistent backend outage to abort the run")
	}
}
