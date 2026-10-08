# 부품은 맞는데 전체가 틀릴 때

업데이트: 2026-10-08 KST. [PR 1384](https://github.com/kimjooyoon/meta-ontology-go/pull/1384)를
필수 CI 확인 후 개발 브랜치에 병합했고, 공개 0.6.12 실행 파일에 포함했습니다.

[0.6.12 후보 사용법](https://github.com/kimjooyoon/meta-ontology-go/blob/c42ebae1eb15b4e2bbb9612f8ba9f413c6c12093/docs/releases/0.6.12-dev.md)과
[로컬 배포 회귀 기록](https://github.com/kimjooyoon/meta-ontology-go/tree/c42ebae1eb15b4e2bbb9612f8ba9f413c6c12093/docs/research/release-0612-20261008)도
공개했습니다. 네 플랫폼 후보에서 새 명령을 실행·재실행했고 실제 값이 같았습니다.
배포 준비 PR 1385도 병합했고 공개 파일을 설치해 다시 사용했습니다.
기본 브랜치 반영 상태는 [현재 상태](Current-Status)에 기록합니다.

함수 하나의 예제가 너무 적으면 서로 다른 구현이 같은 점수를 받을 수 있습니다.
예를 들어 `0을 넣으면 0`이라는 조건은 `그대로 반환`과 `두 배로 반환`이 모두 맞힙니다.
그 함수를 가져다 쓴 프로그램이 `3을 넣으면 6`을 기대하면 차이가 드러납니다.

`body-construct`는 이때 전체 프로그램의 결과를 보고 다른 조합을 시도합니다.
부품별 검사도 매번 함께 남깁니다. 아래 함수가 바뀌면 그것을 호출하는 함수의
기존 검사 결과를 다시 계산합니다.

## 조립 흐름

```mermaid
flowchart TD
    A["기본 코드·선택지·기대값"] --> B["살펴볼 순서 결정<br/>모델 또는 고정 순서"]
    B --> C["함수 조합을 만들고<br/>부품별 검사"]
    C --> D["전체 프로그램을 컴파일·실행"]
    D -->|실행 성공| E{"부품과 전체의<br/>기대값을 충족하나?"}
    D -->|실행 오류| H["오류와 시도 기록 저장"]
    E -->|예| F["선택한 코드와 결과 저장"]
    E -->|아니오·시도 가능| C
    E -->|후보 또는 횟수 소진| G["부분 결과와 미해결 항목 저장"]
```

두 부품을 함께 바꿔야 결과가 좋아지는 경우도 있습니다. 하나를 바꾸고 점수가
오르지 않았다고 바로 끝내면 이런 조합을 놓칩니다. 지금 구현은 허용된 조합을
정해진 한도까지 살펴봅니다. 서로 모순된 기대값은 미해결 상태로 남습니다.

## 자체 모델을 붙여 본 결과

계산 두 개와 조건 하나를 선택하는 프로그램을 준비했습니다. 소스와 검사 입력을
먼저 커밋하고, 기존 자체 그래프 모델을 재학습 없이 연결했습니다.

| 전체 조립 한도 | 고정 순서의 시도 / 실행 검사 | 모델 순서의 시도 / 실행 검사 |
| ---: | --- | --- |
| 1 | 1회 / 1개 충족 | 1회 / 7개 충족 |
| 2 | 2회 / 1개 충족 | 1회 / 7개 충족 |
| 4 | 4회 / 1개 충족 | 1회 / 7개 충족 |
| 8 | 8회 / 7개 충족 | 1회 / 7개 충족 |

실행 검사는 모두 일곱 사례를 사용했습니다. 고정 순서의 여덟 번째
조합과 모델의 첫 조합은 같은 Gooo 코드였고 실제 출력도 같았습니다.
한 프로그램을 두 방식과 네 한도로 실행한 여덟 번의 관측입니다.
일곱 평가 입력 중 하나는 조립에도 썼고, 0은 부품의 예제에도 들어 있습니다.

이 경로에서 모델은 처음에 순서를 제안합니다. 이후 실패는 저장된 순서에서
다음 조합으로 넘어가게 합니다. 네 번의 모델 판단은 약 42~46µs였고,
전체 조립에는 컴파일·실행 시간이 추가됩니다. 호스트 CPU 사용률은 측정하지 않았습니다.
임시 모델 파일을 지운 뒤에도 저장한 조립과 일곱 출력이 새 추론 없이 재현됐습니다.

## 직접 실행하기

공개 0.6.12 또는 해당 개발 소스에서 실행합니다. `--construction-cases`는 조립에 사용하는 입력,
`--cases`는 선택 뒤에 실행할 입력입니다. 두 집합에 겹치는 입력이 있으면 결과에 표시합니다.

```sh
go run ./cmd/gooo body-construct \
  --source examples/caller-guided-construction/main.gooo.fixture --entry Main \
  --construction-cases examples/caller-guided-construction/construction-cases.json \
  --cases examples/caller-guided-construction/evaluation-cases.json \
  --attempts 2 --out /tmp/my-caller-construction
```

새 출력 폴더를 지정합니다. 첫 조합은 3을, 다음 조합은 6을 반환합니다.
저장한 기록을 다시 실행하면 당시 시도한 조합도 모두 재검사합니다.
선택이 끝난 일반 Gooo 소스와 생성된 Go 파일도 남깁니다.

현재 범위는 한 구성 안의 레코드 선택 본문 최대 16개와 전체 조립 최대 64회입니다.
패키지를 가로지르는 동시 조립, source-fill·IR 탐색과의 연결, 여러 함수의 조합을
고르는 Gooo 정책은 다음 확장 범위입니다.

## 다음 시도를 Gooo가 정하도록 연결하기

생태계 작업장에 `workbench construct`를 추가했습니다.
부품 검사·전체 호출 검사·별도 평가를 읽고, Gooo 코드가 다음 행동과 시도 한도를
계산합니다. 후보가 남으면 한도를 늘려 자동으로 다시 조립합니다. 한도 확대는
처음부터 실행하므로, 1·2·4·8회 한도를 사용한 기록은 총 15번의 프로그램 시도로 셉니다.

같은 예제에 자체 모델을 붙이면 한 회차·한 번의 조립으로 일곱 평가 출력을
맞혔습니다. 로컬 후보, CI, 공개 실행 파일에서 같은 최종 Gooo 코드가 나왔습니다.
아직 선택지나 기대값을 자동 수정하지는 않으며, 그런 조치가 필요하면 이유를 남깁니다.
[소스와 명령](https://github.com/kimjooyoon/gooo-ecosystem-workbench/tree/ce4cd166e886cfd0bd3c8f8557709ba18d5639f2)
· [실제 실행과 재집계](https://raw.githubusercontent.com/wiki/kimjooyoon/meta-ontology-go/observations/joint-loop-20261008/README.md).

## 실패한 예제를 다음 조립에 넣기

CI를 통과해 병합한 작업장 [PR 32](https://github.com/kimjooyoon/gooo-ecosystem-workbench/pull/32)에서는
평가에 실패한 사례를 Gooo 규칙이 골라 다음 조립에 반영합니다. 입력과 기대값 전체를
복사하고, 원본과 추가한 행의 출처를 남깁니다. 중복은 한 번만 추가하며 모순된
기대값은 둘 다 보존합니다. 회차나 사례 수의 상한에 닿으면 결과와 이유를 저장합니다.

반복에 쓰는 `--evaluation-cases`는 선택에 영향을 줍니다. 마지막에 별도로 확인할
예제는 `--holdout-cases`로 전달합니다. 마지막 파일은 선택이 끝나야 컴파일러에
전달되며, 저장한 조립을 새 추론 없이 재실행합니다.

| 프로그램 | 기본 순서의 시도 | 기존 모델 순서의 시도 | 각 경로의 마지막 평가 |
| --- | ---: | ---: | ---: |
| 산술 예제 | 16 | 1 | 4/4 |
| 새 요금 계산 | 1 | 16 | 4/4 |

요금 계산에서는 모델이 잘못된 조합을 먼저 골랐습니다. 실패 사례 네 개를 다음
조건에 반영하고 시도 한도를 늘려 같은 최종 코드에 도달했습니다. 두 프로그램,
네 실행에서 관측한 결과입니다. 모델의 가중치와 원래 기대값은 그대로 사용했습니다.
마지막 평가의 네 입력은 각 실행의 조립 입력과 겹치지 않았고, 큰 정수도 정확히
비교했습니다. 입력이 다르다는 사실만으로 학습 자료와의 독립성을 주장하지 않습니다.

[구현·사용법](https://github.com/kimjooyoon/gooo-ecosystem-workbench/tree/d214fb286da36242e6c4605ebdb53fafa26a831d)
· [실행 시간·실패·원본과 재집계](https://github.com/kimjooyoon/gooo-ecosystem-workbench/tree/d214fb286da36242e6c4605ebdb53fafa26a831d/publication/joint-feedback-20261008).

[소스와 사용법](https://github.com/kimjooyoon/meta-ontology-go/tree/16bdd4cc5b9eb958d190eaec88067e5ab5c44ab1/examples/caller-guided-construction)
· [고정 계획·원본 결과·Go 재집계](https://github.com/kimjooyoon/meta-ontology-go/tree/16bdd4cc5b9eb958d190eaec88067e5ab5c44ab1/docs/research/caller-guided-construction-20261008)
· [처음 발견한 실패](https://raw.githubusercontent.com/wiki/kimjooyoon/meta-ontology-go/observations/caller-obligation-gap-20261008/README.md)
· [언어 발전 방향](Growing-Gooo-Through-Useful-Tools)
