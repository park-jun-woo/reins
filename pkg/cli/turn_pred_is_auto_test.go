//ff:func feature=cli type=helper control=sequence
//ff:what TestPredIsAuto — isAuto 술어(CtxAuto 부재→비활성, 비불리언→비활성, true→활성)를 고정한다.

package cli

import (
	"testing"

	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// TestPredIsAuto pins the isAuto predicate (decision 5): an unset CtxAuto (manual)
// and a mistyped value stay inactive, a true flag activates automatic driving.
func TestPredIsAuto(t *testing.T) {
	fn := predIsAuto().Fn
	if on, _ := fn(toulmin.NewContext(), nil); on != -1.0 {
		t.Fatal("isAuto(absent) = true, want false")
	}
	mistyped := toulmin.NewContext()
	mistyped.Set(ctxAuto, "yes")
	if on, _ := fn(mistyped, nil); on != -1.0 {
		t.Fatal("isAuto(mistyped) = true, want false")
	}
	auto := toulmin.NewContext()
	auto.Set(ctxAuto, true)
	if on, _ := fn(auto, nil); on != 1.0 {
		t.Fatal("isAuto(true) = false, want true")
	}
}
