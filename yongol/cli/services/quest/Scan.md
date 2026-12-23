## tangdown:주제
- 이 문서는 `quest` 의 `Scan` 이다

## tangdown:참조
- `ratchet` 는 `reins/pkg/cli` 에서 참조한다
- `domain` 는 `consumer/pkg/domain` 에서 참조한다

## tangdown:업무
- `Scan` 를 한다면
  1. {session: 맥락["query"]["session"], out: 맥락["query"]["out"]} 로 `ratchet`.`Load` 해서 {store: 맥락["store"]} 에 쓴다
  2. `domain`.`Bind` 해서 {def: 맥락["def"], opts: 맥락["opts"]} 에 쓴다
  3. {store: 맥락["store"], def: 맥락["def"], opts: 맥락["opts"]} 로 `ratchet`.`OpenQuest` 해서 {quest: 맥락["quest"]} 에 쓴다
  4. {quest: 맥락["quest"], inputs: 맥락["request"]["inputs"]} 로 `ratchet`.`Seed` 한다
