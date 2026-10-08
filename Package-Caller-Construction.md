# 가져온 함수까지 함께 조립하기

업데이트: 2026-10-09 KST. [PR 1402](https://github.com/kimjooyoon/meta-ontology-go/pull/1402)에
구현과 예제를 공개했습니다. 로컬 실행과 회귀 검사를 마쳤고, 필수 CI와 병합을 기다리고 있습니다.
현재 공개 설치본은 0.6.16이며 새 명령은 해당 개발 소스에서 빌드해 사용합니다.

재시도 도구에서 ‘8번까지 사용했으면 더 늘리지 않는다’는 함수를 가져왔다고 해봅시다.
그 함수의 예제가 `0번 사용 → 다음은 1번` 하나뿐이면, 경계에서 틀리는 구현도 통과합니다.
실제로 `8번 사용, 상한 8번`을 넣어봐야 차이가 드러납니다.

`gooo package construct`는 가져온 함수의 선택지를 남겨두고, 호출 결과를 보면서
다른 조합을 시도합니다. 각 함수의 예제도 다시 확인합니다. 모델이 있으면 처음
살펴볼 순서를 제안하고, 연결하지 않으면 정해진 순서로 진행합니다.

## 실제로 확인한 결과

두 패키지 예제에서 기존 실행 경로는 호출 조건 1개를 맞히지 못했습니다.
새 조립 경로에서는 타입과 지역 계산이 잘못된 후보 2개를 건너뛰고, 실행 중
0으로 나누는 후보도 기록한 뒤 다음으로 진행했습니다.

| 시도 한도 | 선택 후 별도 평가 | 남은 기록 |
| ---: | ---: | --- |
| 5회 | 1/4 | 실패 후보와 현재까지 고른 부분 결과 |
| 6회 | 4/4 | 상한에서 멈추는 조건과 올바른 상한 값 |

조립에 사용한 입력 1개와 이후 평가 입력 4개를 구분합니다. 평가에는
`9007199254740993`도 포함합니다. 평가 결과를 바꾸어도 이미 고른 코드는 바뀌지 않습니다.
패키지와 함수의 식별 정보, 원래 입력과 기대값, 각 후보의 실패 이유를 함께 저장합니다.

세 패키지 예제도 만들었습니다. 예산 계산과 숫자·조건 조립을 묶은 48개 조합입니다.
기본 순서는 48번, 기존 자체 모델의 순서는 41번 시도해 같은 코드와 평가 4/4를 얻었습니다.
모델 판단은 한 번이었고 약 29µs 걸렸습니다. 전체 명령에는 컴파일과 실행이 더해져
8.42초가 걸렸습니다. 관련된 한 예제의 관측이며, 패키지 구성에 따라 탐색 순서도 달라집니다.
[빌드·입력·실제 출력·대조 원본](https://raw.githubusercontent.com/wiki/kimjooyoon/meta-ontology-go/observations/package-caller-construction-20261009/README.md).

## 사용하기

[예제와 명령 전체](https://github.com/kimjooyoon/meta-ontology-go/tree/e6a22ba3329c4511ce53296b65b42dc79dbad263/examples/package-caller-construction)를
내려받고 이 소스 리비전으로 컴파일러를 빌드합니다. 예제 폴더에서는 다음처럼 실행합니다.

```sh
gooo package construct --json --construction-cases construction-cases.json \
  --cases evaluation-cases.json --attempts 6 gooo.workspace.json > construction.json

gooo package construct --json --receipt construction.json \
  --cases evaluation-cases.json gooo.workspace.json > replay.json
```

저장 재실행은 원래 시도한 조합들을 다시 검사하고, 선택한 코드를 새 평가 입력에 실행합니다.
새 모델 호출은 0회이며 모델 파일도 필요 없습니다. 폴더를 옮겨도 같은 패키지 소스라면
이어 쓸 수 있습니다. 소스나 패키지 연결이 달라지면 새 조립 기록을 만듭니다.

다음에는 이 패키지 조립 결과를 Gooo로 작성한 다음 작업 선택 규칙에 연결합니다.
실제 작은 도구를 여러 라이브러리로 나누어 만들면서 부족한 표현을 찾아갈 계획입니다.
