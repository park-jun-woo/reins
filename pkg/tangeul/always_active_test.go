//ff:func feature=tangeul type=helper control=iteration dimension=1
//ff:what TestAlwaysActive — 항진 워런트 alwaysActive가 어떤 ctx/specs에서도 (true, nil)을 내는지 검증한다.

package tangeul

import (
	"testing"

	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// TestAlwaysActive: the tautology warrant returns (true, nil) for any ctx/specs.
func TestAlwaysActive(t *testing.T) {
	cases := []toulmin.Context{
		nil,
		toulmin.NewContext(),
	}
	for i, ctx := range cases {
		ok, ev := alwaysActive(ctx, nil)
		if ok != 1.0 || ev != nil {
			t.Fatalf("case %d: got (%v,%v) want (true,nil)", i, ok, ev)
		}
	}
}
