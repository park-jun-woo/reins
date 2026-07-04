//ff:func feature=quest type=helper control=iteration dimension=1
//ff:what TestApplyN — ApplyN의 두 계약을 고정한다. ① Apply 위임 회귀: 다섯 Outcome 전부에 대해 ApplyN(…, MaxTries)의 최종 Item이 Apply와 JSON 바이트 동일. ② maxTries 인자 실효: maxTries=1이면 첫 FAIL에서 DONE 잠금, maxTries=5면 세 번째 FAIL에도 TODO 유지 — 기준값이 파라미터로 흐름을 바꾼다.

package quest

import (
	"encoding/json"
	"testing"
)

// TestApplyN pins ApplyN's two contracts: ① Apply delegation regression (byte-identical
// Items across the five outcomes) and ② the maxTries parameter actually shifting the DONE
// lock threshold.
func TestApplyN(t *testing.T) {
	outcomes := []Outcome{OutPass, OutReview, OutFail, OutSkip, OutBlock}
	for _, o := range outcomes {
		v := Verdict{Outcome: o, RootCause: "r", Facts: []Fact{{Rule: "r", Where: "w"}}}
		a := &Item{Key: "x", State: TODO}
		b := &Item{Key: "x", State: TODO}
		Apply(a, v, "now")
		ApplyN(b, v, "now", MaxTries)
		ja, _ := json.Marshal(a)
		jb, _ := json.Marshal(b)
		if string(ja) != string(jb) {
			t.Fatalf("%s: Apply=%s ApplyN=%s, want byte-identical", o, ja, jb)
		}
	}

	one := &Item{Key: "x", State: TODO}
	ApplyN(one, Verdict{Outcome: OutFail}, "now", 1)
	if one.State != DONE {
		t.Fatalf("maxTries=1 first FAIL: state=%s, want DONE", one.State)
	}

	five := &Item{Key: "x", State: TODO}
	for i := 0; i < 3; i++ {
		ApplyN(five, Verdict{Outcome: OutFail}, "now", 5)
	}
	if five.State != TODO || five.Tries != 3 {
		t.Fatalf("maxTries=5 after 3 FAILs: state=%s tries=%d, want TODO/3", five.State, five.Tries)
	}
}
