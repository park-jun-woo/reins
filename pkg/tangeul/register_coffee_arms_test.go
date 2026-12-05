//ff:func feature=tangeul type=helper control=iteration dimension=1
//ff:what registerCoffeeArms — 커피 픽스처 팔 액션 4종을 registry에 등록하는 테스트 헬퍼. 각 액션은 coffeeCounts의 대응 카운터를 올린다(틱 멱등성 계수, loadCoffee에서 추출).

package tangeul

import (
	"testing"

	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// registerCoffeeArms registers the coffee fixture's arm actions; each one
// increments its coffeeCounts counter so tick idempotency can be measured
// (extracted from loadCoffee).
func registerCoffeeArms(t *testing.T, reg *Registry, c *coffeeCounts) {
	t.Helper()
	arms := map[string]*int{
		"placeCup":    &c.placeCup,
		"pourWater":   &c.pourWater,
		"extractShot": &c.extractShot,
		"serve":       &c.serve,
	}
	for name, ctr := range arms {
		ctr := ctr
		if err := reg.RegisterAction("팔", name, func(_ toulmin.Context) error { *ctr++; return nil }); err != nil {
			t.Fatal(err)
		}
	}
}
