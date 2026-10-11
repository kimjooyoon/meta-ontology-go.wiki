# 문자열을 읽고 찾는 0.6.31

업데이트: 2026-10-12.

[공개 0.6.31 개발판](https://github.com/kimjooyoon/meta-ontology-go/releases/tag/v0.6.31-dev)은
Gooo 본문에 횟수가 정해진 반복문과 문자열 바이트 접근을 추가했습니다.
소스는 `c56007f5881296cb3181ff056c50a4ae917a9850`, Go는 1.27.2,
판단 모델 SDK는 0.2.41입니다.

## 작은 검색 함수를 Gooo로 쓰기

[검색 예제](https://github.com/kimjooyoon/meta-ontology-go/tree/c56007f5881296cb3181ff056c50a4ae917a9850/examples/bounded-text-search)는
문자열에서 원하는 바이트를 찾아 위치를 돌려줍니다. 다른 Gooo 패키지가 이 함수를
가져와 사용합니다. 입력은 문자열과 찾을 값이고, 값이 없으면 -1을 돌려줍니다.

| 문자열 | 찾을 값 | 위치 |
| --- | --- | ---: |
| `gooo` | `o`의 값 111 | 1 |
| `가x` | `x`의 값 120 | 3 |
| `가` | 두 번째 바이트 값 176 | 1 |
| 빈 문자열 | `a`의 값 97 | -1 |

위치는 UTF-8 바이트를 기준으로 셉니다. `가`는 세 바이트이므로 뒤의 `x`는 위치 3입니다.
입력 Text는 올바른 UTF-8이며 최대 1,024바이트입니다. NUL도 입력에 포함할 수 있습니다.

해당 소스의 루트 폴더에서 다음처럼 실행합니다. 모델과 API 키는 필요하지 않습니다.

```sh
gooo package execute --json \
  --cases examples/bounded-text-search/cases.json \
  examples/bounded-text-search/gooo.workspace.json > search-execution.json
gooo package replay --json --receipt search-execution.json \
  --cases examples/bounded-text-search/cases.json \
  examples/bounded-text-search/gooo.workspace.json
```

## 반복문의 약속

카운터는 먼저 지역 변수로 선언합니다. 반복문은 `for i = 0; i < N; i = i + 1`
형식이며 N은 1부터 1,024 사이의 리터럴입니다. 본문은 길이를 확인해 일찍 반환하거나
다른 지역 변수를 갱신할 수 있습니다. 카운터 변경·가리기, 직접 중첩된 반복문,
동적 상한은 거부합니다. 보조 함수 호출도 최대 반복 횟수를 기존 4,096회 한도에 반영합니다.

컴퓨트를 들여쓰기와 줄바꿈으로 둘러싸도 처리합니다. 문자열 리터럴 안의 공백은 값으로 유지합니다.

## 확인한 범위

[병합 소스의 플랫폼 검사](https://github.com/kimjooyoon/meta-ontology-go/actions/runs/38156418124)는
Linux amd64, macOS amd64·arm64, Windows amd64에서 같은 열 개 사례와 저장 재실행을
통과했습니다. 서로 다른 사례 열 개를 네 플랫폼에서 반복한 결과입니다. 모델 호출은 0회입니다.
해석기 검사는 다섯 문자열과 258개 찾을 값의 1,290개 조합을 Go `strings.IndexByte`와 비교했습니다.

[원본 배포 작업](https://github.com/kimjooyoon/meta-ontology-go/actions/runs/38158359923)의
공개 파일 9개, 체크섬 항목 8개, 소스 태그와 배포 기록을 확인했습니다.
공개 macOS arm64 실행 파일도 체크섬과 소스 정보를 대조해 설치했습니다.

기존 모델과 원래 학습·선택 관측은 각 모델의 기록에 남아 있습니다.
[모델 받기](Canonical-Decision-Hub)와 [앞선 조립 기능](Helper-Construction-Release-0.6.30)을
함께 볼 수 있습니다. 바이트 배열 출력, 비트 연산과 더 넓은 반복 표현은 후속 과제입니다.
