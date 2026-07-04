//ff:type feature=cli type=model
//ff:what GateOptions — 퀘스트 판정을 TANGEUL 게이트 문서(gate.md)로 교체하는 옵트인. nil이면 기존 Definition 판정(Evaluator 또는 Rules 집계)이 computeVerdict로 그대로 쓰인다. Src는 gate.md 원문(소비자 go:embed 권장), Path는 로드 에러 표시용·Src 부재 시 os.ReadFile 대상, Case는 진입 케이스("" ⇒ "제출 통과"), Registry는 게이트 술어 바인딩(RulePred 등록본), Provider는 ground 이름→resolve(nil ⇒ ground 미사용), Resolver는 스냅샷 주입용(nil ⇒ 실네트워크).

package cli

import (
	"github.com/park-jun-woo/reins/pkg/ground"
	"github.com/park-jun-woo/reins/pkg/tangeul"
)

// GateOptions opts a quest into judging with a TANGEUL gate document (gate.md) instead
// of the Definition's own judgment. When nil, the existing Definition judgment (an
// Evaluator graph or a Rules aggregation) is used as-is via computeVerdict.
type GateOptions struct {
	// Src is the gate.md source (consumers should go:embed it to keep a single binary).
	Src []byte
	// Path is the display path for load errors (e.g. "comail/gate.md") and, when Src is
	// nil, the file read at command start so a `.md` edit reflects without a rebuild.
	Path string
	// Case is the entry case name. Empty ⇒ "제출 통과".
	Case string
	// Registry binds the gate predicates (the RulePred registrations).
	Registry *tangeul.Registry
	// Provider resolves a ground name to its value. Nil ⇒ no ground is used.
	Provider tangeul.GroundProvider
	// Resolver injects the snapshot's network seam. Nil ⇒ the real network resolver.
	Resolver ground.Resolver
}
