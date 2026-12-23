//ff:func feature=cli type=command control=iteration dimension=1
//ff:what TestEscalatedTransition — "↑ escalating" 1회 출력 트리거의 결정론 검증. 승격 파생값이 마지막 Attempt에서 false→true로 전이한 턴에서만 true이고, 이미 승격된 뒤(직전 시점 true)나 매칭 없음에서는 false임을 표로 고정한다 — 재시작 무중복.

package cli

import (
	"testing"

	"github.com/park-jun-woo/reins/pkg/quest"
)

// TestEscalatedTransition pins the once-only "↑ escalating" trigger: true only on the
// turn where the Log-derived escalation flips false→true at the last Attempt, and false
// once already escalated or when no EscalateOn RootCause appears.
func TestEscalatedTransition(t *testing.T) {
	escalateOn := escalateRootCauses([]string{"not-bad"})
	att := func(rc string) quest.Attempt { return quest.Attempt{Outcome: "FAIL", RootCause: rc} }
	genErr := quest.Attempt{Kind: quest.KindGenerateError, Outcome: "FAIL", RootCause: "backend-error"}

	cases := []struct {
		name string
		log  []quest.Attempt
		want bool
	}{
		{"empty", nil, false},
		{"no match", []quest.Attempt{att("fmt")}, false},
		{"flips at last", []quest.Attempt{att("not-bad")}, true},
		{"flips after a non-escalating FAIL", []quest.Attempt{att("fmt"), att("not-bad")}, true},
		{"already escalated before last", []quest.Attempt{att("not-bad"), att("fmt")}, false},
		{"already escalated, trailing generate-error", []quest.Attempt{att("not-bad"), genErr}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			it := &quest.Item{Key: "a", Log: c.log}
			if got := escalatedTransition(it, escalateOn); got != c.want {
				t.Fatalf("escalatedTransition = %v, want %v", got, c.want)
			}
		})
	}
}
