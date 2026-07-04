//ff:type feature=cli type=model
//ff:what turnRuntime — 한 명령 실행분의 턴 실행 문맥. doc(내장 turn.md의 조립본), def(도메인 게이트 계약), opts(루프 설정, nil 허용), s(로드된 세션), sessionPath/outPath(영속 경로), backend(L0 생성자), 그리고 gate.md 판정 옵트인 필드(gateDoc/gateCase/gateProvider/newSnap — wireGate가 Options.Gate에서 채움, 미설정이면 legacy computeVerdict). 래칫 액션·게이트 술어 클로저가 이 구조체를 캡처해 세션·경로·백엔드·문서 정의(최대 시도)·게이트 문서를 호출 시점에 읽는다 — registry 조립 후 Load 순서가 만드는 순환을 lazy 참조로 해소한다.

package cli

import (
	"github.com/park-jun-woo/reins/pkg/gate"
	"github.com/park-jun-woo/reins/pkg/ground"
	"github.com/park-jun-woo/reins/pkg/llm"
	"github.com/park-jun-woo/reins/pkg/quest"
	"github.com/park-jun-woo/reins/pkg/tangeul"
)

// turnRuntime is one command invocation's turn-execution context: the assembled turn
// document, the domain gate contract, the (optional) loop options, the loaded session,
// the persistence paths, and the L0 generator backend. The ratchet actions and the gate
// predicate capture this struct so they read the session, paths, backend, and the
// document's `최대 시도` definition at call time — a lazy reference dissolving the cycle
// created by "assemble the registry, then Load the document".
type turnRuntime struct {
	doc         *tangeul.Doc
	def         gate.Definition
	opts        *LoopOptions
	s           *quest.Session
	sessionPath string
	outPath     string
	backend     llm.Backend

	// Gate-document judgment (wireGate sets these when Options.Gate != nil; all zero
	// ⇒ the legacy computeVerdict path). gateDoc is the loaded gate.md, gateCase its
	// entry case, gateProvider the ground resolver, newSnap the per-turn snapshot
	// factory (ground.NewSnapshot(Resolver)) — Phase002's per-request snapshot supply.
	gateDoc      *tangeul.Doc
	gateCase     string
	gateProvider tangeul.GroundProvider
	newSnap      func() *ground.Snapshot
}
