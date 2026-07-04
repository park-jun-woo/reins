//ff:func feature=cli type=helper control=sequence level=error
//ff:what applyVerdict — verdict를 아이템 래칫에 적용하고 영속화하는 공용 꼬리. now=현재시각(UTC RFC3339)·maxTries=quest.MaxTries로 applyVerdictAt에 위임한다(applyVerdictAt는 턴 registry의 recordAttempt가 CtxNow·문서 최대 시도로 직접 부르는 코어). PASS 잠금 권한은 여전히 게이트뿐 — 이 헬퍼는 주어진 verdict를 적용할 뿐이다.

package cli

import (
	"time"

	"github.com/park-jun-woo/reins/pkg/quest"
)

// applyVerdict ratchets a verdict onto an item and persists it, delegating to
// applyVerdictAt with the current UTC time and quest.MaxTries (applyVerdictAt is the core
// the turn registry's recordAttempt calls directly with CtxNow and the document's max
// tries). It does not lock PASS on its own — the caller supplies the verdict, and PASS
// still originates only at the gate.
func applyVerdict(s *quest.Session, it *quest.Item, v quest.Verdict, outPath, sessionPath string) error {
	now := time.Now().UTC().Format(time.RFC3339)
	return applyVerdictAt(s, it, v, now, quest.MaxTries, outPath, sessionPath)
}
