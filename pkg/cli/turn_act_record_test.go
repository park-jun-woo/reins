//ff:func feature=cli type=helper control=sequence level=error
//ff:what TestActRecordAttempt — 기록 액션(CtxVerdict 부재→무동작, 정상→applyVerdictAt 후 CtxRecorded 마크, 영속화 실패→에러 전파·마크 없음)을 고정한다.

package cli

import (
	"path/filepath"
	"testing"

	"github.com/park-jun-woo/reins/pkg/quest"
	"github.com/park-jun-woo/reins/pkg/tangeul"
)

// TestActRecordAttempt pins the record action (decision 1): without a CtxVerdict it is
// a no-op, with one it ratchets via applyVerdictAt and marks CtxRecorded, and a
// persistence failure propagates without setting the mark.
func TestActRecordAttempt(t *testing.T) {
	it := &quest.Item{Key: "k", State: quest.TODO}
	rt, _, _ := newTurnRT(t, stubDef{}, nil, []*quest.Item{it}, nil)
	noVerdict := newTurnCtx(it, "t", false)
	if err := rt.actRecordAttempt()(noVerdict); err != nil {
		t.Fatalf("actRecordAttempt(no verdict) = %v, want nil", err)
	}
	if _, ok := noVerdict.Get(ctxRecorded); ok || it.Tries != 0 {
		t.Fatalf("no-verdict record marked=%v tries=%d, want unmarked/0", ok, it.Tries)
	}

	ctx := newTurnCtx(it, "2026-01-02T03:04:05Z", false)
	ctx.Set(tangeul.CtxVerdict, quest.Verdict{Outcome: quest.OutFail})
	if err := rt.actRecordAttempt()(ctx); err != nil {
		t.Fatalf("actRecordAttempt(FAIL verdict) = %v, want nil", err)
	}
	if _, ok := ctx.Get(ctxRecorded); !ok || it.Tries != 1 {
		t.Fatalf("recorded=%v tries=%d, want marked/1", ok, it.Tries)
	}

	it2 := &quest.Item{Key: "k", State: quest.TODO}
	rtBad, _, _ := newTurnRT(t, stubDef{}, nil, []*quest.Item{it2}, nil)
	rtBad.outPath = filepath.Join(rtBad.sessionPath, "out.jsonl")
	badCtx := newTurnCtx(it2, "t", false)
	badCtx.Set(tangeul.CtxVerdict, quest.Verdict{Outcome: quest.OutFail})
	if err := rtBad.actRecordAttempt()(badCtx); err == nil {
		t.Fatal("actRecordAttempt(bad outPath) = nil, want a persistence error")
	}
	if _, ok := badCtx.Get(ctxRecorded); ok {
		t.Fatal("failed record still marked CtxRecorded, want unmarked")
	}
}
