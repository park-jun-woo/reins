//ff:func feature=tangeul type=helper control=sequence
//ff:what TestNodeActive — 노드 활성 판독 분기 고정: 활성 trace 엔트리는 true, 비활성 엔트리·trace 미등장·미바인딩 이름은 모두 false.

package tangeul

import (
	"testing"

	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// TestNodeActive: an activated trace entry reads true; an inactive entry, an
// absent trace entry, and an unbound name all read false.
func TestNodeActive(t *testing.T) {
	rt := &caseRT{binds: []NodeBind{
		{Name: "갑", Short: "s갑"}, {Name: "을", Short: "s을"}, {Name: "병", Short: "s병"},
	}}
	idx := map[string]toulmin.TraceEntry{"s갑": {Activated: true}, "s병": {Activated: false}}
	if !nodeActive(rt, idx, "갑") {
		t.Fatal("갑: activated entry should read true")
	}
	if nodeActive(rt, idx, "병") {
		t.Fatal("병: inactive entry should read false")
	}
	if nodeActive(rt, idx, "을") {
		t.Fatal("을: absent trace entry should read false")
	}
	if nodeActive(rt, idx, "없음") {
		t.Fatal("없음: unbound name should read false")
	}
}
