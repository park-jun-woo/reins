<p align="center">
  <img src="docs/reins.webp" alt="reins — 확률적으로 생성한 결과를 기계가 검증하고 PASS로 확정해 진척을 쌓아 간다" width="100%">
</p>

# reins

[![Version](https://img.shields.io/badge/version-v0.4.0-blue.svg)](https://github.com/park-jun-woo/reins/releases)
[![MIT License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![skills.sh](https://skills.sh/b/park-jun-woo/reins)](https://skills.sh/park-jun-woo/reins)

**Go로 작성한 퀘스트 CLI 개발 프레임워크**다. 완료 판정 권한을 기계에 맡긴다.
*“생성은 확률적이고 검증은 결정적이다.”* [how-make-quest](https://www.parkjunwoo.com/tech/how-make-quest.md) 방법론을 재사용할 수 있게 구현했다.

여러 단계에 걸친 업무에서 AI가 스스로 완료를 판정하면 일찍 끝내기 쉽다. reins는 결정적으로 작동하는 **게이트**에 완료 판정을 맡긴다. 생성 결과가 불안정해도 완료 판정을 신뢰할 수 있으며 에이전트를 교체해도 진행 상황은 쌓인다.

> 아래는 개요다. 상세 API와 패턴은 **[에이전트용 설명서](MANUAL.md)**를 참고한다.

## 빠른 시작

**1. 스킬 설치(권장)** 코딩 에이전트에 퀘스트 작성법을 제공한다.

```bash
npx skills add park-jun-woo/reins
```

**2. 에이전트에 작성 요청** Claude Code나 Codex에 다음처럼 요청한다.

```
/reins-quest Build a quest that summarizes Common Crawl news by the 5W1H principle (who/what/when/where/why/how)
```

에이전트가 [SKILL.md](SKILL.md)를 읽고 `gate.Definition`의 뼈대를 만든다.

**3. 직접 작성** 라이브러리를 추가하고 `gate.Definition`의 메서드 4개를 구현한 다음 `main`에 한 줄로 연결한다.

```bash
go get github.com/park-jun-woo/reins@latest
```

```go
func main() {
    cli.NewQuestCmd("myquest", myDef{}, cli.Options{Version: "0.1"}).Execute()
}
```

`scan / next / submit / status / export / rules`와 선택 명령 `loop`를 사용할 수 있다. 게이트 구성은 [퀘스트 만들기](#퀘스트-만들기), 전체 절차는 [SKILL.md](SKILL.md)를 참고한다.

## 핵심 원리

- **래칫**은 한 방향으로만 움직이는 상태 기계다. PASS를 되돌릴 수 없어 남은 작업량이 늘지 않는다(`remaining(t+1) ≤ remaining(t)`).
- **게이트**는 위반 탐지 규칙의 모음이다. 문제를 찾으면 규칙은 true와 사실(`Fact`)을 전달한다. `Evaluate`는 등급(Fail/Review)에 따라 PASS/REVIEW/FAIL을 결정한다. Fail이 하나라도 있으면 FAIL이다.
- **권한 분리** L1 기계만 PASS를 확정한다. L2 AI는 REVIEW만 요청하고 L3 사람이 남은 판단을 맡는다.
- **사실 기반 피드백** FAIL의 위치와 기대값, 실제 값을 `Fact`로 알려 모델이 피드백에 맞춰 수렴하게 한다.

## 게이트 구현 두 가지

| 구현 | 용도 | 동작 |
|---|---|---|
| **등급 집계**(`pkg/gate`) | 독립 규칙과 단순 게이트 | `Rule` 목록을 `Evaluate`로 집계한다. Fail이 있으면 FAIL, 그다음 Review가 있으면 REVIEW, 나머지는 PASS다. |
| **반박 그래프**(`pkg/graph`) | 규칙 우선순위와 원인 피드백 | toulmin h-Categoriser에서 항상 참인 PASS 근거에 위반 규칙을 반박으로 연결하고 `Supersedes`로 우선순위를 선언한다. 간선이 없으면 등급 집계와 같다. |

`Definition`이 `gate.Evaluator`를 구현하면 그래프를 사용한다. `pkg/ground`와 단계별 평가로 HTTP와 DNS 작업을 분리한다. 비용이 낮은 검사에서 실패하면 네트워크에 접근하지 않는다. `Verdict.Feedback`으로 실패 이유와 수정 방법을 전달한다.

> `pkg/graph`와 `pkg/ground`만 toulmin에 의존한다. toulmin은 reins를 참조하지 않는다. `pkg/gate`와 `pkg/cli`에서 그래프를 쓰지 않으면 toulmin을 링크하지 않는다.

## 구성 (`pkg/`)

| 패키지 | 역할 | 의존성 |
|---|---|---|
| `pkg/textmatch` | `Normalize`(NFC)·`Contains`·`MissingTokens`로 본문 포함 여부를 검사해 환각 방지 | x/text |
| `pkg/temporal` | 달력, 구성 요소, 오프셋을 담은 `Spec`을 그레고리력 ISO로 정규화 | 없음 |
| `pkg/quest` | 래칫 핵심 `State`·`Item`·`Verdict`/`Fact`·`Apply`·`Session`·`Export` | 없음 |
| `pkg/gate` | 게이트 계약 `Definition`·`Rule`·`Context`·`Evaluate`(등급 집계)·`Evaluator`(그래프 연결) | quest |
| `pkg/graph` | 반박 그래프 `Graph`·`Warrant`·`Counter`·`Attacks`·`Supersedes`·`EvaluateStaged` | gate, quest, toulmin |
| `pkg/ground` | 요청별 스냅숏과 `Resolver` 주입을 지원하는 `HTTPBody`·`MXResolves` | net |
| `pkg/llm` | 생성(L0) 전용 어댑터. ollama/xai/gemini는 HTTP와 환경 변수 키, claude/grok/codex/geminicli는 CLI 로그인 사용. num_ctx 자동 조절 | net/http, os/exec |
| `pkg/cli` | Cobra의 `NewQuestCmd`로 scan/next/submit/status/export/rules와 선택 명령 `loop` 구성 | cobra, quest, gate, llm |

## how-make-quest의 표준 명령

```
scan    Seed N quests from input + initialize Progress (for streaming sources the consumer adds a run variant)
next    Emit one TODO + its authoring prompt and verification context
submit  Submit → gate evaluation → verdict → PASS lock / on FAIL, Fact + walkthrough feedback
status  Progress aggregate (PASS/REVIEW/DONE/TODO/SKIPPED/BLOCKED …)
export  Emit terminal results as JSONL (source preserved, emit-once ratchet)
rules   Print the gate's rule catalog (auto-rulebook — audit the list of cheeses it blocks)
loop    (opt-in) the automatic repeat of submit — the LLM generates, the gate judges and locks (below)
```

## 선택 기능 `loop`로 무인 실행

외부 에이전트가 `next`와 `submit`을 반복하는 과정을 CLI에 맡긴다. LLM이 생성하고 게이트가 판정한다. `cli.Options{Loop: &cli.LoopOptions{…}}`를 지정해야 명령이 추가되므로 기존 동작은 유지된다.

```
for each remaining TODO:
  system = global + RuleSystem[the root-cause rule of the previous FAIL]   # per-rule coaching
  raw    = backend.Complete(system, Render(it)+feedback)                    # LLM generates (L0)
  verdict = gate verdict → ratchet Apply → export                          # same path as submit
  on FAIL, feed the feedback (identical to submit's output) back and retry (<MaxTries); otherwise lock → next
```

- LLM은 생성(L0)만 맡고 게이트만 PASS를 확정한다. MaxTries를 넘기면 DONE으로 확정해 반복을 끝낸다.
- 두 구현 모두 `Verdict.RootCause`에 실패 원인을 기록한다. 해당 규칙에 맞춘 지시를 다음 실행에 전달한다.
- HTTP는 `--model ollama:gemma4:e4b`(기본), `xai:…`, `gemini:…`를 지원한다. 로컬 ollama는 키가 필요 없으며 프롬프트 길이로 num_ctx를 조절한다. `claude:…`, `grok:…`, `codex:…`, `geminicli:…`는 CLI 로그인으로 한 번씩 생성한다. 세션 유지에는 `REINS_<NAME>_SESSION=continue`를 설정한다.
- HTTP에서는 `--model ollama:qwen3:8b?max_output_tokens=8192&think=false`처럼 출력 한도, 온도, 추론을 지정한다. 추론이 잘리면 `max_output_tokens`를 높인다. ollama의 `num_ctx`도 함께 늘어난다. 0은 기존 기본값(2048, 온도 0)을 유지하며 알 수 없는 키는 오류다.

```bash
ccnews run --max-warcs 1                 # seed (streaming ingestion)
ccnews loop --model ollama:gemma4:e4b    # gemma4 generates the remaining TODOs → gate judges
```

## 퀘스트 만들기

`gate.Definition`의 메서드 4개만 구현하면 reins가 래칫, 명령 구성, 집계와 내보내기를 제공한다.

```go
type Definition interface {
    Seed(args []string) ([]*quest.Item, error)            // input → initial TODO seeds
    Render(s *quest.Session, it *quest.Item) (string, error)                // the authoring prompt + verification context that next shows
    Prepare(s *quest.Session, it *quest.Item, raw []byte) (gate.Context, *quest.Verdict, error) // decode the submission (short-circuit if short)
    Rules() []gate.Rule                                   // the gate's violation-rule catalog
}

func main() { cli.NewQuestCmd("myquest", myDef{}, cli.Options{}).Execute() }
```

```go
// One cheese-defense rule = one violation detector. Found a new cheese → add one rule and the gate grows.
var whoAnchorPresent = gate.Rule{
    Meta: gate.RuleMeta{ID: "who-anchor-present", Level: gate.LevelFail, Desc: "the required who anchor exists in the source"},
    Check: func(ctx gate.Context) (bool, quest.Fact) {
        sub := ctx.Submission.(*Event6)
        if miss := textmatch.MissingTokens(ctx.Source, sub.Who.Anchors); len(miss) > 0 {
            return true, quest.Fact{Where: "who.anchors", Expected: "a source substring", Actual: miss[0]}
        }
        return false, quest.Fact{}
    },
}
```

규칙 우선순위, 원인 피드백, 네트워크 검증이 필요하면 그래프(`pkg/graph`, `gate.Evaluator`, `pkg/ground`)를 사용한다. [설명서](MANUAL.md)를 참고한다.

## 구현 현황

v1의 8개 패키지가 `go build`와 `go test`를 통과했다. `filefunc validate` 0/0, `tsma` TODO 0건(모든 함수 포함), gofmt 검사 통과. 등급 집계, toulmin 반박 그래프, 근거 수집과 단계별 평가, `loop` 무인 생성·검증(`pkg/llm`, ollama/xai/gemini)을 구현했다.

첫 적용 사례인 이메일 수집 도구 `comail`에서 scan/next/submit/status/export, 그래프 판정, Supersedes, 피드백, 실제 네트워크 단계별 평가, 래칫 확정까지 실행했다. 설계는 `plans/reins/Phase007-toulmin-gate.md`에 있다.

## 저장소 구성

- `pkg/` 프레임워크 Go 모듈(`github.com/park-jun-woo/reins`)
- `MANUAL.md` AI 에이전트용 상세 설명서
- `plans/reins/` 설계 문서. Phase001–006은 v1 기본 구성, Phase007은 toulmin 그래프, Phase008은 페이로드 복원, Phase009는 loop(이전 이름 agent) 명령과 `pkg/llm`을 다룬다.
- `plans/ccnews/`·`plans/comail/` 적용 사례별 설계 및 이식 단계
- `comail/`과 `ccnews/`는 독립 go.mod가 있는 모듈이다. reins를 가져와 도메인만 구현한다. comail은 그래프로 이식했고 ccnews는 이식 설계 중이다.

## 설계 원칙

- 입력만으로 판정하는 게이트를 명시하고 기계에만 PASS 권한을 부여한다.
- 규칙은 위반을 탐지하고 등급으로 심각도를 표시한다. 연속 가중치는 실제 경합(L2 합의)에만 사용한다.
- 게이트를 속일 방법마다 방어 규칙 하나를 두고 자동 목록으로 감사한다.
- 네트워크는 근거 수집 단계에 격리하고 규칙은 순수하게 유지한다.
- 두 번째 적용 사례(`ccnews`)로 검증한 뒤 추상화를 확정한다.
