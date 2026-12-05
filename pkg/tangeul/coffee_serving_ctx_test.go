//ff:func feature=tangeul type=helper control=sequence
//ff:what coffeeServingCtx — `서빙 가능` 진리표의 한 조합(complete, tempLow)을 실은 새 Context를 만드는 테스트 헬퍼. 호출마다 새 ctx라 런타임/참조 평가가 서로 오염되지 않는다.

package tangeul

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// coffeeServingCtx builds a fresh Context carrying one (complete, tempLow)
// truth-table combination, so runtime and reference evaluations never share
// state.
func coffeeServingCtx(complete, low bool) toulmin.Context {
	ctx := toulmin.NewContext()
	ctx.Set("complete", complete)
	ctx.Set("tempLow", low)
	return ctx
}
