//ff:func feature=tangeul type=helper control=sequence
//ff:what TestLoadErrors — 로드 전량 검사 4종을 고정한다: (a) 미등록 술어/액션 심볼, (b) 미지 섹션 헤더(파서 에러), (c) bare 반박 규칙, (d) 술어 자리 액션·액션 자리 술어 참조. 각각 Load가 에러를 내야 한다.

package tangeul

import (
	"testing"

	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

func TestLoadErrors(t *testing.T) {
	pred := Pred{Fn: func(toulmin.Context, toulmin.Specs) (float64, any) { return 1.0, nil }}
	act := func(toulmin.Context) error { return nil }

	// (a) unregistered predicate — using node with no registered symbol.
	t.Run("unregistered predicate", func(t *testing.T) {
		src := header + `
## tangl:참조
- ` + "`구동`" + ` 은 ` + "`reins/drive`" + ` 에서 참조한다
## tangl:사안
- ` + "`케이스`" + ` 의 경우에
  - ` + "`플래그`" + ` 는 ` + "`구동`" + `.` + "`isAuto`" + ` 쓰는 일반 규칙이다
`
		_, err := Load([]byte(src), "t.md", NewRegistry())
		mustErrContains(t, err, "unregistered predicate")
	})

	// (a) unregistered action — do referencing an unregistered action.
	t.Run("unregistered action", func(t *testing.T) {
		reg := NewRegistry()
		_ = reg.RegisterPred("구동", "isAuto", pred)
		src := header + `
## tangl:참조
- ` + "`구동`" + ` 은 ` + "`reins/drive`" + ` 에서 참조한다
- ` + "`잠금`" + ` 은 ` + "`reins/quest`" + ` 에서 참조한다
## tangl:사안
- ` + "`케이스`" + ` 의 경우에
  - ` + "`플래그`" + ` 는 ` + "`구동`" + `.` + "`isAuto`" + ` 쓰는 일반 규칙이다
  - ` + "`플래그`" + ` 면 ` + "`잠금`" + `.` + "`lock`" + ` 한 번만 실행한다
`
		_, err := Load([]byte(src), "t.md", reg)
		mustErrContains(t, err, "unregistered action")
	})

	// (b) unknown section header — parser rejects.
	t.Run("unknown section", func(t *testing.T) {
		src := header + `
## tangl:존재안함
- 아무말
## tangl:사안
- ` + "`케이스`" + ` 의 경우에
  - ` + "`유효`" + ` 는 일반 규칙이다
`
		_, err := Load([]byte(src), "t.md", NewRegistry())
		if err == nil {
			t.Fatal("unknown section should fail to load")
		}
	})

	// (c) bare counter rule — implicit tautology rebuttal is unsafe.
	t.Run("bare counter rule", func(t *testing.T) {
		src := header + `
## tangl:사안
- ` + "`케이스`" + ` 의 경우에
  - ` + "`유효`" + ` 는 일반 규칙이다
  - ` + "`위반`" + ` 은 반박 규칙이다
  - ` + "`위반`" + ` 이면 ` + "`유효`" + ` 무효다
`
		_, err := Load([]byte(src), "t.md", NewRegistry())
		mustErrContains(t, err, "bare counter/except rule")
	})

	// (d) namespace asymmetry — a predicate slot referencing an action-only symbol.
	t.Run("predicate slot referencing action", func(t *testing.T) {
		reg := NewRegistry()
		_ = reg.RegisterAction("구동", "isAuto", act) // registered as action, not predicate
		src := header + `
## tangl:참조
- ` + "`구동`" + ` 은 ` + "`reins/drive`" + ` 에서 참조한다
## tangl:사안
- ` + "`케이스`" + ` 의 경우에
  - ` + "`플래그`" + ` 는 ` + "`구동`" + `.` + "`isAuto`" + ` 쓰는 일반 규칙이다
`
		_, err := Load([]byte(src), "t.md", reg)
		mustErrContains(t, err, "unregistered predicate")
	})

	// (d) namespace asymmetry — an action slot referencing a predicate-only symbol.
	t.Run("action slot referencing predicate", func(t *testing.T) {
		reg := NewRegistry()
		_ = reg.RegisterPred("구동", "isAuto", pred)
		_ = reg.RegisterPred("잠금", "lock", pred) // registered as predicate, not action
		src := header + `
## tangl:참조
- ` + "`구동`" + ` 은 ` + "`reins/drive`" + ` 에서 참조한다
- ` + "`잠금`" + ` 은 ` + "`reins/quest`" + ` 에서 참조한다
## tangl:사안
- ` + "`케이스`" + ` 의 경우에
  - ` + "`플래그`" + ` 는 ` + "`구동`" + `.` + "`isAuto`" + ` 쓰는 일반 규칙이다
  - ` + "`플래그`" + ` 면 ` + "`잠금`" + `.` + "`lock`" + ` 한 번만 실행한다
`
		_, err := Load([]byte(src), "t.md", reg)
		mustErrContains(t, err, "unregistered action")
	})
}

const header = `# 테스트
## tangl:주제
- 이 문서는 ` + "`테스트`" + ` 이다`
