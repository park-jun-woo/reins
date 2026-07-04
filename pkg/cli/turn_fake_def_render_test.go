//ff:func feature=cli type=helper control=sequence
//ff:what fakeDef.Render — "render:<key>"를 돌려주고, renders 카운터가 설정돼 있으면 호출을 계수한다(틱 멱등성 측정용).

package cli

import "github.com/park-jun-woo/reins/pkg/quest"

func (d fakeDef) Render(_ *quest.Session, it *quest.Item) (string, error) {
	if d.renders != nil {
		*d.renders++
	}
	return "render:" + it.Key, nil
}
