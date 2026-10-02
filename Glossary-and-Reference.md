# 용어와 참고 자료

업데이트: 2026-10-03.

## 자주 만나는 말

| 용어 | 쉬운 뜻 |
| --- | --- |
| Ontology | 대상과 관계를 프로그램이 다룰 수 있도록 정한 의미 구조 |
| Entity | 작업의 입력·출력·자료로 다루는 대상 |
| Activity | 입력과 출력을 연결하는 작업 |
| Agent | 작업에 관여하는 주체 |
| Stable ID | 표시 이름과 별도로 유지하는 정체성 |
| Semantic IR | 선언을 정규화해 컴파일러가 다루는 중간 표현 |
| Typed path | 타입과 범위가 정해진 부품을 결합하는 코드 경로 |
| Shared judge | 여러 결정에 같은 작은 신경망을 재사용하는 모델 |
| FP32 | 32비트 부동소수점 가중치 표현 |
| PTQ | 학습한 가중치를 이후에 양자화하는 방식 |
| QAT | 양자화의 영향을 고려하며 학습하는 방식 |
| Ternary | `-1, 0, 1` 세 값을 사용하는 가중치 표현 |
| Profile | 지원하는 문법·타입·타깃·연산의 명시된 범위 |
| BX | 소스와 의미 표현의 양방향 관계 |
| Provenance | 입력·작업·결과가 어디에서 왔는지 연결한 기록 |
| Receipt | 입력·선택·결과·범위를 연결한 구조화 기록 |
| Finite completeness | 제공된 유한 예시를 만족한 정도 |
| UNKNOWN | 필요한 관측과 후속 작업이 남아 있는 상태 |
| Deterministic continuation | 같은 선언과 조건에서 정해진 순서로 진행하는 경로 |

확률, 유한 충족률과 미해결 상태의 읽는 법은 [지표와 증거](Metrics-and-Evidence)에 예제로 설명했습니다.

## 질문에서 원문으로

| 질문 | 원문 |
| --- | --- |
| 언어의 방향과 다음 작업은? | [한국어 방향 문서](https://github.com/kimjooyoon/meta-ontology-go/blob/75b2b7d91d601d694f858e347c36eac6e34cde6f/docs/language-direction.ko.md) |
| 조건·대입·분기를 어떻게 생성하나? | [바디 생성 계약](https://github.com/kimjooyoon/meta-ontology-go/blob/75b2b7d91d601d694f858e347c36eac6e34cde6f/docs/language/body-codegen.md) |
| 모델을 어떻게 연결하나? | [세 선택 모델 계약](https://github.com/kimjooyoon/meta-ontology-go/blob/75b2b7d91d601d694f858e347c36eac6e34cde6f/docs/three-choice-path-model.md) |
| 모델의 가중치와 품질은? | [Hugging Face 모델 카드](https://huggingface.co/asketeddy/gooo-shared-judgment-tiny-v1) |
| Go에서 모델을 어떻게 실행하나? | [Go SDK](https://github.com/kimjooyoon/gooo-decision-runtime) |
| 학습·실험·실패 기록은? | [연구 저장소](https://github.com/kimjooyoon/gooo-neural-decision-experiments) |
| 이전·이후 완전성은 어떻게 비교하나? | [completeness-delta](https://github.com/kimjooyoon/meta-ontology-go/blob/75b2b7d91d601d694f858e347c36eac6e34cde6f/docs/completeness-delta.md) |
| 어떤 연구에서 배우고 있나? | [연구 연결과 감사](Research-Connections) |
| 실제 병합·배포 상태는? | [현재 상태](Current-Status) |
| 이전 판단을 찾으려면? | [보관 기록](Archive) · [위키 변경 이력](https://github.com/kimjooyoon/meta-ontology-go/wiki/_history) |

이 표의 컴파일러 소스 링크는 `75b2b7d`에 고정했습니다. 각 연구 결과에는 관측한 모델·소스 리비전이 따로 기록되어 있습니다.

[문서 홈](Home)
