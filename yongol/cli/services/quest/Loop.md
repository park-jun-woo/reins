## tangdown:주제
- 이 문서는 `quest` 의 `Loop` 이다

## tangdown:참조
- `ratchet` 는 `reins/pkg/cli` 에서 참조한다
- `domain` 는 `consumer/pkg/domain` 에서 참조한다
- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙
- `저장된 시도 한도 도달` 은 {value: 맥락["turn"]["Tries"], target: 맥락["turn"]["TryLimit"]} 을 기준으로 하는 `expression`.`IsAtLeast` 쓰는 규칙이다
- `승격 원인 기록` 은 {value: 맥락["turn"]["CauseSeen"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `승격 모델 없음` 은 {value: 맥락["turn"]["HasFallback"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `생성 실패` 는 {value: 맥락["failed"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다

- `생성 실패 누적` 은 {value: 맥락["turn"]["FailureNumber"], target: 맥락["turn"]["FailureLimit"]} 을 기준으로 하는 `expression`.`IsAtLeast` 쓰는 규칙이다
- `생성 성공` 은 {value: 맥락["failed"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다

## tangdown:사안
- `시도 소진 복구` 의 경우에
  1. `저장된 시도 한도 도달` 은 일반 규칙이다

- `모델 승격` 의 경우에
  1. `승격 원인 기록` 은 일반 규칙이다
  2. `승격 모델 없음` 은 예외 규칙이다
  3. `저장된 시도 한도 도달` 은 예외 규칙이다
  4. `승격 모델 없음` 이면 `승격 원인 기록` 무효다
  5. `저장된 시도 한도 도달` 이면 `승격 원인 기록` 무효다

- `연속 장애 중단` 의 경우에
  1. `생성 실패 누적` 은 일반 규칙이다
  2. `생성 성공` 은 예외 규칙이다
  3. `생성 성공` 이면 `생성 실패 누적` 무효다

- `생성 재시도` 의 경우에
  1. `생성 실패` 는 일반 규칙이다
  2. `생성 실패 누적` 은 예외 규칙이다
  3. `생성 실패 누적` 이면 `생성 실패` 무효다

## tangdown:업무
- `Loop` 를 한다면
  1. {session: 맥락["query"]["session"], out: 맥락["query"]["out"]} 로 `ratchet`.`Load` 해서 {store: 맥락["store"]} 에 쓴다
  2. `domain`.`Bind` 해서 {def: 맥락["def"], opts: 맥락["opts"]} 에 쓴다
  3. {store: 맥락["store"], def: 맥락["def"], opts: 맥락["opts"]} 로 `ratchet`.`OpenQuest` 해서 {quest: 맥락["quest"]} 에 쓴다
  4. {quest: 맥락["quest"], model: 맥락["query"]["model"], limit: 맥락["query"]["max-items"]} 로 `ratchet`.`Candidates` 해서 {turns: 맥락["turns"]} 에 쓴다
  5. 맥락["turns"] 의 각 `turn` 에 대하여
    1. `시도 소진 복구` 면 {turn: 맥락["turn"]} 로 `ratchet`.`RecoverExhausted` 해서 {submissions: 맥락["submissions"], failed: 맥락["failed"]} 에 쓴다
    2. `모델 승격` 이면 {turn: 맥락["turn"]} 로 `ratchet`.`Escalate` 한다
    3. `시도 소진 복구` 가 아니면 {turn: 맥락["turn"]} 로 `ratchet`.`Compose` 해서 {system: 맥락["system"], prompt: 맥락["prompt"]} 에 쓴다
    4. `시도 소진 복구` 가 아니면 {turn: 맥락["turn"], system: 맥락["system"], prompt: 맥락["prompt"]} 로 `ratchet`.`Complete` 해서 {submissions: 맥락["submissions"], failed: 맥락["failed"]} 에 쓴다
    5. `연속 장애 중단` 이면 {turn: {attempt: 맥락["turn"], final: true}} 로 `ratchet`.`RecordOutage` 한다
    6. `생성 재시도` 면 {turn: {attempt: 맥락["turn"], final: false}} 로 `ratchet`.`RecordOutage` 한다
    7. 맥락["submissions"] 의 각 `raw` 에 대하여
      1. {turn: 맥락["turn"], raw: 맥락["raw"]} 로 `ratchet`.`Prepare` 해서 {gates: 맥락["gates"]} 에 쓴다
      2. 맥락["gates"] 의 각 `gate` 에 대하여
        1. `제출 통과` 면 {turn: 맥락["turn"]} 로 `ratchet`.`Approve` 한다
        2. {gate: 맥락["gate"], result: 판정["제출 통과"]} 로 `domain`.`Verdict` 해서 {verdict: 맥락["verdict"]} 에 쓴다
        3. {turn: 맥락["turn"], verdict: 맥락["verdict"]} 로 `ratchet`.`Resolve` 한다
      3. `마지막 시도` 면 {turn: {attempt: 맥락["turn"], final: true}} 로 `ratchet`.`Record` 한다
      4. `마지막 시도` 가 아니면 {turn: {attempt: 맥락["turn"], final: false}} 로 `ratchet`.`Record` 한다
  6. {quest: 맥락["quest"]} 로 `ratchet`.`LoopSummary` 한다
