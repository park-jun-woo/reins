## tango:Subject
- this document is `Submit` of `quest`

## tango:See
- see `ratchet` from `reins/pkg/cli`
- see `domain` from `consumer/pkg/domain`

## tango:Provides
- provides `Submit`
  1. do `ratchet`.`Load` with {session: ctx["query"]["session"], out: ctx["query"]["out"]} into {store: ctx["store"]}
  2. do `domain`.`Bind` into {def: ctx["def"], opts: ctx["opts"]}
  3. do `ratchet`.`OpenQuest` with {store: ctx["store"], def: ctx["def"], opts: ctx["opts"]} into {quest: ctx["quest"]}
  4. do `ratchet`.`FindSubmission` with {quest: ctx["quest"], key: ctx["query"]["key"], in: ctx["query"]["in"]} into {turn: ctx["turn"], raw: ctx["raw"]}
  5. do `ratchet`.`Prepare` with {turn: ctx["turn"], raw: ctx["raw"]} into {gates: ctx["gates"]}
  6. for each `gate` in ctx["gates"]
    1. do `ratchet`.`Approve` with {turn: ctx["turn"]} when `제출 통과`
    2. do `domain`.`Verdict` with {gate: ctx["gate"], result: judgments["제출 통과"]} into {verdict: ctx["verdict"]}
    3. do `ratchet`.`Resolve` with {turn: ctx["turn"], verdict: ctx["verdict"]}
  7. do `ratchet`.`Record` with {turn: ctx["turn"]}
