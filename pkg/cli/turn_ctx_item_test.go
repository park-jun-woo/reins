//ff:func feature=cli type=helper control=sequence
//ff:what TestItemOf — ctx 아이템 조회 삼분기(부재→nil, 타입 불일치→nil, 정상→*quest.Item)를 고정한다.

package cli

import (
	"testing"

	"github.com/park-jun-woo/reins/pkg/quest"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// TestItemOf pins the shared ctx-item lookup: absent key and a mistyped value both
// yield nil, a stored *quest.Item comes back as-is.
func TestItemOf(t *testing.T) {
	if got := itemOf(toulmin.NewContext()); got != nil {
		t.Fatalf("itemOf(empty) = %v, want nil", got)
	}
	mistyped := toulmin.NewContext()
	mistyped.Set(ctxItem, "not an item")
	if got := itemOf(mistyped); got != nil {
		t.Fatalf("itemOf(mistyped) = %v, want nil", got)
	}
	it := &quest.Item{Key: "k", State: quest.TODO}
	ctx := toulmin.NewContext()
	ctx.Set(ctxItem, it)
	if got := itemOf(ctx); got != it {
		t.Fatalf("itemOf(ctx) = %v, want the stored item", got)
	}
}
