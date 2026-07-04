//ff:func feature=cli type=helper control=iteration dimension=1
//ff:what maxTries — 문서 정의 `최대 시도`를 호출 시점에 rt.doc에서 읽는다(래칫 액션의 기준 조달). 정의가 없거나 정수가 아니면 quest.MaxTries로 폴백. triesExhausted 술어가 같은 값을 ConstSpec으로 받으므로 기준의 SSOT는 문서 하나다 — 문서의 3을 5로 고치면 소진 판정과 DONE 잠금 기준이 함께 바뀐다.

package cli

import (
	"strconv"

	"github.com/park-jun-woo/reins/pkg/quest"
)

// maxTries reads the `최대 시도` definition from rt.doc at call time (the ratchet actions'
// threshold source). It falls back to quest.MaxTries when the definition is absent or
// non-integer. The triesExhausted predicate receives the same value as a ConstSpec, so the
// single source of truth is the document: editing its 3 to 5 shifts both the exhaustion
// judgment and the DONE lock threshold together.
func (rt *turnRuntime) maxTries() int {
	for _, d := range rt.doc.AST.Defs {
		if d.Name != "최대 시도" {
			continue
		}
		if n, err := strconv.Atoi(d.Value); err == nil {
			return n
		}
	}
	return quest.MaxTries
}
