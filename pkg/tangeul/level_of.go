//ff:func feature=tangeul type=helper control=selection
//ff:what levelOf — gen/level_arg.go의 런타임 대응. ast.Level을 toulmin.Level로 매핑한다: LevelFail→toulmin.Fail, LevelReview→toulmin.Review, 그 외→toulmin.Unset. 수치 정렬은 같지만 명시 매핑으로 툴체인 타입 분리를 지킨다.

package tangeul

import (
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
	"github.com/park-jun-woo/toulmin/pkg/tangl/ast"
)

// levelOf maps an ast.Level to a toulmin.Level (the runtime counterpart of
// gen/level_arg.go): LevelFail→Fail, LevelReview→Review, otherwise Unset. The
// numeric ordering matches, but the explicit mapping keeps the tool-chain types
// distinct.
func levelOf(l ast.Level) toulmin.Level {
	switch l {
	case ast.LevelFail:
		return toulmin.Fail
	case ast.LevelReview:
		return toulmin.Review
	default:
		return toulmin.Unset
	}
}
