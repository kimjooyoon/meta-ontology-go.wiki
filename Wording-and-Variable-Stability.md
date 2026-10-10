# 설명과 변수 이름을 바꾸어도 같은 규칙을 조립할까?

2026-10-11 KST. **실행 전 계획**입니다. 결과는 아직 없습니다.

대기 작업 수를 0~24 사이로 제한하는 규칙 하나를 사용합니다. 같은 요구를 영어,
한국어, 다른 영어 표현으로 적고, 식을 직접 쓰거나 긴 변수명·짧은 변수명으로 바꿉니다.
소스의 기대 출력과 중간 조건은 고정합니다. 자체 모델이 표현의 변화에 얼마나
민감한지 확인하려는 실험입니다.

| 고정할 것 | 바꿀 것 | 읽을 결과 |
| --- | --- | --- |
| 요구, 의미 ID, 후보 네 개, 검사 사례, 시도 예산 | 설명 3종 × 본문 표현 3종 | 첫 선택, 검사한 후보 수, 최종 검사 결과 |
| 각 소스와 실행 입력 | 고정 순서·ordered 모델·interaction 모델 | 모델 호출, 입력 식별값, 전체 시간과 메모리 |

9개 표현에 각 방식으로 한 번씩, 총 27회 실행할 계획입니다. 한 업무를 여러 방식으로
본 것이므로 독립된 업무 27개의 정확도로 계산하지 않습니다. 후속 실행 입력에는
선택에 쓰인 입력과 겹치는 값이 있고, 모델 학습에 노출됐는지는 확인되지 않았습니다.

SDK 0.2.39에 이미 공개한 두 모델을 그대로 사용합니다. 학습과 보정은 하지 않습니다.
실험용 컴파일러는 두 모델을 연결한 개발 소스 `2e0e34f8`이며 공개 PR 준비 중입니다.
공개 0.6.27 실행 파일에는 이 연결이 아직 포함되지 않습니다.

[고정한 전체 계획](https://raw.githubusercontent.com/wiki/kimjooyoon/meta-ontology-go/observations/wording-stability-20261011/PROTOCOL.md) ·
[27회 순서와 파일 식별값](https://raw.githubusercontent.com/wiki/kimjooyoon/meta-ontology-go/observations/wording-stability-20261011/corpus/plan.json) ·
[Go 실행기](https://raw.githubusercontent.com/wiki/kimjooyoon/meta-ontology-go/observations/wording-stability-20261011/run.go) ·
[저장 결과 요약 쿼리](https://raw.githubusercontent.com/wiki/kimjooyoon/meta-ontology-go/observations/wording-stability-20261011/summarize.jq).

실패한 실행과 미완료 결과도 그대로 남깁니다. 실행 순서와 PC의 다른 작업 영향을
완전히 분리한 성능 실험은 아니므로 시간 차이를 일반적인 속도 향상으로 해석하지 않습니다.
관측된 표현의 문제를 다음 언어·모델 입력 개선의 근거로 삼겠습니다.
