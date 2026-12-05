//ff:func feature=tangeul type=helper control=sequence
//ff:what TestNodeShortName — 단축명 조립 3분기 고정: specs 없으면 base(toulmin.FuncName)만, 정상 spec은 SpecName+JSON 접미사, Marshal 불가 spec(chan 값)은 %+v 폴백으로 이어 붙는다.

package tangeul

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// TestNodeShortName: with no specs the name is just the shortened func base;
// a marshalable spec appends SpecName+JSON; a spec json.Marshal rejects (a
// chan value) falls back to its %+v rendering.
func TestNodeShortName(t *testing.T) {
	base := toulmin.FuncName(alwaysActive)
	if got := nodeShortName(alwaysActive, nil); got != base {
		t.Fatalf("no specs: %q, want bare base %q", got, base)
	}
	good := ConstSpec{Name: "한도", Value: 3}
	got := nodeShortName(alwaysActive, []toulmin.Spec{good})
	want := base + `#한도{"Name":"한도","Value":3}`
	if got != want {
		t.Fatalf("marshalable spec: %q, want %q", got, want)
	}
	bad := ConstSpec{Name: "불량", Value: make(chan int)}
	got = nodeShortName(alwaysActive, []toulmin.Spec{bad})
	if !strings.HasPrefix(got, base+"#불량{Name:불량 Value:") {
		t.Fatalf("unmarshalable spec: %q, want the %%+v fallback suffix", got)
	}
}
