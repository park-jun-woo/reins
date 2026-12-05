//ff:func feature=cli type=helper control=sequence
//ff:what itemOf — ctx의 아이템(CtxItem)을 *quest.Item으로 꺼낸다. 부재·타입 불일치는 nil. 캐스케이드 진행(run 간선)이 아이템 존재를 보장하는 액션들이 공유하는 조회다.

package cli

import (
	"github.com/park-jun-woo/reins/pkg/quest"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// itemOf extracts the ctx item under ctxItem as a *quest.Item, or nil when absent or
// mistyped. It is the shared lookup for actions whose cascade position guarantees the item
// is present.
func itemOf(ctx toulmin.Context) *quest.Item {
	v, ok := ctx.Get(ctxItem)
	if !ok {
		return nil
	}
	it, _ := v.(*quest.Item)
	return it
}
