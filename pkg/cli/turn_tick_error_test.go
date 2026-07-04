//ff:func feature=cli type=helper control=sequence level=error
//ff:what TestHandleTickError — 틱 에러 처리 삼분기(일반 에러→전파, GenerateError→기록·렌더·차단기 계수, 기록 영속화 실패→그 에러 전파)를 고정한다.

package cli

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/park-jun-woo/reins/pkg/quest"
)

// TestHandleTickError pins the RunCase error split (decision 2): a non-GenerateError
// propagates as-is (fail-fast), a GenerateError is recorded without consuming a try and
// counted on the breaker, and a failure while recording it propagates instead.
func TestHandleTickError(t *testing.T) {
	it := &quest.Item{Key: "k", State: quest.TODO}
	rt, _, _ := newTurnRT(t, stubDef{}, nil, []*quest.Item{it}, nil)
	consec := 0
	fatal := errors.New("engine boom")
	if err := rt.handleTickError(it, fatal, &consec, &bytes.Buffer{}); err != fatal {
		t.Fatalf("non-GenerateError = %v, want the same error propagated", err)
	}

	cause := errors.New("backend down")
	ge := &GenerateError{Err: cause}
	var out bytes.Buffer
	if err := rt.handleTickError(it, ge, &consec, &out); err != nil {
		t.Fatalf("GenerateError below limit = %v, want nil", err)
	}
	if it.State != quest.TODO || it.Tries != 0 || consec != 1 {
		t.Fatalf("item=%s tries=%d consec=%d, want TODO/0/1 (no try consumed)", it.State, it.Tries, consec)
	}
	if !strings.Contains(out.String(), "backend-error") {
		t.Fatalf("out=%q, want the backend-error verdict rendered", out.String())
	}

	it2 := &quest.Item{Key: "k", State: quest.TODO}
	rtBad, _, _ := newTurnRT(t, stubDef{}, nil, []*quest.Item{it2}, nil)
	rtBad.sessionPath = t.TempDir()
	consec2 := 0
	if err := rtBad.handleTickError(it2, ge, &consec2, &bytes.Buffer{}); err == nil {
		t.Fatal("record failure = nil error, want the persistence error propagated")
	}
}
