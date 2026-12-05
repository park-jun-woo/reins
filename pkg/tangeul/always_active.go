//ff:func feature=tangeul type=helper control=sequence
//ff:what alwaysActive — 항진 워런트 함수. bare 일반 규칙(Using·Checking 모두 없음)의 결정론적 기본 판정으로 쓴다(README §6.1의 `후보 유효` 는 일반 규칙이다). 코드젠은 bare를 동명 Go 함수로 풀지만 런타임 registry에는 그 함수가 없으므로 항진을 부여한다.

package tangeul

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// alwaysActive is the tautology warrant function used as the deterministic
// default for a bare general rule (no using/checking clause). Codegen resolves a
// bare node to a same-named Go function, but the runtime registry has no such
// function, so it is given a tautology instead. Misfire risk is offset by the
// bare-counter/except ban plus whole-document symbol checking in resolveSymbols.
func alwaysActive(_ toulmin.Context, _ toulmin.Specs) (float64, any) {
	return 1.0, nil
}
