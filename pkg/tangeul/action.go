//ff:type feature=tangeul type=model
//ff:what ActionFunc — do/undo 액션 시그니처. 부수효과를 내고 에러를 반환한다. 에러는 Run 중단→보상(tangl.Compensate) 경로를 탄다.

package tangeul

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// ActionFunc is a do/undo action. It performs a side effect and returns an
// error; on error the enclosing Run aborts and takes the compensation
// (tangl.Compensate) path.
type ActionFunc func(ctx toulmin.Context) error
