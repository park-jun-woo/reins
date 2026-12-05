//ff:func feature=tangeul type=helper control=iteration dimension=1
//ff:what nodeShortName — 노드가 등록할 toulmin ruleID의 단축명을 조립 시 미리 계산한다(pkg/graph의 shortNameFor(ruleIDFor(...)) 대응). 모든 노드 fn이 asRuleFunc 한 소스 위치를 공유해 funcID base가 같으므로, 단축명의 변별은 "#specs" 접미사가 맡는다. toulmin ruleID 규칙을 재현: base=toulmin.FuncName(fn)(이미 단축), specs 각각을 SpecName()+json.Marshal(정렬·"+" 결합)로 이어 붙인다. shortName은 base만 줄이고 접미사는 그대로 두므로 재단축 불필요. 이 값이 EvaluateCase trace 엔트리 Name과 일치해 collectRemaining이 노드를 되찾는다.

package tangeul

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// nodeShortName precomputes, at assembly time, the short name of the toulmin ruleID
// a node registers (the counterpart of pkg/graph's shortNameFor(ruleIDFor(...))).
// Every node fn shares one asRuleFunc source location, so their funcID bases collide;
// the "#specs" suffix does the disambiguating. It reproduces toulmin's ruleID rule:
// the base is toulmin.FuncName(fn) (already shortened), and each spec is joined as
// SpecName()+json.Marshal (sorted, "+"-separated) — toulmin's shortName only shortens
// the base and keeps the suffix verbatim, so no re-shortening is needed. This value
// equals the EvaluateCase trace entry Name, letting collectRemaining recover the node.
func nodeShortName(fn any, specs []toulmin.Spec) string {
	base := toulmin.FuncName(fn)
	if len(specs) == 0 {
		return base
	}
	ids := make([]string, len(specs))
	for i, s := range specs {
		b, err := json.Marshal(s)
		if err != nil {
			b = []byte(fmt.Sprintf("%+v", s))
		}
		ids[i] = s.SpecName() + string(b)
	}
	sort.Strings(ids)
	return base + "#" + strings.Join(ids, "+")
}
