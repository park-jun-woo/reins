//ff:func feature=cli type=helper control=sequence level=error
//ff:what checkRecordEquiv — 한 Outcome에 대해 turn 경로와 quest.Apply 단독의 최종 Item이 바이트 동일한지 대조한다(TestTurnRecordEquivalence의 케이스 본체). fakeDef{short}로 verdict를 CtxVerdict에 주입해 runTurnSubmit을 돌리고, quest.Apply(itB, v, turn이 스탬프한 CollectedAt)와 비교한다. Emitted(export 래칫·부수효과)는 정렬해 State/Tries/Verdict/Reason/CollectedAt/Log만 대조한다.

package cli

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/park-jun-woo/reins/pkg/quest"
)

// checkRecordEquiv compares one outcome's turn-path Item to quest.Apply alone (the case body
// of TestTurnRecordEquivalence): fakeDef injects the verdict via short, runTurnSubmit drives
// the turn path, and quest.Apply reuses the turn-stamped CollectedAt. Emitted (an export
// side-effect) is aligned so only the golden's ratchet fields are compared.
func checkRecordEquiv(t *testing.T, o quest.Outcome) {
	t.Helper()
	v := quest.Verdict{Outcome: o, RootCause: "r", Facts: []quest.Fact{{Rule: "r", Where: "w", Expected: "e", Actual: "a"}}}
	itA := &quest.Item{Key: "k", State: quest.TODO}
	rt, _, _ := newTurnRT(t, fakeDef{short: &v}, nil, []*quest.Item{itA}, nil)
	var out bytes.Buffer
	if err := runTurnSubmit(rt, "k", []byte("payload"), &out); err != nil {
		t.Fatalf("%s: runTurnSubmit: %v", o, err)
	}
	itB := &quest.Item{Key: "k", State: quest.TODO}
	quest.Apply(itB, v, itA.CollectedAt)
	itB.Emitted = itA.Emitted
	ja, _ := json.Marshal(itA)
	jb, _ := json.Marshal(itB)
	if string(ja) != string(jb) {
		t.Fatalf("%s: turn=%s apply=%s, want byte-identical", o, ja, jb)
	}
}
