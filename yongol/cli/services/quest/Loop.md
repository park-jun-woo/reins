## tango:Subject
- this document is `Loop` of `quest`

## tango:See
- see `ratchet` from `reins/pkg/cli`
- see `domain` from `consumer/pkg/domain`
- see `expression` from `tangostd/expression`

## tango:Rules
- `generation error` uses `expression`.`IsTrue` with {value: ctx["failed"]}

## tango:Cases
- in case of `generation failed`
  1. `generation error` is a general rule

## tango:Provides
- provides `Loop`
  1. do `ratchet`.`Load` with {session: ctx["query"]["session"], out: ctx["query"]["out"]} into {store: ctx["store"]}
  2. do `domain`.`Bind` into {def: ctx["def"], opts: ctx["opts"]}
  3. do `ratchet`.`OpenQuest` with {store: ctx["store"], def: ctx["def"], opts: ctx["opts"]} into {quest: ctx["quest"]}
  4. do `ratchet`.`Turns` with {quest: ctx["quest"], model: ctx["query"]["model"], limit: ctx["query"]["max-items"]} into {turns: ctx["turns"]}
  5. for each `turn` in ctx["turns"]
    1. do `ratchet`.`Compose` with {turn: ctx["turn"]} into {system: ctx["system"], prompt: ctx["prompt"]}
    2. do `ratchet`.`Complete` with {turn: ctx["turn"], system: ctx["system"], prompt: ctx["prompt"]} into {submissions: ctx["submissions"], failed: ctx["failed"]}
    3. do `ratchet`.`RecordOutage` with {turn: ctx["turn"]} when `generation failed`
    4. for each `raw` in ctx["submissions"]
      1. do `ratchet`.`Prepare` with {turn: ctx["turn"], raw: ctx["raw"]} into {gates: ctx["gates"]}
      2. for each `gate` in ctx["gates"]
        1. do `ratchet`.`Approve` with {turn: ctx["turn"]} when `제출 통과`
        2. do `domain`.`Verdict` with {gate: ctx["gate"], result: judgments["제출 통과"]} into {verdict: ctx["verdict"]}
        3. do `ratchet`.`Resolve` with {turn: ctx["turn"], verdict: ctx["verdict"]}
      3. do `ratchet`.`Record` with {turn: ctx["turn"]}
  6. do `ratchet`.`LoopSummary` with {quest: ctx["quest"]}
