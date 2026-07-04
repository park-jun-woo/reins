//ff:func feature=cli type=command control=sequence level=error
//ff:what TestTurnNextComposeIdentity — 조립 동일성 골든. 직전 FAIL을 담은 아이템에서 runTurnNext가 출력하는 프롬프트가 composeFromLog 직접 호출 결과와 바이트 동일함을(같은 Log 상태) 고정한다 — README §2 결정론 기준의 문서 경로 검증. 자동 구동 비활성이라 백엔드는 호출되지 않고 프롬프트만 나온다.

package cli

import (
	"bytes"
	"testing"

	"github.com/park-jun-woo/reins/pkg/quest"
)

// TestTurnNextComposeIdentity pins the compose-identity golden: for an item carrying a prior
// FAIL, runTurnNext's printed prompt is byte-identical to composeFromLog called directly
// (same Log state) — the document-path check of README §2's determinism criterion.
func TestTurnNextComposeIdentity(t *testing.T) {
	it := &quest.Item{Key: "k", State: quest.TODO, Tries: 1, Log: []quest.Attempt{{
		Try: 1, Outcome: "FAIL", RootCause: "not-bad",
		Facts: []quest.Fact{{Rule: "not-bad", Where: "body", Expected: "good", Actual: "bad"}},
	}}}
	rt, _, _ := newTurnRT(t, stubDef{}, nil, []*quest.Item{it}, nil)
	_, want, err := composeFromLog(rt.def, rt.opts, rt.s, it)
	if err != nil {
		t.Fatalf("composeFromLog: %v", err)
	}
	var out bytes.Buffer
	if err := runTurnNext(rt, &out); err != nil {
		t.Fatalf("runTurnNext: %v", err)
	}
	if out.String() != want+"\n" {
		t.Fatalf("runTurnNext prompt = %q, want composeFromLog %q + newline", out.String(), want)
	}
}
