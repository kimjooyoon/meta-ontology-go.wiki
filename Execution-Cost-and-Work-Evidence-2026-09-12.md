# 실행 비용과 작업량의 증거 지도

**2026-09-12 추가 관측.** 이 페이지는 언어 전체의 지표 목록이나 실시간 대시보드가 아니라, 자기개선 실행 경로의 비용·작업량 지표를 읽는 상세 지도입니다. 이미 공개한 [전체 지표 탐색](https://kimjooyoon.github.io/gooo-site/metric-map.html)과 [과거 관측값](Metrics-and-Evidence)을 대체하지 않습니다. 수치는 해당 head와 실행에 고정됩니다.

## 1. 먼저 묻는 질문

검증이 오래 걸릴 때 필요한 것은 단순히 “느리다”는 점수가 아닙니다.

1. 어떤 Gooo 작업이 어떤 입력으로 실행됐는가?
2. 변환·평가·검증 중 어느 구간에서 시간이 관측됐는가?
3. 그 검증 출력에서 실제로 몇 행을 읽었는가?
4. 출력에 캐시 표기가 있었는가, 실제 재사용까지 증명됐는가?
5. 출력이 잘렸다면 무엇까지 말할 수 있는가?

이 질문에 답하는 관측과, 동작을 생략하거나 변경해도 된다는 권한은 다릅니다. 진단 지표가 CI 우회 권한을 만들지 않습니다.

## 2. 숫자와 메타 코드의 연결

```text
.gooo 작업 입력 계약
  | source digest + semantic digest
  v
선택 계획 + 실행 명세
  | head + plan digest + manifest digest
  v
작업 Activity / action indicator / first 또는 replay
  |
  +-- evaluator: 적용 가능한가?
  +-- executor: 허용된 변환 실행
  +-- verifier: 변환 결과 검사
          |
          v
      PROCESS_RETURNED
          |
          +-- cost.elapsed_ns: 그 프로세스 구간의 시간
          +-- 실제 stdout의 digest와 바이트 수
          +-- verifier_work: 제한된 출력 파싱의 작업량
                  |
                  v
              행 수 / 상태 / 표기 / 읽은 범위
                  |
                  v
              사람이 보는 요약과 원본 증거
```

연결할 소스는 [Gooo 입력 계약](https://github.com/kimjooyoon/meta-ontology-go/blob/b3c688bde7fe5e0b3215c0328315923eb440cae1/internal/meta/generation/operation-input-contract.gooo), [실행 trace](https://github.com/kimjooyoon/meta-ontology-go/blob/b3c688bde7fe5e0b3215c0328315923eb440cae1/scripts/meta-execution/trace.go), [작업량·시간 관측](https://github.com/kimjooyoon/meta-ontology-go/blob/b3c688bde7fe5e0b3215c0328315923eb440cae1/scripts/meta-execution/trace_cost.go), [출력 파서와 표시 제한](https://github.com/kimjooyoon/meta-ontology-go/blob/b3c688bde7fe5e0b3215c0328315923eb440cae1/scripts/meta-execution/verifier_package_summary.go)입니다. 이 링크의 head는 #814의 PR 후보이며, 공개 릴리스나 병합 완료를 뜻하지 않습니다.

## 3. 지표 사전: 한국어 의미와 금지되는 해석

| 실제 필드 | 한국어 의미 | 단위·범위 | 이것만으로 말할 수 없는 것 |
| --- | --- | --- | --- |
| `cost.elapsed_ns` | 관측 경계 사이에 흐른 시간 | 정수 ns, 해당 구간 | CPU 사용량, 전체 CI 시간, 원인 |
| `verifier_work.observed_rows` | 파서가 인식한 패키지 요약 행 | 행, 반복된 경로도 별도 행 | 고유 패키지 수, 테스트 사례 수 |
| `elapsed_observed_rows` | 시간이 표시된 행 | 행 | 실행한 테스트 수 |
| `elapsed_unknown_rows` | 행에 시간이 관측되지 않은 경우 | 행 | 실행 시간이 0이라는 주장 |
| `ok_rows`, `fail_rows`, `question_rows` | 출력의 상태 표기별 행 | 세 범주 | 언어 기능의 성공·실패·완성률 |
| `cached_marker_rows` | `(cached)` 표기를 읽은 행 | 행 | 해당 head에서 사례를 재실행했다는 증거 |
| `no_test_files_marker_rows` | 테스트 파일 없음 표기 | 행 | 제품 효용 또는 의미 검증 완료 |
| `no_tests_to_run_marker_rows` | 실행 대상 테스트 없음 표기 | 행 | 모든 테스트가 성공했다는 주장 |
| `build_failed_marker_rows`, `setup_failed_marker_rows` | 빌드·설정 실패 표기 | 행 | 실패를 UNKNOWN으로 바꿀 허가 |
| `unmarked_rows` | 위 표기가 없는 인식 행 | 행 | 아무 작업도 하지 않았다는 주장 |
| `unrecognized_lines` | 파서가 요약 행으로 인식하지 않은 줄 | 줄 | 그 줄의 의미·성공 여부 |
| `input_coverage` | 파서가 본 입력의 범위 | 상태값 | 전체 테스트 분모 |
| `process_binding` | 실제 출력과 프로세스 관측의 digest·크기 대응 | MATCHED / UNOBSERVED / MISMATCH | 실행 진위 또는 의미 수용의 독립 증명 |
| `execution_claims` | 출력에서 실행 수를 추정하지 않음 | NOT_INFERRED | 실행 사례 계수 |
| `reuse_authority` | 재사용 해석의 한계 | OUTPUT_MARKER_ONLY | 검증 생략 권한 |
| `improvement` | 통제된 개선 관측의 상태 | 현재 UNKNOWN | 시간·메모리·추론 비용 감소 |

단위는 `PACKAGE_SUMMARY_ROWS_NOT_TEST_CASES`, 범위는 `BOUNDED_STDOUT_PARSE_ONLY`입니다. 원문 stdout 전체를 보고서에 복사하는 대신 digest와 계수를 결합합니다. 이 사전은 #814에 추가된 필드의 해설이며, 아래에서 따로 확인하지 않은 실제 실행값을 채우지 않습니다.

## 4. 세 계수 축은 서로 합산하지 않음

```text
observed_rows = elapsed_observed_rows + elapsed_unknown_rows

observed_rows = ok_rows + fail_rows + question_rows

observed_rows = cached_marker_rows
              + no_test_files_marker_rows
              + no_tests_to_run_marker_rows
              + build_failed_marker_rows
              + setup_failed_marker_rows
              + unmarked_rows
```

세 식은 같은 행을 서로 다른 관점으로 나눈 것입니다. 세 우변을 모두 더하면 같은 행을 세 번 세게 됩니다. 같은 패키지 경로의 첫 실행과 재실행도 서로 다른 관측입니다. 시간·상태·표기의 보존 관계가 맞아도 전체 테스트 사례 수는 여전히 별도 자료가 필요합니다.

## 5. 낮은 해상도와 누락을 구분

기존 파서는 입력 64 KiB, 한 줄 1 KiB, 인식 행 512개로 제한됩니다. #814의 계수는 화면용 샘플링 전에 만들어지지만, 이 파서 제한을 넘어서 전체 입력을 센다는 뜻은 아닙니다.

| `input_coverage` | 읽는 방법 |
| --- | --- |
| COMPLETE | 제한된 파서의 입력 관측 범위가 완료됨. 테스트 의미 전체가 완전하다는 뜻은 아님 |
| TRUNCATED | 입력·줄·행 제한에 걸림. 계수는 읽은 범위에만 유효 |
| UNRECOGNIZED_INPUT | 요약으로 해석할 수 없는 입력. 테스트 0개로 해석하지 않음 |
| NO_PACKAGE_SUMMARIES | 패키지 요약을 확보하지 못함. 실행 0건으로 해석하지 않음 |

표시용 파일의 `TRUNCATED_OUTPUT_FILE`은 위 파서 상태와 다른 층입니다. 화면에 16행만 남았다는 이유로 원래 관측도 16행이었다고 말하면 안 됩니다. 반대로 원래 계수가 남았더라도 파서 한도 밖의 행 수는 알 수 없습니다.

현재 구현은 이 상태들을 기록합니다. 출력이 잘리면 자동으로 재실행하거나 검증 범위를 축소하는 기능을 이 페이지가 새로 선언하는 것은 아닙니다. 이미 관측된 실패·바인딩 모순은 낮은 해상도라는 이유로 사라지지 않습니다.

## 6. 실제로 관측된 비용: 서로 다른 실행을 섞지 않음

[#812의 전용 변환 실행](https://github.com/kimjooyoon/meta-ontology-go/actions/runs/34663073699)에서 아래 네 검증 구간을 원본 trace와 패키지 요약의 invocation·action·pass로 대응했습니다. 자세한 판단과 artifact digest는 [관측 기록](https://github.com/kimjooyoon/meta-ontology-go/pull/812#issuecomment-5642677316)에 있습니다.

| 작업·회차 | verifier `elapsed_ns` | 출력에 표시된 meta-execution 패키지 시간 ns |
| --- | ---: | ---: |
| SplitGoDeclarations 첫 실행 | 404406650568 | 308074000000 |
| SplitGoDeclarations 재실행 | 391197952633 | 313281000000 |
| CollapseAssignReturn 첫 실행 | 387758864690 | 306963000000 |
| CollapseAssignReturn 재실행 | 389482664680 | 309026000000 |

네 프로세스의 종료 코드는 모두 0입니다. 각각의 표시용 요약은 `TRUNCATED_OUTPUT_FILE`이고 16행이 남아 있었습니다. 이 16을 실행 테스트 분모로 사용하지 않습니다. 두 시간 열은 측정 경계가 다르므로 차이를 곧바로 컴파일 비용이나 캐시 손실이라고 부르지 않습니다.

현재 #814 head `b3c688bde7fe5e0b3215c0328315923eb440cae1`의 [기본 CI 테스트](https://github.com/kimjooyoon/meta-ontology-go/actions/runs/34667266730/job/103481648690)는 02:26:07 UTC에 성공했습니다. 작업 전체는 450초이고, 로그의 meta-execution 패키지 행은 `314.557s`입니다. 두 값은 다른 범위입니다. 이전 표와 조건을 고정한 before/after 쌍이 아니므로 개선률은 계산하지 않습니다.

현재 관측에서 공개 요약 화면에 #814의 새 `verifier_work` 원본 레코드는 아직 확인하지 못했습니다. 따라서 새 계수의 실제 값은 **미관측**으로 두고, 전용 실행 artifact에서 확인하는 것을 다음 작업으로 남깁니다. 테스트 작업의 통과를 새 계수의 실제 관측으로 대신하지 않습니다.

## 7. 구현·CI·병합을 분리한 상태

| 작업 | 확인된 상태 | 아직 닫지 않은 범위 |
| --- | --- | --- |
| [#811 정책 변경 실행](https://github.com/kimjooyoon/meta-ontology-go/pull/811) | dev 병합, merge 79fc7b58 | 독립 수용, 공통 실행기로의 정책 자동 채택 |
| [#812 실제 비용 요약](https://github.com/kimjooyoon/meta-ontology-go/pull/812) | dev 병합, merge ada5aa05 | 성능 개선, 전체 CI 비용 원인 |
| [#813 독립 보고서 대조](https://github.com/kimjooyoon/meta-ontology-go/pull/813) | CI가 생산자 패키지 의존을 거부함. 병합 안 함 | 소비자 독립성, 최종 CI 수용 |
| [#814 검증 출력 작업량](https://github.com/kimjooyoon/meta-ontology-go/pull/814) | 기본 테스트·형식·정적·의미론 검사 통과. 전체 CI 진행 중 | 실제 계수 증거, 최종 정책 CI, 병합 |

#814의 Go 1.27 CI formatter 피드백은 [기록된 패치](https://github.com/kimjooyoon/meta-ontology-go/pull/814#issuecomment-5642814786)를 그대로 반영했습니다. 후속 formatter 영수증의 변경 경로 0개·패치 0바이트·재실행 일치로 형식 피드백만 닫았습니다. 이것을 의미론적 FIXED_POINT 수용이나 자기개선 전체 완료로 확대하지 않습니다.

## 8. 다음 결정을 위한 최소 증거

| 결정하고 싶은 것 | 필요한 증거 | 현재 이 페이지가 허용하지 않는 단축 |
| --- | --- | --- |
| 새 작업량이 실제 실행과 연결됨 | 현재 head의 PROCESS_RETURNED, 원본 출력 바인딩, 작업·회차·계수·범위 | 작성된 테스트 수를 실제 계수로 대체 |
| 느린 구간을 줄임 | 같은 입력·계약·도구·범위의 정확한 before/after, 반례·권한 비회귀 | 다른 CI 실행 시간끼리 개선률 계산 |
| 이전 검증을 재사용함 | 재사용 대상의 정확한 입력·환경·검증 계약과 유효한 증거 | `(cached)`만 보고 CI 생략 |
| 정책 변경을 자동 채택함 | 독립 관찰·실행 증거와 기존 권한 경계 | 보고서가 자기 일관적이라는 이유만으로 적용 |
| 언어의 사용자 효용이 늘어남 | 해당 사용자 경로의 실제 결과 | PR 수·코드 줄 수·CI 성공 수로 대체 |

현재는 관측을 더 명확하게 만드는 절편입니다. 실험 언어의 진전을 위해 모든 것을 먼저 완벽하게 만들 필요는 없지만, 작은 성공의 범위를 크게 부풀려서도 안 됩니다.

