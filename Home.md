# Gooo: 의도를 코드와 관측으로 이어가는 언어

업데이트: 2026-10-05 KST.

Gooo는 **의도, 코드의 조립 규칙, 실행에서 확인한 결과를 함께 다루는
실험적 메타프로그래밍 언어**입니다. Go로 컴파일러와 작은 모델의 실행기를
개발하고 있습니다. 현재는 조건·대입, 여러 입력의 연결, 레코드 값과 필드
후보식을 작은 프로그램으로 조립하는 데 집중합니다.

설계도와 조립 작업장을 떠올리면 이해하기 쉽습니다. Gooo는 부품의 의미와
연결 규칙을 적습니다. 작은 모델은 허용된 부품의 조합을 어느 순서로
시도할지 제안합니다. 컴파일러가 코드를 만들고 실행한 뒤, 맞은 항목과
남은 항목을 기록합니다. 모델을 연결하지 않으면 결정론적으로 조립합니다.

**처음이라면:** [시작하기](Getting-Started) → [선언 안에 조립 의도 적기](Gooo-Source-Assembly)
→ [기록값을 연결해 실행하기](Native-Record-Values).

## 지금 해볼 수 있는 것

| 하고 싶은 일 | 사용할 흐름 | 안내 |
| --- | --- | --- |
| 조건·변수·대입을 가진 본문 작성 | Gooo 계산 본문을 Go 함수로 생성 | [여러 줄 본문](Writing-Multiline-Bodies) |
| 제목·상태 같은 기록 전달 | 여러 입력과 레코드 값을 `bind`로 연결해 실행 | [입력 연결](Native-Input-Joins) · [기록값](Native-Record-Values) |
| 후보식 중 적절한 조합 선택 | 필드 두 후보식과 한영 의도를 작은 모델에 전달 | [공유 필드 판단](Shared-Field-Judgment) · [혼합 요구 모델](Paired-Intent-Models) |
| 몇 퍼센트까지 만들었는지 확인 | 제공한 예시의 출력·필드 충족 수와 실제 값을 읽기 | [부분 완전성](Native-Record-Field-Assembly) |
| 입력을 바꿔 계속 실행 | 한 번 컴파일한 그래프를 다시 사용 | [그래프 재사용](Retained-Body-Composition) |
| 선택된 코드를 다음 작업에 사용 | 조립한 Gooo와 실행 기록을 저장하고 재실행 | [소스 조립](Gooo-Source-Assembly) · [기록 비교](Comparing-Body-Runs) |

모델은 조립 때 판단합니다. 생성된 프로그램을 실행하거나 저장한 조립을
재사용할 때는 추가 모델 호출 없이 현재 입력의 실제 값을 얻습니다.
함수 호출·반복문 등의 확장은 [현재 지원 범위](Current-Status)에서 확인합니다.

## 최근 실험에서 배운 점

[순차 필드 조립](Sequential-Field-Updates)은 필드별 대입과 저장한 값을
후보식으로 조립하는 기능이며 main에 병합·설치했습니다. 여섯 코드 형태를72개 그래프로 실행했습니다.
같은 목표 조합에서는 모델의 첫 후보가 모두 맞았지만,현재 모델은 갱신된
필드와 저장해 둔 필드를 같은 배열로 읽는 한계도 확인했습니다.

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
| Go 추론 SDK | [gooo-decision-runtime](https://github.com/kimjooyoon/gooo-decision-runtime) | 고정 배열과 작은 모델의 추론 |
| 학습·비교 실험 | [연구 저장소](https://github.com/kimjooyoon/gooo-neural-decision-experiments) | 학습 도구·비교 조건·원본 기록 |
| 자체 모델 | [공유 필드 판단기](https://huggingface.co/asketeddy/gooo-record-shared-field-tiny-v1) · [혼합 필드 v2](https://huggingface.co/asketeddy/gooo-record-field-tiny-v2) · [전체 후보 판단기](https://huggingface.co/asketeddy/gooo-order-judge-tiny-v1) | 가중치·사용 예제·측정 범위 |

초기에는 [Laya](https://huggingface.co/convaiinnovations/laya)로 구조화된 경로 선택을
실험했습니다. 그 경험을 이어 Gooo 자료와 직접 초기화한 가중치로 자체 모델을
키우고 있습니다. SKETCH, DeepCoder, DreamCoder, BitNet b1.58, PROV-O 등에서
배우는 점과 인용은 [참고 연구](Research-Connections)에 정리했습니다.

[언어 둘러보기](Language-Tour) · [작은 모델의 조립 과정](Models-and-Metaprogramming)
· [현재 배포와 지원 범위](Current-Status) · [과거 기록](Archive).
