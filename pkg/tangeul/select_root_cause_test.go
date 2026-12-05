//ff:func feature=tangeul type=helper control=sequence
//ff:what TestSelectRootCause — 결정타 선택 전 분기 고정: 잔존 없음→zero, 잔존 Fail 중 배제 도달수 최대가 결정타(비-Fail 건너뜀·첫 Fail 채택 후 더 큰 reach로 교체), Fail 없으면(REVIEW) 첫 잔존, 결정타 외 전부 siblings.

package tangeul

import (
	"testing"

	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// TestSelectRootCause: empty remaining returns zero; among remaining Fails the
// greatest supersede reach wins (non-Fail skipped, the first Fail is adopted
// then replaced by a larger reach); with no Fail the first remaining is the
// root; everything else becomes a sibling.
func TestSelectRootCause(t *testing.T) {
	mk := func(name string, lvl toulmin.Level) remainingEntry {
		return remainingEntry{bind: NodeBind{Name: name, ID: name}, entry: toulmin.TraceEntry{Level: lvl}}
	}
	rt := &caseRT{reach: map[string]int{"강": 5}}

	root, sibs := selectRootCause(rt, nil)
	if root.bind.ID != "" || sibs != nil {
		t.Fatalf("empty: (%+v, %v), want zero root and nil siblings", root, sibs)
	}

	root, sibs = selectRootCause(rt, []remainingEntry{
		mk("검토", toulmin.Review), mk("약", toulmin.Fail), mk("강", toulmin.Fail),
	})
	if root.bind.ID != "강" {
		t.Fatalf("mixed: root = %q, want 강 (greatest reach Fail)", root.bind.ID)
	}
	if len(sibs) != 2 || sibs[0].bind.ID != "검토" || sibs[1].bind.ID != "약" {
		t.Fatalf("mixed: siblings = %+v, want [검토 약]", sibs)
	}

	root, sibs = selectRootCause(rt, []remainingEntry{mk("검토", toulmin.Review)})
	if root.bind.ID != "검토" || sibs != nil {
		t.Fatalf("review only: (%q, %v), want first remaining and nil siblings", root.bind.ID, sibs)
	}
}
