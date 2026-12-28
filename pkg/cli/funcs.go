//ff:type feature=cli type=registry
//ff:what Reins quest actions callable from Yongol/TANGDOWN services.

package cli

import "github.com/tangine/tangine/go/pkg/tangine"

// Funcs exposes the quest host to TANGDOWN.
var Funcs = tangine.Registry{
	"Approve": {Fn: Approve, Usage: `
in:
  turn: any
`},
	"RecoverExhausted": {Fn: RecoverExhausted, Usage: `
in:
  turn: any
out:
  submissions: any
  failed: bool
`},
	"Escalate": {Fn: Escalate, Usage: `
in:
  turn: any
`},
	"Catalog": {Fn: Catalog, Usage: `
in:
  def: any
`},
	"Complete": {Fn: Complete, Usage: `
in:
  turn: any
  system: string
  prompt: string
out:
  submissions: any
  failed: bool
`},
	"Compose": {Fn: Compose, Usage: `
in:
  turn: any
out:
  system: string
  prompt: string
`},
	"Export": {Fn: Export, Usage: `
in:
  store: any
`},
	"FindSubmission": {Fn: FindSubmission, Usage: `
in:
  quest: any
  key: string
  in: string
out:
  turn: any
  raw: any
`},
	"Load": {Fn: Load, Usage: `
in:
  session: string
  out: string
out:
  store: any
`},
	"LoopSummary": {Fn: LoopSummary, Usage: `
in:
  quest: any
`},
	"NextPrompt": {Fn: NextPrompt, Usage: `
in:
  quest: any
`},
	"OpenQuest": {Fn: OpenQuest, Usage: `
in:
  store: any
  def: any
  opts: any
out:
  quest: any
`},
	"Prepare": {Fn: Prepare, Usage: `
in:
  turn: any
  raw: any
out:
  gates: any
`},
	"Progress": {Fn: Progress, Usage: `
in:
  store: any
`},
	"Record": {Fn: Record, Usage: `
in:
  turn: any
`},
	"RecordOutage": {Fn: RecordOutage, Usage: `
in:
  turn: any
`},
	"Resolve": {Fn: Resolve, Usage: `
in:
  turn: any
  verdict: any
`},
	"Seed": {Fn: Seed, Usage: `
in:
  quest: any
  inputs: any
`},
	"Candidates": {Fn: Candidates, Usage: `
in:
  quest: any
  model: string
  limit: int64
out:
  turns: any
`},
	"Turns": {Fn: Turns, Usage: `
in:
  quest: any
  model: string
  limit: int64
out:
  turns: any
`},
}
