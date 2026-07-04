//ff:func feature=cli type=helper control=sequence
//ff:what TestMaxTries — 문서 `최대 시도` 판독(정수 정의→그 값, 타 정의 건너뜀·비정수→quest.MaxTries 폴백)을 고정한다.

package cli

import (
	"bytes"
	"testing"

	"github.com/park-jun-woo/reins/pkg/quest"
)

// TestMaxTries pins the document threshold read: the stock turn.md's integer `최대
// 시도` returns 3, while a variant with a leading unrelated definition and a
// non-integer value skips the mismatch and falls back to quest.MaxTries.
func TestMaxTries(t *testing.T) {
	it := &quest.Item{Key: "k", State: quest.TODO}
	rt, _, _ := newTurnRT(t, stubDef{}, nil, []*quest.Item{it}, nil)
	if got := rt.maxTries(); got != 3 {
		t.Fatalf("maxTries(stock doc) = %d, want 3", got)
	}

	orig := []byte("- `최대 시도` 는 3 을 뜻한다")
	repl := []byte("- `보조 상수` 는 7 을 뜻한다\n- `최대 시도` 는 몇 을 뜻한다")
	variant := bytes.Replace(turnMD, orig, repl, 1)
	if bytes.Equal(variant, turnMD) {
		t.Fatal("definition replacement did not match — check the turn.md definition line")
	}
	s := &quest.Session{Version: 1, Items: []*quest.Item{it}}
	rtVar, err := newTurnRuntimeSrc(variant, stubDef{}, nil, s, "s", "o", nil)
	if err != nil {
		t.Fatalf("newTurnRuntimeSrc(variant): %v", err)
	}
	if got := rtVar.maxTries(); got != quest.MaxTries {
		t.Fatalf("maxTries(variant doc) = %d, want the %d fallback", got, quest.MaxTries)
	}
}
