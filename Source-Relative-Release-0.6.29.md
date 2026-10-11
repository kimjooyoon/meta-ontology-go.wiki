# 0.6.29: 관계 모델 연결과 실제 입력 이력

업데이트: 2026-10-11 KST.

[0.6.29-dev 공개 파일](https://github.com/kimjooyoon/meta-ontology-go/releases/tag/v0.6.29-dev)은
Go 1.27.2와 판단 모델 SDK 0.2.41을 사용합니다. 작은 자체 모델이 Gooo의 조건식과
예시의 관계를 읽어 후보 순서를 제안하고, Gooo가 후보를 조립해 결과를 확인합니다.
모델을 생략하면 정해진 순서로 진행합니다.

## 어떤 부분이 달라졌나

- Hugging Face의 관계 모델을 `body-context`와 `body-construct`에서 읽습니다.
- 실패한 후보를 포함해 실제 내부 함수에 들어간 값을 기록합니다.
- 보고서에서 이미 사용한 입력, 새 입력, 중복 행과 미측정 항목을 구분합니다.
- 저장된 결과를 텍스트·Markdown·JSON으로 읽을 수 있습니다.

모델은 허용된 조합에서 먼저 확인할 것을 고릅니다. 예산 안에서 끝내지 못한 결과와
맞지 않은 예시는 기록에 남습니다. 모델의 첫 선택 성적과 최종 프로그램의 사례 통과율을
각각 읽으면 어디서 도움이 됐고 어디서 추가 탐색이 필요했는지 볼 수 있습니다.

## 설치 뒤 먼저 확인하기

운영체제에 맞는 공개 파일을 받아 압축을 풀고 실행 파일을 사용합니다.
실제 프로그램을 실행하는 명령에는 Go 1.27.2가 필요합니다.

```sh
gooo version --build --json
gooo help models
```

이 버전의 식별값은 컴파일러 `0.6.29-dev`, Go `go1.27.2`,
판단 모델 SDK `v0.2.41-experimental`, 소스 `90ff2bb5aeffc2ac553496b646d14db1e8d33fdb`입니다.

관계 모델은 [Hugging Face](https://huggingface.co/asketeddy/gooo-canonical-decision-tiny-v1)의
`research/source-relative-learning-20261011/result/model-relative.json`입니다.
파일 SHA256은 `cae32bdad17ab818498c6099066918cd9c9c591eb118afe1bc6a7ef82dc83cc4`입니다.
현재 가중치는 원래 공개한 파일과 같습니다.

같은 버전의 소스 예제를 사용하는 [모델 받기와 실행 명령](https://github.com/kimjooyoon/meta-ontology-go/blob/90ff2bb5aeffc2ac553496b646d14db1e8d33fdb/docs/source-relative-contract-model.md)을
따라 `body-context`로 입력을 먼저 읽을 수 있습니다. 이 사전 확인은 예측이나 후보 실행을 하지 않습니다.
그다음 `body-construct`에 모델을 전달하면 조립을 시작합니다.

## 실제 설치 점검에서 확인한 예

별도의 작은 점검 예제는 호출자의 입력을 제곱해 내부 함수에 보냅니다.
내부 함수는 그 값을 그대로 반환하거나 두 배로 만드는 두 선택을 갖습니다.

| 단계 | 기록된 결과 |
| --- | --- |
| 조립 입력 `5` | 내부 함수에 `25`를 전달 |
| 첫 후보 | `25`를 반환해 기대값 `50`과 달랐음 |
| 다음 후보 | `50`을 반환해 조립 사례 통과 |
| 평가 입력 `-5` | 내부 입력은 다시 `25`; 이전에 사용한 입력으로 분류 |
| 평가 입력 `0` | 소스의 지역 예시에 이미 포함된 값으로 분류 |
| 평가 입력 `6`, `6` | 두 행이 하나의 새 입력을 공유하며 모두 `72`를 반환 |

평가 결과는 **4행 통과, 고유 입력 3개, 중복 1행, 겹치는 입력 2개, 새 입력 1개**입니다.
실패한 첫 후보에도 실제 내부 입력 `25`가 남았습니다. 이 점검은 모델 없이 수행했습니다.
새 입력의 통과율 `1/1`은 이 기록에서 확인한 범위입니다. 지역 후보를 검사하면서 관측하지 못한
내부 호출이나 모델 학습 데이터와의 중복 여부는 별도로 미측정으로 남습니다.

## 배포 확인 범위

- [원본 PR](https://github.com/kimjooyoon/meta-ontology-go/pull/1455)의 여섯 검사와 실제 증거 파일을 확인했습니다.
- 병합된 소스의 [CI](https://github.com/kimjooyoon/meta-ontology-go/actions/runs/38110037134)와
  [네 플랫폼 준비 검사](https://github.com/kimjooyoon/meta-ontology-go/actions/runs/38110037245)가 통과했습니다.
- [배포 실행](https://github.com/kimjooyoon/meta-ontology-go/actions/runs/38112408370)이 공개 파일을 만들었습니다.
- 공개 태그, 파일 체크섬, 실행 파일에 기록된 소스·Go·SDK 버전을 대조했습니다.
- 실제 공개 macOS arm64 파일로 관계 모델 입력 배열, 위 결정론적 조립 점검과 저장된 보고서 여섯 조회를 확인한 뒤 설치했습니다.

다른 플랫폼은 해당 CI 실행 결과가 근거입니다. 이 페이지의 설치 관찰은 macOS arm64에서 수행했습니다.
원래의 모델 연구를 다시 학습하거나 실행한 결과를 이 배포 점검에 섞지 않았습니다.

## 남아 있는 자동화 문제

같은 소스의 [main 자동 반영](https://github.com/kimjooyoon/meta-ontology-go/actions/runs/38111347945)은
GitHub App 설정 누락으로 종료됐습니다. 현재 배포 경로는 `dev`의 검증된 소스를 사용합니다.

[변환 기록의 복구 확인](https://github.com/kimjooyoon/meta-ontology-go/actions/runs/38111347888)도 실패했습니다.
격리된 작업공간에서는 변환 2개와 결과 기록 2개가 확인됐고, 원본 저장소 변경은 0개였습니다.
복구 확인은 변환이 더 생기지 않는 상태를 요구해 두 항목을 거절했습니다.
이 상태를 어떻게 다음 관측으로 이어갈지는 남은 작업입니다. 원래 기록의 실패와 미해결 항목을 유지합니다.

## 원래 연구 결과는 어떻게 읽나

[조건 관계 학습](Source-Relative-Learning)에서 관련 사례의 첫 선택은 `64/128`이었고,
간단한 규칙도 같은 수를 맞혔습니다. 고정된 네이티브 관찰에서는 모델과 고정 순서 모두
두 후보를 확인했습니다. 첫 후보는 출력 `1/4`와 중간 조건 `3/3`을 만족했고,
다음 후보는 출력 `4/4`와 조건 `3/3`을 만족했습니다.

그 관찰은 원래 고정한 개발 소스에 속하며, 당시 기록하지 않은 입력 이력은 계속 `UNKNOWN`입니다.
새 버전이 과거 기록에 없던 사실을 채우지는 않습니다. 실제 사용에 관한 성적은
각 프로그램의 요구와 별도 평가 입력을 정해 확인해야 합니다.

[조립 결과 읽기](Reading-Construction-Results) · [현재 상태](Current-Status) · [시작하기](Getting-Started)
