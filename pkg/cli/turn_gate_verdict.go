//ff:func feature=cli type=helper control=sequence level=error
//ff:what gateVerdict — predGatePass의 계산부(판정 경로 선택). ctx의 아이템·제출물을 꺼내, Options.Gate가 배선됐으면(rt.gateDoc != nil) gateDocVerdict(gate.md 문서 판정)로, 아니면 computeVerdict(legacy Evaluator/Rules)로 quest.Verdict를 낸다 — 드라이버·턴 문서는 어느 쪽인지 모른다(같은 심볼 `게이트`.`제출 통과`). 아이템 부재는 계약 위반 에러, Prepare 에러만 계산부에서 전파.

package cli

import (
	"fmt"

	"github.com/park-jun-woo/reins/pkg/quest"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// gateVerdict is predGatePass's compute half, selecting the judgment path: it reads the
// ctx item and submission, then judges via gateDocVerdict (gate.md document) when
// Options.Gate is wired (rt.gateDoc != nil), else via computeVerdict (the legacy
// Evaluator/Rules path). The driver and turn document do not know which — the same symbol
// `게이트`.`제출 통과` binds either. A missing item is a contract-violation error; only a
// Prepare error propagates from the compute half.
func (rt *turnRuntime) gateVerdict(ctx toulmin.Context) (quest.Verdict, error) {
	it := itemOf(ctx)
	if it == nil {
		return quest.Verdict{}, fmt.Errorf("turn: gate reached without an item")
	}
	raw, _ := strOf(ctx, ctxSubmission)
	auto := autoOf(ctx)
	if rt.gateDoc != nil {
		return rt.gateDocVerdict(it, []byte(raw), auto)
	}
	return computeVerdict(rt.def, rt.s, it, []byte(raw), auto)
}
