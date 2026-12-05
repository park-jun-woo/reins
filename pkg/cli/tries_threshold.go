//ff:func feature=cli type=helper control=sequence
//ff:what triesThreshold — specs에서 ConstSpec `최대 시도`의 정수 기준값을 꺼낸다(triesExhausted 술어용). 정의가 없거나 정수가 아니면 quest.MaxTries로 폴백. rt.maxTries()가 rt.doc에서 읽는 값과 같은 문서 정의를 본다.

package cli

import (
	"github.com/park-jun-woo/reins/pkg/quest"
	"github.com/park-jun-woo/reins/pkg/tangeul"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// triesThreshold extracts the integer `최대 시도` threshold from a ConstSpec in specs (for
// the triesExhausted predicate), falling back to quest.MaxTries when the definition is
// absent or non-integer. It reads the same document definition rt.maxTries() reads.
func triesThreshold(specs toulmin.Specs) int {
	sp := specs.Find("최대 시도")
	if cs, ok := sp.(tangeul.ConstSpec); ok {
		if n, ok := cs.Value.(int); ok {
			return n
		}
	}
	return quest.MaxTries
}
