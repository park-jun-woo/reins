//ff:func feature=cli type=command control=sequence level=error
//ff:what 한 퀘스트의 표준 reins CLI(루트 + scan/next/submit/status/export/rules)를 조립한다. persistent 플래그 --session(기본 session.json)·--out(기본 "<name>-results.jsonl")를 달고, 도메인 로직은 gate.Definition만 끼우면 된다.

package cli

import (
	"github.com/park-jun-woo/reins/pkg/gate"
	"github.com/park-jun-woo/reins/pkg/quest"
	"github.com/spf13/cobra"
)

// NewQuestCmd builds the standard reins CLI for a quest: a root command named name
// with the canonical subcommands scan/next/submit/status/export plus rules. The
// quest's domain logic is supplied by def; reins drives the ratchet, the level
// aggregation, and the export.
//
// Persistent flags: --session (default "session.json") and --out (default
// "<name>-results.jsonl"). Subcommands load the session, mutate it via the pure
// quest core, and save.
//
// Consumer-specific subcommands supplied via opts.ExtraCommands are attached to
// the root after the canonical ones.
func NewQuestCmd(name string, def gate.Definition, opts Options) *cobra.Command {
	defaultOut := opts.Out
	if defaultOut == "" {
		defaultOut = name + "-results.jsonl"
	}

	var (
		sessionPath string
		outPath     string
	)

	root := &cobra.Command{
		Use:           name,
		Short:         name + " — a reins quest CLI",
		Version:       opts.Version,
		SilenceUsage:  true,
		SilenceErrors: false,
	}
	root.PersistentFlags().StringVar(&sessionPath, "session", "session.json", "session state file")
	root.PersistentFlags().StringVar(&outPath, "out", defaultOut, "export output file (JSONL)")

	load := func() (*quest.Session, error) { return loadSession(sessionPath) }

	root.AddCommand(
		newScanCmd(def, &sessionPath, load),
		newNextCmd(def, opts.Loop, opts.Gate, &sessionPath, &outPath, load),
		newSubmitCmd(def, opts.Loop, opts.Gate, &sessionPath, &outPath, load),
		newStatusCmd(load),
		newExportCmd(&sessionPath, &outPath, load),
		newRulesCmd(def),
	)
	// Attach the loop command only when opted in (opts.Loop != nil), before the
	// consumer-specific ExtraCommands. nil ⇒ no loop command (backward-compatible).
	if opts.Loop != nil {
		root.AddCommand(newLoopCmd(def, opts.Loop, opts.Gate, &sessionPath, &outPath, load))
	}
	// Attach consumer-specific subcommands after the canonical ones. Nil or
	// empty is a no-op, keeping existing callers unaffected.
	root.AddCommand(opts.ExtraCommands...)
	return root
}
