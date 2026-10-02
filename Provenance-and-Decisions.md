# Provenance와 결정

업데이트: 2026-10-03.

**Provenance는 결과의 출처와 만들어진 과정을 연결하는 정보**입니다. 조립품의 작업 기록처럼, 사용한 원본과 부품, 수행한 작업, 검사 결과와 남은 일을 다음 작업에 전달합니다.

## 어떤 연결을 남기나

```text
원본·입력
  → 작업·도구·모델
  → 후보·생성물
  → 실제 관측
  → 적용 범위와 판단
  → 다음 작업
```

Gooo의 대상·활동·주체와 파생 관계는 [PROV-O의 어휘](https://www.w3.org/TR/prov-o/)를 참고합니다. 구체적인 입력 필드와 검증은 각 Gooo 계약에서 정의합니다.

## 모델을 연결하면 무엇을 기록하나

현재 바디 경로에는 원본·계획·유한 예시·모델 메타데이터·가중치의 해시, 실제 예측 수, 후보 시도, 타입 거절, 생성 결과와 피드백 기록이 연결됩니다. 모델이 받지 못한 전체 입력도 원문과 해시로 남습니다.

| 관측 | 다음 작업에 도움이 되는 이유 |
| --- | --- |
| 원본과 계획 | 어떤 선언과 선택 공간에서 나온 결과인지 재구성 |
| 모델과 계산 규칙 | 같은 판단을 다시 실행하고 차이의 원인 추적 |
| 실패 입력·기대값·결과 | 다음 후보의 판단 문맥과 회귀 사례로 사용 |
| 생성물과 실행 | 선택한 바디가 실제 출력으로 이어졌는지 확인 |
| 미해결 항목과 다음 작업 | 부족한 관측을 찾아 작업을 재개 |

[현재 모델 계약](https://github.com/kimjooyoon/meta-ontology-go/blob/75b2b7d91d601d694f858e347c36eac6e34cde6f/docs/three-choice-path-model.md)과 [400회 생성의 독립 기록 대조](https://github.com/kimjooyoon/gooo-neural-decision-experiments/blob/7cc8a38add5b184c1e36980f65b6330f21a44ff6/docs/full-input-native-results-20261003.md)에서 구현과 관측을 함께 볼 수 있습니다.

## 이전·이후를 이어서 보기

`completeness-delta`는 두 관측의 의무와 범위를 대조합니다. 새로 충족한 항목, 회귀, 빠진 관측, 제거되거나 바뀐 의무를 함께 보여줍니다. 분모를 바꾸었을 때는 그 변경도 기록해야 다음 개선을 판단할 수 있습니다. [비교 계약](https://github.com/kimjooyoon/meta-ontology-go/blob/75b2b7d91d601d694f858e347c36eac6e34cde6f/docs/completeness-delta.md).

원본 연구 자료는 날짜와 리비전에 고정합니다. 후속 해석이나 수정은 새로운 기록으로 연결해, 처음 어떤 조건에서 무엇을 관측했는지 계속 읽을 수 있게 합니다.

## 언어 개발의 기록

컴파일러 변경에는 Git 커밋과 PR, 해당 커밋의 CI, 산출물과 병합 결과가 연결됩니다. [#1158](https://github.com/kimjooyoon/meta-ontology-go/pull/1158)은 SDK 계약과 컴파일러 연결을, [공개 연구](https://github.com/kimjooyoon/gooo-neural-decision-experiments)는 모델 학습과 실제 생성 관측을 담습니다.

이전 정책 수정 연구에서도 반례에서 요청을 도출한 [#816](https://github.com/kimjooyoon/meta-ontology-go/pull/816), 별도 소비자가 관측을 재구성한 [#831](https://github.com/kimjooyoon/meta-ontology-go/pull/831), 수정된 정책을 다음 실행에서 사용한 [#832](https://github.com/kimjooyoon/meta-ontology-go/pull/832)의 연결을 따라갈 수 있습니다. 당시 실행은 각 기록의 소스와 입력을 기준으로 읽습니다.

[지표와 증거](Metrics-and-Evidence) · [참고 연구](Research-Connections) · [문서 홈](Home)
