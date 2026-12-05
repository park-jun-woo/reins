//ff:func feature=tangeul type=helper control=sequence
//ff:what TestTier0SubCase — tier-0 서브케이스 조립 고정: 일반 롤과 Needs 없는 위반 노드는 keep, Needs 있는 위반 노드(tier-1)는 서브케이스 바인딩에서 빠진다.

package tangeul

import (
	"testing"

	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// TestTier0SubCase: the general-role warrant and the no-Needs counter are
// kept; the counter whose binding declares Needs (tier-1) is dropped from the
// assembled sub-case's bindings.
func TestTier0SubCase(t *testing.T) {
	src := `# 단계
## tangl:주제
- 이 문서는 ` + "`t0게이트`" + ` 이다
## tangl:참조
- ` + "`검사`" + ` 는 ` + "`x/y`" + ` 에서 참조한다
## tangl:사안
- ` + "`케이스`" + ` 의 경우에
  - ` + "`유효`" + ` 는 일반 규칙이다
  - ` + "`로컬`" + ` 는 ` + "`검사`" + `.` + "`local`" + ` 쓰는 반박 규칙이다
  - ` + "`원격`" + ` 는 ` + "`검사`" + `.` + "`net`" + ` 쓰는 반박 규칙이다
  - ` + "`로컬`" + ` 이면 ` + "`유효`" + ` 무효다
  - ` + "`원격`" + ` 이면 ` + "`유효`" + ` 무효다
`
	quietFn := func(toulmin.Context, toulmin.Specs) (float64, any) { return -1.0, nil }
	reg := NewRegistry()
	if err := reg.RegisterPred("검사", "local", Pred{ID: "local", Fn: quietFn}); err != nil {
		t.Fatal(err)
	}
	if err := reg.RegisterPred("검사", "net", Pred{ID: "net", Fn: quietFn, Needs: []string{"source-body"}}); err != nil {
		t.Fatal(err)
	}
	d, err := Load([]byte(src), "t0.md", reg)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	rt := tier0SubCase(d.AST, d.AST.Cases[0], d.reg, d.cases)
	if rt == nil || len(rt.binds) != 2 {
		t.Fatalf("tier-0 binds = %+v, want exactly [유효 로컬]", rt)
	}
	if rt.binds[0].Name != "유효" || rt.binds[1].Name != "로컬" {
		t.Fatalf("tier-0 binds = [%s %s], want [유효 로컬] (원격 dropped)", rt.binds[0].Name, rt.binds[1].Name)
	}
}
