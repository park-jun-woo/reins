## tangdown:주제
- 이 문서는 `quest` 의 `Submit` 이다

## tangdown:참조
- `ratchet` 는 `tomun/pkg/cli` 에서 참조한다
- `domain` 는 `consumer/pkg/domain` 에서 참조한다

- `비교` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙
- `시도 한도 도달` 은 {value: 맥락["turn"]["TryNumber"], target: 맥락["turn"]["TryLimit"]} 을 기준으로 하는 `비교`.`IsAtLeast` 쓰는 규칙이다

## tangdown:사안
- `마지막 시도` 의 경우에
  1. `시도 한도 도달` 은 일반 규칙이다

## tangdown:업무
- `Submit` 를 한다면
  1. {session: 맥락["query"]["session"], out: 맥락["query"]["out"]} 로 `ratchet`.`Load` 해서 {store: 맥락["store"]} 에 쓴다
  2. `domain`.`Bind` 해서 {def: 맥락["def"], opts: 맥락["opts"]} 에 쓴다
  3. {store: 맥락["store"], def: 맥락["def"], opts: 맥락["opts"]} 로 `ratchet`.`OpenQuest` 해서 {quest: 맥락["quest"]} 에 쓴다
  4. {quest: 맥락["quest"], key: 맥락["query"]["key"], in: 맥락["query"]["in"]} 로 `ratchet`.`FindSubmission` 해서 {turn: 맥락["turn"], raw: 맥락["raw"]} 에 쓴다
  5. {turn: 맥락["turn"], raw: 맥락["raw"]} 로 `ratchet`.`Prepare` 해서 {gates: 맥락["gates"]} 에 쓴다
  6. 맥락["gates"] 의 각 `gate` 에 대하여
    1. `제출 통과` 면 {turn: 맥락["turn"]} 로 `ratchet`.`Approve` 한다
    2. {gate: 맥락["gate"], result: 판정["제출 통과"]} 로 `domain`.`Verdict` 해서 {verdict: 맥락["verdict"]} 에 쓴다
    3. {turn: 맥락["turn"], verdict: 맥락["verdict"]} 로 `ratchet`.`Resolve` 한다
  7. `마지막 시도` 면 {turn: {attempt: 맥락["turn"], final: true}} 로 `ratchet`.`Record` 한다
  8. `마지막 시도` 가 아니면 {turn: {attempt: 맥락["turn"], final: false}} 로 `ratchet`.`Record` 한다
