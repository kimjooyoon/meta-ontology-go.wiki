# 현재 상태와 지원 범위

조회 기준: **2026-10-03 KST**. 아래는 이 문서를 갱신하며 확인한 공개 상태입니다.

## 코드·모델·배포 위치

| 대상 | 확인한 상태 | 읽는 방법 |
| --- | --- | --- |
| 컴파일러 개발 소스 | [`75b2b7d`](https://github.com/kimjooyoon/meta-ontology-go/commit/75b2b7d91d601d694f858e347c36eac6e34cde6f), [#1158](https://github.com/kimjooyoon/meta-ontology-go/pull/1158) 병합 | SDK v0.2.15, V3/V4 입력과 계산 규칙 지원 |
| 기본 브랜치 반영 | [#1159](https://github.com/kimjooyoon/meta-ontology-go/pull/1159) 병합, [`fc0e99c4`](https://github.com/kimjooyoon/meta-ontology-go/commit/fc0e99c4efb12dc525d574d2c4b9b0e1101c376b) | 여섯 필수 CI와 승격 증거 확인 완료. 해당 main으로 로컬 실행 파일도 갱신 |
| 최근 컴파일러 배포 태그 | [v0.6.0-dev](https://github.com/kimjooyoon/meta-ontology-go/releases/tag/v0.6.0-dev), 2026-09-29 | 해당 태그 시점의 프리릴리스 |
| Go SDK | [v0.2.16-experimental](https://github.com/kimjooyoon/gooo-decision-runtime/releases/tag/v0.2.16-experimental) | 고정 배열 추론, V3/V4 로더, 실패 피드백, 후보를 구분하는 관측 입력 추천 |
| 추가 관측 통합 | [#1160](https://github.com/kimjooyoon/meta-ontology-go/pull/1160), 실험 소스 [`2f02d244`](https://github.com/kimjooyoon/meta-ontology-go/commit/2f02d2441b8f0bc5ce3a7920918158985b9d31c1) | Gooo 기준 함수의 관측을 조립에 반영. 코드 생성 24회와 컴파일된 실행 48회 완료; 병합 상태는 PR 참조 |
| 공개 소형 모델 | [gooo-shared-judgment-tiny-v1](https://huggingface.co/asketeddy/gooo-shared-judgment-tiny-v1) | 자체 학습 모델, FP32/PTQ/QAT, 날짜별 원본 증거 |

## 현재 사용할 수 있는 언어 경로

| 경로 | 지원 내용 | 확인 범위 |
| --- | --- | --- |
| 선언 검사와 Go 구조 생성 | Entity·Activity·안정적 ID·관계 검사와 생성 | 원본 선언과 생성 구조의 연결 |
| 단일 소스 `run` | 선언의 입력·출력 전이 해석 | 결과에 명시된 실행 계약 |
| 바디 생성 | Integer·Boolean·Text, `let`, 대입, `if/else`, `return` | 한 입력, 지원되는 결과 타입, 닫힌 문법 |
| 소형 모델 경로 조립 | 조건·참조·대입·분기·순서의 허용된 선택 조합 | 현재 모델 연구는 제한된 Integer→Integer 과제 |
| 실패 피드백 | 실제 유한 예시의 실패로 남은 경로 재정렬 | 입력·기대값·결과·시도 예산을 기록 |
| 모델 없는 실행 | 선언된 순서와 대체 경로로 결정론적 진행 | 모델 호출 수 0 |
| 완전성 비교 | 이전·이후 관측, 미해결 항목과 회귀 비교 | `completeness-delta`와 각 결과의 명시된 범위 |

[시작하기](Getting-Started) · [모델과 코드 조립](Models-and-Metaprogramming) · [고정 소스의 상세 계약](https://github.com/kimjooyoon/meta-ontology-go/blob/75b2b7d91d601d694f858e347c36eac6e34cde6f/docs/language/body-codegen.md)

다음 개발은 [최근 연구와 작은 기능](Recent-Research-and-Next-Steps)을 따릅니다.
학습 없이 다음 관측 입력을 고르는 Go SDK API와 컴파일러 연결을 구현했습니다.
같은 결과를 반복 계산하는 비용, 연산 순서, 조립법 재사용을 이어갑니다.

## 최근 확인한 진전

- 네 학습 조건, 열두 FP32/PTQ/QAT 모델을 6,400회 로컬 GPU 업데이트 후 공개했습니다.
- 같은 개발 집합의 첫 경로 전체 예시 충족 수는 FP32 대조군 113/512, 전체 문장 조각 조건 368/512였습니다.
- 플랫폼별 계산 순위 차이 272건을 기록했고, 계산 규칙을 명시한 후 18,432개 입력 쌍의 중간값과 전체 순위를 일치시켰습니다.
- 컴파일러 `e461c1d`와 SDK v0.2.15로 400회 생성, 816회 모델 판단, 800회 실행을 관측했습니다. 9,600개 기대값과 192개 저장 표현 비교 쌍이 일치했습니다.

각 숫자의 분모, 실패한 조건과 원본 자료는 [지표와 증거](Metrics-and-Evidence)에 연결했습니다.

## 계속 해결하는 문제

문장 표현 변화, 연산 순서 구분, 한·영 의미 연결, 더 넓은 타입과 새로운 과제에서의 품질을 연구하고 있습니다. 기존 통합 실행 400건의 첫 미해결 항목은 `permission_boundary`입니다. 유한 동작 확인과 실행 권한의 관측은 각각의 항목에 남습니다.

전체 데이터 분할과 열한 표현을 비교하는 [다음 프로토콜](https://github.com/kimjooyoon/gooo-neural-decision-experiments/blob/04093a9/docs/full-input-all-forms-protocol-20261003.md)은 공개했습니다. 이 페이지에서는 계획된 호출 수를 완료된 결과에 합산하지 않습니다.

## 검증과 변경 반영

#1158은 [CI 37075742362](https://github.com/kimjooyoon/meta-ontology-go/actions/runs/37075742362)의 여섯 필수 검사와 증거 묶음을 통과했습니다. 별도 [구현 후속 버전 호환성 관측](https://github.com/kimjooyoon/meta-ontology-go/actions/runs/37075587369)은 고정된 과거 버전과의 비교가 구현 변경 외의 범위를 포함해 `AXIS_MISMATCH`로 실패했습니다. 해당 실패도 기록에 남아 있습니다.

현재 main 보호 규칙은 여섯 필수 CI와 승인 리뷰 0건으로 확인했습니다. Guardian은 필수 체크에 없습니다. 변경의 수락 여부는 소스에 결속된 검사와 관측으로 다룹니다. [기여 절차](Governance-and-Contributing).

[이전 2026-09-13 상태](Archive-Status-2026-09-13-1427) · [전체 보관 기록](Archive) · [문서 홈](Home)
