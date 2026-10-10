# 입력과 원하는 결과를 함께 읽는 모델 받기

2026-10-11 KST. [SDK 0.2.39 실험판](https://github.com/kimjooyoon/gooo-decision-runtime/releases/tag/v0.2.39-experimental)을
공개했습니다. Gooo 소스, 출력 예시, 중간 조건의 관계를 읽고 먼저 시도할 경로를 고르는
작은 자체 모델입니다. Go SDK가 한 번 판단한 뒤 Gooo의 유한 후보 검사로 이어갑니다.

기존 연구에서 학습한 모델 파일을 버전에 고정한 배포입니다. 원래 가중치·평가·실패 기록을
그대로 보관했습니다. 현재는 SDK API와 예제 명령에서 사용하며, 일반 컴파일러 0.6.26의
모델 옵션은 이전 선택별 사례 모델까지 지원합니다. 새 모델의 컴파일러 연결은 후속 작업입니다.

## 준비된 모델로 실행

Go 1.27.2와 빈 작업 폴더를 준비하고 배포 파일 여섯 개를 받습니다.

```sh
base=https://github.com/kimjooyoon/gooo-decision-runtime/releases/download/v0.2.39-experimental
for file in model-interaction-v1.json model-ordered-v1.json example.json MODEL.md LICENSE MODEL-SHA256SUMS; do
  curl -fSLo "$file" "$base/$file"
done
shasum -a 256 -c MODEL-SHA256SUMS

GOWORK=off GOTOOLCHAIN=go1.27.2 go run \
  github.com/kimjooyoon/gooo-decision-runtime/examples/contract-model@v0.2.39-experimental \
  search -model model-interaction-v1.json example.json
```

Linux에서는 체크섬 명령으로 `sha256sum -c MODEL-SHA256SUMS`도 사용할 수 있습니다.
`example.json`은 원래 평가에 사용한 Gooo 경로 계획 하나입니다. 위 명령은 그 문서를
새로 탐색하므로, 실행 결과는 새로운 로컬 실행으로 읽습니다. 공개 성적표는 원래 연구의
기록이며 이 배포를 준비하며 다시 학습하거나 실험하지 않았습니다.

모델 옵션을 생략하면 고정 순서로 탐색합니다. 지원 밖 소스는 이유와 판단 0회를 남기고
고정 순서로 이어갑니다. 지원하는 소스에서는 후보를 실행하기 전에 한 번 판단하고,
이후 후보 검사에는 그 순서를 재사용합니다.

## 크기와 관측 범위

| 항목 | 원래 연구에서 확인한 값 |
| --- | --- |
| 매개변수 | FP32 19,034개 |
| 가중치 배열 | 76,136바이트 |
| 배포 모델 JSON | 223,039바이트 |
| 전체 연구 프로세스의 최대 메모리 | RSS 35.56MiB |
| 학습 | 로컬 CPU 2.024초 |
| 판단 중앙값 | 98.458µs |
| 지원 범위 평가의 첫 후보 성공 | 60/64 |

학습 문서 8개, 지원 범위 평가 64개, 지원 밖 문서 8개를 사용했습니다. 거리 계산 한 틀의
상수·한영 설명·소스 형태를 바꾼 평가입니다. 영문 분기 설명을 붙인 대입문 4개에서는
처음 고른 경로가 틀렸고, 이후 후보 검사로 작성된 요구를 만족했습니다. 고정 순서도
충분한 후보 검사 후 같은 요구를 만족했습니다.

모델이 시도한 후보는 줄었지만, 이 작은 예제의 전체 탐색 시간은 비교 모델보다 조금
늘었습니다. 일반적인 한영 이해, 새 알고리즘, 양자화 품질과 고객의 비용 절감은 이
실험에서 측정하지 않았습니다. [전체 성적과 실패](Condition-Candidate-Decision-Model)를 함께 읽어 주세요.

[원래 선택 점수를 읽은 후속 분석](Interaction-Score-Inspection)에서는 성공·실패 문서의
점수 차이 범위가 겹쳤습니다. 후보 순위 점수를 정답 확률로 쓰려면 별도의 검증이 필요합니다.

## 배포 확인

- 소스: SDK main `142c3293e54df42b907fb47e6b166439ad4f03f6`.
- [버전 태그 CI](https://github.com/kimjooyoon/gooo-decision-runtime/actions/runs/38068293977): 형식·정적·단위·race·기존 호환성 재생 검사 통과.
- 파일 6개의 공개 다운로드를 원본과 바이트 단위로 대조하고 전체 체크섬을 확인했습니다.
- 모델 SHA256: `4b61fe8d84df77c8dfac6a880eedcddfd8f5f903fa538d1e80532dd77f74b1ac`.
- 가중치·비교 모델·예제는 원래 연구 파일과 동일하며 MIT 라이선스를 포함합니다.

[계산 구조와 Go API](https://github.com/kimjooyoon/gooo-decision-runtime/blob/142c3293e54df42b907fb47e6b166439ad4f03f6/docs/interaction-requirement-contract.md) ·
[고정한 자료·원본 관측·독립 검산](https://github.com/kimjooyoon/gooo-decision-runtime/tree/142c3293e54df42b907fb47e6b166439ad4f03f6/studies/interaction-requirement-learning-20261011).
