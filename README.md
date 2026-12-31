<p align="center">
  <img src="docs/reins.webp" alt="reins — 확률적으로 생성한 결과를 기계가 검증하고 PASS로 확정해 진척을 쌓아 간다" width="100%">
</p>

# reins

[![Version](https://img.shields.io/badge/version-v0.5.0-blue.svg)](https://github.com/park-jun-woo/reins/releases)
[![MITNC-1.1 License](https://img.shields.io/badge/license-MITNC--1.1-blue.svg)](LICENSE)
[![skills.sh](https://skills.sh/b/park-jun-woo/reins)](https://skills.sh/park-jun-woo/reins)

**Go로 작성한 퀘스트 CLI 개발 프레임워크**다. 완료 판정 권한을 기계에 맡긴다.
*“생성은 확률적이고 검증은 결정적이다.”* [how-make-quest](https://www.parkjunwoo.com/tech/how-make-quest.md) 방법론을 재사용할 수 있게 구현했다.

여러 단계에 걸친 업무에서 AI가 스스로 완료를 판정하면 일찍 끝내기 쉽다. reins는 결정적으로 작동하는 **게이트**에 완료 판정을 맡긴다. 생성 결과가 불안정해도 완료 판정을 신뢰할 수 있으며 에이전트를 교체해도 진행 상황은 쌓인다.

> 아래는 개요다. 상세 API와 패턴은 **[에이전트용 설명서](MANUAL.md)**를 참고한다.

## 용골 CLI

같은 상위 폴더에 reins와 이를 사용하는 프로젝트를 둔다. 프로젝트의 `yongol/manifest.yaml`에 `extends: ../../reins/yongol`을 지정해 [퀘스트 앱](yongol/cli)을 상속한다. OpenCLI와 한국어 TANGDOWN을 선택하고 프런트엔드는 비활성화한다.

- `yongol/cli/services/quest/`에서 추상 사안 `제출 통과`를 구현한다. [Submit](yongol/cli/services/quest/Submit.md)과 [Loop](yongol/cli/services/quest/Loop.md)가 모두 `맥락["gate"]`를 근거로 이 사안을 평가한다.
- `yongol/cli/custom/pkg/domain`의 `Funcs`에 `Bind`와 `Verdict`를 등록한다. `Bind`는 `def`(gate.Definition)와 `opts`(*cli.LoopOptions)를 반환한다. `Verdict`는 `gate`와 판정 결과 `result`를 받아 `verdict`(quest.Verdict)를 만든다. PASS는 사안의 판정과 일치해야 한다.
- [호스트](pkg/cli/funcs.go)는 세션을 읽고 대기 중인 시도를 스트림으로 제공한다. 재시도마다 새 시도가 생긴다. `--max-items`는 처리가 끝난 항목을 세며 생성 장애가 발생한 항목은 대기 상태로 남는다.

## Next와 판정

`next`는 [Next.md](yongol/cli/services/quest/Next.md)에서 `NextPrompt`를 호출한다. `Session.NextTODO`가 저장 순서대로 첫 TODO를 선택한다. 직전 제출이 실패했다면 그 뒤에 생성 장애가 있어도 같은 실패 피드백을 붙인다. 조회는 세션을 바꾸지 않는다. TODO가 없으면 `no TODO items remaining`을 출력한다.

공통 자동 루프도 매번 `NextTODO`로 항목을 선택한다. [Loop.md](yongol/cli/services/quest/Loop.md)는 저장된 시도가 이미 소진된 항목을 추가 생성 없이 DONE으로 복구한다. 그 외에는 승격 모델 설정과 실패 원인 기록을 보고 모델 승격 여부를 판정한다. 제출과 자동 루프가 공유하는 `마지막 시도` 판정은 FAIL일 때만 DONE 잠금에 사용한다.

## CLI 생성

Go 1.27.5 이상과 `yongl`을 준비한다. 추상 사안을 구현한 프로젝트의 루트에서 실행한다. 아래에서 tsma는 실제 명령 이름으로 바꾼다. 생성 시 artifacts 디렉터리가 교체된다.

```sh
yongl check yongol
yongl gen yongol artifacts
(cd artifacts/backend && GOWORK=off go install ./cmd/tsma)
```

## 명령

| 명령 | 기능 |
|---|---|
| scan [inputs...] | 고유 키로 항목 추가 |
| next | 다음 TODO와 이전 피드백 표시 |
| submit --key KEY [--in FILE] | 파일이나 표준 입력으로 받은 제출물 판정 |
| status | 상태별 건수 표시 |
| export | 처리가 끝난 항목을 한 번씩 내보내기 |
| rules | 프로젝트 규칙 목록 표시 |
| loop [--model MODEL] [--max-items N] | 대기 항목 처리 및 실패 시 재시도 |

`--session`과 `--out`으로 실행별 파일을 분리한다. 기본값은 `session.json`과 `<명령 이름>-results.jsonl`이다. `--in`에 경로를 지정하면 Prepare에 전달하고, `-`를 지정하면 표준 입력을 읽는다. 생략하면 OpenCLI 기본값을 따른다. 자동 시도에서는 생성한 내용을 전달한다.

## 구현과 검증

공통 명령은 `yongol/cli/api`, 업무는 `yongol/cli/services/quest`에 정의한다. `pkg/cli`는 업무 호출을 연결하고 `pkg/quest`는 세션 저장과 상태 전이, 내보내기를 담당한다. `pkg/gate`는 측정 계약을 정의하고 `pkg/llm`은 모델을 호출한다.

저장소 루트에서 `go test ./...`를 실행한다. 같은 상위 폴더에 TSMA가 있으면 `go test -tags=integration ./pkg/cli -run TestGeneratedQuest -count=1`로 임시 폴더에 CLI를 생성하고 합성 세션에서 Next, 재시도, 장애, 종료와 내보내기를 확인한다. Huma는 자체 Loop를 사용하므로 별도로 생성해 검증한다.
