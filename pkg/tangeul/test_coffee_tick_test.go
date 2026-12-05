//ff:func feature=tangeul type=helper control=iteration dimension=1
//ff:what TestCoffeeTickIdempotency — 커피 픽스처에서 같은 ctx로 RunCase를 3회 반복해 `한 번만` 액션(placeCup/pourWater/extractShot/serve)이 1회만, 무가드 액션(CoffeeStatus)이 3회 발화함을 고정한다. once 마크가 같은 ctx에 영속돼 틱 재실행에서 중복 발화를 막는다.

package tangeul

import (
	"testing"

	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

func TestCoffeeTickIdempotency(t *testing.T) {
	d, c := loadCoffee(t)
	ctx := toulmin.NewContext()
	for _, k := range []string{"ordered", "cupPlaced", "waterPoured", "complete"} {
		ctx.Set(k, true)
	}
	ctx.Set("noCup", false)
	ctx.Set("tempLow", false)

	for i := 0; i < 3; i++ {
		if err := d.RunCase("컵 놓기 가능", ctx); err != nil {
			t.Fatalf("tick %d: %v", i, err)
		}
	}

	if c.placeCup != 1 || c.pourWater != 1 || c.extractShot != 1 || c.serve != 1 {
		t.Fatalf("once-guarded actions not idempotent across 3 ticks: %+v", *c)
	}
	if c.coffeeStatus != 3 {
		t.Fatalf("unguarded CoffeeStatus fired %d times, want 3", c.coffeeStatus)
	}
}
