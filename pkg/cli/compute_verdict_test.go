//ff:func feature=cli type=helper control=sequence level=error
//ff:what TestComputeVerdict — computeVerdict(판정 반쪽)의 전 분기를 고정한다(삭제된 evaluateAndApply 판정 시나리오의 이관). "good"이면 Rules 집계로 PASS, "skip"이면 Prepare short-circuit로 SKIPPED, graphDef+"bad"이면 Evaluator 그래프가 FAIL·RootCause 채움, errDef Prepare 에러는 그대로 전파(verdict 없음). Apply/Save 없음 — 상태 불변(기록은 recordAttempt 몫).

package cli

import (
	"testing"

	"github.com/park-jun-woo/reins/pkg/quest"
)

// TestComputeVerdict pins every branch of computeVerdict, the judgment half migrated from
// the deleted evaluateAndApply tests: a "good" submission aggregates Rules to PASS, "skip"
// short-circuits to SKIPPED via Prepare, graphDef+"bad" fills a FAIL with a RootCause via
// the Evaluator graph, and an errDef Prepare error propagates with no verdict. There is no
// Apply/Save — the item state is unchanged (recording is recordAttempt's job).
func TestComputeVerdict(t *testing.T) {
	newItem := func() (*quest.Session, *quest.Item) {
		s := quest.New()
		it := &quest.Item{Key: "a", State: quest.TODO}
		s.Items = append(s.Items, it)
		return s, it
	}

	t.Run("rules aggregate PASS", func(t *testing.T) {
		s, it := newItem()
		v, err := computeVerdict(stubDef{}, s, it, []byte("good"), false)
		if err != nil {
			t.Fatalf("computeVerdict: %v", err)
		}
		if v.Outcome != quest.OutPass {
			t.Fatalf("outcome = %v, want PASS", v.Outcome)
		}
		if it.State != quest.TODO {
			t.Fatalf("state = %v, want TODO (computeVerdict does not apply)", it.State)
		}
	})

	t.Run("prepare short-circuit SKIP", func(t *testing.T) {
		s, it := newItem()
		v, err := computeVerdict(stubDef{}, s, it, []byte("skip"), false)
		if err != nil {
			t.Fatalf("computeVerdict: %v", err)
		}
		if v.Outcome != quest.OutSkip {
			t.Fatalf("outcome = %v, want SKIPPED short-circuit", v.Outcome)
		}
	})

	t.Run("evaluator graph FAIL carries RootCause", func(t *testing.T) {
		s, it := newItem()
		v, err := computeVerdict(graphDef{}, s, it, []byte("bad"), false)
		if err != nil {
			t.Fatalf("computeVerdict: %v", err)
		}
		if v.Outcome != quest.OutFail {
			t.Fatalf("outcome = %v, want FAIL", v.Outcome)
		}
		if v.RootCause == "" {
			t.Fatalf("graph FAIL verdict missing RootCause: %+v", v)
		}
	})

	t.Run("prepare error propagates", func(t *testing.T) {
		s, it := newItem()
		if _, err := computeVerdict(errDef{prepareErr: true}, s, it, []byte("x"), false); err == nil {
			t.Fatal("computeVerdict = nil error, want Prepare error")
		}
	})
}
