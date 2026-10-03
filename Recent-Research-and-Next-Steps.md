# 최근 연구와 다음 작은 언어 기능

2026-10-03 기준으로 Laya, 최근 논문, OpenAI·Meta의 공식 자료와
해커뉴스·긱뉴스의 사용 기록을 읽고 Gooo의 다음 작업을 좁혔습니다.
**작은 업무 범위를 선언하고, 적은 학습으로 조립한 뒤, 실행에서 얻은 사실로 완성도를 높이는 방향**입니다.

## 후속 실험: 16 KiB로 전체 코드 후보 판단하기

### 최근 추가: 과거 결과의 재현과 플랫폼 차이를 함께 읽기

계속 실패하던 초기 모델 감사의 비교 경로를 정리했습니다. 새 Go 검증기는 실행
환경의 고정 원본과 모든 입력·실수값·후보 순위·가중치를 대조하고, 원래 두 환경에서
달랐던 101개 항목의 양쪽 값과 272개 순위도 남깁니다. 새 macOS·Linux 실행은
각각 18,432개 기록과 24개 compact 형식 모델 파일을 재현했습니다. 새 산술의 플랫폼 간
검사는 별도로 통과했습니다. 연구 PR #1은 19개 검사와 내려받은 기록·소스의
독립 확인 뒤 병합했습니다. [재현 방법과 결과 읽기](Replaying-Legacy-Arithmetic).

### 최근 추가: 반복 Go 버전 확인을 보관하기

같은 프로세스에서 정규 Go 실행파일의 첫 실제 버전 확인을 보관하도록 바꿨습니다.
현재 Go 파일 전체의 해시와 내장 버전·플랫폼·환경을 매번 확인하고, 원본·계획·부모
재검사와 실제 실행 두 번은 유지합니다. 셸 래퍼는 매번 새 버전 확인을 실행합니다.
사용자는 `body-path-run --repeat`의 같은 명령에서 이 경로를 받습니다.

한영·모델·결정론 네 조건을 기존→개선→개선→기존 순으로 실행했습니다. 버전마다
첫 요청 8개와 반복 40개를 구분했으며 반복 응답 중앙값은 79.91→63.69ms였습니다.
현재 자식 CPU 합 중앙값은 31.21→13.37ms, Go 버전 자식은 48→8회입니다.
총 96회 생성·48회 실제 모델 판단·192회 실제 실행은 12,288/12,288 기대값 및
생성 Go 96/96 일치를 유지했습니다. 같은 두 과제의 반복 관측이며 새 학습은 0회입니다.

현재 자원에서 이전 버전 확인을 제외하는 runtime v3를 추가했습니다. 과거 v2
기록 8쌍의 비교 결과가 이전 도구와 정확히 같고, 프로필이 바뀐 네 비교는 숫자
완전성 변화를 계산하지 않습니다. 전체 호스트 CPU와 모델만의 메모리는 미측정입니다.
[재사용 조건·명령·현재 비용 읽기](Reusing-Body-Tools)
· [공개 원본·실패·재현](https://github.com/kimjooyoon/gooo-neural-decision-experiments/tree/main/publication/toolchain-version-reuse-20261003).

### 최근 추가: 파일에서 조립하고 결과를 남기는 명령

원본 Gooo·조립 계획·기대값 파일을 `gooo body-path-run`에 직접 연결했습니다.
이름이 다른 활동, 짧은 레시피와 전체 타입 계획을 받아 바디를 생성하고 곧바로
현재 입력을 두 번 실행합니다. 원본·생성 Go·세부 기록과 요약을 다음 요청 전에 저장합니다.
모델을 생략하면 결정론적으로 진행합니다. [파일 실행 안내](File-Based-Body-Run).

[개발 #1186](https://github.com/kimjooyoon/meta-ontology-go/pull/1186)과
[main #1187](https://github.com/kimjooyoon/meta-ontology-go/pull/1187)의 필수 여섯 검사와
원본 증거를 독립 확인해 병합하고, 깨끗한 main `fc854ef4`를 설치했습니다.
한영·모델·결정론 네 조건을 두 번씩 조립해 8회 생성·실제 모델 판단 4회·실제 실행
16회와 **1,024/1,024 유한 기대값**을 확인했습니다. 추가 학습은 0회입니다.
한 정수 연산 가족의 128개 입력을 반복 확인한 범위이며 새로운 과제의 일반 정확도는
별도로 관측해야 합니다. 조건 분기·변수 선택 예제도 6/6을 충족했습니다.

반복 응답은 약 29–33ms였고 최초 모델 응답 496.27·474.29ms도 남겼습니다.
반복 요청의 현재 자식 CPU 합은 8.83–10.96ms, 최대 단일 자식 RSS는 약
14.24–14.42MB였습니다. 과거 빌드와 호스트 전체 CPU·모델 자체 메모리는 포함하지 않습니다.
기대값을 바꾼 127/128, 모호한 원본의 0/4와 관측 뒤 4/4도 따로 보존했습니다.
관측으로 후보가 하나가 된 경로의 실제 모델 판단은 0회입니다.
[사용법·설치·CI·실패·시간과 자원의 모든 원본](https://github.com/kimjooyoon/gooo-neural-decision-experiments/tree/main/publication/body-path-file-cli-20261003).

실행기는 새 owned runtime v2 기록을 내지만 설치본의 `completeness-delta`는 그 형식을
읽지 못하는 문제를 찾았습니다. [소비자 수정 #1188](https://github.com/kimjooyoon/meta-ontology-go/pull/1188)은
로컬 race/vet를 통과했고 기존 기록 12쌍을 비교한 뒤 같은 모델로 새로 2회 생성·4회 실행,
256/256 기대값을 확인했습니다. 개발과 [main #1189](https://github.com/kimjooyoon/meta-ontology-go/pull/1189)의
필수 여섯 검사·원본 증거를 독립 확인해 병합하고 깨끗한 main `05746e4a`를 설치했습니다.
설치본에서도 같은 모델로 새로 256/256 기대값과 별도 조건·변수 예제 6/6을 확인했습니다.
과거 설치 기록 18쌍은 수정 후보와 바이트 단위로 같은 비교 결과를 냈습니다.
생성→실행의 범위 변화와 재사용 때 자원 분모 4→3은 숫자상의 개선으로 계산하지 않습니다.
[원본 실패와 수정의 재현 기록](https://github.com/kimjooyoon/gooo-neural-decision-experiments/tree/main/publication/owned-runtime-comparison-20261003).

### 최근 추가: 바디를 여러 줄로 직접 쓰기

현재 긴 `computes` 문자열을 `\n`으로 쓰는 부담을 줄이려고 백틱 문자열을
추가했습니다. 원본 줄바꿈·역슬래시·진단 위치를 보존하고 기존 토큰과 바디 해석에
연결합니다. [PR #1190](https://github.com/kimjooyoon/meta-ontology-go/pull/1190)의
로컬 race/vet가 통과했고 한영·모델·결정론 8회 생성·실제 판단 4회·실제 실행 16회에서
1,024/1,024 기대값 및 기존 생성 Go 여덟 파일의 일치를 확인했습니다.
개발과 [main #1191](https://github.com/kimjooyoon/meta-ontology-go/pull/1191)의 필수 여섯
검사·불변 증거를 독립 확인해 병합하고 깨끗한 main `eb8477d5`를 설치했습니다.
설치본에서 새로 같은 1,024/1,024 기대값·생성 Go 8/8 일치와 별도 clamp 8/8을
확인했습니다. 이번 반복 응답 77–94ms는 앞선 개발 소스의 28–33ms보다 느렸습니다.
현재 자식 CPU 합 27.163–34.796ms와 최대 단일 자식 RSS 14.17–14.39MB도 기록했습니다.
한국어 모델 반복에서 바디 생성은 3.591ms였고 `go version` 자식은 21.568ms였습니다.
판단 이후의 검증·실행 비용을 나누어 줄일 근거이며, 캐시·호스트 작업이 통제되지
않은 시간 관측도 원본 그대로 남겼습니다. [작성 안내](Writing-Multiline-Bodies).
[실제 raw 소스·원본 실패·시간·검사](https://github.com/kimjooyoon/gooo-neural-decision-experiments/tree/main/publication/raw-body-usability-20261003).

### 재현 경로의 사용성

옛 실험의 두 준비 스크립트가 Go1.27.1 갱신 때 바뀌면서 고정 해시 확인에서 멈추는
문제를 확인했습니다. 현재 파일·옛 사본·원래 freeze를 각각 결속하는 Go 도구를
공개했습니다. 소스 해시를 붙인 로컬 실행과 Linux 기본 재현 작업은 52/52 저장
프로그램 및 후보 93/96과 원래 컴파일 실패 세 개를 재확인했습니다.
같은 32개 과제의 재실행이고 모델 판단은 0회입니다.
별도 후보 재현도 Go로 연결했습니다. 원래 93/96과 수정 96/96 후보를 실제 실행하고,
복사본에서 지운 뒤 새로 나온 189개 결과 파일이 고정 결과와 일치함을 확인했습니다.
계획 96개와 선택 입력 피드백 32묶음을 새 실행에 결속했습니다. 지정된 정답 후보는
선택 입력 137/137과 평가 입력 95/95를 충족하며, 각 대안의 실패도 따로 기록합니다.
모델 판단은 0회이고 같은 32개 과제의 후보 동작을 다시 관측한 결과입니다.
로컬 race/vet·실제 실행 및 공개 CI의 일곱 검사군 통과 뒤
[PR #19](https://github.com/kimjooyoon/gooo-metaprogramming-experiments/pull/19)를 병합했습니다.
[새 실행·후보별 충족 수·CI 원본](https://github.com/kimjooyoon/gooo-neural-decision-experiments/tree/main/publication/go-revision2-replay-20261003).
[두 재현 명령과 결과 읽기](Replaying-Body-Experiments).
[원본·버전 결속·미측정 분모·실행법](https://github.com/kimjooyoon/gooo-neural-decision-experiments/tree/main/publication/go-baseline-replay-20261003).

### 최근 추가: 같은 실행파일로 현재 입력 검사하기

반복 조립 뒤 매번 같은 프로그램을 빌드하는 비용을 줄였습니다. 컴파일러의
[실행기와 `--execute` 연결 #1184](https://github.com/kimjooyoon/meta-ontology-go/pull/1184)는
같은 조립물의 실행파일 한 개를 보관합니다. 새 요청은 원본·계획·부모 기록과
실행파일을 다시 확인한 뒤 현재 입력을 두 번 실행합니다. 기대값이 바뀌면 새 결과를
내며, 이전 합격이나 이전 빌드 비용을 현재 관측으로 재사용하지 않습니다.
생성이 끝나면 같은 프로세스에서 곧바로 실행하는 경로입니다.

자체 모델의 기존 한영 소스 64개, 예산 1·8로 512회 생성·판단과 1,024회 실제 실행을
완료했습니다. 전체 선택·순위·생성 코드·실제 값이 최초 관측과 같았고, 미충족까지
포함해 3,720/4,096 기대값을 유지했습니다. 추가 학습은 0회입니다.
실제 빌드 384회, 실행파일 재사용 128회였습니다.

같은 바디의 두 번째 호출은 실행 관측 중앙값이 293.60→28.89ms로 줄었습니다.
현재 자식 CPU 합은 214.98→9.76ms, 현재 자식 중 최대 단일 RSS는 약 86.2→14.5MB였습니다.
128쌍 모두 빨랐지만, macOS 한 장비에서 관측한 값이며 호스트 캐시·스케줄링 변동이
남습니다. 최초 호출은 중앙값 299.50ms로 여전히 빌드했습니다.
CPU·RSS는 현재 자식 프로세스의 값이고 모델 자체나 전체 호스트 자원과 구분합니다.

Go 예제에 `--retain-native`를 추가하면 이 경로를 사용할 수 있습니다.
모델과 결정론 경로 각각 두 요청을 실행해 합계 32/32 기대값을 확인했습니다.
두 번째 응답은 생성·실행을 포함해 각각 24.41·24.90ms였습니다.
최초 수집에서 찾은 부모 기록의 JSON 순서 문제와 원본 실패도 함께 보존했습니다.
정확한 소스의 Linux 후속 작업도 같은 네 바디와 32/32 기대값을 확인했습니다.
Linux 반복 응답은 모델 36.10ms, 결정론 38.31ms였고 두 번째 실행파일을 재사용했습니다.
[사용법·고정 프로토콜·모든 원본과 비용](https://github.com/kimjooyoon/gooo-neural-decision-experiments/tree/main/publication/retained-native-execution-20261003).

개발 #1184와 [main #1185](https://github.com/kimjooyoon/meta-ontology-go/pull/1185)는
필수 여섯 CI와 정확한 증거의 독립 검증 뒤 병합됐습니다. 깨끗한 main `8c6ec01c`를
로컬에 설치해 같은 네 바디와 32/32 기대값을 재확인했습니다. 모델·결정론의 반복
응답은 30.72·29.52ms였습니다. 첫 모델 응답 1,267.64ms와 새 기대값의 1/2 결과,
누락된 기대값의 생성 전 거부도 남겼습니다. 가중치는 그대로입니다.

**2026-10-03 추가.** 연산 순서를 입력에 남긴 뒤, 전체 한영 지시와 여덟 코드 후보를
함께 비교하는 작은 판단기를 학습했습니다. 64개 요청, 4,096개 파라미터와 400번의 갱신을
사용했고 Go CPU 학습은 89.61ms였습니다. 같은 공작물의 부품을 따로 점수 매기던 단계에서
조립된 모양을 함께 보는 단계로 옮긴 실험입니다.

| 관측 | 결과 | 읽는 범위 |
| --- | --- | --- |
| 개발 집합 첫 선택 완성 | 결정론 48/96, 모델 82/96 | 네 계산 계열의 새 표현·이름·상수 대비 |
| 실제 후보 평가 | 결정론 144회, 모델 136회 | 최대 여덟 후보, 세 선택 입력 |
| 동일 구조 재사용 추가 | 모델 110회, 결정론 144회 | 가중치 갱신 0회, 관측한 집합에 대한 후속 개선 |
| 유한 완전성 | 모두 96/96 요청, 768/768 기대값 | 각 요청의 여덟 평가 입력 |
| 전체 탐색 중앙값 | 결정론 322µs, 모델+재사용 339µs | 후보 준비·기록을 포함한 타입 인터프리터 경로 |

처음의 새 상수 조건에서는 모델이 오히려 평가를 48회에서 52회로 늘렸습니다.
교환 가능한 식의 중복을 생략하면 38회로 줄었습니다. 첫 결과와 후속 결과를 모두
남겼습니다. 평가 횟수는 줄었지만 전체 시간에는 후보 준비 비용이 더 크게 작용합니다.
판단만의 중앙값 1.875µs와 전체 탐색 시간을 분리해서 읽는 이유입니다.

한글 예제에서는 원본 바디가 다음과 같았습니다.

```gooo
let value = input;
value = value + 1;
value = value * 2;
return value
```

지시를 “계산 순서는 다음과 같다: 2를 곱한다. 이어서 1을 더한다.”로 주면
모델이 두 대입문의 순서를 바꾸는 후보를 첫 번째로 골랐습니다. 조립된 타입 바디는
`input * 2 + 1`의 동작으로 여덟 평가 입력을 모두 충족했습니다.
이 관측의 ID는 `new-template-add-multiply-ko-s0-w1-t2`이며 전체 탐색 기록에 들어 있습니다.
모델은 허용된 대입문 순서를 고르고, 컴파일러가 만든 타입 계획 안에서 조립합니다.

실제 모델 판단 480회와 타입 탐색 960회로 원본 예측·동작을 재현했고 Linux CI의 새
판단기 작업도 통과했습니다. 기존 연구 CI의 과거 산술 비교 실패는 별도로 남아 있습니다.
새 모델은 [Hugging Face](https://huggingface.co/asketeddy/gooo-order-judge-tiny-v1)에 공개했고,
[GitHub의 원본·소스·실행법](https://github.com/kimjooyoon/gooo-neural-decision-experiments/tree/8a41bb0f825dfd3f950101b33491581492c740f6/publication/order-judge-initial-20261003)에서
따라 실행할 수 있습니다. 이후 SDK v0.2.19로 공개하고 컴파일러 내부 호출까지 연결했습니다.

### 연결해서 실제로 생성·실행한 결과

기존 새 표현·새 상수 과제 64개에서 256회 생성, 모델 판단 128회, 컴파일된 실행 512회를
완료했습니다. 모델의 출력으로 소스에 결속된 실제 코드 후보를 고른 뒤, 결과 하나가
나올 때마다 곧바로 빌드하고 두 번 실행했습니다. 추가 학습은 0회입니다.

| 관측 | 결정론 | 모델과 동일 구조 재사용 |
| --- | ---: | ---: |
| 한 번 시도 후 완성 | 32/64 | 52/64 |
| 최대 여덟 번 시도 후 완성 | 64/64 | 64/64 |
| 최대 여덟 번 조건의 실제 후보 평가 | 96회 | 76회 |
| 생성 명령 시간 중앙값 | 8.58ms | 9.26ms |
| 최대 RSS 중앙값 | 17.56MiB | 18.60MiB |

첫 시도의 모델 완성 수는 영어 28/32, 한국어 24/32입니다. 최대 여덟 번 조건에서는
양쪽 모두 512/512 유한 기대값을 충족했고, 첫 시도 실패까지 합치면 1,706/2,048입니다.
각각 새 프로세스를 띄운 관측이며, 모델 판단만의 중앙값은 2.75µs였습니다.
한 코어 기준 생성 명령 CPU 중앙값은 88.14→92.50%입니다. 평가 횟수와 전체 지연의
변화를 따로 보고, 이제 후보 준비·모델 로딩·기록 비용을 줄입니다.

[모든 원본·실패·비용과 소스](https://github.com/kimjooyoon/gooo-neural-decision-experiments/tree/main/publication/order-judge-native-20261003)
· [SDK의 Linux amd64·macOS arm64 전체 기록 재현](https://github.com/kimjooyoon/gooo-neural-decision-experiments/tree/main/publication/order-judge-sdk-20261003).

이 연결은 [main #1177](https://github.com/kimjooyoon/meta-ontology-go/pull/1177)에 반영했습니다.
깨끗한 설치본에서도 한영 요청 여덟 개를 모델 사용·미사용으로 생성해 32회 실행했고,
128/128 기대값과 기존 순위·선택 결과가 일치했습니다.
[설치 원본](https://github.com/kimjooyoon/gooo-neural-decision-experiments/tree/main/publication/order-judge-installed-main-20261003)
· [바로 실행할 예제](https://github.com/kimjooyoon/gooo-neural-decision-experiments/tree/main/examples/whole-candidate-order)
· [준비 비용을 줄이는 다음 실험 계획](https://github.com/kimjooyoon/gooo-neural-decision-experiments/blob/main/docs/order-preparation-protocol-20261003.ko.md).

이 접근은 Laya의 구조화된 선택 방식과 아래 Joy 연구의 확률 분해 문제에서 출발했습니다.
Gooo에서 가져가는 작은 원리는 **실제 연산을 후보 입력에 남기고, 실행으로 확인한 동일
구조를 재사용하는 것**입니다. 학습 규모를 늘리기 전에 준비된 후보 재사용과
판단→검사→생성의 연결 비용을 낮추겠습니다.

### 같은 프로세스에서 반복 조립하기

기존 워커를 유지하며 한영 요청 여덟 개를 반복·묶음으로 처리했습니다. 96회 생성,
48회 모델 판단과 192회 실제 실행에서 768/768 기대값이 일치했습니다. 입력을 닫기
전에도 결과가 나왔고, 네 요청을 함께 보낸 경우도 완료했습니다. 같은 계획을 연속
요청한 두 번째 모델 호출 16건은 후보 준비를 재사용했습니다. 서로 다른 두 계획을
교차한 묶음에서는 재사용이 없었습니다. 최신 계획 하나를 보관하는 메모리 제한의
특성이므로, 같은 소스의 작업을 모아 처리하는 방법부터 관측하려고 합니다.

한 워커에서 순차 모델 요청의 응답 중앙값은 첫 번째 2.034ms, 두 번째 1.995ms였습니다.
각 조건이 여덟 건인 작은 관측입니다. 전체 수집은 31.08초였고, 생성 결과의 빌드·실행을
포함한 CPU 시간은 23.05초, 기록된 최대 RSS는 약 83.6MiB였습니다. 묶음 응답 시간에는
이전 결과를 실행한 시간이 섞이므로 병렬 속도 향상의 근거로 사용하지 않습니다.
[원본·한계·즉시 실행 기록](https://github.com/kimjooyoon/gooo-neural-decision-experiments/tree/main/publication/prepared-worker-native-20261003).

사용성을 위해 [#1180](https://github.com/kimjooyoon/meta-ontology-go/pull/1180)에서
`gooo body-path-stream` 명령을 추가했습니다. 별도 워커 파일을 빌드하는 단계가 줄고,
짧은 소스 레시피를 한 줄씩 보낼 수 있습니다. 모델 옵션을 생략하면 결정론적으로
진행합니다. 로컬에서 공개 모델로 네 개 바디를 조립해 여덟 번 실행했고 32/32 기대값이
일치했습니다. dev와 [main #1181](https://github.com/kimjooyoon/meta-ontology-go/pull/1181)의
전체 CI와 원본 증거를 확인한 뒤 병합했습니다. 깨끗한 main `cb2892cb` 설치본에서도
같은 네 개 바디와 32/32 기대값이 일치했고, 두 번째 모델 요청은 후보 준비를
재사용했습니다. [설치 원본과 따라 실행할 예제](https://github.com/kimjooyoon/gooo-neural-decision-experiments/tree/main/publication/body-stream-installed-main-20261003)를
공개했습니다. 각 요청의 성공 여부는 결과의 `status`에서 읽습니다.

이 예제를 Go 명령 하나로 연결했습니다. 파일을 읽어 요청을 보내고 응답을 받으면
즉시 컴파일·실행한 뒤 다음 요청을 보냅니다. 로컬과 Linux 각각 네 바디, 여덟 번
실행과 32/32 기대값을 확인했습니다. 로컬 반복 응답은 약 2ms였고, 전체 실행 명령은
약 0.31~0.66초였습니다. 빌드와 첫 실행이 각각 비용을 냈습니다. 네 실행파일 지문이
같아서, 같은 파일을 보관하되 현재 입력·기대값을 새로 실행하는 비교를 계획했습니다.
이후 위의 보관 실행기 구현과 512회 생성 비교를 완료했습니다. 앞선 비용과 실패
관측은 그대로 남기고, 보관 여부와 현재 호출 비용을 분리해 읽습니다.
[따라 실행하기·모든 비용·Linux의 긴 첫 실행 기록](https://github.com/kimjooyoon/gooo-neural-decision-experiments/tree/main/publication/order-example-immediate-20261003)
· [다음 비교 계획](https://github.com/kimjooyoon/gooo-neural-decision-experiments/blob/main/docs/retained-native-execution-protocol-20261003.ko.md).

## 지금 가져오는 원리

### 한 요청 안에서 같은 검증을 반복하지 않기

짧은 레시피를 전개할 때 원본의 Go 검증 결과를 두 번 만들던 부분을 줄였습니다.
현재 소스·작업·생성물의 지문과 타입·재현 결과를 확인한 뒤, 그 요청의 기존 결과를
사용합니다. 대체 바디와 현재 원본이 일치하는 검사는 계속 수행하고, 다음 요청은
새 소스를 읽습니다.

기존 16 KiB 모델로 추가 학습 없이 512회 생성과 1,024회 실제 실행을 완료했습니다.
원본의 선택·순위·생성 코드와 유한 결과가 모두 같았습니다. 한 번 시도의 미완성도
그대로 남겼습니다. 이 수집의 시간 비교에서는 개선이 확인되지 않았습니다.

그래서 같은 입력을 기존·수정 버전에 번갈아 보내는 네 쌍의 측정을 추가했습니다.
총 8,192회 전개에서 4,096쌍의 전체 문서와 계획 지문이 일치했고, 전개 중앙값은
0.371→0.292ms, 호출당 할당량은 728,580→571,800바이트였습니다. 할당량은 새 객체를
만드는 비용이며 상주 메모리와 구분합니다. 3,345쌍은 빨랐고 751쌍은 느렸습니다.
전체 생성 명령과 실제 실행의 비용은 별도로 기록했습니다.

[측정 원본·초기 시간 비교·느려진 사례·재현법](https://github.com/kimjooyoon/gooo-neural-decision-experiments/tree/main/publication/source-recipe-projection-reuse-20261003)
· [컴파일러 #1182](https://github.com/kimjooyoon/meta-ontology-go/pull/1182).

dev와 [main #1183](https://github.com/kimjooyoon/meta-ontology-go/pull/1183)의 여섯 필수 검사,
원본 증거와 현재 소스 연결을 확인한 뒤 일반 PR 병합으로 반영했습니다. 새 main
`3bee55da` 설치본에서 한영 예제·통합 스트림·한 명령 Go 예제를 24회 생성하고
48회 실제 실행했습니다. 192/192 기대값과 기존 코드·선택 기록이 일치했습니다.
모델 판단 12회, 추가 학습 0회입니다.
[설치·CI·실제 실행 원본](https://github.com/kimjooyoon/gooo-neural-decision-experiments/tree/main/publication/recipe-projection-installed-main-20261003).

### 준비한 후보의 실제 재사용

SDK v0.2.20은 합법적인 후보 여덟 개와 모델 지문을 준비해 보관합니다. 컴파일러는 소스를
매번 읽고 계획과 연결한 뒤, 같은 계획일 때 그 준비물을 씁니다. 모델 판단과 현재 예시의
평가는 매번 새로 합니다. 마치 같은 부품용 작업대를 다음 공작물에도 쓰는 방식입니다.

추가 학습 없이 512회 생성·512회 판단·1,024회 컴파일된 실행을 관측했습니다. 두 번째
API 호출의 생성 중앙값은 1.02→0.69ms, 계획 읽기·모델 준비를 합치면 2.22→1.63ms였습니다.
기존의 전체 선택과 실제 결과가 같았고, 예산 한 번에서의 미완성도 남겼습니다. 새 프로세스를
띄운 과거 CLI 비용과 직접 비교하지 않습니다. 다음 비용 후보는 약 0.85ms가 드는 반복
소스·조립 계획 전개입니다. 문법과 소스가 바뀌었는지 확인하는 비용을 함께 봐야 합니다.

[원본·실패·재현법](https://github.com/kimjooyoon/gooo-neural-decision-experiments/tree/main/publication/order-prepared-native-20261003)
· [공개 SDK](https://github.com/kimjooyoon/gooo-decision-runtime/releases/tag/v0.2.20-experimental)
· [병합한 컴파일러 PR](https://github.com/kimjooyoon/meta-ontology-go/pull/1178).

이 최적화는 [main #1179](https://github.com/kimjooyoon/meta-ontology-go/pull/1179)까지
병합하고 설치했습니다. 설치본 `8117fbae`에서도 한영 요청의 모델·결정론 경로를
16회 생성하고 32회 실제 실행해 128/128 기대값과 기존 순위·선택 결과가 일치했습니다.
[설치와 원본 CI 증거](https://github.com/kimjooyoon/gooo-neural-decision-experiments/tree/main/publication/order-prepared-installed-main-20261003).

| 단서 | Gooo에서 할 일 |
| --- | --- |
| [Laya](https://huggingface.co/convaiinnovations/laya)의 구조화된 판단 | 조건·연산·변수처럼 좁은 선택지에 모델을 사용합니다. |
| [9월 27일 결정 일관성 연구](https://arxiv.org/abs/2609.33971) | 개별 판단을 이어 붙인 최종 프로그램에서 충족률을 측정합니다. |
| [9월 25일 LAVOIR](https://arxiv.org/abs/2609.30706)의 정보 가치 | 남은 후보들의 차이가 가장 잘 드러나는 실행 입력을 고릅니다. |
| [OpenAI의 실행 문맥 분석](https://openai.com/index/how-two-settings-tripled-our-arc-agi-3-scores/) | 실패 입력·실제 출력·남은 후보를 다음 시도까지 유지합니다. |
| [Meta Muse Spark 1.1](https://ai.meta.com/blog/introducing-muse-spark-meta-model-api/)의 전체 작업 지연 관점 | 모델 호출뿐 아니라 조립·평가·생성·실행까지 함께 측정합니다. |
| [Meta의 조립식 절차](https://engineering.fb.com/2026/09/02/ml-applications/organizational-second-brain-ai-learns-from-experts/), 9월 2일 | 타입·허용 연산·예시를 자료로 두고, 자주 쓰는 조립법을 매개변수로 재사용합니다. |
| [Context Language Models](https://arxiv.org/abs/2609.37725v1), 9월 29일 | 원본과 관측 이력을 보존하면서 다음 선택에 필요한 사실을 작은 작업 문맥으로 정리합니다. |
| [Meta KernelEvolve 개발 기록](https://engineering.fb.com/2026/04/02/developer-tools/kernelevolve-how-metas-ranking-engineer-agent-optimizes-ai-infrastructure/), 4월 2일 | 실행 비용·실패를 다음 탐색에 주고, 성공한 조립 구조를 재사용합니다. |

추가 자료는 조립과 문맥 관리에 대한 설계 단서입니다. Meta의 시스템은 사람의 검토를
포함하며, Gooo에서는 선언된 기준 함수와 실제 실행을 자동 관측의 근거로 사용합니다.
CLM의 접미 캐시 재사용은 이전 문맥의 계산 상태를 사용하는 근사법입니다.
Gooo의 후보 출력 재사용은 고정된 계획과 입력의 값을 보관하고 원본에서 재현합니다.
두 방식의 비용과 정확성 범위를 각각 살펴봅니다.

첫 구현은 Go SDK의 `PreparedPlan.RankProbes`와 실행 예제입니다.
예를 들어 `x-2`와 `2-x`는 `x=2`에서 모두 0입니다. 입력 3을 관측하면
서로 다른 결과가 나와 경로를 구분할 수 있습니다. 이미 선언된 테스트 오라클이
기대값을 주면, 시스템이 그 관측을 다음 예시에 추가해 조립을 이어갑니다.

최대 후보 64개, 기존 예시 128개, 관측 입력 32개를 다룹니다. 출력 행렬은
연속 배열 16 KiB이며, 모델 호출·추가 학습은 0회입니다. 제한된 후보만 봤으면
`PARTIAL`, 기대값이 없거나 관측으로도 구분되지 않으면 해당 미해결 상태를 남깁니다.
SDK v0.2.16으로 공개했고, 컴파일러 CLI 자동 관측 연결도
[#1160](https://github.com/kimjooyoon/meta-ontology-go/pull/1160)으로 dev에 병합했습니다.
main에도 [#1161](https://github.com/kimjooyoon/meta-ontology-go/pull/1161)로 반영했습니다.
설치된 `a4f9c1c7` 버전에서 모델 없는 관측 기반 생성과 실제 실행을 확인했습니다.
이 기록은 최초 배포 시점이며, 이후 반영 상태는 [현재 상태](Current-Status)에 있습니다.
[코드와 실행 예제](https://github.com/kimjooyoon/gooo-decision-runtime/tree/main/examples/probe-ranking).

이 예제는 후보 2개를 1개로 좁혔고, 실제 main 컴파일러로 생성한 Go도 다섯 입력의
실행 검사를 통과했습니다. [원본 기록과 범위](https://github.com/kimjooyoon/gooo-neural-decision-experiments/tree/main/publication/agile-probes-20261003)를 공개했습니다.

## 컴파일러에 연결해서 본 결과

새 `--path-observation` 경로는 같은 Gooo 소스의 별도 기준 함수에서 실제 결과를
얻고, 예시를 추가한 뒤 모델 또는 결정론적 탐색으로 몸체를 조립합니다. 원래 예시와
추가 관측을 따로 기록하며, 실제 실행 전에 후보 출력과 기준 함수 결과를 재현합니다.

세 번의 뺄셈 순서를 조립하는 한 과제에서 **24회 생성, 자체 모델 판단 24회,
컴파일된 프로그램 실행 48회**를 관측했습니다. 한영 지시와 두 번의 반복을 사용했습니다.
기준 함수 관측을 켠 8회는 48/48 실행 기대값을 충족했습니다. 대조군까지 포함하면
84/144이며, 원래의 예시 하나에는 모든 조건이 맞았습니다. 모델의 영어 지시는 바로
맞는 경로를 골랐고 한국어 지시는 추가 탐색이 필요했습니다.

모델을 연결한 관측 경로의 코드 생성 중앙값은 9.94 ms, 최대 RSS 중앙값은 19.08 MiB,
프로세스 CPU는 한 코어 기준 92.37%였습니다. 관측을 끈 모델 경로는 8.58 ms였습니다.
조건당 네 프로세스의 작은 관측이며, 컴퓨터 전체 CPU 증가량은 측정하지 않았습니다.
이번에는 가중치 갱신 없이 완성을 도왔고, 후보를 다시 계산하는 비용이 추가됐습니다.
다음에는 관측으로 후보가 하나로 좁혀졌을 때 계산을 재사용하는 경로를 다룹니다.

[사용법과 제한](https://github.com/kimjooyoon/meta-ontology-go/blob/2f02d2441b8f0bc5ce3a7920918158985b9d31c1/docs/path-observation-loop.md)
· [전체 비교·원본 실행·독립 재검사](https://github.com/kimjooyoon/gooo-neural-decision-experiments/tree/main/publication/path-observation-loop-20261003).

### 같은 관측 결과를 다시 계산하는 비용 줄이기

[SDK v0.2.17](https://github.com/kimjooyoon/gooo-decision-runtime/releases/tag/v0.2.17-experimental)은
이미 얻은 출력 값을 고정 배열에 보관합니다. 기준 함수가 새 기대값을 주면 이 값으로
후보를 걸러냅니다. 조건부 후보 네 개에서 두 번 관측을 추가했을 때 전체 재계산과
같은 후보·추천 입력을 얻었고, 추가 평가 호출은 0회였습니다.

초기 계산을 끝낸 뒤의 처리만 1,000회씩 세 번 측정했습니다. 재계산은
58.75–72.30µs, 재사용은 1.209–1.245µs였고 재사용 경로의 연산당 할당량은
993B였습니다. 초기 계산, 전체 코드 생성, 프로세스 메모리는 각각 따로 측정할
범위입니다. 컴파일러에는 [#1162](https://github.com/kimjooyoon/meta-ontology-go/pull/1162)의
선택적 `reuse_probe_outputs`로 연결했습니다. 기존 기록은 원래 계산 방식으로
재현하고, 재사용 기록은 첫 후보 출력부터 다시 계산해 검증합니다.

[측정 조건과 원본](https://github.com/kimjooyoon/gooo-decision-runtime/blob/fdea0fda3c8c2f645d8b7429b515add1a6152518/benchmarks/probe-session-20261003.md).

### 실제 생성 비용을 다시 비교한 결과

자체 소형 모델의 가중치를 고정한 채 96회 생성, 모델 판단 120회, 컴파일된 실행
192회를 추가로 수행했습니다. 같은 과제의 한영 지시를 조건당 여섯 번 반복했습니다.
기준 함수가 있는 두 방식은 288/288 기대값을 충족했고, 24개의 재계산·재사용
비교 쌍에서 생성된 소스와 실행 결과가 같았습니다. 전체 대조군 결과는 396/576입니다.

| 모델을 연결한 조건 | 매번 재계산 | 출력 재사용 |
| --- | ---: | ---: |
| 요청당 후보 평가 | 33회 | 14회 |
| 관측 단계 중앙값 | 0.603ms | 0.333ms |
| 전체 코드 생성 중앙값 | 9.213ms | 9.372ms |
| 프로세스 CPU, 한 코어 기준 | 92.35% | 93.02% |
| 최대 RSS 중앙값 | 18.83MiB | 18.83MiB |

후보 평가 횟수는 줄었고, 전체 생성 시간은 이번 측정에서 소폭 늘었습니다.
모델을 끈 조건도 8.314ms에서 8.502ms로 늘었습니다. 기계 전체 CPU 증가량은
측정하지 않았습니다. 각 행은 12개 프로세스의 중앙값이며 한 과제의 관측입니다.

이 실험의 구현은 후보가 하나가 된 뒤에도 모델 판단과 탐색을 이어갔습니다.
그 후속 작업으로 아래 직접 투영을 구현했습니다. [재사용 실험의 원본·모든 대조군·독립 재검사](https://github.com/kimjooyoon/gooo-neural-decision-experiments/tree/main/publication/path-observation-reuse-20261003).

### 관측으로 확정됐으면 바로 조립하기

`resolve_unique_candidate`는 선언한 전체 후보를 확인해 하나가 남았을 때
모델을 읽거나 탐색하기 전에 해당 몸체를 구성합니다. 작업장에서 맞는 부품이
확인되면 그대로 끼우는 단계입니다. 타입 검사, 생성 결과의 유한 평가와 원본
관측 재현을 거칩니다. 후보가 여러 개거나 관측 예산이 부족하면 탐색을 이어갑니다.

새 실험은 120회 생성·240회 실행, 대조군의 모델 판단 120회를 기록했습니다.
직접 조립한 24개 요청은 모델 판단·추가 탐색 0회로 144/144 기대값을 충족했습니다.
기준 함수를 사용한 전체 조건은 432/432, 모든 대조군까지 포함하면 540/720입니다.
24개 비교 쌍에서 직접 조립과 기존 탐색의 생성 코드·실행 결과가 일치했습니다.

| 모델 사용을 요청한 조건 | 재사용 후 탐색 | 재사용 후 직접 조립 |
| --- | ---: | ---: |
| 12개 요청의 실제 모델 판단 | 48회 | 0회 |
| 추가 검색을 포함한 탐색 시도 | 54회 | 0회 |
| 전체 생성 중앙값 | 9.491ms | 8.267ms |
| 프로세스 CPU, 한 코어 기준 | 92.45% | 88.01% |
| 최대 RSS 중앙값 | 18.77MiB | 17.29MiB |

한 과제의 한영 지시를 여섯 번 반복한 결과입니다. 새 프로세스를 사용해 모델 로딩
생략 비용도 포함하며, 컴퓨터 전체 CPU 증가량은 측정하지 않았습니다. 최초 대조군의
454.69ms 표본도 보존했습니다. 확정 근거와 생략한 작업은 별도 기록으로 남깁니다.

[구현 PR 1164](https://github.com/kimjooyoon/meta-ontology-go/pull/1164)
· [원본·모든 조건·독립 검산](https://github.com/kimjooyoon/gooo-neural-decision-experiments/tree/main/publication/path-observation-resolution-20261003).
이 기능은 [PR 1165](https://github.com/kimjooyoon/meta-ontology-go/pull/1165)로 main에 반영됐고,
`57dfe4ec` 설치본에서 새 관측·재사용·기존 탐색의 생성 및 실제 실행을 확인했습니다.
가중치 갱신 없이 작은 계약을 마치는 비용을 줄였습니다. 관측으로도 남는 모호함과
선언한 후보 밖의 동작은 계속 별도 범위로 기록합니다.

## 긴 계획을 소스에서 꺼내 쓰기

Meta의 조립식 절차에서 가져온 작은 원리를 구현했습니다. `computes`가 바디 구조를
제공하고, 조립 계획은 바꿀 위치와 한영 의도만 지정합니다. 도면을 다시 쓰는 대신
움직일 관절만 표시하는 방식입니다. 피연산자 순서·분기 배치·변수 참조·대입 대상·
인접한 두 문장의 순서를 선택할 수 있습니다. 원본 소스의 타입과 구조를 확인한 뒤
기존 모델 판단·테스트·생성 경로로 연결합니다.

뺄셈 세 번인 한 과제에서 24회 생성·48회 실행을 비교했습니다. 전체 계획과 짧은
계획의 12쌍은 확장된 구조와 생성 코드가 같았습니다. 압축 JSON은 1,538→569바이트로
약 63% 줄었고, 자체 모델은 세 선택을 한 번에 판단해 총 6회 호출됐습니다.
가중치를 새로 학습하지 않았습니다.

최초 예시 하나만 쓰면 독립 실행 기대값은 12/72가 맞았습니다. 기준 함수에서
구별 입력을 얻은 조건은 72/72, 전체 합계는 84/144입니다. 이 결과는 한 과제의
유한 관측이며, 예시를 더 잘 고르는 것이 실제 조립에 주는 효과를 보여줍니다.

자체 모델 연결 조건의 생성 중앙값은 전체 계획 8.14ms, 짧은 계획 8.60ms였습니다.
최대 RSS 중앙값은 17.33→17.64MiB입니다. 짧은 계획을 펼치는 추가 비용을 포함합니다.
CPU는 한 코어 기준 86.78→86.53%였으며 전체 컴퓨터의 사용량 증가는 측정하지 않았습니다.
조건당 세 표본이고 최초 계수 오류로 멈춘 수집 기록도 별도로 보존했습니다.

[구현 PR #1168](https://github.com/kimjooyoon/meta-ontology-go/pull/1168)은 여섯 필수 검사와
원본 증거 확인을 거쳐 dev에 병합됐습니다. [main 승격 #1169](https://github.com/kimjooyoon/meta-ontology-go/pull/1169)도 전체 CI와 원본 증거 확인 후 병합했고, `b506d0dd`를 로컬에 설치했습니다.
[측정 조건·원본·독립 재검사](https://github.com/kimjooyoon/gooo-neural-decision-experiments/tree/82afdff/publication/source-recipes-20261003)
· [한국어 설명](https://github.com/kimjooyoon/gooo-neural-decision-experiments/blob/82afdff/docs/source-recipes-20261003.ko.md).

## 좁은 범위에서도 유용하게

후속 작업에서는 `return 2 - 3`처럼 선언한 입력을 읽지 않는 함수가 조립에서 막히는
문제를 고쳤습니다. 입력은 함수의 약속으로 남기고, 본문에서 사용할지는 허용합니다.
SDK v0.2.18을 공개했고 컴파일러 [#1170](https://github.com/kimjooyoon/meta-ontology-go/pull/1170)을 dev에 병합했습니다.
main에도 [#1171](https://github.com/kimjooyoon/meta-ontology-go/pull/1171)로 병합했고,
`729482ed`를 로컬에 설치한 뒤 두 경로의 12/12 기대값과 네 실행을 확인했습니다.

새 상수 과제를 자체 모델과 결정론적 경로로 각각 세 번 조립했습니다. 총 6회 생성·12회
실행에서 36/36 기대값을 충족했습니다. 모델은 실제로 3회 호출됐고 추가 학습은 없습니다.
생성 중앙값은 모델 미사용 9.21ms, 사용 9.73ms였고, 후보 평가는 5회에서 7회로 늘었습니다.
이 한 과제는 결정론적 경로가 더 적은 비용으로 완성했습니다. 모델을 쓰는 위치는 이런
실제 비용과 미해결 선택을 기준으로 정합니다. [원본과 측정 범위](https://github.com/kimjooyoon/gooo-neural-decision-experiments/tree/de2b2e8/publication/constant-recipes-20261003).

이어 `else if`를 짧은 조립 계획에 넣을 때 막히던 부분을 고쳤습니다. 다음 조건을
이전 조건의 else 안에 담아 기존 분기 구조로 조립합니다. 조건의 순서와 변수 범위를
유지하며, SDK나 모델 크기를 늘리지 않았습니다. 예를 들어 “음수는 0, 10 미만은
입력 그대로, 그 이상은 10”이라는 세 구간을 하나의 Gooo 바디로 표현할 수 있습니다.

한 범위 제한 함수의 6회 생성·12회 실행에서 42/42 기대값을 충족했습니다. 모델은
실제로 3회 판단했고, 양쪽 경로 모두 첫 후보로 완성했습니다. 모델 미사용/사용의
생성 중앙값은 7.96/9.23ms, 최대 RSS 중앙값은 17.45/17.91MiB였습니다.
첫 미사용 실행에는 367.18ms가 걸렸고 원인은 분리하지 않았습니다. 모든 표본과
시도하지 않은 7/8 조합을 공개합니다. 이 결과는 조건식 표현과 연결을 확인한 작은
관측입니다. [PR #1172](https://github.com/kimjooyoon/meta-ontology-go/pull/1172)는 전체 CI와 원본 증거 확인 후 dev에 병합했습니다.
[PR #1173](https://github.com/kimjooyoon/meta-ontology-go/pull/1173)에서 main 반영 검사를 진행합니다.
[개발 소스·원본·재현 방법](https://github.com/kimjooyoon/gooo-neural-decision-experiments/tree/855ae1c318160a8134494bfb4650ea557220fe91/publication/condition-chain-recipes-20261003).

별도 후속 관측에서는 8개 조합을 모두 살폈습니다. 기존 예시에서 6개가 탈락하고 2개가
남았으며, 준비한 7개 입력으로도 둘을 구별하지 못했습니다. 컴파일러는 `AMBIGUOUS`를
기록한 채 조립을 이어갔고, 두 생성 결과의 14/14 실행 기대값은 일치했습니다.
기능을 충족한 정도와 경로를 하나로 확정한 정도를 별도로 읽을 수 있습니다.
이 관측에는 요청마다 후보 평가 38회가 추가됐습니다. [모든 후보 관측과 비용 범위](https://github.com/kimjooyoon/gooo-neural-decision-experiments/tree/72775fbc48bcbbd99cbe3de6973dd470bfe5db7a/publication/condition-chain-observation-20261003).

연산 순서를 위한 첫 보조 특징을 Go로 구현했습니다. 네 연산 조합의 한영 지시와
네 표현 방식으로 32쌍을 만들고, 기존 자체 모델을 실제로 64회 호출했습니다.
기존 V4 특징과 판단이 각 쌍에서 같았고, 128바이트 절 연결 배열은 32쌍을 구별했습니다.
기존 V3 위치 표현도 32쌍을 구별했습니다. 다음 질문은 V4 특징을 보존한 채 순서 단서를
추가하면 실제 조립과 표현 변화 대응에 도움이 되는가입니다.

특징 생성은 M4 / Go 1.27.1에서 372–619ns/op, 힙 할당 0회였습니다.
`A B A C A D`와 `A C A B A D`는 절 연결 횟수가 같아 계속 충돌합니다.
새 배열은 아직 학습된 모델에 들어가지 않으며, 컴파일된 Gooo 실행이나 새로운
정답률은 이번 사전 실험에 포함되지 않습니다. [전체 관측과 반례](https://github.com/kimjooyoon/gooo-neural-decision-experiments/tree/main/publication/intent-order-preflight-20261003).

### 실제 코드 조립에서 확인한 순서 문제

기존 두 모델을 main 컴파일러에 붙여 96회 생성·192회 실행·64회 실제 판단을
관측했습니다. 네 연산 조합의 한영 지시와 양쪽 순서를 사용했습니다.

| 경로 | 첫 시도에 모든 기대값 충족 | 최대 8개 경로 시도 후 | 후속 탐색의 총 후보 평가 |
| --- | ---: | ---: | ---: |
| 결정론적 조립 | 8/16 요청 | 16/16 요청 | 24회 |
| 위치를 보존하는 자체 모델 | 6/16 요청 | 16/16 요청 | 53회 |
| 문장 조각 빈도를 쓰는 자체 모델 | 6/16 요청 | 16/16 요청 | 46회 |

후속 탐색 조건은 각각 128/128 기대값을 충족했습니다. 첫 시도 실패까지 포함한
전체 결과는 554/768입니다. 추가 학습은 0회였습니다. 생성 중앙값은 후속 탐색에서
각각 8.13·9.35·8.86ms였고, 첫 결정론적 실행의 574.74ms도 보존했습니다.
위치 특징은 입력 쌍을 구별했지만 첫 선택을 개선하지 못했습니다.
[모든 조건·실패·시간·메모리](https://github.com/kimjooyoon/gooo-neural-decision-experiments/tree/eaeca70c8f6b4068089804d387faf31feea43ead/publication/native-order-20261003).

이어 같은 지시를 두고 원본 코드의 두 연산만 뒤집었습니다. 올바른 선택은 서로
반대여야 했지만, 모델이 보는 순서 선택 입력은 같았습니다. 두 요청 모두 같은 경로를
골라 하나는 8/8, 다른 하나는 0/8 기대값을 충족했습니다.
[코드 순서가 입력에서 사라지는 반례](https://github.com/kimjooyoon/gooo-neural-decision-experiments/tree/7400a97d4b14f76fabefdfefa82f82a1ef297faa/publication/root-order-source-alias-20261003).

### 작은 구조 표현을 실제 소스에서 꺼내기

컴파일러가 검증한 구조를 명시적으로 내보내는 `body-context --include-plan`을
[#1174](https://github.com/kimjooyoon/meta-ontology-go/pull/1174)에 구현했습니다.
소스와 맞는지 확인한 타입 계획을 받아, 두 대입의 연산·피연산자 종류·정수 상수를
선택지당 48바이트로 표현합니다. 두 선택지의 배열은 96바이트이며, 컴파일러와 JSON의
전체 메모리는 별도입니다. 조립 도면에서 다음 두 동작을 작은 카드에 적는 셈입니다.

네 연산 조합, 두 소스 순서, 한영 지시, 세 표현으로 48개를 관측했습니다.
순서 반전 24쌍을 구별했고, 변수명 변경 16쌍과 교환 가능한 피연산자 변경 16쌍은
같은 표현을 유지했습니다. 한영 지시를 바꾼 24쌍에서도 소스 표현은 같았습니다.
기존 V3 순서 판단 입력은 순서 반전 24쌍에서 모두 같았습니다.
[소스·원본 구조·배열·수치](https://github.com/kimjooyoon/gooo-neural-decision-experiments/tree/f663ed3061fdb000e74a1346623d86e92bb38aaa/publication/source-order-preflight-20261003).

배열 구성만 측정하면 M4에서 28.02–29.31ns, 힙 할당 0회였습니다. 소스 읽기와
검증을 포함한 별도 프로세스의 구조 추출 중앙값은 6.119ms였습니다. 이번 관측은
모델 판단·새 학습·네이티브 실행 0회이며, 새 정답률은 아직 없습니다. 두 단순 정수
대입을 다루며 중첩 식·분기·여러 변수는 다음 범위입니다.

이 구조 표현과 전체 지시를 함께 받는 별도 모델의 학습·SDK·컴파일러 연결을 완료했습니다.
현재는 가중치를 유지하며 후보 준비를 재사용하고, 한 프로세스에서 반복 조립하는
사용성을 다듬습니다. 다음 비용 후보는 소스·레시피를 매번 전개하는 구간입니다.
소스와 예시가 달라지면 새 내용을 검사하는 계약을 유지하면서 반복 비용을 측정합니다.

완전성은 “제공한 기능 중 무엇이 실행됐고 무엇이 남았는가”로 읽습니다.
첫 선택의 정답률, 예시 충족률, 관측 후 남은 후보, 전체 비용을 따로 표시합니다.
다음 작업의 이유가 이 기록에서 드러나도록 만드는 것이 언어의 중요한 역할입니다.

[HN 토론](https://news.ycombinator.com/item?id=49848537)과
[긱뉴스 실측 소개](https://news.hada.io/topic?id=34599)는 사용 중 생기는 문제의 단서로 읽었습니다.
작성자들의 장비·과제·표본은 Gooo의 실험과 다릅니다. 기술 판단에는 원문 논문과 구현,
우리 실행 결과를 연결했습니다.

기존 33,792개 표현 입력은 준비·검사가 완료됐고 모델 호출은 0회입니다.
계획한 811,008회 판단 수집보다 위의 작은 언어 기능을 우선합니다.
대규모 실험 프로토콜과 과거 결과는 그대로 보존합니다.

[원문 자료·채택 이유·후속 측정 계획](https://github.com/kimjooyoon/gooo-neural-decision-experiments/blob/main/docs/agile-language-research-20261003.ko.md)
· [모델과 메타프로그래밍](Models-and-Metaprogramming) · [문서 홈](Home)
