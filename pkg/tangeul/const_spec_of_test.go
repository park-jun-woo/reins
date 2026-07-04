//ff:func feature=tangeul type=helper control=sequence
//ff:what TestConstSpecOf — 정의 테이블에서 term을 찾으면 파싱된 Value를 실은 ConstSpec을, 못 찾으면 이름만 실은 ConstSpec을 내는지 검증한다.

package tangeul

import (
	"testing"

	"github.com/park-jun-woo/toulmin/pkg/tangl/ast"
)

// TestConstSpecOf: a term found in the document's Defs yields a ConstSpec with
// the parsed literal value; a missing term yields a name-only ConstSpec.
func TestConstSpecOf(t *testing.T) {
	a := &ast.Document{Defs: []ast.Definition{
		{Name: "임계", Value: "650"},
		{Name: "서빙 온도", Value: "65°C"},
	}}

	got := constSpecOf(a, "임계")
	if got.Name != "임계" || got.Value != 650 {
		t.Fatalf("임계 = %+v, want {임계 650}", got)
	}
	got = constSpecOf(a, "서빙 온도")
	if got.Name != "서빙 온도" || got.Value != "65°C" {
		t.Fatalf("서빙 온도 = %+v, want verbatim string value", got)
	}
	got = constSpecOf(a, "없음")
	if got.Name != "없음" || got.Value != nil {
		t.Fatalf("없음 = %+v, want name-only ConstSpec", got)
	}
}
