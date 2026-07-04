//ff:type feature=cli type=model
//ff:what turnMD — reins가 공급하는 프레임워크 턴 문서(turn.md) 전문을 go:embed로 내장한 바이트. newTurnRuntime이 tangeul.Load에 넘겨 4단계 캐스케이드 그래프를 조립한다. 소비자 오버라이드는 후속 과제 — 현재는 모든 퀘스트가 이 한 문서를 공유한다.

package cli

import _ "embed"

// turnMD is the embedded framework turn document (turn.md) reins supplies to every
// quest. newTurnRuntime hands it to tangeul.Load to assemble the four-stage cascade
// graph. Consumer override is a later task; for now every quest shares this one document.
//
//go:embed turn.md
var turnMD []byte
