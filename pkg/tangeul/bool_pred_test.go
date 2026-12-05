//ff:func feature=tangeul type=helper control=sequence
//ff:what boolPred — ctx의 bool 키 하나를 읽어 활성 여부로 돌려주는 술어를 만드는 테스트 헬퍼(커피 픽스처 센서용).

package tangeul

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// boolPred builds a predicate that reads a boolean ctx key.
func boolPred(key string) Pred {
	return Pred{Fn: func(ctx toulmin.Context, _ toulmin.Specs) (float64, any) {
		v, _ := ctx.Get(key)
		b, _ := v.(bool)
		if b {
			return 1.0, nil
		}
		return -1.0, nil
	}}
}
