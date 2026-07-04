//ff:func feature=tangeul type=helper control=sequence level=error
//ff:what TestResolveGrounds — tier1 ground resolve 전 분기 고정: 이름 없으면 provider 0회에 (nil,nil), 성공이면 이름별 1회 resolve된 맵, resolve 에러는 그 이름에서 즉시 terminal FAIL(Rule "ground"/Where <이름>/Actual <err>).

package tangeul

import (
	"errors"
	"testing"

	"github.com/park-jun-woo/reins/pkg/gate"
	"github.com/park-jun-woo/reins/pkg/ground"
	"github.com/park-jun-woo/reins/pkg/quest"
	"github.com/park-jun-woo/toulmin/pkg/tangl/ast"
)

// TestResolveGrounds: with no tier-1 names the provider is never called and
// (nil, nil) returns; on success every name resolves once into the map; a
// resolve error stops immediately as a terminal FAIL Fact
// (Rule "ground" / Where <name> / Actual <err>).
func TestResolveGrounds(t *testing.T) {
	gctx := gate.Context{}
	rtNone := &caseRT{binds: []NodeBind{{Name: "워런트", Role: ast.GeneralRule}}}
	fatal := func(name string, _ gate.Context, _ *ground.Snapshot) (string, error) {
		t.Fatalf("provider must not be called without tier-1 names, got %q", name)
		return "", nil
	}
	if g, v := resolveGrounds(rtNone, gctx, nil, fatal); g != nil || v != nil {
		t.Fatalf("no names: (%v, %v), want (nil, nil)", g, v)
	}

	rt := &caseRT{binds: []NodeBind{{Name: "원격", Role: ast.CounterRule, Needs: []string{"g1", "g2"}}}}
	okProv := func(name string, _ gate.Context, _ *ground.Snapshot) (string, error) { return name + "!", nil }
	g, v := resolveGrounds(rt, gctx, nil, okProv)
	if v != nil || len(g) != 2 || g["g1"] != "g1!" || g["g2"] != "g2!" {
		t.Fatalf("success: (%v, %v), want both grounds resolved", g, v)
	}

	errProv := func(name string, _ gate.Context, _ *ground.Snapshot) (string, error) {
		return "", errors.New("resolve boom")
	}
	g, v = resolveGrounds(rt, gctx, nil, errProv)
	if g != nil || v == nil || v.Outcome != quest.OutFail {
		t.Fatalf("error: (%v, %v), want nil map and terminal FAIL", g, v)
	}
	want := quest.Fact{Rule: "ground", Where: "g1", Actual: "resolve boom"}
	if len(v.Facts) != 1 || v.Facts[0] != want {
		t.Fatalf("error fact = %+v, want %+v", v.Facts, want)
	}
}
