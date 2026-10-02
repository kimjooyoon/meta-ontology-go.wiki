> 2026-09-13 14:27 KST의 상태 원문입니다. 최신 안내는 [현재 상태](Current-Status)를 참고하세요.

# 현재 상태와 지원 범위

**조회 기준: 2026-09-13 14:27 KST.** 이 페이지는 조회 시점의 스냅샷입니다. 자동 갱신되는 상태판이 아닙니다.

입문은 [문서 홈](https://github.com/kimjooyoon/meta-ontology-go/wiki/)에서 시작하세요. 구현의 큰 그림과 현재 전달 상태를 구분해 읽는 페이지입니다.

## 개발 소스와 배포물을 구분합니다

| 대상 | 확인한 상태 | 해석 |
| --- | --- | --- |
| 개발 기준 | [`cf967409f846`](https://github.com/kimjooyoon/meta-ontology-go/commit/cf967409f8462934dee56e159ae7e530da1347a9), #832 병합 | 이 위키의 고정 소스 링크 기준 |
| 최근 공개 배포물 | [v0.4.0-dev](https://github.com/kimjooyoon/meta-ontology-go/releases/tag/v0.4.0-dev), 2026-08-28 공개 | 프리릴리스; 최신 dev 기능 전체를 포함한다는 뜻 아님 |
| 공식 안정 릴리스 | 조회한 최근 배포 목록에는 프리릴리스만 있음 | 운영 준비가 끝났다는 주장을 하지 않음 |

## 처음 사용하는 사람이 알아야 할 범위

| 기능 | 현재 안내 | 중요한 경계 |
| --- | --- | --- |
| 선언 검사 | billing 예제로 시작 | 실제 업무 실행의 증거는 아님 |
| Go 구조 생성 | conformance 예제를 임시 출력으로 생성 | 생성 영역과 수작업 슬롯 구분 |
| 단일 소스 `run` | 선언과 입력·출력 전이 해석 | `DECLARATION_RESOLUTION_ONLY` |
| 값·패키지·정책 경로 | 각각의 계약과 예제에서 사용 | 모든 프로파일의 보편적 실행 아님 |
| 정책 수정과 다음 실행 | 제한된 원본·후보·증거 연결 | 일반적인 자동 채택·외부 효용은 미입증 |

[시작하기](https://github.com/kimjooyoon/meta-ontology-go/wiki/Getting-Started) · [실행 범위](https://github.com/kimjooyoon/meta-ontology-go/wiki/Working-with-Gooo) · [구현 참고 자료](https://github.com/kimjooyoon/meta-ontology-go/wiki/Glossary-and-Reference)

## 현재 자기개선 경로의 진행

| 작업 | 전달 상태 | 확인한 내용 |
| --- | --- | --- |
| [#816](https://github.com/kimjooyoon/meta-ontology-go/pull/816) | 병합 | 원본에 결속된 반례에서 수정 요청 도출 |
| [#822](https://github.com/kimjooyoon/meta-ontology-go/pull/822) | 병합 | 롤백된 처리 기록과 성공한 조정의 Accepted 분리 |
| [#831](https://github.com/kimjooyoon/meta-ontology-go/pull/831) | 병합 | 고정한 별도 소비자의 실제 호출과 재구성 |
| [#832](https://github.com/kimjooyoon/meta-ontology-go/pull/832) | 병합 | 수정된 Gooo 정책을 다음 실행에서 사용 |
| [#833](https://github.com/kimjooyoon/meta-ontology-go/pull/833) | OPEN | 고정 목표를 이용한 선택·파일 생성·후속 실행의 native 사례; 전체 CI는 진행 중 |
| 목표 실행에서 반례의 기대 판정 도출 | 로컬 준비 커밋, 미게시 | 원격 CI 실행·PR·병합 근거 없음 |

#833의 조회한 head는 `aa09d0b733834d45c433b8ef5224873d6c8d90d9`입니다. 해당 시점의 검사 항목은 성공 66, 생략 10, 진행 1이며, 남은 작업은 [CI policy](https://github.com/kimjooyoon/meta-ontology-go/actions/runs/34738883896/job/103676289342)입니다. 항목 집합은 후속 작업이 생성되면 달라질 수 있습니다.

별도 [component 실행](https://github.com/kimjooyoon/meta-ontology-go/actions/runs/34738883919)에서는 합성 후보가 자기 기대값 4개를 만족해도 고정 목표와 다르면 거절되는 사례와 다음 프로세스의 실행 증거를 확보했습니다. 이는 PR 전체의 병합 승인이나 일반적인 자기개선 성과를 대신하지 않습니다. [정확한 증거와 제한](https://github.com/kimjooyoon/meta-ontology-go/pull/833#issuecomment-5651241567)

## 아직 주장하지 않는 것

- 임의의 프로그램을 자동으로 개선하고 채택하는 완성된 언어.
- 독립 사용자가 실제 업무에서 확인한 외부 효용.
- 동일 비교 조건에서 입증된 일반적인 속도·메모리 개선.
- 별도 소비자라는 이유만으로 확보된 의미 모델·인증·권한의 완전한 독립성.
- 문서에 선언된 정책과 GitHub의 실제 보호 설정이 언제나 일치한다는 보장.

현재는 새 지표 수를 늘리기보다, 문제 관측에서 다음 실행까지의 작은 연결을 닫고 그 경계를 유지하는 데 집중합니다.

## 과거 상태가 필요하다면

[개편 직전 상태 문서](https://github.com/kimjooyoon/meta-ontology-go/wiki/Archive-Status-2026-09-13)와 [보관 기록](https://github.com/kimjooyoon/meta-ontology-go/wiki/Archive)을 참고하세요. 과거의 OPEN·실패·진행 수치를 현재 상태로 덮어쓰거나 재사용하지 않습니다.
