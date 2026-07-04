//ff:func feature=cli type=command control=sequence level=error
//ff:what `next` 명령(읽기·비변이). 세션을 로드해 턴 런타임을 조립하고(백엔드 없음 — 생성 미발화) opts.Gate를 배선한 뒤 runTurnNext로 업무 `다음`을 진행한다 — 자동 구동 비활성이라 조립 후 캐스케이드가 자연 정지하고 CtxPrompt(직전 FAIL 시 표준 실패 꼬리 포함)를 출력한다. TODO가 없으면 그 사실만 알린다.

package cli

import (
	"github.com/park-jun-woo/reins/pkg/gate"
	"github.com/spf13/cobra"
)

// newNextCmd builds the `next` command: it loads the session, assembles a turn runtime
// (no backend — generation never fires on this endpoint), wires Options.Gate, and runs
// the `다음` endpoint via runTurnNext. With 자동 구동 inactive the cascade stops after
// composition and prints CtxPrompt (with the standard failure tail when the last judged
// attempt was a FAIL); when no TODO remains it reports that.
func newNextCmd(def gate.Definition, loopOpts *LoopOptions, gateOpts *GateOptions, sessionPath, outPath *string, load sessionLoader) *cobra.Command {
	return &cobra.Command{
		Use:   "next",
		Short: "show the next TODO item (read-only)",
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := load()
			if err != nil {
				return err
			}
			rt, err := newTurnRuntime(def, loopOpts, s, *sessionPath, *outPath, nil)
			if err != nil {
				return err
			}
			if err := rt.wireGate(gateOpts); err != nil {
				return err
			}
			return runTurnNext(rt, cmd.OutOrStdout())
		},
	}
}
