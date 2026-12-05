//ff:func feature=tangeul type=helper control=sequence level=error
//ff:what TestGateVerdictErrorPaths — GateVerdict 전 경로 고정: 미지 케이스는 error, tier-0 엔진 오류(패닉)·tier-0 잔존 Fail 단락(provider 0회)·ground resolve 실패·전체 평가 엔진 오류는 각각 Verdict로 환원, tier-1 청정 통과는 PASS.

package tangeul

import (
	"errors"
	"testing"

	"github.com/park-jun-woo/reins/pkg/gate"
	"github.com/park-jun-woo/reins/pkg/ground"
	"github.com/park-jun-woo/reins/pkg/quest"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// TestGateVerdictErrorPaths: an unknown case returns an error; a tier-0
// engine fault (panicking rule), a tier-0 residual Fail (short-circuit, zero
// provider calls), a ground resolve failure, and a full-evaluation engine
// fault each reduce to a Verdict; a clean tier-1 run ends PASS.
func TestGateVerdictErrorPaths(t *testing.T) {
	mk := func(p Pred, needs string) *Doc {
		src := `# 오류
## tangl:주제
- 이 문서는 ` + "`err게이트`" + ` 이다
## tangl:참조
- ` + "`검사`" + ` 는 ` + "`x/y`" + ` 에서 참조한다
## tangl:사안
- ` + "`케이스`" + ` 의 경우에
  - ` + "`유효`" + ` 는 일반 규칙이다
  - ` + "`문제`" + ` 는 실패를 보고하는 ` + "`검사`" + `.` + "`chk`" + ` 쓰는 반박 규칙이다
  - ` + "`문제`" + ` 면 ` + "`유효`" + ` 무효다
`
		if needs != "" {
			p.Needs = []string{needs}
		}
		reg := NewRegistry()
		if err := reg.RegisterPred("검사", "chk", p); err != nil {
			t.Fatal(err)
		}
		d, err := Load([]byte(src), "err.md", reg)
		if err != nil {
			t.Fatalf("load: %v", err)
		}
		return d
	}
	run := func(d *Doc, caseName string, prov GroundProvider) (quest.Verdict, error) {
		gctx := gate.Context{Item: &quest.Item{Key: "K"}}
		return d.GateVerdict(caseName, gctx, ground.NewSnapshot(nil), prov)
	}
	boom := func(toulmin.Context, toulmin.Specs) (float64, any) { panic("boom") }
	fire := func(toulmin.Context, toulmin.Specs) (float64, any) { return 1.0, nil }
	quiet := func(toulmin.Context, toulmin.Specs) (float64, any) { return -1.0, nil }
	okProv := func(string, gate.Context, *ground.Snapshot) (string, error) { return "본문", nil }
	fatalProv := func(name string, _ gate.Context, _ *ground.Snapshot) (string, error) {
		t.Errorf("provider must not run after a tier-0 Fail, got %q", name)
		return "", nil
	}

	dPanic0 := mk(Pred{ID: "chk", Fn: boom}, "")
	if _, err := run(dPanic0, "없는케이스", nil); err == nil {
		t.Fatal("unknown case: want error, got nil")
	}
	if v, err := run(dPanic0, "케이스", nil); err != nil || v.Outcome != quest.OutFail || v.Facts[0].Rule != "graph" {
		t.Fatalf("tier-0 engine fault: (%+v, %v), want engine FAIL", v, err)
	}
	dFail0 := mk(Pred{ID: "chk", Fn: fire}, "")
	if v, err := run(dFail0, "케이스", fatalProv); err != nil || v.Outcome != quest.OutFail || v.RootCause != "chk" {
		t.Fatalf("tier-0 residual Fail: (%+v, %v), want short-circuit FAIL at chk", v, err)
	}
	dPanic1 := mk(Pred{ID: "chk", Fn: boom}, "source-body")
	errProv := func(string, gate.Context, *ground.Snapshot) (string, error) { return "", errors.New("망") }
	if v, err := run(dPanic1, "케이스", errProv); err != nil || v.Outcome != quest.OutFail || v.Facts[0].Rule != "ground" {
		t.Fatalf("ground resolve failure: (%+v, %v), want terminal ground FAIL", v, err)
	}
	if v, err := run(dPanic1, "케이스", okProv); err != nil || v.Outcome != quest.OutFail || v.Facts[0].Rule != "graph" {
		t.Fatalf("full-eval engine fault: (%+v, %v), want engine FAIL", v, err)
	}
	dClean1 := mk(Pred{ID: "chk", Fn: quiet}, "source-body")
	if v, err := run(dClean1, "케이스", okProv); err != nil || v.Outcome != quest.OutPass {
		t.Fatalf("clean tier-1 run: (%+v, %v), want PASS", v, err)
	}
}
