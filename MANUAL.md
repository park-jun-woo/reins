# reins — Manual for AI Agents

A quest-CLI development framework (Go). **It moves the authority to declare "done" from the AI to a
deterministic machine gate.** *"Generation is probabilistic; verification is deterministic."*

A consumer plugs in only the domain logic (`gate.Definition`); reins supplies the ratchet, the command
skeleton, aggregation, feedback, and export. Agents are disposable; progress is cumulative and
irreversible.

---

## Core model

- **Ratchet** — a one-way state machine. Once PASS, it is irreversible; the remaining work
  monotonically decreases.
- **Gate** — a set of violation-detecting rules. Each rule fires (true) when it finds a problem and
  carries a `Fact`. Severity is a **level** (Fail/Review): a single decisive violation is FAIL.
- **Authority asymmetry** — only the machine locks PASS. L1 machine (deterministic, sole PASS
  authority) / L2 AI (skeptic, REVIEW only) / L3 human (the remainder).
- **Fact feedback** — a FAIL is not an opinion but a located, quantified value (`Fact`). It turns a
  sycophantic model toward *convergence*.

## Package map

| Package | Role | Deps |
|---|---|---|
| `pkg/quest` | Ratchet core — `Item`·`State`·`Verdict`/`Fact`·`Session`·`Apply`·`Export` | (pure) |
| `pkg/gate` | Gate contract — `Definition`·`Rule`·`Level`·`Context`·`Evaluate`(level aggregation)·`Evaluator` | quest |
| `pkg/graph` | **Defeat-graph backend** — toulmin h-Categoriser. `Graph`·`Counter`·`Supersedes`·staged eval | gate, quest, **toulmin** |
| `pkg/ground` | Network ground primitives — `HTTPBody`·`MXResolves` (injectable, snapshot) | (pure net) |
| `pkg/textmatch` | Body-containment verification — `Normalize`(NFC)·`Contains`·`MissingTokens`. Hallucination block | x/text |
| `pkg/temporal` | Time normalization — structured `Spec` → Gregorian ISO | (pure) |
| `pkg/llm` | LLM call adapters — `Backend`(ollama/xai/gemini HTTP + `claude`/`grok`/`codex`/`geminicli` subprocess)·`CallFunc`·`FromFlag`·shared `runSubprocess`/no-tools preamble·auto `num_ctx`. Generation (L0) only; never judges/locks | net/http, os/exec |
| `pkg/tangeul` | TANGEUL(.md) runtime loader — parse→validate→symbol registry→per-case toulmin graph. Drives `turn.md` and `gate.md` | gate, ground, quest, **toulmin** |
| `pkg/cli` | Cobra scaffold — `NewQuestCmd` → scan/next/submit/status/export/rules (+ opt-in `loop`); drives the `turn.md` cascade | cobra, llm, tangeul, **toulmin** |

> **toulmin isolation**: `pkg/gate` still does not import toulmin (a graph-free consumer's judgment
> stays toulmin-free). `pkg/cli` links tangeul (hence toulmin) unconditionally since Phase004 — the
> intended end of the isolation, since the turn document is interpreted at runtime.

---

## The simplest quest (4 methods + one line of main)

Implement the four `gate.Definition` methods and reins supplies the rest:

```go
type Definition interface {
    Seed(args []string) ([]*quest.Item, error)            // input → initial TODOs
    Render(s *quest.Session, it *quest.Item) (string, error)                // the authoring prompt `next` shows (read-only s.Meta)
    Prepare(s *quest.Session, it *quest.Item, raw []byte, auto bool) (gate.Context, *quest.Verdict, error) // decode a submission (short-circuit if non-nil; may update s.Meta); auto = run mode (true under the loop tick, false for manual next/submit)
    Rules() []gate.Rule                                   // the gate's violation-rule catalog
}

func main() { cli.NewQuestCmd("myquest", myDef{}, cli.Options{Version: "0.1"}).Execute() }
```

**One rule = one violation detector.** On fire it returns `(true, Fact{Where,Expected,Actual})`:

```go
var whoAnchorPresent = gate.Rule{
    Meta: gate.RuleMeta{ID: "who-anchor-present", Level: gate.LevelFail, Desc: "required who anchor is real"},
    Check: func(ctx gate.Context) (bool, quest.Fact) {
        sub := ctx.Submission.(*Event6)
        if miss := textmatch.MissingTokens(ctx.Source, sub.Who.Anchors); len(miss) > 0 {
            return true, quest.Fact{Where: "who.anchors", Expected: "source substring", Actual: miss[0]}
        }
        return false, quest.Fact{}
    },
}
```

`gate.Evaluate(rules, ctx)` aggregates fired rules by level: **any Fail→FAIL, else any Review→REVIEW,
else PASS**. Deterministic (same `(rules, ctx)` → same `Verdict`).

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

## Command skeleton (NewQuestCmd)

```
scan    input → seed N quests (for a streaming source, the consumer adds a run variant)
next    one TODO + the authoring prompt / verification context
submit  submit → gate eval → verdict → lock PASS / on FAIL emit Fact feedback
status  progress tally (PASS/REVIEW/DONE/TODO/SKIPPED/BLOCKED)
export  emit terminal results as JSONL (originals preserved, emit-once)
rules   the gate's rule catalog (auto rulebook — audit the cheese it blocks)
```

`submit` takes `--key <k>` + `--in <file>|-` (raw bytes → `Prepare` decodes). Every submit auto-emits
terminal items to `--out` (default `<name>-results.jsonl`). Tune via `Options{Out, Version,
ExtraCommands, Loop, Gate}`.
All four commands are entry points into one turn document (`turn.md`; see *Turn model* below).

---

## Unattended drive: the `loop` command (opt-in)

The same `next`→`submit` an external agent runs by hand, closed **in-process** as a generate→gate→retry
loop: an LLM generates each TODO's payload, the gate judges, FAIL feedback is fed back until PASS or
`MaxTries`. Opt in with `Options{Loop: &LoopOptions{…}}` (nil ⇒ the command is not attached, fully
backward-compatible).

```go
type LoopOptions struct {
    DefaultModel string            // "" ⇒ "ollama:gemma4:e4b"
    System       string            // global generation system prompt
    RuleSystem   map[string]string // toulmin rule ID → extra system coaching when that rule was the FAIL root cause
    LLM          llm.Backend       // injected backend (tests); when set, --model is ignored
    Escalate     llm.Backend       // stronger fallback; used once a FAIL RootCause hits EscalateOn (Log-derived latch)
    EscalateOn   []string          // FAIL RootCause IDs that promote an item to Escalate ("" ⇒ never)
    MaxGenFails  int               // circuit-breaker: consecutive generation-failure / judgment-miss ticks before abort (0 ⇒ 3)
}
```

The loop (`loop [--model backend:model] [--max-items N]`) is one **entry point** of the turn graph
(see *Turn model* below): every tick runs one turn (compose→generate→judge→record) driven by
`turn.md`, until all items are terminal.

```
for !questComplete() {                                     // `퀘스트 완료` (all items terminal)
    it := s.NextTODO()
    // one auto tick == one turn, driven by turn.md:
    //   조립.composeFromLog   → (system, prompt) assembled from the Log alone
    //   생성.complete         → backend.Complete(system, prompt)   (LLM generates, L0)
    //   게이트.제출 통과       → judge (Evaluate; PASS only via 래칫.lockPass)
    //   래칫.recordAttempt    → Apply + Save + export (the one irreversible step)
}
```

There is no in-memory feedback: turn N's compose input is the persistent `Item.Log` of turn N-1
alone (`composeFromLog`). `next`/`submit`/`loop` are three entry points into the *same* turn document,
so swapping drivers mid-quest yields a byte-identical prompt for the same Log state (proven by the
driver-swap golden E2E, `pkg/cli/turn_driver_swap_test.go`).

- **Generation errors consume no try** — a backend failure is recorded to the Log as a
  `KindGenerateError` Attempt (audit trail preserved) but leaves `Tries` unchanged; the item stays
  TODO. `Tries` counts gate FAIL verdicts only. Termination for a persistent outage is the **loop
  circuit breaker**, not `MaxTries`: `LoopOptions.MaxGenFails` (0 ⇒ 3) consecutive generation
  failures / judgment misses on one item abort `loop` with an error, leaving the item TODO (an
  operational outage, not the item's fault). Compose anchors on the last *judged* Attempt
  (`lastJudged` skips trailing generation errors), so a prior FAIL's feedback — not the infra error —
  is what the retry sees.
- **Escalation is Log-derived** — no persistent latch, no loop-local variable: every turn recomputes
  "does any prior FAIL RootCause fall in `EscalateOn`?" from the Log and picks `Escalate` vs the
  primary backend accordingly. Restart tolerance is free: same binary + same Log ⇒ same backend
  choice. Empty `EscalateOn` ⇒ never escalate, even when `Escalate` is set.
- **Authority asymmetry holds** — the LLM is only the generator (L0). **Only the gate locks PASS.** The
  loop calls `quest.Apply`; on the `MaxTries`-th FAIL it locks DONE → `NextTODO` drops it → the loop
  terminates (monotone convergence). The framework exposes no API to grant the LLM PASS authority.
- **`Verdict.RootCause`** (additive, backward-compatible field) names the rule that caused FAIL/REVIEW —
  set deterministically on **both** paths: flat `gate.Evaluate` (first fired Fail rule's ID) and the
  graph backend (`selectRootCause`'s top counter). `RuleSystem[RootCause]` turns it into rule-specific
  coaching on retry.
- **Feedback parity** — the FAIL text fed to the model is the very string `submit` prints
  (`renderVerdict`/`renderVerdictText` shared), so human-visible and model-visible feedback never drift.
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

---

## Turn model (`turn.md`) & gate.md opt-in

reins drives every quest through one framework document, `pkg/cli/turn.md` (a TANGEUL doc, embedded
via `go:embed`, interpreted at runtime by `pkg/tangeul`). It defines the turn as a four-stage cascade
and the two facts that make drivers interchangeable:

> **Turn N = the Nth recorded Attempt. Turn N's compose input is turn N-1's persistent Log alone.**

| Stage | turn.md symbol | Go binding (registry) |
|---|---|---|
| compose  | `조립.composeFromLog`   | Log → `(system, prompt)` (pure) |
| generate | `생성.complete`         | `llm.Backend.Complete` (L0; escalation picks the backend from the Log) |
| judge    | `게이트.제출 통과`        | `Evaluate` (pure; PASS lock authority is `래칫.lockPass` alone) |
| record   | `래칫.recordAttempt`     | `Apply` + Save + export (the one irreversible step) |

`next`/`submit`/`loop` are three entry points into this document; `자동 구동` (`구동.isAuto`, set only
by the internal tick driver) is the single rule that separates manual from automatic. Auditing "how
does loop differ from next?" is reading that one rule, not two code paths. The authority asymmetry is
auditable in the document itself: exactly one edge triggers `래칫.lockPass` (sourced from the machine
judgment `게이트 통과`), and the `생성` alias binds no lock action — no document edit can lock through
a symbol the registry does not expose.

**Gate document opt-in (`Options{Gate}`).** By default a quest judges with its `Definition`
(`Evaluator` graph or `Rules()` aggregation), adapted into the `게이트.제출 통과` slot with no consumer
change. A quest may instead move its *judgment* into a per-quest TANGEUL **`gate.md`** document
(`Seed`/`Prepare` stay Go — decision 6) by supplying `Options{Gate: &GateOptions{…}}`:

```go
type GateOptions struct {
    Src      []byte                 // gate.md source (go:embed it; single binary)
    Path     string                 // display path for load errors; read via os.ReadFile when Src == nil
    Case     string                 // entry case; "" ⇒ "제출 통과"
    Registry *tangeul.Registry      // gate predicate bindings (RulePred registrations)
    Provider tangeul.GroundProvider // ground name → value (nil ⇒ no ground)
    Resolver ground.Resolver        // snapshot network seam (nil ⇒ real network)
}
```

The document + registry are whole-checked once at command start (a symbol/document mismatch is an
immediate command error). Bind existing `gate.Rule`s as document predicates with
`tangeul.RulePred(r gate.Rule, needs ...string)` — `Pred.ID` inherits `RuleMeta.ID` (continuity of
the `RootCause`/`RuleSystem` keys) and ground dependencies are declared in the `needs` args, not on
the document surface. Reference consumer: **comail** — `comail/main.go` (go:embeds `gate.md` into
`Options.Gate`), `comail/gate_registry.go` (8 predicates bound under the `검사` alias),
`comail/internal/comailquest/provider.go` (the `tangeul.GroundProvider`).

**Breaking changes (v0.4.0).** reins now builds on the toulmin engine module
`github.com/park-jun-woo/toulmin/go` (import `github.com/park-jun-woo/toulmin/go/pkg/toulmin`) and
its current rule form `func(toulmin.Context, toulmin.Specs) (float64, any)` — the verdict is in
[-1, 1], positive means the rule holds (reins predicates return 1 or -1). The legacy
`(bool, any)` form is gone from reins: `graph.(*Graph).Warrant` takes the float64 form, and
`tangeul.PredFunc` (hence `tangeul.Pred.Fn`) is now `func(toulmin.Context, toulmin.Specs) (float64, any)`.
Rewrite a predicate's `return true, ev` as `return 1.0, ev` and `return false, ev` as `return -1.0, ev`.
`gate.Rule.Check` (`(bool, quest.Fact)`) is unchanged.

**Breaking changes (v0.3.1).** `Render`'s contract narrows to "authoring prompt + verification
context only" — the standard failure tail is owned by `composeFromLog`, so a `Definition` must not
reconstruct its own tail from the previous Log entry (doing so double-exposes it on the next/loop
prompt; see the `gate.Definition.Render` doc comment). `quest.MetaLoop` is removed — the old loop
seam flag on the session is gone because compose is Log-only and nothing may seam through the
session. The run mode a Definition still needs at `Prepare` time (e.g. to write a generated
artifact to disk only under the loop) now arrives as an explicit `auto bool` argument to `Prepare`,
derived from the turn ctx's `ctxAuto` (true under the internal tick driver, false for manual
next/submit) — an argument, not persisted state, so determinism and Log-only compose hold.

---

## Advanced: the defeat-graph backend (pkg/graph)

Use it when rules are **not independent** (one violation makes another moot). If a `Definition`
implements `gate.Evaluator` (`Evaluate(ctx) quest.Verdict`), reins takes that path instead of
`Rules()` (`Rules()` is kept for the `rules` catalog). **If level aggregation suffices, do not use the
graph** (it is overkill).

Topology: **one tautology PASS warrant + every violation = a Counter that attacks the warrant**.

```go
g := graph.NewGraph("myquest")
pass   := g.Warrant(alwaysTrue)                          // always-active PASS warrant
fmtR   := g.Counter(ruleEmailFormat,      gate.LevelFail).Attacks(pass)
holder := g.Counter(ruleSourceLacksEmail, gate.LevelFail).Attacks(pass)
free   := g.Counter(ruleFreemail,         gate.LevelReview).Attacks(pass)

fmtR.Supersedes(holder)     // bad format → drop the source check from the tally (precedence)
free.Supersedes(holder)     // freemail → absorb the source check → preserve REVIEW
```

- **`.Supersedes(...)`** = reins-side deterministic precedence (an active upstream counter excludes a
  downstream one from the tally). It replaces hand-rolled guards. (toulmin's `Attacks` defeat only
  lowers the verdict float and cannot clear *Activated*, so crisp precedence goes through Supersedes.)
- **`.Attacks(target)`** = a toulmin graph edge (for the verdict/contest). Violation→warrant is Attacks.
- Decision: `g.Evaluate(ctx)` takes *active counters − superseded = remaining* and aggregates them by
  Level → `Verdict` (+ the walkthrough `Feedback`). With zero edges it equals `gate.Evaluate`
  (`graph.FromRules(rules)`).

### Side effects / network: ground provider + staged eval (G5)

Do not put side effects (HTTP/DNS) inside rules. reins provides **ground primitives**:

```go
snap := ground.NewSnapshot(nil)                 // nil = real net; tests inject a fake Resolver
// a counter declares its ground dependency → automatic tier classification
holder := g.Counter(ruleSourceLacksEmail, gate.LevelFail).Attacks(pass).Needs("source-body")
mx     := g.Counter(ruleMxMissing,        gate.LevelFail).Attacks(pass).Needs("mx")

// the consumer maps a ground name → the actual resolve
provider := func(name string, ctx gate.Context, snap *ground.Snapshot) (string, error) {
    c := ctx.Submission.(*Candidate)
    switch name {
    case "source-body": return snap.HTTPBody(c.Source)
    case "mx":          b, e := snap.MXResolves(domain(c.Email)); return fmt.Sprint(b), e
    }
    return "", fmt.Errorf("unknown ground %q", name)
}
v := g.EvaluateStaged(ctx, snap, provider)
```

- **Staged**: the no-ground tier 0 is evaluated first → **if a FAIL remains, stop immediately (no
  ground is resolved = zero network)**. If clean, each ground is snapshot-resolved once → injected into
  `ctx.Grounds` → tier 1 is evaluated.
- A ground is **snapshotted/cached once per request** (re-reading the same URL is still one call).
  Rules read `ctx.Grounds["source-body"]` and stay pure. A resolve failure is a deterministic FAIL Fact.
- Inject the `ground.Resolver` interface (`Fetch`/`LookupMX`) so tests are deterministic with no
  network.

### Walkthrough feedback (Verdict.Feedback)

On FAIL/REVIEW, graph evaluation fills `Verdict.Feedback` with an **agent-facing walkthrough** — not a
flat Fact list but *"why you lost + what to change to win"*:

```
FAIL. root cause = email-format (remaining active FAIL, upstream).
  Fact: where=email expected="valid email format" actual="not-an-email"
  source-lacks-email: superseded by email-format → side-branch.
  → to flip the verdict, clear email-format.
```

The cli `submit` prints `Feedback` when present, otherwise the Fact list (backward-compatible for
level-aggregation consumers).

---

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

---

## Conventions (philosophy)

- **State the deterministic gate** — judge from input alone; only the machine locks PASS.
- **Rules are violation detectors; severity is a level** — never fake a hard check with a weight
  (continuous weighting is for the graph's genuine contest only).
- **Cheese defense first** — for every answer to "how would I fool this gate?", add one rule (audited
  by the auto catalog).
- **Side effects through ground, rules stay pure** — the network is owned by reins ground primitives,
  isolated by staged eval.
- **No N=1 abstraction** — freeze a new abstraction only after a second consumer validates it.

## Quick decision guide

| Situation | Use |
|---|---|
| Independent rules, simple gate | `gate.Rule` + `Rules()` (level aggregation) |
| Inter-rule precedence / root-cause feedback | `pkg/graph` + `Evaluator` + `Supersedes` |
| Side-effect verification (HTTP/DNS) | `pkg/ground` + `.Needs()` + `EvaluateStaged` |
| Block body hallucination | `textmatch.MissingTokens` |
| Date/time normalization | `pkg/temporal` |
| Short-circuit an untrusted submission | `Prepare`'s `short` verdict (`OutSkip`/`OutBlock`) |
| A streaming source instead of a one-shot seed | the consumer adds a `run` command (not yet shipped by reins) |
| Unattended drive (LLM generates, gate judges) | `Options{Loop}` + `pkg/llm` — the opt-in `loop` command; rule-specific coaching via `RuleSystem`/`Verdict.RootCause` |
| Judgment as an auditable TANGEUL document | `Options{Gate: &GateOptions{…}}` + `tangeul.RulePred` (reference: `comail/gate.md`) |
