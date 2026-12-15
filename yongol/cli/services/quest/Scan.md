## tango:Subject
- this document is `Scan` of `quest`

## tango:See
- see `ratchet` from `reins/pkg/cli`
- see `domain` from `consumer/pkg/domain`

## tango:Provides
- provides `Scan`
  1. do `ratchet`.`Load` with {session: ctx["query"]["session"], out: ctx["query"]["out"]} into {store: ctx["store"]}
  2. do `domain`.`Bind` into {def: ctx["def"], opts: ctx["opts"]}
  3. do `ratchet`.`OpenQuest` with {store: ctx["store"], def: ctx["def"], opts: ctx["opts"]} into {quest: ctx["quest"]}
  4. do `ratchet`.`Seed` with {quest: ctx["quest"], inputs: ctx["request"]["inputs"]}
