//ff:func feature=cli type=helper control=sequence level=error
//ff:what applyVerdictAt — 판정 반영 후 세션을 저장하고 종료된 항목을 내보낸다.

package cli

import (
	"github.com/park-jun-woo/reins/pkg/quest"
)

func applyVerdictAt(s *quest.Session, it *quest.Item, v quest.Verdict, now string, maxTries int, outPath, sessionPath string) error {
	quest.ApplyN(it, v, now, maxTries)
	return persistVerdict(s, outPath, sessionPath)
}

func persistVerdict(s *quest.Session, outPath, sessionPath string) error {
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
