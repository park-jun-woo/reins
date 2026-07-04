//ff:func feature=cli type=helper control=sequence level=error
//ff:what handleTickError — RunCase 에러를 처리한다. *GenerateError면(생성 실패) backendErrorVerdict로 applyGenerateErrorAt(기록·try 불소비)하고 렌더한 뒤 차단기 계수(결정 2). 그 외(영속화·엔진)는 그대로 전파(fail-fast). 영속화 실패만 fatal이고 생성 에러 자체는 기록된다.

package cli

import (
	"errors"
	"io"

	"github.com/park-jun-woo/reins/pkg/quest"
)

// handleTickError handles a RunCase error. A *GenerateError (generation failure) is recorded
// via backendErrorVerdict + applyGenerateErrorAt (consuming no try), rendered, and counted on
// the breaker (decision 2). Any other error (persistence/engine) propagates (fail-fast): only
// a persistence failure is fatal, while the generation error itself is recorded.
func (rt *turnRuntime) handleTickError(it *quest.Item, err error, consec *int, out io.Writer) error {
	var ge *GenerateError
	if !errors.As(err, &ge) {
		return err
	}
	v := backendErrorVerdict(ge.Unwrap())
	if aerr := applyGenerateErrorAt(rt.s, it, v, rt.outPath, rt.sessionPath); aerr != nil {
		return aerr
	}
	renderVerdict(out, it.Key, it, v)
	return rt.breakerCount(it, "generation failure", ge.Unwrap(), consec)
}
