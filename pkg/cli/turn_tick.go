//ff:func feature=cli type=command control=iteration dimension=1 level=error
//ff:what runTurnLoop — tangl:내부 틱 실행기. `퀘스트 완료`가 활성일 때까지(questComplete) NextTODO 아이템으로 자동 틱을 연속 실행한다(대기 없음, 틱 1회 = 턴 1회). --max-items는 TODO를 떠난 아이템 수로 계수. 같은 아이템 연속 생성 실패·판정 불발 M회면 runTurnTick이 에러로 중단(§5 루프 차단기) — 아이템 바뀌면 연속 카운터 리셋.

package cli

import (
	"fmt"
	"io"

	"github.com/park-jun-woo/reins/pkg/quest"
)

// runTurnLoop is the tangl:Internal tick runner: until 퀘스트 완료 is active (questComplete)
// it runs auto ticks over NextTODO items back-to-back (no wait; one tick = one turn). It
// counts items that left TODO for --max-items and resets the consecutive-failure counter
// when the item changes. M consecutive generation failures or judgment misses on one item
// abort via runTurnTick (§5 circuit breaker).
func runTurnLoop(rt *turnRuntime, maxItems int, out io.Writer) error {
	consec, lastKey, itemsLeft := 0, "", 0
	for {
		done, err := rt.questComplete()
		if err != nil {
			return err
		}
		it := rt.s.NextTODO()
		if done || it == nil {
			break
		}
		if maxItems > 0 && itemsLeft >= maxItems {
			break
		}
		if it.Key != lastKey {
			consec, lastKey = 0, it.Key
		}
		prev := it.State
		if err := rt.runTurnTick(it, &consec, out); err != nil {
			return err
		}
		if prev == quest.TODO && it.State != quest.TODO {
			itemsLeft++
		}
	}
	fmt.Fprintf(out, "loop: processed %d item(s)\n", itemsLeft)
	return nil
}
