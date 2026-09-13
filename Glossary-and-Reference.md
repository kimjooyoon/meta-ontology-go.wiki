# 8. 용어와 참고 자료

## 자주 만나는 말

| 용어 | 쉬운 뜻 | 혼동하지 않을 것 |
| --- | --- | --- |
| Ontology | 대상과 관계를 프로그램이 다룰 수 있게 정한 의미 구조 | 모든 지식의 완전한 모델 |
| Entity | 입력·출력·자료처럼 다루는 대상 | 실행 중 실제로 존재한 한 건의 증거 |
| Activity | 입력과 출력을 연결하는 작업 | 그 작업이 실제 실행됐다는 기록 |
| Agent | 작업에 관여하는 주체 | 인증된 실행 주체의 증명 |
| Stable ID | 이름과 구분되는 안정적 정체성 | 리비전이 바뀌어도 유효한 증거 |
| Semantic IR | 정규화된 중간 의미 표현 | 독립적인 업무 의도의 원본 |
| Profile | 지원할 문법·타깃·연산의 경계 | 모든 기능에 적용되는 보편적 지원 |
| BX | 소스와 의미 표현의 양방향 관계 | 임의의 Go 수정의 자동 역변환 |
| Claim | 검증하려는 범위 있는 주장 | 이미 확인된 사실 |
| Evidence | 주장을 지지하거나 반박하는 근거 | 근거를 요약한 점수 |
| Receipt | 입력·결과·범위를 연결한 구조화 기록 | 기록한 주장의 자동 승인 |
| Witness | 특정 관측이나 검증을 보여주는 결과 | 모든 입력에 대한 증명 |
| Provenance | 출처·작업·결과·결정의 연결 | 단순히 길게 쌓은 메모 |
| Conformance | 정해진 계약과 사례에서의 적합성 | 제품 전체 완성도 |
| UNKNOWN | 필요한 근거나 해석이 아직 부족함 | 0, 성공, 알려진 반례의 삭제 |
| REFUTED | 관측된 모순이나 반례로 반박됨 | 자료가 아직 없다는 상태 |
| Admission | 특정 정책·범위에서 받아들일 수 있음 | 자동 파일 수정이나 배포 |
| Materialization | 결과를 실제 파일 등으로 만듦 | 저장소 채택이나 운영 반영 |

같은 문자열이라도 결과 스키마가 다르면 의미가 달라질 수 있습니다. 실제 필드의 계약이 이 간단한 번역보다 우선합니다.

## 질문에서 원문으로

| 질문 | 따라갈 원본 |
| --- | --- |
| 가장 작은 문법 예제는? | [billing 원본](https://github.com/kimjooyoon/meta-ontology-go/blob/cf967409f8462934dee56e159ae7e530da1347a9/examples/billing/main.gooo) |
| 검사와 생성 명령은? | [실행 가능한 적합성 안내](https://github.com/kimjooyoon/meta-ontology-go/blob/cf967409f8462934dee56e159ae7e530da1347a9/docs/conformance.md) |
| `run`은 실제로 무엇을 하나? | [소스 실행 계약](https://github.com/kimjooyoon/meta-ontology-go/blob/cf967409f8462934dee56e159ae7e530da1347a9/docs/language/language-source-execution.md) |
| 누가 무엇을 바꿀 수 있나? | [거버넌스 계약](https://github.com/kimjooyoon/meta-ontology-go/blob/cf967409f8462934dee56e159ae7e530da1347a9/docs/governance.md) |
| 양방향 변경이 실패하면? | [Reconcile 구현](https://github.com/kimjooyoon/meta-ontology-go/blob/cf967409f8462934dee56e159ae7e530da1347a9/internal/bidir/reconcile_part01.go) · [회귀 조건](https://github.com/kimjooyoon/meta-ontology-go/blob/cf967409f8462934dee56e159ae7e530da1347a9/internal/bidir/reconcile_rollback_attempt_test.go) |
| 정책 반례에서 어떻게 요청을 만드나? | [요청 도출 구현](https://github.com/kimjooyoon/meta-ontology-go/blob/cf967409f8462934dee56e159ae7e530da1347a9/internal/meta/policycompilation/counterexample_revision.go) |
| 다음 실행이 무엇을 받아들이나? | [다음 실행 구현](https://github.com/kimjooyoon/meta-ontology-go/blob/cf967409f8462934dee56e159ae7e530da1347a9/internal/meta/policycompilation/next_execution.go) |
| 실제 실행·병합은 어디서 보나? | [현재 상태](https://github.com/kimjooyoon/meta-ontology-go/wiki/Current-Status) · [Actions](https://github.com/kimjooyoon/meta-ontology-go/actions) |
| 과거 판단은 어디에 남나? | [보관 기록](https://github.com/kimjooyoon/meta-ontology-go/wiki/Archive) · [위키 변경 이력](https://github.com/kimjooyoon/meta-ontology-go/wiki/_history) |

이 페이지의 소스 링크는 `cf967409f846`에 고정되어 있습니다. 최신 코드를 볼 때는 버전 차이를 먼저 확인하세요.

---

이전: [개발자 경험 설계](https://github.com/kimjooyoon/meta-ontology-go/wiki/Design-and-Developer-Experience) · [문서 홈](https://github.com/kimjooyoon/meta-ontology-go/wiki/)
