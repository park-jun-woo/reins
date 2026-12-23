//ff:func feature=cli type=helper control=sequence level=error
//ff:what composeFromLog — 턴 N의 (system, prompt)를 오직 영속 상태(def·opts·Session·Item.Log)에서 조립하는 순수 함수. prompt=def.Render[+마지막 판정 Attempt가 FAIL이면 표준 실패 꼬리], system=composeSystem(loopSystem, loopRuleSystem[마지막 판정 RootCause]). 조립 기준은 마지막 항목이 아니라 lastJudged(trailing 생성 에러 스킵)라, 생성 에러는 내용 비평으로 되먹이지 않고 직전 FAIL 피드백이 보존된다. 실패 꼬리는 현행 loop와 바이트 동일. 결정론: 같은 입력 → 같은 출력.

package cli

import (
	"github.com/park-jun-woo/reins/pkg/gate"
	"github.com/park-jun-woo/reins/pkg/quest"
)

// composeFromLog assembles turn N's (system, prompt) from persistent state alone
// (def, opts, Session, Item.Log) — the single, driver-agnostic compose path. It is
// pure: same (def, opts, Session, Item.Log) → same (system, prompt). The prompt is
// def.Render, plus the standard failure tail (byte-identical to the current loop) when
// the last judged Attempt is a FAIL; the system is composeSystem with the FAIL's rule
// coaching. The anchor is lastJudged (not the last log entry), so a trailing generation
// error is skipped rather than fed back as a content critique — an infra error is not a
// content critique — and a prior FAIL's feedback is preserved across it.
func composeFromLog(def gate.Definition, opts *LoopOptions, s *quest.Session, it *quest.Item) (system, prompt string, err error) {
	base, err := def.Render(s, it)
	if err != nil {
		return "", "", err
	}
	last := lastJudged(it)
	if last == nil || last.Outcome != string(quest.OutFail) {
		return composeSystem(loopSystem(opts), ""), base, nil
	}
	tail := "\n\n--- PREVIOUS ATTEMPT FAILED ---\n" + renderVerdictText(it.Key, it, last.Verdict())
	return composeSystem(loopSystem(opts), loopRuleSystem(opts)[last.RootCause]), base + tail, nil
}
