//ff:func feature=tangeul type=helper control=sequence
//ff:what Load — TANGEUL 로드 파이프라인. ① ko 파싱(구문, path:line) → ② validate(구조, multi-error) → ③ resolveSymbols(심볼 전량 검사, 미등록 즉시 에러) → ④ assemble(케이스별 toulmin.Graph 조립). 어느 단계든 실패하면 즉시 에러 반환 — 로드 성공 = 전량 검사 통과.

package tangeul

import (
	"github.com/park-jun-woo/toulmin/pkg/tangl/codec/ko"
	"github.com/park-jun-woo/toulmin/pkg/tangl/validate"
)

// Load runs the full TANGEUL load pipeline: ① parse with the ko codec (syntax,
// path:line), ② validate structure (multi-error), ③ resolveSymbols (whole-
// document symbol check, unregistered symbol fails immediately), ④ assemble one
// toulmin.Graph per case. Any stage failing returns immediately — a successful
// Load means every check passed.
func Load(src []byte, path string, reg *Registry) (*Doc, error) {
	d, err := ko.KoCodec{}.Encode(src, path)
	if err != nil {
		return nil, err
	}
	a := d.AST
	if err := validate.Validate(a); err != nil {
		return nil, err
	}
	if err := resolveSymbols(a, reg); err != nil {
		return nil, err
	}
	return assemble(a, reg)
}
