//ff:func feature=cli type=command control=sequence level=error
//ff:what TestRunTurnNext — 다음 엔드포인트 사분기(TODO 없음 안내, 정상 프롬프트 출력, 시도 소진 lockDone 후 무프롬프트, lockDone Save 실패→Run 에러)를 고정한다.

package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/park-jun-woo/reins/pkg/quest"
)

// TestRunTurnNext pins the `다음` endpoint: an empty session reports no TODO, a TODO
// item prints its composed prompt, an exhausted-yet-TODO item is reclaimed by the
// defensive lockDone (no prompt printed), and a lockDone save failure surfaces as a
// Run error.
func TestRunTurnNext(t *testing.T) {
	rtEmpty, _, _ := newTurnRT(t, stubDef{}, nil, nil, nil)
	var outEmpty bytes.Buffer
	if err := runTurnNext(rtEmpty, &outEmpty); err != nil || !strings.Contains(outEmpty.String(), "no TODO items remaining") {
		t.Fatalf("empty session = %v %q, want the no-TODO notice", err, outEmpty.String())
	}

	it := &quest.Item{Key: "k", State: quest.TODO}
	rt, _, _ := newTurnRT(t, stubDef{}, nil, []*quest.Item{it}, nil)
	var out bytes.Buffer
	if err := runTurnNext(rt, &out); err != nil || !strings.Contains(out.String(), "render:k") {
		t.Fatalf("happy = %v %q, want the composed prompt printed", err, out.String())
	}

	spent := &quest.Item{Key: "k", State: quest.TODO, Tries: quest.MaxTries}
	rtSpent, _, _ := newTurnRT(t, stubDef{}, nil, []*quest.Item{spent}, nil)
	var outSpent bytes.Buffer
	if err := runTurnNext(rtSpent, &outSpent); err != nil || outSpent.String() != "" {
		t.Fatalf("exhausted = %v %q, want lockDone with no prompt", err, outSpent.String())
	}
	if spent.State != quest.DONE {
		t.Fatalf("exhausted item = %s, want the defensive DONE lock", spent.State)
	}

	spent2 := &quest.Item{Key: "k", State: quest.TODO, Tries: quest.MaxTries}
	rtBad, _, _ := newTurnRT(t, stubDef{}, nil, []*quest.Item{spent2}, nil)
	rtBad.sessionPath = t.TempDir()
	if err := runTurnNext(rtBad, &bytes.Buffer{}); err == nil {
		t.Fatal("lockDone save to a directory = nil error, want the Run error")
	}
}
