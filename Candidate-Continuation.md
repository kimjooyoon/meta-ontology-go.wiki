# 조합 하나가 실패해도 다음 코드로 이어가기

업데이트: 2026-10-05 KST.

현재는 공개 개발 PR1237의 관측입니다. 아래 새 예제는 해당 작업 브랜치의
소스와 실행기로 따라할 수 있습니다. main 배포는 진행 중이며, 완료하면
이 페이지와 [시작하기](Getting-Started)의 고정 소스를 갱신합니다.

두 후보식을 하나씩 바꿨을 때는 유효해도, 함께 바꾸면 저장 변수를 읽는
곳이 모두 사라질 수 있습니다. Go의 미사용 변수 오류가 이 조합에서
발생했습니다. 이전에는 전체 탐색이 멈추어, 앞에서 찾은 부분 결과와 뒤의
유효한 후보도 사용할 수 없었습니다.

[개발 PR1237](https://github.com/kimjooyoon/meta-ontology-go/pull/1237)은 실패한
조합을 기록하고 같은 예산 안에서 다음 후보를 시도합니다. 실제 컴파일러의
배포·설치 상태는 [현재 상태](Current-Status)에 연결합니다.

```sh
gooo body-codegen --json --activity Select \
  examples/body-codegen/record-candidate-continuation.gooo.fixture
gooo body-compose \
  --source examples/body-codegen/record-candidate-continuation.gooo.fixture \
  --cases examples/body-codegen/record-field-updates-cases.json \
  --out /tmp/gooo-record-continuation
```

실패한 후보에는 `TYPECHECK_FAILED`, 조합 번호와 컴파일러의 이유가 남습니다.
이 후보에서는 예시를 실행하지 않았으므로 테스트 분모는 0입니다. 예산을
하나 사용한 뒤 다음 후보로 이어갑니다. 선택된 구현의 기능 충족 수는
그 구현을 실제로 실행한 결과로 계산합니다.

## 같은 작은 예제에서 확인한 결과

| 진행 방식 | 시도 예산 | 후보 시도 | 타입 탈락 | 선택 필드 | 실제 이름 있는 출력 |
| --- | ---: | ---: | ---: | ---: | ---: |
| 결정론 순서 |4 |4 |1 |12/15 |6/14 |
| 결정론 순서 |8 |7 |1 |15/15 |14/14 |
| 공개 자체 QAT 모델 |4 |4 |1 |15/15 |14/14 |
| 공개 자체 QAT 모델 |8 |4 |1 |15/15 |14/14 |

이 표는 하나의 작성 예제 관측입니다. 부분 결과의 실제 기록 필드는17/21개,
완전한 결과는21/21개였습니다. 한 출력의 일부 필드가 맞는 경우와 그 출력
전체가 맞는 경우를 따로 셉니다. 기존 모델 가중치와 학습량을 유지했습니다.

모델은 처음 순서를 정할 때 한 번 호출합니다. 실패 후보를 만날 때 추가
추론은 없으며, 저장한 선택의 네 재실행에서도 새 추론은 0회였습니다.
새 출처 입력용 가중치 학습은 [별도 후속 과제](Value-Origins)입니다.

이번 모델 판단은20.084µs·36.708µs, 생성·빌드·실행은319.90ms·328.11ms였습니다.
명령 CPU는 한 코어 기준78.9%·81.5%, 최대 단일 프로세스 메모리는약81~83MiB로
관측했습니다. 실행 순서와 첫 호출 비용까지 [원본](https://github.com/kimjooyoon/gooo-neural-decision-experiments/tree/main/publication/record-candidate-continuation-20261005)에
보존합니다. 호스트 전체 CPU 증가량과 GPU 이용률은 측정 항목으로 남아 있습니다.

## 결과 읽기

연구 저장소의 Go 요약 도구가 선택 필드의 실제 값과 기대값을 다시 비교합니다.
후보를 시도한 수, 테스트한 수와 타입 검사에서 탈락한 수를 나누고, 탈락한
조합과 이유도 표시합니다.

```sh
go run ./cmd/record-completeness --input /path/to/body-compose-result.json
```

소스나 개별 후보식에 오류가 있으면 생성 전에 진단합니다. 요청 취소나
다른 생성 오류는 호출을 멈춥니다. 예산 안에 유효한 구현이 하나도 없으면
그 이유를 설명합니다. 이러한 결과를 다음 조립이나 예시 보완의 입력으로
사용하며 작은 범위의 완전성을 계속 높입니다.

[소스 가이드](https://github.com/kimjooyoon/meta-ontology-go/blob/main/docs/record-candidate-continuation.md)
· [순차 대입](Sequential-Field-Updates) · [완전성 지표](Metrics-and-Evidence).
