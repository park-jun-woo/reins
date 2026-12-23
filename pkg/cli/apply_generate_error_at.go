//ff:func feature=cli type=helper control=sequence level=error
//ff:what applyGenerateErrorAt — 생성 에러 verdict를 아이템 래칫에 기록하고 영속화하는 헬퍼. quest.ApplyGenerateError(Kind 스탬프·Tries 불변)→s.Save→newJSONLSink→exportAndSave. try를 소비하지 않으므로 아이템은 TODO로 남는다 — 연속 실패의 종료는 루프 차단기가 담당(결정 2). Phase004(틱 실행기)가 인계.

package cli

import (
	"time"

	"github.com/park-jun-woo/reins/pkg/quest"
)

// applyGenerateErrorAt records a generation-error verdict on an item and persists it:
// quest.ApplyGenerateError (stamps Kind, leaves Tries unchanged) → Save → exportAndSave.
// It consumes no try, so the item stays TODO — termination for persistent generation
// failure is the loop circuit breaker's job (decision 2). It mirrors applyVerdict on the
// generation-error path and is the seam Phase004's tick runner inherits. A persistence
// failure still propagates (fatal), even though the generation error itself is recorded.
func applyGenerateErrorAt(s *quest.Session, it *quest.Item, v quest.Verdict, outPath, sessionPath string) error {
	now := time.Now().UTC().Format(time.RFC3339)
	quest.ApplyGenerateError(it, v, now)
	if err := s.Save(sessionPath); err != nil {
		return err
	}
	sink, err := newJSONLSink(outPath)
	if err != nil {
		return err
	}
	if _, err := exportAndSave(s, sink, sessionPath); err != nil {
		return err
	}
	return nil
}
