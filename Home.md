# Gooo: 의도를 코드와 관측으로 이어가는 언어

업데이트: 2026-10-08 KST.

Gooo는 **의도, 코드의 조립 규칙, 실행에서 확인한 결과를 함께 다루는
실험적 메타프로그래밍 언어**입니다. Go로 컴파일러와 작은 모델의 실행기를
개발하고 있습니다. 현재는 조건·대입, 여러 입력의 연결, 레코드 값과 필드
후보식을 작은 프로그램으로 조립하는 데 집중합니다.

설계도와 조립 작업장을 떠올리면 이해하기 쉽습니다. Gooo는 부품의 의미와
연결 규칙을 적습니다. 작은 모델은 허용된 부품의 조합을 어느 순서로
시도할지 제안합니다. 컴파일러가 코드를 만들고 실행한 뒤, 맞은 항목과
남은 항목을 기록합니다. 모델을 연결하지 않으면 결정론적으로 조립합니다.

**처음이라면:** [흐름도로 보는 Gooo](Gooo-in-a-Flowchart) → [Gooo 진단 도구 만들고 재사용하기](Reusable-Diagnostic-Tools) → [시작하기](Getting-Started)
→ [선언 안에 조립 의도 적기](Gooo-Source-Assembly)
→ [기록값을 연결해 실행하기](Native-Record-Values).

### 0.6.7 개발판: 조립한 프로그램 이어 만들기

[0.6.7 개발판](https://github.com/kimjooyoon/meta-ontology-go/releases/tag/v0.6.7-dev)에
저장한 조립 이어가기와 숫자식 탐색 개선을 담았습니다. 공개 macOS arm64 파일로
보조 함수 0/2 → 2/2, 자체 모델로 시작한 패키지 2/4 → 4/4를 확인했습니다.
저장 재실행의 새 모델 호출은 0회입니다. [설치와 실제 관측](Current-Status)
· [버전별 사용 안내](https://github.com/kimjooyoon/meta-ontology-go/blob/3579b869b6025e34db87d9a283b6aabf54c39eb3/docs/releases/0.6.7-dev.md).

### 결과를 보고 다음 조립 방법 고르기

Gooo로 적은 정책이 실행 결과를 읽고, 소스에 준비한 다음 탐색 방법을 고르게 했습니다.
이 기능은 CI를 통과해 main에 반영했습니다. 이어서 열 입력에 함께 맞는
식을 후보 목록 앞에 담는 실험도 공개했습니다. 같은 후보 한도에서 1/10이 10/10으로
바뀌었고, 별도 평가 세 건도 통과했습니다. 후보를 얼마나 봤는지는 따로 기록합니다.
[쉽게 보는 흐름과 실행 기록](Gooo-in-a-Flowchart) · [병합·배포 상태](Current-Status).

이후 숫자 계산과 모델의 기록 조립을 연결한 작은 센서 예제도 공개했습니다.
Gooo가 조립 방법을 바꾸고, 작은 모델이 결과 필드의 조합을 추천합니다. 고정 순서와
모델 사용, 일찍 멈춘 경우를 [네 조건의 실행 기록](https://github.com/kimjooyoon/gooo-ecosystem-workbench/tree/18204f5894a68e5133276d6f20feeef701a6b584/publication/calibrated-report-20261008)에 함께 담았습니다.

### 작은 기능을 Gooo로 만들어 쓰기

[필요한 값을 미리 준비하고 결과에 연결하기](Candidate-Locals)에서는 조립 후보가 일부
지역 변수를 쓰지 않아도 평가할 수 있게 한 변경을 설명합니다. 재시도 정책에서 자체
모델이 고른 첫 후보와 고정 순서의 여덟 후보를 비교했고, 별도 실행은 모두 12/12였습니다.
컴파일러는 PR 단계이고, 공용 실행기는 새 버전으로 공개했습니다.

[재시도 판단 모듈](https://github.com/kimjooyoon/gooo-ecosystem-workbench/tree/5f2eff007d9ae24ce9c9a4566b614fb88be24f86/examples/retry-policy)은
성공 여부, 실패 종류와 사용한 횟수를 받아 다음 시도 여부와 대기 시간을 돌려줍니다.
분기와 정수 계산을 Gooo에 두고 작은 모델이 결과 필드를 조립합니다. 고정 순서로도
같은 기능을 만들며, 저장한 코드는 새 모델 호출 없이 재사용합니다.
입력 200개의 검사와 별도 실행 기록을 공개했고, 병합 상태는 [현재 상태](Current-Status)에서 확인합니다.

### 앞서 반영한 기능: 만든 도구를 이어 고치기

[보조 함수를 바꾸며 조립 이어가기](Continuing-Constructed-Helpers)를 개발 소스에 추가했습니다.
함수를 먼저 구성하고, 그 함수를 쓰는 후보의 점수를 다시 계산합니다.
중첩 예제는 0/2에서 2/2, 진단 앱은 2/4에서 4/4로 이어졌고, 추가 모델 호출은 0회였습니다.
0.6.7 공개 실행 파일로도 실행할 수 있고, 안내에는 최초 관측의 고정 소스를 함께 보관했습니다.

### 0.6.6 개발판으로 작은 도구 실행하기

[0.6.6 개발판](https://github.com/kimjooyoon/meta-ontology-go/releases/tag/v0.6.6-dev)에 진단 시작 템플릿, 패키지 간 함수 호출,
보조 함수 본문 조립과 실제 호출 인자 관측을 담았습니다.
`gooo init --template diagnostic`으로 여섯 파일을 만들고 자신의 규칙을 넣어 볼 수 있습니다.
선택한 프로그램을 저장하면 새 입력에도 추가 추론 없이 재사용합니다.

공개 macOS arm64 실행 파일로 여덟 흐름을 실행했습니다. 진단 도구는 출력 기대값 8/8,
호출 앱은 4/4를 충족했고, 일찍 멈춘 조립은 앱 출력 2/4를 남겼습니다.
Gooo 설명 도구는 이 부분 결과에서 다음 후보 탐색을 제안합니다.
[직접 실행하기](Reusable-Diagnostic-Tools) · [관측과 남은 범위](Constructed-Helpers-and-Policies).

[발전 방향과 다음 과제](Growing-Gooo-Through-Useful-Tools)는 이 작은 도구를
실제 작업에 적용하면서 언어의 표현을 넓히는 순서를 설명합니다.

## 지금 해볼 수 있는 것

0.6.7 개발판에서는 앱 안에서 보조 함수를 호출하고, 그 함수의 본문도
Gooo 선택지로 먼저 조립합니다. Gooo 정책 패키지가 후보의 검사 결과를 읽고
탐색을 조절합니다. [부품 조립과 다음 작업 안내](Constructed-Helpers-and-Policies)는
공개 실행 파일의 결과와 부분 조립을 함께 따라 읽습니다.

| 하고 싶은 일 | 사용할 흐름 | 안내 |
| --- | --- | --- |
| 작은 진단 프로그램을 만들어 계속 사용 | Gooo 조건과 선택지로 조립하고 저장된 프로그램에 새 입력 전달 | [진단 도구 재사용](Reusable-Diagnostic-Tools) |
| 언어의 기본 도구를 써 보기 | Gooo 표준 함수·진단·새 Gooo 파일 생성 | [생태계 작업장](Ecosystem-Workbench) |
| 조합 하나가 실패한 뒤 계속 생성 | 탈락 이유와 부분 결과를 보존하고 다음 후보 시도 | [후보 실패 이후의 생성](Candidate-Continuation) |
| 현재 값과 저장값을 구분해 보기 | 정의·복사·갱신의 소스 관계와 모델 입력을 내보내기 | [값의 출처](Value-Origins) |
| 조건·변수·대입을 가진 본문 작성 | Gooo 계산 본문을 Go 함수로 생성 | [여러 줄 본문](Writing-Multiline-Bodies) |
| 제목·상태 같은 기록 전달 | 여러 입력과 레코드 값을 `bind`로 연결해 실행 | [입력 연결](Native-Input-Joins) · [기록값](Native-Record-Values) |
| 후보식 중 적절한 조합 선택 | 필드 두 후보식과 한영 의도를 작은 모델에 전달 | [공유 필드 판단](Shared-Field-Judgment) · [혼합 요구 모델](Paired-Intent-Models) |
| 몇 퍼센트까지 만들었는지 확인 | 제공한 예시의 출력·필드 충족 수와 실제 값을 읽기 | [부분 완전성](Native-Record-Field-Assembly) |
| 입력을 바꿔 계속 실행 | 한 번 컴파일한 그래프를 다시 사용 | [그래프 재사용](Retained-Body-Composition) |
| 선택된 코드를 다음 작업에 사용 | 조립한 Gooo와 실행 기록을 저장하고 재실행 | [소스 조립](Gooo-Source-Assembly) · [기록 비교](Comparing-Body-Runs) |

모델은 조립 때 판단합니다. 생성된 프로그램을 실행하거나 저장한 조립을
재사용할 때는 추가 모델 호출 없이 현재 입력의 실제 값을 얻습니다.
개발 소스의 순수 함수 호출과 남아 있는 재귀·반복문 범위는 [현재 지원 범위](Current-Status)에서 확인합니다.

## 최근 실험에서 배운 점

[생태계 작업장](Ecosystem-Workbench)을 새 공개 저장소로 만들었습니다.
표준 함수13개와 진단·시작 프로그램을 Gooo로 작성하고, 실제 Gooo 소스를
생성해 다시 검사합니다. 기존 자체 모델은 선언된 후보의 순서를 제안합니다.
고정 사례의 출력151/151개와 레코드 필드66/66개, 다섯 저장 재실행을 확인했습니다.
함수·사례·반복 실행은 각 단위로 기록하며 다음 작업은 언어 사용 도구에 집중합니다.

[순차 필드 조립](Sequential-Field-Updates)은 필드별 대입과 저장한 값을
후보식으로 조립하는 기능이며 main에 병합·설치했습니다. 여섯 코드 형태를72개 그래프로 실행했습니다.
같은 목표 조합에서는 모델의 첫 후보가 모두 맞았지만,현재 모델은 갱신된
필드와 저장해 둔 필드를 같은 배열로 읽는 한계도 확인했습니다.

그 관측을 이어 [새 출처 입력](Value-Origins)을 구현했습니다. 지역값 정의,
복사와 이전 대입을 따라가며 현재 기록과 저장 기록을 구분합니다. 새 입력의
가중치 학습을 준비하는 단계이고, 공개된 기존 가중치는 계속 사용합니다.
[후보 조합 실패 후 이어가기](Candidate-Continuation)에서는 문제 조합의
이유를 남기고 다음 구현을 시도해 유효한 부분 결과를 유지합니다. main에 병합·설치했고,
기존 모델과 설치본 관측을 함께 공개했습니다.

[공유 필드 판단](Shared-Field-Judgment)은 같은 판단기를 세 필드에 사용합니다.
같은 학습량과 본문 평가에서 첫 완전 조합은 앞선27.6%에서FP32 75.0%,
QAT87.5%로 올랐습니다. 새 표현에서는23.4%·19.9%로 떨어집니다. 원시자료와
실패도 공개하고, 실제 활성 필드126/144개와 유지 분기의 결과를 따로 셉니다.
가중치 파일은8,288 B·446 B입니다. 문맥 해석을 포함한 판단은약9µs이며,
전체 생성·빌드·실행 비용도 함께 읽습니다.

[반대·혼합 요구를 학습한 필드 모델](Paired-Intent-Models)은 같은 크기의
자체 모델에 작은 짝지은 자료를 가르칩니다.7,168개 소스 관측과GPU3,840회
갱신 뒤 다른 본문의 첫 완전 조합 비율은 기존12.5%에서FP32 27.6%로 올랐고,
새로운 표현에서는15.8%였습니다. 삼진화의 개선은 작았습니다.

360개 실제 그래프를 두 번씩 실행했습니다. 선택한24개 소스의 변환 활성
필드는 첫 후보에서FP32 108/144개, 결정론72/144개를 맞췄습니다. 입력을
그대로 반환해 맞은 필드는 따로 셉니다. 여덟 후보 예산이면 모든 필드를
채웠습니다. Go 요약 명령이 비율·남은 부분·시간과 메모리를 함께 보여줍니다.

[그래프 재사용](Retained-Body-Composition)에서는 같은 작성 예제의 여섯 입력
묶음을 실행할 때 전체 시간 중앙값이약2.33초에서0.50초로 줄었습니다.
여섯 명령과 한 명령의 시작 비용이 포함된 비교이며, 실제 값과 일부만 맞은
결과를 유지했습니다. 코드 조립의 판단 비용과 빌드·실행 비용을 함께 살펴봅니다.

## 어떤 차별점을 만들고 있나

코드를 여러 번 생성하다 보면 원래 의도, 고른 경로와 확인한 동작이 흩어집니다.
Gooo는 이 내용을 선언·중간 표현·생성 결과·관측 기록으로 연결해 다음 작업의
입력으로 이어 쓰려 합니다. 판단 단위를 작게 정해 로컬 모델로 빠르게
조립하고, 완전성과 남은 부분을 실제 실행에서 조금씩 확인하는 방향입니다.

현재 수치는 Gooo 내부의 같은 조건을 비교한 실험입니다. 다른 언어와의
정량 비교에는 공통 과제와 완료 기준을 준비하고 있습니다.
[지표 읽는 법과 원본](Metrics-and-Evidence) · [최근 연구와 다음 작은 기능](Recent-Research-and-Next-Steps).

## 공개 코드와 모델

| 구성 | 위치 | 담고 있는 것 |
| --- | --- | --- |
| 언어·컴파일러 | [meta-ontology-go](https://github.com/kimjooyoon/meta-ontology-go) | 선언·의미 IR·생성·실행 관측 |
| Gooo 생태계 도구 | [gooo-ecosystem-workbench](https://github.com/kimjooyoon/gooo-ecosystem-workbench) | Gooo로 작성한 기본 함수·진단·프로젝트 생성·완전성 영수증·인보이스·CI 계획·JEV 기능 탐색 연결 |
| Go 추론 SDK | [gooo-decision-runtime](https://github.com/kimjooyoon/gooo-decision-runtime) | 고정 배열과 작은 모델의 추론 |
| 학습·비교 실험 | [연구 저장소](https://github.com/kimjooyoon/gooo-neural-decision-experiments) | 학습 도구·비교 조건·원본 기록 |
| 자체 모델 | [공유 필드 판단기](https://huggingface.co/asketeddy/gooo-record-shared-field-tiny-v1) · [혼합 필드 v2](https://huggingface.co/asketeddy/gooo-record-field-tiny-v2) · [전체 후보 판단기](https://huggingface.co/asketeddy/gooo-order-judge-tiny-v1) | 가중치·사용 예제·측정 범위 |

초기에는 [Laya](https://huggingface.co/convaiinnovations/laya)로 구조화된 경로 선택을
실험했습니다. 그 경험을 이어 Gooo 자료와 직접 초기화한 가중치로 자체 모델을
키우고 있습니다. SKETCH, DeepCoder, DreamCoder, BitNet b1.58, PROV-O 등에서
배우는 점과 인용은 [참고 연구](Research-Connections)에 정리했습니다.

[언어 둘러보기](Language-Tour) · [작은 모델의 조립 과정](Models-and-Metaprogramming)
· [현재 배포와 지원 범위](Current-Status) · [과거 기록](Archive).
