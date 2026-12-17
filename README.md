<p align="center">
  <img src="docs/reins.webp" alt="reins — AI generation is probabilistic; a machine gate locks PASS via a one-way ratchet, and verified progress accumulates" width="100%">
</p>

# reins

[![Version](https://img.shields.io/badge/version-v0.4.0-blue.svg)](https://github.com/park-jun-woo/reins/releases)
[![MIT License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![skills.sh](https://skills.sh/b/park-jun-woo/reins)](https://skills.sh/park-jun-woo/reins)

**A quest-CLI development framework** (Go). reins — it moves the authority to judge completion from the AI to a machine gate.
*"Generation is probabilistic, verification is deterministic."* (A reusable implementation of the [how-make-quest](https://www.parkjunwoo.com/tech/how-make-quest.md) methodology.)

On multi-step tasks, AI agents *judge their own completion* and quit early. reins hands the completion verdict
to a deterministic **gate**, so even an unreliable generator yields trustworthy completion. Agents are
disposable; progress accumulates.

> **For the detailed API and patterns, see [MANUAL.md](MANUAL.md)** (Manual for AI Agents). This document is an overview.

## Yongol CLI

A consuming project can inherit the [quest application](yongol/cli) by setting
`extends: ../../reins/yongol` in its `yongol/manifest.yaml` for sibling checkouts.
Use an OpenCLI controller, English TANGO and a disabled frontend.
The template supplies `scan`, `next`, `submit`, `status`, `export`, `rules` and `loop`.
The consumer's binary name determines the default `<binary>-results.jsonl`.

- Implement the abstract case `제출 통과` in `yongol/cli/services/quest/`. Both
  [Submit](yongol/cli/services/quest/Submit.md) and [Loop](yongol/cli/services/quest/Loop.md)
  judge it against `ctx["gate"]`.
- Register `Bind` and `Verdict` in the consumer's `pkg/domain` registry `Funcs`.
  `Bind` returns `def` (`gate.Definition`) and `opts` (`*cli.LoopOptions`).
  `Verdict` receives `gate` and the existing judgment `result`, then outputs a
  `quest.Verdict` named `verdict`. A PASS must agree with the case.
- The [host](pkg/cli/funcs.go) loads sessions and exposes pending attempts as
  a stream. Each retry receives a new attempt. The loop counts terminal items
  toward `--max-items`. Generation outages leave the item pending.

## Generate a consumer CLI

From the consumer checkout, with Go 1.27.4+, yongl and the sibling repositories available, run the following commands. Replace tsma with the consumer name. Generation replaces the artifacts directory.

```sh
yongl check yongol
yongl gen yongol artifacts
(cd artifacts/backend && GOWORK=off go install ./cmd/tsma)
```

The shared template has an abstract case. Generate it through the consumer manifest so the case has a concrete implementation.

## Commands

| Command | Purpose |
|---|---|
| scan [inputs...] | Add items by unique key |
| next | Render the next TODO and its previous feedback |
| submit --key KEY [--in FILE] | Judge one submission from a file or stdin |
| status | Print state counts |
| export | Emit terminal items once |
| rules | Show the consumer's rule catalog |
| loop [--model MODEL] [--max-items N] | Process pending items and retry failed attempts |

Use --session and --out to isolate runs. The defaults are session.json and the binary name followed by -results.jsonl.
A named --in passes the file path to Prepare. An explicit dash reads stdin. An omitted value uses the OpenCLI default. Automatic attempts pass generated content.

## Implementation

The shared OpenCLI definition lives in yongol/cli/api. TANGO documents in yongol/cli/services/quest define each workflow. The Go host in pkg/cli exposes operations for these documents. pkg/quest implements session persistence, item transitions and export. pkg/gate defines the measurement contract. pkg/llm handles model calls.

Run `go test ./...` here and generate both consumer CLIs to check the shared contract.
