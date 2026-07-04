//ff:func feature=cli type=helper control=sequence level=error
//ff:what newTurnRuntime — 내장 turn.md로 턴 런타임을 조립한다. newTurnRuntimeSrc에 turnMD를 넘겨 위임할 뿐 — 정상 명령 경로의 진입점이고, 재정렬 변형 등 커스텀 문서는 테스트가 newTurnRuntimeSrc를 직접 부른다.

package cli

import (
	"github.com/park-jun-woo/reins/pkg/gate"
	"github.com/park-jun-woo/reins/pkg/llm"
	"github.com/park-jun-woo/reins/pkg/quest"
)

// newTurnRuntime assembles a turn runtime from the embedded turn.md. It just delegates to
// newTurnRuntimeSrc with turnMD — the entry point for the normal command path; tests that
// need a custom document (e.g. the reordered-rules variant) call newTurnRuntimeSrc directly.
func newTurnRuntime(def gate.Definition, opts *LoopOptions, s *quest.Session, sessionPath, outPath string, backend llm.Backend) (*turnRuntime, error) {
	return newTurnRuntimeSrc(turnMD, def, opts, s, sessionPath, outPath, backend)
}
