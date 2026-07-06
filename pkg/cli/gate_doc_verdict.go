//ff:func feature=cli type=helper control=sequence level=error
//ff:what gateDocVerdict — gate.md 문서로 판정하는 gatePred 계산부(computeVerdict와 대칭). def.Prepare(s,it,raw,auto)로 short-circuit·gate.Context를 얻어(Seed/Prepare Go 잔류 — 결정 6), short가 있으면 그것, 없으면 rt.gateDoc.GateVerdict(gateCase, gctx, newSnap(), gateProvider)로 staged 판정한다(요청당 스냅샷·ground provider). Prepare 에러만 error로 반환. rt.gateVerdict가 Options.Gate 설정 시 이 경로를 탄다.

package cli

import (
	"github.com/park-jun-woo/reins/pkg/quest"
)

// gateDocVerdict is gatePred's compute half — judging via the gate.md document
// (symmetric to computeVerdict). def.Prepare yields the short-circuit verdict and the
// gate.Context (Seed/Prepare stay Go — decision 6); a short verdict wins, otherwise
// rt.gateDoc.GateVerdict judges the entry case in staged form with a per-turn snapshot
// and the ground provider. Only a Prepare error returns as an error. rt.gateVerdict takes
// this path when Options.Gate is set.
func (rt *turnRuntime) gateDocVerdict(it *quest.Item, raw []byte, auto bool) (quest.Verdict, error) {
	gctx, short, err := rt.def.Prepare(rt.s, it, raw, auto)
	if err != nil {
		return quest.Verdict{}, err
	}
	if short != nil {
		return *short, nil
	}
	return rt.gateDoc.GateVerdict(rt.gateCase, gctx, rt.newSnap(), rt.gateProvider)
}
