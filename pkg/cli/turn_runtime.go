//ff:type feature=cli type=model
//ff:what turnRuntime — 신용골 퀘스트 실행에 필요한 세션, 저장 경로, 소비자와 생성기.

package cli

import (
	"github.com/park-jun-woo/reins/pkg/gate"
	"github.com/park-jun-woo/reins/pkg/llm"
	"github.com/park-jun-woo/reins/pkg/quest"
)

type turnRuntime struct {
	def         gate.Definition
	opts        *LoopOptions
	s           *quest.Session
	sessionPath string
	outPath     string
	backend     llm.Backend
}
