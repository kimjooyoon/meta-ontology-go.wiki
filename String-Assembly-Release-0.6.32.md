# 문자열 함수와 한 조건 조립의 0.6.32

업데이트: 2026-10-12.

[공개 0.6.32 개발판](https://github.com/kimjooyoon/meta-ontology-go/releases/tag/v0.6.32-dev)의
소스는 `83928fa4538245abe33b08549da47f8cbdc50ed2`입니다. Go 1.27.2와 판단 SDK 0.2.41을 사용합니다.
공개 파일의 체크섬·출처를 확인하고 실제 macOS arm64 파일을 설치했습니다.

## 문자열 함수를 Gooo에서 가져다 쓰기

[문자열 패키지](https://github.com/kimjooyoon/meta-ontology-go/tree/83928fa4538245abe33b08549da47f8cbdc50ed2/examples/bounded-string-operations)는
부분 문자열 찾기, 겹치지 않는 횟수 세기, 유니코드 문자 수를 Gooo로 구현합니다.
다른 Gooo 패키지가 함수를 가져와 위치·횟수·문자 수를 담은 기록값을 만듭니다.

스무 입력의 결과를 Go `strings.Index`, `strings.Count`, `utf8.RuneCountInString`과 비교했습니다.
입력 Text는 올바른 UTF-8, 최대 1,024바이트입니다. 검색 위치는 바이트 단위이며,
빈 검색어의 횟수는 유니코드 문자 수에 하나를 더한 값입니다.

## 조건 하나만 비워 두기

반복문과 반환 값을 모두 모델에 부탁할 필요는 없습니다. 도면에 스위치 자리 하나를
남기듯이, Gooo 소스에서 비교 조건 하나를 비우고 넣을 수 있는 두 식을 적습니다.

[한 조건 예제](https://github.com/kimjooyoon/meta-ontology-go/tree/83928fa4538245abe33b08549da47f8cbdc50ed2/examples/single-condition-byte-search)는
원하는 바이트가 처음 나온 위치를 찾습니다. 반복문·길이 확인·반환은 소스가 직접 정하고,
`match` 자리에는 `<` 또는 `==`를 넣어 여섯 선택 사례를 확인합니다. 네 보류 사례는 따로 기록합니다.
이 예제는 모델과 API 키 없이 정해진 순서로 진행합니다. 소스의 빈칸은 한 개부터 여덟 개까지 허용합니다.

해당 소스 체크아웃 루트에서 공개 `gooo`로 실행합니다.

```sh
gooo package execute --json \
  --cases examples/single-condition-byte-search/cases.json \
  examples/single-condition-byte-search/gooo.workspace.json > byte-execution.json
gooo package replay --json --receipt byte-execution.json \
  --cases examples/single-condition-byte-search/cases.json \
  examples/single-condition-byte-search/gooo.workspace.json
```

## 확인한 결과의 분모

[병합 소스의 네 플랫폼 검사](https://github.com/kimjooyoon/meta-ontology-go/actions/runs/38171136075)는
두 패키지를 실제 바이너리로 실행하고 같은 프로그램을 저장 재실행합니다.

| 예제 | 선택 사례 | 보류 사례 | 패키지 실행·저장 재실행 | 모델 호출 |
| --- | ---: | ---: | ---: | ---: |
| 문자열 함수 | 고정 소스 | 별도 없음 | 각각 20/20 | 0 |
| 한 바이트 조건 | 6/6 | 4/4 | 각각 10/10 | 0 |

열 개 패키지 입력은 그 여섯 선택·네 보류 입력을 다시 사용합니다.
네 플랫폼에서 반복한 것은 플랫폼 확인 범위를 넓힙니다. 서로 다른 입력 수는 스무 개와 열 개 그대로입니다.
검사는 소스·입력·프로그램·원래 결과 파일의 식별값과 모든 실제 출력을 함께 확인합니다.

## 자체 모델을 실제로 쓴 다른 관측

[재시도 예산 규칙](https://huggingface.co/asketeddy/gooo-canonical-decision-tiny-v1/tree/40c3a564b8d99c91a7a8fba830f02718111652bd/research/retry-budget-native-20261012)에는
기존 19,034개 매개변수 모델을 연결했습니다. 첫 제안은 출력 0/6·분기 조건 3/3이었습니다.
Gooo가 다음 분기 배치를 확인한 뒤 출력 6/6, 이후 입력의 실행·저장 재실행 각각 8/8을 만족했습니다.
모델 호출은 처음 한 번이며, 그 기록의 예측 시간은 약 0.163ms, 가중치 배열은 약 74KiB입니다.
별도 새 학습을 수행하지 않았고, 큰 정수와 원래 실패도 공개 기록에 남겼습니다.

이 관측의 시험 생산자는 `UNBOUND_LOCAL_SOURCE`입니다. 알려진 체크아웃 정보와 공개 바이너리의
생산자 확인은 구분해서 기록합니다. 전체 메모리·모델 단독 CPU 점유율·다른 입력의 정답률은 측정 범위 밖입니다.

[발행 실행](https://github.com/kimjooyoon/meta-ontology-go/actions/runs/38173071143) ·
[기술 안내](https://github.com/kimjooyoon/meta-ontology-go/blob/83928fa4538245abe33b08549da47f8cbdc50ed2/docs/releases/0.6.32-dev.md) ·
[앞선 바이트 검색](Byte-Search-Release-0.6.31).
