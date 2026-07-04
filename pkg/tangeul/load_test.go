//ff:func feature=tangeul type=helper control=sequence level=error
//ff:what TestLoadPipeline — Load의 남은 분기 고정: 최소 유효 문서는 조립까지 성공(Doc 반환), 미지 노드를 무효화하는 attack은 validate 단계에서 에러.

package tangeul

import "testing"

// TestLoadPipeline: a minimal valid document loads through assembly (Doc
// returned), and an attack referencing an undeclared node fails at the validate
// stage.
func TestLoadPipeline(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		src := header + `
## tangl:사안
- ` + "`케이스`" + ` 의 경우에
  - ` + "`유효`" + ` 는 일반 규칙이다
`
		d, err := Load([]byte(src), "t.md", NewRegistry())
		if err != nil {
			t.Fatalf("Load: %v", err)
		}
		if d == nil || d.Subject != "테스트" || len(d.cases) != 1 {
			t.Fatalf("doc = %+v, want assembled 테스트 doc with 1 case", d)
		}
	})

	t.Run("validate error", func(t *testing.T) {
		src := header + `
## tangl:사안
- ` + "`케이스`" + ` 의 경우에
  - ` + "`유효`" + ` 는 일반 규칙이다
  - ` + "`유령`" + ` 이면 ` + "`유효`" + ` 무효다
`
		if _, err := Load([]byte(src), "t.md", NewRegistry()); err == nil {
			t.Fatal("attack from an undeclared node should fail validate")
		}
	})
}
