# 작은 도구를 만들면서 Gooo를 발전시키기

업데이트: 2026-10-08 KST.

Gooo는 **프로그램의 의미와 조립 가능한 선택지를 소스에 적고, 작은 모델의
제안과 실제 검사 결과를 이용해 코드를 구성하는 메타프로그래밍 언어**로 발전시킵니다.
다른 개발자가 작은 도구를 만들어 사용하고, 실패한 지점을 다음 언어 기능으로
이어갈 수 있게 하는 것이 지금의 목표입니다.

작업장을 생각하면 쉽습니다. 온톨로지는 부품의 이름과 관계를 정하고, Gooo 소스는
조립 규칙과 확인할 작동을 적습니다. 모델은 어느 조합부터 시도할지 제안합니다.
컴파일러는 그 조합을 실행 가능한 코드로 만들고, 관측 기록은 어떤 입력에서
무엇이 맞았고 남았는지 보여줍니다. 모델을 연결하지 않아도 정해진 순서로 진행합니다.

## 지킬 설계 기준

| 요소 | 맡는 일 | 바꿀 때 확인할 것 |
| --- | --- | --- |
| Gooo 소스와 온톨로지 | 개념의 의미, 타입, 관계, 허용할 조립과 의무 | 의미와 선택 공간이 어디서 달라지는지 |
| 컴파일러 | 선언을 검사하고 본문과 실행 구조로 변환 | 같은 소스의 변환과 출처가 재현되는지 |
| 자체 소형 모델 | 선언된 선택지의 시도 순서를 제안 | 같은 후보·검사·예산에서 결과가 어떻게 바뀌는지 |
| 검사와 실제 실행 | 명시한 기대값과 의무를 관측 | 사례·필드·입력의 분모와 아직 확인하지 못한 범위 |
| PROV와 실행 기록 | 소스, 선택, 산출물과 관측을 연결 | 이전 판단을 어떤 근거로 이어 쓰거나 다시 검사하는지 |

모델을 교체해도 허용되는 구성과 검사 기준은 소스에 남습니다. 제한된 예산에서
고른 프로그램은 달라질 수 있으므로 실제 출력도 비교합니다. 도메인을 교체하는
실험에서는 개념과 의무의 변경을 명시합니다. 현재 두 도메인 도구는 지원하는
레코드 구성 안에서 공통 보고 타입과 렌더링 패키지를 재사용합니다.

## 지금 직접 확인할 수 있는 흐름

[0.6.6 개발판](https://github.com/kimjooyoon/meta-ontology-go/releases/tag/v0.6.6-dev)으로
[진단 도구](Reusable-Diagnostic-Tools)를 만들 수 있습니다. 조건, 변수 대입,
필드 선택지와 검사 사례가 Gooo에 들어 있습니다. 모델 없이 시작하고,
[자체 QAT 모델](https://huggingface.co/asketeddy/gooo-record-shared-field-tiny-v1)을
연결해 같은 과제를 비교할 수 있습니다.

공개 macOS arm64 파일로 실행한 진단 도구는 기대 출력 8/8, 보조 함수 호출 앱은
4/4를 충족했습니다. 두 과제에서 결정론 순서는 네 후보, 모델 순서는 두 후보를
시도해 같은 생성 코드와 출력을 얻었습니다. 일찍 멈춘 경우에는 부품 검사 3/5와
앱 출력 2/4가 남고, 다른 Gooo 도구가 `CONTINUE_CANDIDATES`를 제안했습니다.
[부분 결과와 원본](Constructed-Helpers-and-Policies)에서 이어 읽을 수 있습니다.

저장한 프로그램을 새 입력에 실행하는 경로는 추가 추론 0회입니다.
이 관측은 두 작은 과제와 명시한 기대값에 적용됩니다. 외부 사용자가 독립적으로
설치하고 자신의 문제로 확장한 결과를 다음 공개 기록으로 축적합니다.

## 구현된 다음 단계와 이어갈 순서

[보조 함수 후속 조립](Continuing-Constructed-Helpers)을 개발 소스에 구현했습니다.
중첩 함수 앱은 0/2에서 2/2, 진단 앱은 2/4에서 4/4로 이어졌습니다.
모델의 과거 제안은 보존하고, 바뀐 함수에 의존하는 후보의 현재 점수를 다시 계산합니다.
공개 0.6.6 배포 이후의 기능이며, 고정 소스와 원본 관측을 함께 제공합니다.

| 순서 | 만들 것 | 완료를 판단할 실제 사례 |
| --- | --- | --- |
| 1 | 구현된 레코드 후속 조립을 패키지 사용 흐름으로 연결 | 함수 변경 후 호출자를 재검사하는 현재 기능에 패키지 소스와 중첩 입력 이력을 연결 |
| 2 | Gooo 진단의 제안을 소비하는 작은 개발 도구 | 부분 결과에서 허용된 다음 후보를 정해진 예산으로 조립하고 원래 검사로 평가하며, 예산 소진도 결과로 저장 |
| 3 | 새로운 도메인의 재사용 패키지 | 공통 보고·호출 구조를 사용하면서 해당 도메인의 타입·조건·의무를 Gooo로 표현 |
| 4 | 실제 작업에서 얻은 소형 모델 학습 자료 | 시도한 경로, 반례, 결과와 소스의 연결을 유지하고 과제 계열을 나눠 학습·평가 |
| 5 | 독립 재현을 위한 짧은 사용 흐름 | 새 환경에서 설치·수정·실행·부분 결과 확인·저장 재실행까지 따라 한 기록 |

첫 과제는 언어 의미와 직접 연결됩니다. 보조 함수의 동작이 바뀌면 이전에 맞았던
호출자의 결과도 바뀔 수 있습니다. 과거 점수를 현재의 판단에 쓰기 전에 다시 검사하고,
유지한 선택·다시 검사한 선택·새로 시도한 선택을 구분합니다.
현재 `body-compose` 레코드 선택 경로에서 실행과 재현을 확인했습니다.

두 번째 과제에서는 먼저 한정된 레코드 선택 흐름을 연결합니다. 시작 입력 이후에는
Gooo 정책과 Go 실행기가 다음 조립과 검사를 진행하도록 만들고, 사람이 수정하거나
다시 시작해야 했던 지점은 실행 결과에 남깁니다. 후보 공간에 답이 없는 사례도
포함해 남은 의무를 설명합니다.

언어 확장은 이런 도구에서 필요해진 표현을 기준으로 선택합니다. 모델 학습도
실제 Gooo 후보와 한국어·영어 의도, 실패 기록을 중심으로 진행합니다.

## 비교 결과를 읽는 기준

첫 비교는 같은 소스·후보·검사·예산에 결정론 순서와 자체 모델을 적용합니다.
검사를 충족한 과제 수, 시도 후보 수, 전체 시간, 모델 호출·판단 시간, CPU 시간과
메모리, 사람의 개입, 재실행 결과를 함께 공개합니다.

부품 사례 3/5, 출력 2/4, 필드 충족 수는 각각의 단위로 읽습니다. 기대값 없이
넣은 입력은 반환값을 관측하며 정답률은 미관측으로 둡니다. 더 강한 코드 모델이나
병렬 에이전트와 비교할 때도 같은 과제와 검증 기준을 준비한 뒤 결과를 냅니다.

연구 설명은 기존 [비교 조건과 연구 맥락](https://github.com/kimjooyoon/meta-ontology-go/blob/86d218f05d1b6a48ad295ac8eea7c58165386292/docs/research/verified-construction-thesis.md)으로
연결합니다. Rosette, DreamCoder, Halide와 PROV-O에서 이어지는 질문을 밝히고,
Gooo의 역할 분리가 실제로 유용한지는 재현 가능한 도구와 비교로 보여 줍니다.

## 외부에 보여 줄 순서

처음 보는 사람에게는 짧은 실행 예제, 부분 결과의 설명, 같은 과제의 비교,
언어 설계 순서로 소개합니다. 소스·컴파일러·모델·학습 자료·실행 기록과
라이선스 정보를 연결해 다른 사람이 이어 연구할 수 있게 합니다.

성장은 다른 개발자가 재현한 실행, 자기 과제에 적용한 사례, 실패에서 얻은 언어
개선으로 확인합니다. 상용 도구의 형태는 반복해서 쓰는 작업과 요청이 쌓인 뒤
구체화합니다. 현재 계획의 기준은 실행 가능한 공개 기술과 실제 사용입니다.

## English summary

Gooo develops a metaprogramming language in which source declares meaning,
permitted construction choices and verification obligations. An optional small
model suggests a search order. The compiler constructs executable code, while
receipts retain the selected path, observed behavior and remaining obligations.

Record-choice helper continuation now rechecks dependent candidates and preserves
their historical sources. The next steps connect this to package workspaces,
a bounded follow-up operation driven by a Gooo diagnostic, and another
domain package. Compare deterministic and model-guided runs on the same tasks,
choices, budgets and checks. Grow the language and training data from reproducible
failures and independent use.

[진단 도구 시작하기](Reusable-Diagnostic-Tools) · [현재 상태](Current-Status) · [문서 홈](Home)
