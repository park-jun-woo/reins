//ff:func feature=cli type=helper control=sequence
//ff:what fakeDef.Prepare — prepErr가 설정돼 있으면 그 에러를 돌려(판정 불발), 아니면 raw를 Submission으로 담은 Context와 short(설정 시 그 verdict)를 돌려준다.

package cli

import (
	"github.com/park-jun-woo/reins/pkg/gate"
	"github.com/park-jun-woo/reins/pkg/quest"
)

func (d fakeDef) Prepare(_ *quest.Session, it *quest.Item, raw []byte, _ bool) (gate.Context, *quest.Verdict, error) {
	if d.prepErr != nil {
		return gate.Context{}, nil, d.prepErr
	}
	return gate.Context{Item: it, Submission: string(raw)}, d.short, nil
}
