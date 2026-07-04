//ff:func feature=cli type=helper control=sequence level=error
//ff:what newTurnRuntimeSrc — 주어진 문서 소스로 턴 런타임을 조립한다. ① rt 껍데기 생성(doc 미설정) → ② buildTurnRegistry(rt)로 술어·액션 클로저(rt 캡처) 등록 → ③ tangeul.Load로 소스를 전량 검사·조립 → ④ rt.doc 채움. 클로저가 rt.doc을 호출 시점에 읽으므로 등록-후-Load 순환이 lazy 참조로 풀린다. Load 실패(문서/registry 드리프트·미등록 심볼)는 그대로 전파.

package cli

import (
	"github.com/park-jun-woo/reins/pkg/gate"
	"github.com/park-jun-woo/reins/pkg/llm"
	"github.com/park-jun-woo/reins/pkg/quest"
	"github.com/park-jun-woo/reins/pkg/tangeul"
)

// newTurnRuntimeSrc assembles a turn runtime from the given document source: ① build the
// rt shell (doc unset), ② register the predicate/action closures that capture rt via
// buildTurnRegistry, ③ tangeul.Load whole-checks and assembles the source, ④ fill rt.doc.
// Because the closures read rt.doc at call time, the assemble-then-Load cycle resolves as a
// lazy reference. A Load failure (document/registry drift, an unregistered symbol) propagates.
func newTurnRuntimeSrc(src []byte, def gate.Definition, opts *LoopOptions, s *quest.Session, sessionPath, outPath string, backend llm.Backend) (*turnRuntime, error) {
	rt := &turnRuntime{def: def, opts: opts, s: s, sessionPath: sessionPath, outPath: outPath, backend: backend}
	reg, err := buildTurnRegistry(rt)
	if err != nil {
		return nil, err
	}
	doc, err := tangeul.Load(src, "turn.md", reg)
	if err != nil {
		return nil, err
	}
	rt.doc = doc
	return rt, nil
}
