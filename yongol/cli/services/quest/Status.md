## tango:주제
- 이 문서는 `quest` 의 `Status` 이다

## tango:참조
- `ratchet` 는 `reins/pkg/cli` 에서 참조한다

## tango:업무
- `Status` 를 한다면
  1. {session: 맥락["query"]["session"], out: 맥락["query"]["out"]} 로 `ratchet`.`Load` 해서 {store: 맥락["store"]} 에 쓴다
  2. {store: 맥락["store"]} 로 `ratchet`.`Progress` 한다
