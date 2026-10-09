# 연결한 활동의 실패로 다음 조립 진행하기

문구와 정수를 조립한 결과를 다른 활동에 넘겼을 때 새로운 실패가 드러날 수
있습니다. 작업장은 그 실패 행을 원래 입력과 함께 다음 코드 생성에 반영합니다.
`Describe`가 레코드를 조립하고 `Present`가 조건에 따라 `Decorate`를 호출하는
작은 예제로 확인했습니다.

공개 Gooo 0.6.22-dev, Go 1.27.2와 작업장 최신 main에서 실행합니다.
[PR53](https://github.com/kimjooyoon/gooo-ecosystem-workbench/pull/53)은 원본 전체
CI 37942229769의 38단계와 push 검사를 통과해 main 7d64f529에 병합·설치했습니다.
[병합·설치 관측](https://raw.githubusercontent.com/wiki/kimjooyoon/meta-ontology-go/observations/workbench-bound-assembly-feedback-merged-20261009/README.md).
저장소 루트에서:

```sh
go run ./cmd/workbench assemble --source examples/assembly-graph-feedback/source.gooo \
  --entry Present --assembly-activity Describe \
  --cases examples/assembly-graph-feedback/adaptive-cases.json --out out/graph-first
go run ./cmd/workbench construct --assembly out/graph-first \
  --holdout-cases examples/assembly-graph-feedback/holdout-cases.json --out out/graph-next
```

`--entry`는 마지막 실행 활동입니다. `--assembly-activity`는 루트 레코드 조립
활동을 사전 확인하는 이름입니다. 하나의 활동이면 기존 --entry만 사용합니다.
저장 폴더 하나에 원본 소스·입력·생성물·실행 결과가 남습니다.

인자 하나는 활동 이름(`Describe`), 여러 인자는 `Describe.input0`처럼 입력
포트 이름으로 지정합니다. 실제 native 계획의 두 형식을 확인해 연결합니다.

## 원래 입력과 마지막 기대값 유지

소스 사례는 Describe의 입력 배열과 레코드 기대값입니다. 호출 반례는 원래
Describe 입력과 Present의 최종 기대값입니다. 두 종류의 기대값을 그대로
보존해 검사합니다. 중간 레코드로부터 원래 입력을 역산하는 단계는 없습니다.

Gooo의 기존 규칙이 실패 행과 다음 시도 한도를 고릅니다. Go 도구는 파일을
보관하고 명령을 연결합니다. 모델을 명시하면 조립 후보의 순서를 제안하고,
생략하면 소스 순서로 진행합니다. 원래 생성에서 모델을 사용했어도 다음 명령은
모델 옵션을 자동으로 이어받지 않습니다.

## 이번 관측

| 원래 조립 / 후속 조립 | 처음 호출 필드 | 새 회차 | 반복 포함 프로그램 시도 | 후속 모델 호출 | 최종 필드 | 최종 새 추론 |
| --- | --- | --- | --- | --- | --- | --- |
| 고정 / 고정 | 2/6 | 4 | 15 | 0 | 6/6 | 0 |
| 고정 / 자체 모델 | 2/6 | 4 | 13 | 4 | 6/6 | 0 |
| 자체 모델 / 고정 | 4/6 | 4 | 15 | 0 | 6/6 | 0 |
| 자체 모델 / 자체 모델 | 4/6 | 4 | 13 | 4 | 6/6 | 0 |

최종 두 입력은 조립에 사용한 루트 입력 집합 밖에 있으며 선택 뒤에만 실행합니다.
학습 노출 여부는 확인되지 않았습니다. 한 작은 프로그램의 유한 사례 결과로 읽습니다.
원래 폴더의 열한 개 참조 파일은 바이트 단위로 그대로 보관됐습니다.
9007199254740993, 음수, false, 빈 문자열과 한글·이모지를 확인했습니다.
단일 인자 루트의 실제 native 실험도 최종 필드 6/6·새 추론 0회를 확인했습니다.
최종 설치본에서는 모델 시작·고정 후속 경로를 같은 사례로 다시 실행했습니다.

연결 범위는 루트 레코드 조립 하나와 고정된 후속 활동·순수 보조 함수입니다.
추가 루트나 여러 조립 활동의 사례 연결은 기존 전체 construct 경로에서 명시합니다.
[실행 범위와 재현](https://github.com/kimjooyoon/gooo-ecosystem-workbench/tree/main/examples/assembly-graph-feedback),
[계획·관측·원본 해시](https://github.com/kimjooyoon/gooo-ecosystem-workbench/tree/main/publication/assembly-graph-feedback-20261009).

## 참고한 자료

[Matt Pocock의 작은 조합 도구](https://github.com/mattpocock/skills)를 읽고 기존
assemble와 construct를 함께 쓰는 구성을 유지했습니다.
[Michael Lynch의 글쓰기 사례](https://refactoringenglish.com/blog/anti-patterns-software-blogging/)를
참고해 바로 실행하는 예제로 설명합니다.
[Deno의 10월 9일 발표](https://deno.com/blog/cloudflare)에서는 기존 생태계와
실행 경험을 함께 다루는 문제를 읽었습니다. Gooo는 현재 공개 Go 생성과 저장
재생을 연결하는 범위로 가져왔습니다. 각 자료에서 내린 설계 판단이며
[채택·보류 이유](https://github.com/kimjooyoon/gooo-ecosystem-workbench/blob/main/docs/research-graph-feedback-2026-10-09.md)에 남겼습니다.
