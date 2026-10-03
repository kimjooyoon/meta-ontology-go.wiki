# Gooo: 의도를 코드와 관측으로 이어가는 언어

업데이트: 2026-10-03.

Gooo는 **프로그램의 의도와 조립 규칙을 선언하고, 생성된 코드가 어떻게 동작했는지 함께 기록하는 실험적 메타프로그래밍 언어**입니다. 이 저장소에서 Go로 컴파일러를 개발하고, Gooo 전용의 작은 모델을 연결하고 있습니다.

설계도와 조립 작업장을 떠올리면 이해하기 쉽습니다. Gooo는 부품의 의미와 연결 규칙을 담은 설계도입니다. 작은 모델은 허용된 조립 순서를 제안합니다. 컴파일러가 타입과 구조를 확인해 Go 코드를 만들고, 실험 실행기가 빌드와 실행 결과를 기록합니다. 실패한 예시는 다음 시도에 전달됩니다.

[시작하기](Getting-Started) · [언어 둘러보기](Language-Tour) · [작은 모델과 메타프로그래밍](Models-and-Metaprogramming) · [현재 상태](Current-Status)

## 왜 이 연결을 만드는가

코드를 여러 번 생성하고 수정하다 보면 “무엇을 만들려고 했는가”, “왜 이 경로를 골랐는가”, “어디까지 확인했는가”가 흩어집니다. Gooo는 이 내용을 프로그램과 함께 보존해 다음 작업의 입력으로 사용하려 합니다.

| 발전시키는 성질 | 현재 접근 | 확인할 지표 |
| --- | --- | --- |
| 의도와 구현의 연결 | 선언·안정적 ID·중간 표현·생성 결과를 연결 | 원본 추적, 생성·역관측 범위 |
| 적은 자원으로 코드 조립 | 작은 로컬 모델이 허용된 후보에 순위를 부여 | 추가 시도, 모델 호출, 시간, 메모리 |
| 실패를 이용한 다음 시도 | 실제 실패 예시를 다음 판단에 전달 | 같은 예산의 완전·부분 충족률 |
| 변경을 따라가는 작업 기록 | 이전·이후 결과와 미해결 조건을 비교 | 해결·회귀·미관측 항목의 변화 |

차별점은 이 성질들이 함께 작동하도록 언어를 발전시키는 데 있습니다. 현재 수치는 Gooo 내부의 실험 조건을 비교한 결과입니다. 다른 언어와의 정량 비교에는 같은 과제, 도구 예산과 완료 기준을 준비하고 있습니다.

## 지금 어디까지 왔나

초기에는 Laya에 선택지를 주어 생성 경로를 고르는 실험을 했습니다. 이후 Gooo 자료로 새로 학습한 **2,072개 파라미터의 자체 모델**과 **Go 추론 SDK**로 발전했습니다. 현재 모델은 세 가지 이진 선택을 조합한 여덟 경로에 순위를 매깁니다.

- 같은 개발용 512개 표현에서 첫 경로가 모든 제공 예시를 만족한 수는 FP32 대조군 **113개**, 전체 문장 조각을 사용하는 조건 **368개**였습니다. 이 집합은 이전에도 관측한 과제입니다.
- 새 모델 연결 실험은 **400회 생성, 816회 모델 판단, 800회 프로그램 실행**을 기록했습니다. **9,600개 유한 기대값**이 일치했습니다.
- 문장 표현과 연산 순서 구분, 한국어·영어 의미 연결, 삼진 양자화의 품질 손실은 계속 다루는 문제입니다.
- 모델을 연결하지 않은 경로도 선언된 순서에 따라 결정론적으로 진행합니다.
- 최근에는 후보를 구분할 실행 입력을 시스템이 고르고, 기준 함수 관측으로 후보가 하나가 되면 바로 조립하는 경로를 구현했습니다. [최근 연구와 작은 기능](Recent-Research-and-Next-Steps)에 과정과 시간·메모리 측정을 정리했습니다.

[수치의 범위와 원본 자료](Metrics-and-Evidence) · [구현·공개 모델·배포 상태](Current-Status)

## 어디에서 무엇을 볼 수 있나

| 구성 요소 | 공개 위치 | 역할 |
| --- | --- | --- |
| 언어와 컴파일러 | [meta-ontology-go](https://github.com/kimjooyoon/meta-ontology-go) | 선언, 의미 IR, 생성, 실행 계약과 관측 기록 |
| 작은 모델의 실행 | [gooo-decision-runtime](https://github.com/kimjooyoon/gooo-decision-runtime) | 고정 배열을 이용한 Go 추론과 유한 경로 탐색 |
| 학습과 비교 실험 | [gooo-neural-decision-experiments](https://github.com/kimjooyoon/gooo-neural-decision-experiments) | 학습 도구, 비교 조건, 원본 기록과 재현 자료 |
| 모델 가중치 | [Hugging Face](https://huggingface.co/asketeddy/gooo-shared-judgment-tiny-v1) | FP32·삼진 모델, 모델 카드, 실험 증거 |

## 이어서 읽기

- [작은 모델과 메타프로그래밍](Models-and-Metaprogramming): 실제로 무엇을 선택하고 코드를 어떻게 조립하는지.
- [시작하기](Getting-Started), [언어 둘러보기](Language-Tour), [사용 흐름](Working-with-Gooo): 선언 검사부터 바디 생성까지.
- [지표와 증거](Metrics-and-Evidence): 완전성, 정확도, 확률, 시간과 메모리 읽기.
- [원리와 경계](Principles-and-Boundaries), [Provenance와 결정](Provenance-and-Decisions): 의도와 결과가 연결되는 방식.
- [참고 연구](Research-Connections): SKETCH, DeepCoder, DreamCoder, Laya, BitNet b1.58, PROV-O에서 배우는 점.
- [현재 상태](Current-Status), [거버넌스와 기여](Governance-and-Contributing), [과거 기록](Archive): 구현과 개발 이력.

기존의 [오류 처리 코드 생성](Compiler-Generated-Repairs), [수정 프로그램 작성](Writing-a-Repair-Program), [수정 활동 연결](Composing-Repair-Activities) 실습도 각 페이지에 고정된 소스와 실행 기록을 따라 읽을 수 있습니다.
