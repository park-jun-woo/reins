//ff:func feature=cli type=helper control=sequence level=error
//ff:what applyVerdictAt — verdict를 래칫에 적용·영속화하는 코어(now·maxTries 인자화). quest.ApplyN(it, v, now, maxTries)→s.Save→newJSONLSink→exportAndSave(Export 실패여도 Save로 Emitted 래칫 보존). 턴 registry의 recordAttempt 액션이 CtxNow와 문서 정의 최대 시도로 이걸 호출해 quest.Apply와 바이트 동일한 Item을 만든다. applyVerdict는 now=현재시각·maxTries=quest.MaxTries로 이 함수에 위임.

package cli

import (
	"github.com/park-jun-woo/reins/pkg/quest"
)

// applyVerdictAt is the ratchet-and-persist core with injected now and maxTries:
// quest.ApplyN(it, v, now, maxTries) → Save → exportAndSave (the Emitted ratchet survives
// an Export failure). The turn registry's recordAttempt action calls this with CtxNow and
// the document's `최대 시도` definition, yielding an Item byte-identical to quest.Apply.
// applyVerdict delegates here with the current time and quest.MaxTries.
func applyVerdictAt(s *quest.Session, it *quest.Item, v quest.Verdict, now string, maxTries int, outPath, sessionPath string) error {
	quest.ApplyN(it, v, now, maxTries)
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
