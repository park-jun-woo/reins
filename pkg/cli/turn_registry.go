//ff:func feature=cli type=helper control=iteration dimension=1
//ff:what buildTurnRegistry — 턴 문서의 백틱 심볼→Go 함수 registry를 조립한다(§3 표 = 권한 표). 술어 6종(래칫.isTodo/triesExhausted/hasVerdict/allTerminal, 구동.isAuto, 게이트.제출 통과)과 액션 5종(래칫.lockDone/lockPass/recordAttempt, 조립.composeFromLog, 생성.complete)을 등록한다. 각 클로저는 rt를 캡처해 세션·백엔드·문서 정의를 호출 시점에 읽는다. `생성` 아래에는 잠금 액션이 없다 — 권한 비대칭이 이 표에 새겨진다.

package cli

import "github.com/park-jun-woo/reins/pkg/tangeul"

// buildTurnRegistry assembles the turn document's backtick-symbol → Go-function registry
// (the §3 table, which is the authority table). It registers six predicates (래칫.isTodo/
// triesExhausted/hasVerdict/allTerminal, 구동.isAuto, 게이트.제출 통과) and five actions
// (래칫.lockDone/lockPass/recordAttempt, 조립.composeFromLog, 생성.complete). Each closure
// captures rt to read the session, backend, and document definitions at call time. There is
// no lock action under `생성` — the authority asymmetry is engraved in this table.
func buildTurnRegistry(rt *turnRuntime) (*tangeul.Registry, error) {
	reg := tangeul.NewRegistry()
	preds := []struct {
		alias, name string
		p           tangeul.Pred
	}{
		{"래칫", "isTodo", predIsTodo()},
		{"래칫", "triesExhausted", predTriesExhausted()},
		{"래칫", "hasVerdict", predHasVerdict()},
		{"래칫", "allTerminal", rt.predAllTerminal()},
		{"구동", "isAuto", predIsAuto()},
		{"게이트", "제출 통과", rt.predGatePass()},
	}
	for _, e := range preds {
		if err := reg.RegisterPred(e.alias, e.name, e.p); err != nil {
			return nil, err
		}
	}
	acts := []struct {
		alias, name string
		fn          tangeul.ActionFunc
	}{
		{"래칫", "lockDone", rt.actLockDone()},
		{"래칫", "lockPass", rt.actLockPass()},
		{"래칫", "recordAttempt", rt.actRecordAttempt()},
		{"조립", "composeFromLog", rt.actCompose()},
		{"생성", "complete", rt.actComplete()},
	}
	for _, e := range acts {
		if err := reg.RegisterAction(e.alias, e.name, e.fn); err != nil {
			return nil, err
		}
	}
	return reg, nil
}
