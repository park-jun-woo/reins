//ff:func feature=cli type=command control=sequence level=error
//ff:what `loop [--model ...] [--max-items N]` 명령. 백엔드 해석(opts.LLM 우선, 없으면 --model을 llm.FromFlag로 lazy 생성)→세션 로드→턴 런타임 조립·opts.Gate 배선→runTurnLoop로 내부 틱 실행기를 돌린다. --max-items는 TODO를 떠난 아이템 수 상한. 구 loop 봉합 플래그·in-memory feedback은 폐지됐다 — 조립 입력은 오직 영속 Log이고 이중 노출은 경로가 하나라 구조적으로 없다. 종료 보장: 게이트 FAIL 소진 시 DONE 잠금(수렴)·연속 생성 실패/판정 불발은 차단기.

package cli

import (
	"github.com/park-jun-woo/reins/pkg/gate"
	"github.com/park-jun-woo/reins/pkg/llm"
	"github.com/spf13/cobra"
)

// defaultLoopModel is the --model fallback when neither opts.DefaultModel nor the
// flag is set.
const defaultLoopModel = "ollama:gemma4:e4b"

// newLoopCmd builds the `loop` command: it resolves the backend (injected opts.LLM wins,
// otherwise --model via llm.FromFlag), loads the session, assembles a turn runtime, wires
// Options.Gate, and drives the internal tick runner via runTurnLoop. --max-items caps how
// many items may leave TODO. The old loop seam flag and in-memory feedback are gone — the
// compose input is the persistent Log alone and the single path structurally prevents
// double exposure. Termination: DONE lock on gate-FAIL exhaustion (convergence) and the
// circuit breaker on consecutive generation failures / judgment misses.
func newLoopCmd(def gate.Definition, opts *LoopOptions, gateOpts *GateOptions, sessionPath, outPath *string, load sessionLoader) *cobra.Command {
	defaultModel := opts.DefaultModel
	if defaultModel == "" {
		defaultModel = defaultLoopModel
	}
	var (
		model    string
		maxItems int
	)
	cmd := &cobra.Command{
		Use:   "loop [--model backend:model] [--max-items N]",
		Short: "auto-run the generate→gate→retry loop over remaining TODO items",
		RunE: func(cmd *cobra.Command, args []string) error {
			backend := opts.LLM
			if backend == nil {
				b, err := llm.FromFlag(model)
				if err != nil {
					return err
				}
				backend = b
			}
			s, err := load()
			if err != nil {
				return err
			}
			rt, err := newTurnRuntime(def, opts, s, *sessionPath, *outPath, backend)
			if err != nil {
				return err
			}
			if err := rt.wireGate(gateOpts); err != nil {
				return err
			}
			return runTurnLoop(rt, maxItems, cmd.OutOrStdout())
		},
	}
	cmd.Flags().StringVar(&model, "model", defaultModel, "LLM backend:model (ignored if a backend is injected)")
	cmd.Flags().IntVar(&maxItems, "max-items", 0, "max TODO items to process (0 = all)")
	return cmd
}
