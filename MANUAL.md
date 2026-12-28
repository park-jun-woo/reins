# Reins consumer manual

## Core model

- **Ratchet** — a one-way state machine. Once PASS, it is irreversible; the remaining work
  monotonically decreases.
- **Gate** — a set of violation-detecting rules. Each rule fires (true) when it finds a problem and
  carries a `Fact`. Severity is a **level** (Fail/Review): a single decisive violation is FAIL.
- **Authority asymmetry** — only the machine locks PASS. L1 machine (deterministic, sole PASS
  authority) / L2 AI (skeptic, REVIEW only) / L3 human (the remainder).
- **Fact feedback** — a FAIL is not an opinion but a located, quantified value (`Fact`). It turns a
  sycophantic model toward *convergence*.

## Yongol CLI

A consuming project can inherit the [quest application](yongol/cli) by setting
`extends: ../../reins/yongol` in its `yongol/manifest.yaml` for sibling checkouts.
Use an OpenCLI controller, Korean Tangdown and a disabled frontend.
The template supplies `scan`, `next`, `submit`, `status`, `export`, `rules` and `loop`.
The consumer's binary name determines the default `<binary>-results.jsonl`.

- Implement the abstract case `제출 통과` in `yongol/cli/services/quest/`. Both
  [Submit](yongol/cli/services/quest/Submit.md) and [Loop](yongol/cli/services/quest/Loop.md)
  judge it against `맥락["gate"]`.
- Register `Bind` and `Verdict` in the consumer's `pkg/domain` registry `Funcs`.
  `Bind` returns `def` (`gate.Definition`) and `opts` (`*cli.LoopOptions`).
  `Verdict` receives `gate` and the existing judgment `result`, then outputs a
  `quest.Verdict` named `verdict`. A PASS must agree with the case.
- The [host](pkg/cli/funcs.go) loads sessions and exposes pending attempts as
  a stream. Each retry receives a new attempt. The loop counts terminal items
  toward `--max-items`. Generation outages leave the item pending.

## Generate a consumer CLI

From the consumer checkout, with Go 1.27.5+, yongl and the sibling repositories available, run the following commands. Replace tsma with the consumer name. Generation replaces the artifacts directory.

```sh
yongl check yongol
yongl gen yongol artifacts
(cd artifacts/backend && GOWORK=off go install ./cmd/tsma)
```

The shared template has an abstract case. Generate it through the consumer manifest so the case has a concrete implementation.

## Judgment and persistence

1. Implement gate.Definition for Seed, Render, Prepare and Rules. Render supplies the base prompt. The host appends retry feedback from the persisted attempt log.
2. Bind returns the definition and loop options. Prepare supplies the measured gate context. A short verdict may reject or skip an attempt. It cannot grant PASS.
3. Implement the abstract case `제출 통과` in the consumer's Gate.md. Wire all counters to a single claim. Enable trace when Verdict needs individual findings.
4. Submit and Loop evaluate the case. Verdict uses the existing judgment to report evidence and a root cause. Resolve checks agreement with the case before Record updates the session.
5. The iterator revisits pending items until terminal or canceled. A failed generation counts toward the outage limit and leaves the item pending. A failed submission consumes a try. The item limit counts completed items.

TSMA uses the shared loop. Huma supplies its own Loop.md to keep a server alive across live measurements. Both use the same submission case for manual and automatic work within each consumer.

## Next and loop compatibility

`next` calls `NextPrompt` and reads the first TODO in session order through `Session.NextTODO`. It never saves the session. A trailing generation error preserves the previous judged failure feedback. An empty queue prints `no TODO items remaining`.

The shared loop selects work through the same `NextTODO`. Its Tangdown cases recover exhausted TODOs before generation and select the stronger backend when configured and a matching root cause appears in the log. Recovery counts toward the item limit and adds no attempt. Existing generated code can still call `Turns`. Regenerate the consumer to use the new cases through `Candidates`.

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

## Core types

```go
// quest
type Item struct { Key string; State State; Tries int; Payload json.RawMessage; Log []Attempt; Emitted bool; … }
// Payload is raw JSON — write/read it via it.SetPayload(v) / it.DecodePayload(&v), never the field directly.
type State string  // TODO PASS REVIEW DONE SKIPPED BLOCKED  (terminal = PASS/REVIEW/DONE/SKIPPED/BLOCKED)
type Verdict struct { Outcome Outcome; Facts []Fact; Feedback string; RootCause string } // Outcome: PASS REVIEW FAIL SKIPPED BLOCKED; RootCause = the rule that caused FAIL/REVIEW (agent coaching)
type Fact struct { Rule, Where, Expected, Actual string }
type Attempt struct { Try int; Kind string; Outcome string; Reason string; RootCause string; Facts []Fact; Feedback string } // one gate evaluation logged per Log entry — audit trail AND turn-assembly material; RootCause/Facts/Feedback are additive (an old session JSON decodes them to zero values)
const KindGenerateError = "generate-error" // Attempt.Kind of a backend failure — recorded to the Log but consumes NO try (Kind "" = a judged turn)
const MaxTries = 3  // judged FAILs accrued to MaxTries → lock to DONE (Tries counts gate FAIL verdicts only)

// gate
type Context struct { Item *quest.Item; Submission any; Source string; Grounds map[string]string }
type Level int  // LevelFail | LevelReview
```

- `quest.Apply(it, v, now)` — applies a verdict to the ratchet (PASS/REVIEW/SKIPPED/BLOCKED lock, FAIL
  is Tries++).
- `quest.Export(s, sink)` — emits terminal, not-yet-emitted Items to the sink once (the export ratchet).
- If `Prepare`'s `short *quest.Verdict != nil`, the gate is skipped and that verdict short-circuits
  (e.g. an untrusted submission → `OutSkip`).

## Automatic generation

```go
type LoopOptions struct {
    DefaultModel string            // "" ⇒ "ollama:gemma4:e4b"
    System       string            // global generation system prompt
    RuleSystem   map[string]string // tangine rule ID → extra system coaching when that rule was the FAIL root cause
    LLM          llm.Backend       // injected backend (tests); when set, --model is ignored
    Escalate     llm.Backend       // stronger fallback; used once a FAIL RootCause hits EscalateOn (Log-derived latch)
    EscalateOn   []string          // FAIL RootCause IDs that promote an item to Escalate ("" ⇒ never)
    MaxGenFails  int               // circuit-breaker: consecutive generation-failure before abort (0 ⇒ 3)
}
```


- **Backends** (`pkg/llm`): **HTTP** — `ollama:<model>` (local, no key, `num_ctx` auto-sized from prompt
  length), `xai:<model>`/`gemini:<model>` (OpenAI-compat / Gemini, **env-only** API keys); all three are
  `net/http`. **HTTP options** (struct fields; zero ⇒ prior default, fully backward-compatible): all three take
  `MaxOutputTokens int` (0 ⇒ 2048 — raise it so reasoning models like qwen3/gpt-oss aren't truncated; for ollama
  it also grows the auto-sized `num_ctx` so the window holds the larger output) and `Temperature *float64`
  (nil ⇒ 0); ollama additionally takes `Think *bool` (false ⇒ disable reasoning to save the output budget).
  Set them on the injected backend, **or via a `--model` query**: `ollama:qwen3:8b?max_output_tokens=8192&think=false`
  / `xai:grok-4?max_output_tokens=4096&temperature=0.7`. `FromFlag` parses `?k=v&…` after the model and rejects
  any key a backend doesn't accept (allowed: ollama `max_output_tokens`/`num_ctx`/`temperature`/`think`, xai &
  gemini `max_output_tokens`/`temperature`, subprocess none) — no silent caps. **Subprocess** —
  `claude:<model>`/`grok:<model>`/`codex:<model>`/`geminicli:<model>` shell
  out to a CLI via `os/exec`; auth is delegated entirely to that CLI's own login (subscription/OAuth/
  keychain/env key) so reins reads **no API key** for them. All subprocess backends share `runSubprocess`
  and the fixed no-tools preamble (`withNoToolsPreamble`); each exposes a `var exec<Name>` package seam for
  subprocess-free tests, a pointer-receiver adapter that carries an opt-in session id, and a `:<model>` or
  `:default` token (`default` ⇒ the CLI's configured model, since `FromFlag` rejects an empty model).
  Inject `llm.CallFunc` for network-free HTTP tests.
- **`claude:<model>` — Claude CLI** (`claude -p`, headless print): `--max-turns 1` pins a single-shot L0
  generator (no agentic tool loop), `--tools ""` + no-tools preamble block tool narration,
  `--permission-mode dontAsk` keeps it from blocking. Token `claude:opus`/`claude:sonnet`/`claude:default`;
  `REINS_CLAUDE_BIN` overrides the binary; envelope `--output-format json` → `result`/`session_id`/`is_error`.
- **`grok:<model>` — Grok CLI** (`grok -p`, single-turn): the claude twin (`--max-turns 1` +
  `--tools ""`/`--disable-web-search`/`--no-subagents`/`--no-memory` + preamble + `--permission-mode dontAsk`),
  reaching the same xAI models as the `xai:` HTTP backend but over the **CLI login (no API key)**. The user
  prompt travels via `--prompt-file` (grok's `-p` takes the prompt as a value; stdin is not accepted).
  Envelope `--output-format json` → `text`/`sessionId`/`stopReason` (success = `EndTurn`). `REINS_GROK_BIN`
  overrides the binary.
- **`codex:<model>` — Codex CLI** (`codex exec`, headless agent): has **no `--max-turns`**, so the single-shot
  L0 guarantee leans on `-s read-only` (block side effects) + the no-tools preamble + `--ignore-user-config`/
  `--ignore-rules` (keep `CODEX_HOME` auth, drop repo `AGENTS.md`/rules). Output is a `--json` **JSONL event
  stream**: the last `item.completed` with `agent_message` is the result text; `thread.started.thread_id`
  is the session id. The system prompt is prepended into the stdin prompt (codex has no system channel).
  Token `codex:gpt-5`/`codex:o3`/`codex:default`; `REINS_CODEX_BIN` overrides the binary.
- **`geminicli:<model>` — Gemini CLI** (`gemini -p`, headless agent): same model family as the `gemini:` HTTP
  backend but over the **Google-account login (no `GEMINI_API_KEY`)** — hence a *separate token*, since
  `gemini:` is taken by the HTTP backend. Like codex it has **no `--max-turns`**, so the single-shot L0
  guarantee leans on `--approval-mode plan` (read-only) + the no-tools preamble. The prompt rides on stdin
  (`-p ""` triggers headless; stdin carries the body). Output is `--output-format json` → `.response`
  (result) / `.error` / `.stats.tools.calls` (a `calls == 0` smoke confirms no tool was used). Token
  `geminicli:gemini-2.5-pro`/`geminicli:gemini-2.5-flash`/`geminicli:default`; `REINS_GEMINI_BIN` overrides the binary.
- **Session (subprocess backends, default fully stateless)**: each `Complete` is independent (claude
  `--no-session-persistence` / codex `--ephemeral` / grok no-resume), matching the HTTP backends and reins'
  own deterministic FAIL-feedback convergence. Opt into carrying the CLI's own conversation across a run with
  `REINS_<NAME>_SESSION=continue` — the first reply's session id is carried into later calls as `--resume`
  (claude/grok), the `exec resume <id>` subcommand (codex; the read-only flag stays at exec level, before
  the subcommand), or a reins-issued UUID via `--session-id` then `--resume latest` (geminicli). Any other
  value falls back to stateless (no forged session). Note: session mode
  double-exposes the prior attempt (model history *and* re-fed FAIL text), so stateless is recommended.

## Verification primitives

```go
textmatch.Normalize(s)                // NFC + whitespace fold + Trim (no case-fold — ToLower first if needed)
textmatch.Contains(source, token)     // substring after normalization
textmatch.MissingTokens(source, toks) // tokens absent from source (hallucination block)

temporal.Resolve(spec, ref)           // structured Spec (calendar/components/offset) + ref time.Time (injected now) → Gregorian ISO (undetermined ⇒ Determined=false)
temporal.ComponentsInAnchor(...)      // extract time components from an anchor string
```

Match source-language anchors with `Normalize` (combining marks, NFC); the recommended pattern is to
unify the output `value` in English.
