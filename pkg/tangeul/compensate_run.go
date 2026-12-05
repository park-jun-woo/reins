//ff:func feature=tangeul type=helper control=sequence level=error
//ff:what compensateRun — 케이스 실행 실패 시 보상 스택을 LIFO로 발화하고 원인 에러를 반환한다. 보상 자체가 실패하면 tangl.Review로 승급해 반환(Doc.Run의 에러 경로 추출).

package tangeul

import (
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
	"github.com/park-jun-woo/toulmin/pkg/tangl"
)

// compensateRun handles a failed case run: it fires the compensation stack
// (LIFO) and returns the original error; a failed compensation escalates to
// tangl.Review. Extracted from Doc.Run's error path.
func compensateRun(ctx toulmin.Context, err error) error {
	if cerr := tangl.Compensate(ctx); cerr != nil {
		return tangl.Review(ctx, err, cerr)
	}
	return err
}
