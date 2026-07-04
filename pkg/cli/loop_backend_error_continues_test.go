//ff:func feature=cli type=command control=sequence level=error
//ff:what TestLoopBackendErrorAborts — 구 BUG-002 계약의 의도적 반전(스펙 Breaking Change 절). 1번 아이템 backend가 지속 에러면 그 운영 장애가 loop를 에러로 중단시키고(LLM 과금 공회전 방지), 1번은 TODO·Tries 0으로 남으며 2번 아이템은 처리조차 되지 않음을 loop 명령 끝까지로 단언.

package cli

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/reins/pkg/llm"
	"github.com/park-jun-woo/reins/pkg/quest"
)

// TestLoopBackendErrorAborts: the try-non-consumption reversal (decision 2) flips the
// old BUG-002 contract. With two TODO items, item "a"'s backend always errors. That
// persistent operational outage now aborts the run — the loop returns an error rather
// than spinning up paid LLM calls forever — leaving "a" TODO with Tries 0 and never
// reaching item "b". The backend keys off the rendered prompt (stubDef renders
// "render:<key>").
func TestLoopBackendErrorAborts(t *testing.T) {
	dir := t.TempDir()
	session := dir + "/session.json"
	out := dir + "/out.jsonl"

	backend := llm.CallFunc(func(system, user string) (string, error) {
		if strings.Contains(user, "render:a") {
			return "", errBackend // item "a" generation always fails
		}
		return "good", nil
	})
	opts := Options{Loop: &LoopOptions{LLM: backend}}

	if _, err := newLoopRoot(t, opts, session, out, "scan", "a", "b"); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if _, err := newLoopRoot(t, opts, session, out, "loop"); err == nil {
		t.Fatal("loop = nil, want the persistent generation outage on 'a' to abort the run")
	}

	s, err := loadSession(session)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	a, err := s.Find("a")
	if err != nil {
		t.Fatalf("find a: %v", err)
	}
	if a.State != quest.TODO || a.Tries != 0 {
		t.Fatalf("item a = %+v, want TODO with Tries 0 (outage consumes no try, no DONE lock)", a)
	}
	b, err := s.Find("b")
	if err != nil {
		t.Fatalf("find b: %v", err)
	}
	if b.State != quest.TODO || len(b.Log) != 0 {
		t.Fatalf("item b = %+v, want untouched TODO (the abort on 'a' stops the run before 'b')", b)
	}
}
