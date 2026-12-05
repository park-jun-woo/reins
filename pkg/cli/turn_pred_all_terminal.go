//ff:func feature=cli type=helper control=sequence
//ff:what predAllTerminal — 턴 registry의 `래칫`.`allTerminal` 술어(결정 4). 세션에 TODO 아이템이 하나도 없으면(s.NextTODO()==nil) 활성 — 퀘스트 완료 케이스의 종료 조건이다. 세션은 술어가 읽는 환경이라 "남은 할 일" ctx 입력 표면 없이 정직하게 판독한다.

package cli

import (
	"github.com/park-jun-woo/reins/pkg/tangeul"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// predAllTerminal is the turn registry's `래칫`.`allTerminal` predicate (decision 4):
// active when the session has no TODO item left (s.NextTODO() == nil) — the 퀘스트 완료
// case's termination condition. The session is the environment the predicate reads, so it
// judges honestly without any "remaining work" ctx input surface.
func (rt *turnRuntime) predAllTerminal() tangeul.Pred {
	return tangeul.Pred{
		Fn: func(_ toulmin.Context, _ toulmin.Specs) (float64, any) {
			if rt.s.NextTODO() == nil {
				return 1.0, nil
			}
			return -1.0, nil
		},
	}
}
