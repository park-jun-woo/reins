//ff:func feature=cli type=helper control=sequence level=error
//ff:what computeVerdict — 기존 Definition 판정의 순수 계산 반쪽(하위 호환 어댑터의 실체). def.Prepare(s,it,raw,auto)로 short-circuit·gate.Context를 얻어, short가 있으면 그것(OutSkip 등), 없으면 def가 gate.Evaluator면 Evaluate(그래프), 아니면 gate.Evaluate(Rules) 집계를 낸다. Prepare 에러만 error로 반환 — 판정 가능한 결과는 전부 Verdict. Apply/Save/export 없음(기록 반쪽은 recordAttempt가 소유). rt.gateVerdict가 Options.Gate 미설정 시 이 경로를 탄다.

package cli

import (
	"github.com/park-jun-woo/reins/pkg/gate"
	"github.com/park-jun-woo/reins/pkg/quest"
)

// computeVerdict is the pure judgment half of the existing Definition path (the backward-
// compatible adapter's substance): def.Prepare yields a short-circuit verdict and a
// gate.Context; a short verdict wins (e.g. OutSkip), otherwise a gate.Evaluator def uses
// its graph Evaluate, else gate.Evaluate aggregates Rules(). Only a Prepare error returns
// as an error — every judgeable result reduces to a Verdict. There is no Apply/Save/export
// (recordAttempt owns the recording half). rt.gateVerdict takes this path when
// Options.Gate is unset.
func computeVerdict(def gate.Definition, s *quest.Session, it *quest.Item, raw []byte, auto bool) (quest.Verdict, error) {
	gctx, short, err := def.Prepare(s, it, raw, auto)
	if err != nil {
		return quest.Verdict{}, err
	}
	if short != nil {
		return *short, nil
	}
	if ev, ok := def.(gate.Evaluator); ok {
		return ev.Evaluate(gctx), nil
	}
	return gate.Evaluate(def.Rules(), gctx), nil
}
