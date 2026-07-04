//ff:func feature=cli type=command control=sequence level=error
//ff:what TestTurnLoad — 내장 turn.md 로드 전량 검사. ① newTurnRuntime이 §3 registry로 에러 없이 Load(문서/registry 드리프트 없음). ② lockPass 단일 간선 감사: 내장 문서에서 `래칫`.`lockPass` 간선이 정확히 1줄. ③ 심볼 하나를 미등록 심볼로 바꾼 변형은 로드 에러(resolveSymbols가 드리프트를 잡음).

package cli

import (
	"bytes"
	"testing"

	"github.com/park-jun-woo/reins/pkg/quest"
)

// TestTurnLoad whole-checks the embedded turn.md load: ① newTurnRuntime Loads without error
// against the §3 registry, ② the lockPass edge appears exactly once (authority audit), and
// ③ a variant swapping a symbol for an unregistered one fails to load (resolveSymbols catches
// the drift).
func TestTurnLoad(t *testing.T) {
	rt, _, _ := newTurnRT(t, stubDef{}, nil, nil, nil)
	if rt.doc == nil {
		t.Fatal("newTurnRuntime: doc is nil")
	}

	if n := bytes.Count(turnMD, []byte("`래칫`.`lockPass`")); n != 1 {
		t.Fatalf("lockPass edge count = %d, want 1 (authority asymmetry audit)", n)
	}

	drift := bytes.Replace(turnMD, []byte("`래칫`.`isTodo`"), []byte("`래칫`.`nonesuch`"), 1)
	if _, err := newTurnRuntimeSrc(drift, stubDef{}, nil, quest.New(), "s", "o", nil); err == nil {
		t.Fatal("load of a variant with an unregistered symbol = nil error, want load failure")
	}
}
