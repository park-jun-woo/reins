//ff:func feature=tangeul type=helper control=sequence
//ff:what Doc.EvaluateCase — 케이스 하나를 Evaluate 모드로 판독한다(순수, 부수효과 없음). Trace 옵션을 켜 결과에 워런트별 TraceEntry(Name/Role/Activated/Excluded/Level)를 실어 골든 트레이스 검증을 가능케 한다 — Verdict는 Trace 유무와 무관하게 동일.

package tangeul

import (
	"fmt"

	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// EvaluateCase reads a single case in Evaluate mode (pure, no side effects). It
// enables the Trace option so each result carries its warrant TraceEntry
// (Name/Role/Activated/Excluded/Level) for golden-trace verification — Verdicts
// are identical with or without Trace.
func (d *Doc) EvaluateCase(name string, ctx toulmin.Context) ([]toulmin.EvalResult, error) {
	rt, ok := d.cases[name]
	if !ok {
		return nil, fmt.Errorf("tangeul: unknown case %q", name)
	}
	return rt.g.Evaluate(ctx, toulmin.EvalOption{Trace: true})
}
