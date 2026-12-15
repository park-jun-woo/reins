## tango:Subject
- this document is `Status` of `quest`

## tango:See
- see `ratchet` from `reins/pkg/cli`

## tango:Provides
- provides `Status`
  1. do `ratchet`.`Load` with {session: ctx["query"]["session"], out: ctx["query"]["out"]} into {store: ctx["store"]}
  2. do `ratchet`.`Progress` with {store: ctx["store"]}
