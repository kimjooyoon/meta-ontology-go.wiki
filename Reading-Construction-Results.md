# 조립 결과에서 확인한 범위 읽기

업데이트: **2026-10-11 KST**.

Gooo가 본문을 구성한 뒤에는 어떤 사례를 맞혔고 어디서 막혔는지 읽을 수 있어야 합니다.
`body-construct`의 짧은 표는 조립에 사용한 요구와 이후 실행 결과를 나란히 보여줍니다.
팀원에게 결과를 공유하거나 다음에 보완할 사례를 찾는 데 쓰려는 기능입니다.

[PR1451](https://github.com/kimjooyoon/meta-ontology-go/pull/1451)의 원래 필수 검사·준비 검사와
증거 검증을 통과해 개발 브랜치 `949fe887`에 병합했습니다. 병합된 소스의 핵심 CI38086278094와
준비 검사38086278126도 통과했습니다. 자동 main 승격은 기존 App 설정 누락으로 실패했습니다.
후속 변환 기록의 복구 검사도 `ROLLBACK_FIXED_POINT_REJECTED`로 실패한 상태입니다.
공개 0.6.27 실행 파일에는 아직 포함되지 않습니다.
[구현과 영문 안내](https://github.com/kimjooyoon/meta-ontology-go/blob/949fe887c2074d8842f7122f87546bbecb1e5530/docs/construction-results.md)를
해당 소스 기준으로 읽을 수 있습니다.

## 표에 나오는 세 가지 비율

| 항목 | 무엇을 세는가 |
| --- | --- |
| 선택된 본문의 지역 검사 | 선택한 함수 본문의 소스 사례와 조건 |
| 조립에 사용한 호출 결과 | 후보를 고를 때 실제로 확인한 기대 출력 |
| 이후 평가 결과 | 조립 후 별도 입력 파일로 확인한 기대 출력 |

예를 들어 [보관된 조건·분기 기록](https://github.com/kimjooyoon/meta-ontology-go/blob/671ec32176cf7490c44a0e7f56fb6c75b311b905/internal/meta/languagereadiness/toolchainrelease/testdata/typed-path-construct.json.gz)에서는
첫 시도의 호출 결과가 **0/1**이었습니다.
허용한 16회 중 11번째 시도에서 호출 결과 **1/1**을 얻었고, 이후 평가는 **3/3**이었습니다.
짧은 표에도 첫 실패와 나중 결과를 함께 남깁니다. 이 수치는 이미 보관된 실행 기록을
표시한 것이며, 표를 확인하려고 모델이나 프로그램을 다시 실행하지 않았습니다.

분모는 각 칸에 적힌 검사 또는 기대 출력의 개수입니다. 입력 하나에서 여러 활동의
출력을 확인하면 출력 개수가 입력 행 수보다 많아집니다. 이후 평가의 입력이 조립 때와
겹치는지도 보여줍니다. 이 비교가 다루는 것은 호출 입력이며, 지역 사례나 모델 학습에
나왔던 입력인지는 별도 확인이 필요합니다.

## 소스 체크아웃에서 실행하기

아래 명령은 PR1451의 소스 체크아웃과 Go 1.27.2를 사용합니다.
출력 폴더에는 아직 존재하지 않는 이름을 지정합니다.

```sh
GOWORK=off GOTOOLCHAIN=go1.27.2 go run ./cmd/gooo body-construct \
  --source examples/caller-guided-construction/main.gooo.fixture \
  --entry Main \
  --construction-cases examples/caller-guided-construction/construction-cases.json \
  --cases examples/caller-guided-construction/evaluation-cases.json \
  --attempts 2 --out first-construction --format text
```

`--format markdown`을 쓰면 공유하기 좋은 표를 출력합니다. 기본값인 JSON에는
전체 시도와 값이 남습니다. `--out`에 저장하는 Gooo·Go·JSON 파일도 같은 전체 기록입니다.
출력 형식을 고르는 작업에는 추가 모델 호출이나 후보 검사가 없습니다.

## 실패와 미확인 값

실제로 관측한 기대 출력이 모두 틀리면 **0/N**으로 표시합니다. 실행 도구의 문제로
출력을 관측하지 못했다면 **미측정**으로 표시합니다. 값 불일치, 계산 실패, 앞선 활동의
실패 때문에 실행하지 못한 출력도 구분합니다.

짧은 표에는 실패한 출력의 실제 값과 기대값을 최대 8개까지 표시하고 나머지 개수를
알려줍니다. 긴 값은 줄여 표시하므로 전체 값은 JSON에서 확인할 수 있습니다.
실패한 명령은 표를 출력한 뒤에도 실패 상태를 반환합니다.

저장한 조립을 불러오는 명령은 기존 이력을 다시 검사하고 현재 평가를 실행합니다.
이 과정에는 모델 파일이 필요 없습니다. 표에는 재실행 여부와 재검사 실패를 남깁니다.
모든 사례를 통과했을 때도 결과가 확인된 범위는 제공한 사례와 후보 공간입니다.
[사례를 통과해도 의도가 다른 경우](Examples-and-Counterexamples)에서 이 범위를 구체적으로 설명합니다.
