//ff:func feature=cli type=command control=sequence level=error
//ff:what `submit --key <k> [--in <file>|-]` 명령. --key 확인→세션 로드→제출물 raw 로드→턴 런타임 조립(백엔드 없음)·opts.Gate 배선→runTurnSubmit로 업무 `제출`을 진행한다(판정·잠금·기록은 턴 그래프가, Find/TODO 확인·판정 불발 승격은 runTurnSubmit이 소유). 결과와 FAIL 시 피드백은 renderVerdict가 출력한다.

package cli

import (
	"fmt"

	"github.com/park-jun-woo/reins/pkg/gate"
	"github.com/spf13/cobra"
)

// newSubmitCmd builds the `submit` command: it validates --key, loads the session and the
// raw submission, assembles a turn runtime (no backend), wires Options.Gate, and runs the
// `제출` endpoint via runTurnSubmit — the turn graph owns judgment/lock/record while
// runTurnSubmit owns Find, the TODO check, and judgment-miss promotion.
func newSubmitCmd(def gate.Definition, loopOpts *LoopOptions, gateOpts *GateOptions, sessionPath, outPath *string, load sessionLoader) *cobra.Command {
	var (
		key    string
		inPath string
	)
	cmd := &cobra.Command{
		Use:   "submit --key <k> [--in <file>|-]",
		Short: "submit an item for gate evaluation",
		RunE: func(cmd *cobra.Command, args []string) error {
			if key == "" {
				return fmt.Errorf("--key is required")
			}
			s, err := load()
			if err != nil {
				return err
			}
			raw, err := readSubmission(cmd, inPath)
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
			return runTurnSubmit(rt, key, raw, cmd.OutOrStdout())
		},
	}
	cmd.Flags().StringVar(&key, "key", "", "item key to submit (required)")
	cmd.Flags().StringVar(&inPath, "in", "-", "submission file, or - for stdin")
	return cmd
}
