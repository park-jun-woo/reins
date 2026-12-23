//ff:func feature=cli type=helper control=sequence level=error
//ff:what applyVerdict — 현재 시간과 퀘스트의 재시도 한도로 판정을 기록한다.

package cli

import (
	"time"

	"github.com/park-jun-woo/reins/pkg/quest"
)

func applyVerdict(s *quest.Session, it *quest.Item, v quest.Verdict, outPath, sessionPath string) error {
	now := time.Now().UTC().Format(time.RFC3339)
	return applyVerdictAt(s, it, v, now, quest.MaxTries, outPath, sessionPath)
}
