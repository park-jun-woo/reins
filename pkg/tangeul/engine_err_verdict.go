//ff:func feature=tangeul type=helper control=sequence
//ff:what engineErrVerdict — toulmin 엔진 오류(사이클·panic 등)를 결정론적 terminal FAIL Verdict로 환원한다. Fact 리터럴은 현행 pkg/graph와 동일하게 Rule:"graph", Where:"engine", Actual:<err> 관례. GateVerdict가 케이스 평가 실패를 판정 가능한 Verdict로 돌리는 데 쓴다(엔진 오류로 error를 반환하지 않는다).

package tangeul

import (
	"github.com/park-jun-woo/reins/pkg/quest"
)

// engineErrVerdict reduces a toulmin engine error (cycle, panic, …) to a deterministic
// terminal FAIL Verdict. The Fact literal follows the same convention as pkg/graph:
// Rule:"graph", Where:"engine", Actual:<err>. GateVerdict uses it to turn a failed case
// evaluation into a judgeable Verdict rather than returning an error for an engine
// fault.
func engineErrVerdict(err error) quest.Verdict {
	return quest.Verdict{
		Outcome: quest.OutFail,
		Facts: []quest.Fact{{
			Rule:   "graph",
			Where:  "engine",
			Actual: err.Error(),
		}},
	}
}
