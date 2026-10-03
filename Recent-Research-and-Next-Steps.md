# 최근 연구와 다음 작은 언어 기능

2026-10-03 기준으로 Laya, 최근 논문, OpenAI·Meta의 공식 자료와
해커뉴스·긱뉴스의 사용 기록을 읽고 Gooo의 다음 작업을 좁혔습니다.
**작은 업무 범위를 선언하고, 적은 학습으로 조립한 뒤, 실행에서 얻은 사실로 완성도를 높이는 방향**입니다.

## 지금 가져오는 원리

| 단서 | Gooo에서 할 일 |
| --- | --- |
| [Laya](https://huggingface.co/convaiinnovations/laya)의 구조화된 판단 | 조건·연산·변수처럼 좁은 선택지에 모델을 사용합니다. |
| [9월 27일 결정 일관성 연구](https://arxiv.org/abs/2609.33971) | 개별 판단을 이어 붙인 최종 프로그램에서 충족률을 측정합니다. |
| [9월 25일 LAVOIR](https://arxiv.org/abs/2609.30706)의 정보 가치 | 남은 후보들의 차이가 가장 잘 드러나는 실행 입력을 고릅니다. |
| [OpenAI의 실행 문맥 분석](https://openai.com/index/how-two-settings-tripled-our-arc-agi-3-scores/) | 실패 입력·실제 출력·남은 후보를 다음 시도까지 유지합니다. |
| [Meta Muse Spark 1.1](https://ai.meta.com/blog/introducing-muse-spark-meta-model-api/)의 전체 작업 지연 관점 | 모델 호출뿐 아니라 조립·평가·생성·실행까지 함께 측정합니다. |

첫 구현은 Go SDK의 `PreparedPlan.RankProbes`와 실행 예제입니다.
예를 들어 `x-2`와 `2-x`는 `x=2`에서 모두 0입니다. 입력 3을 관측하면
서로 다른 결과가 나와 경로를 구분할 수 있습니다. 이미 선언된 테스트 오라클이
기대값을 주면, 시스템이 그 관측을 다음 예시에 추가해 조립을 이어갑니다.

최대 후보 64개, 기존 예시 128개, 관측 입력 32개를 다룹니다. 출력 행렬은
연속 배열 16 KiB이며, 모델 호출·추가 학습은 0회입니다. 제한된 후보만 봤으면
`PARTIAL`, 기대값이 없거나 관측으로도 구분되지 않으면 해당 미해결 상태를 남깁니다.
SDK v0.2.16으로 공개했고, 컴파일러 CLI 자동 관측 연결도
[#1160](https://github.com/kimjooyoon/meta-ontology-go/pull/1160)으로 dev에 병합했습니다.
main에도 [#1161](https://github.com/kimjooyoon/meta-ontology-go/pull/1161)로 반영했습니다.
설치된 `a4f9c1c7` 버전에서 모델 없는 관측 기반 생성과 실제 실행을 확인했습니다.
[코드와 실행 예제](https://github.com/kimjooyoon/gooo-decision-runtime/tree/main/examples/probe-ranking).

이 예제는 후보 2개를 1개로 좁혔고, 실제 main 컴파일러로 생성한 Go도 다섯 입력의
실행 검사를 통과했습니다. [원본 기록과 범위](https://github.com/kimjooyoon/gooo-neural-decision-experiments/tree/main/publication/agile-probes-20261003)를 공개했습니다.

## 컴파일러에 연결해서 본 결과

새 `--path-observation` 경로는 같은 Gooo 소스의 별도 기준 함수에서 실제 결과를
얻고, 예시를 추가한 뒤 모델 또는 결정론적 탐색으로 몸체를 조립합니다. 원래 예시와
추가 관측을 따로 기록하며, 실제 실행 전에 후보 출력과 기준 함수 결과를 재현합니다.

세 번의 뺄셈 순서를 조립하는 한 과제에서 **24회 생성, 자체 모델 판단 24회,
컴파일된 프로그램 실행 48회**를 관측했습니다. 한영 지시와 두 번의 반복을 사용했습니다.
기준 함수 관측을 켠 8회는 48/48 실행 기대값을 충족했습니다. 대조군까지 포함하면
84/144이며, 원래의 예시 하나에는 모든 조건이 맞았습니다. 모델의 영어 지시는 바로
맞는 경로를 골랐고 한국어 지시는 추가 탐색이 필요했습니다.

모델을 연결한 관측 경로의 코드 생성 중앙값은 9.94 ms, 최대 RSS 중앙값은 19.08 MiB,
프로세스 CPU는 한 코어 기준 92.37%였습니다. 관측을 끈 모델 경로는 8.58 ms였습니다.
조건당 네 프로세스의 작은 관측이며, 컴퓨터 전체 CPU 증가량은 측정하지 않았습니다.
이번에는 가중치 갱신 없이 완성을 도왔고, 후보를 다시 계산하는 비용이 추가됐습니다.
다음에는 관측으로 후보가 하나로 좁혀졌을 때 계산을 재사용하는 경로를 다룹니다.

[사용법과 제한](https://github.com/kimjooyoon/meta-ontology-go/blob/2f02d2441b8f0bc5ce3a7920918158985b9d31c1/docs/path-observation-loop.md)
· [전체 비교·원본 실행·독립 재검사](https://github.com/kimjooyoon/gooo-neural-decision-experiments/tree/main/publication/path-observation-loop-20261003).

### 같은 관측 결과를 다시 계산하는 비용 줄이기

[SDK v0.2.17](https://github.com/kimjooyoon/gooo-decision-runtime/releases/tag/v0.2.17-experimental)은
이미 얻은 출력 값을 고정 배열에 보관합니다. 기준 함수가 새 기대값을 주면 이 값으로
후보를 걸러냅니다. 조건부 후보 네 개에서 두 번 관측을 추가했을 때 전체 재계산과
같은 후보·추천 입력을 얻었고, 추가 평가 호출은 0회였습니다.

초기 계산을 끝낸 뒤의 처리만 1,000회씩 세 번 측정했습니다. 재계산은
58.75–72.30µs, 재사용은 1.209–1.245µs였고 재사용 경로의 연산당 할당량은
993B였습니다. 초기 계산, 전체 코드 생성, 프로세스 메모리는 각각 따로 측정할
범위입니다. 컴파일러에는 [#1162](https://github.com/kimjooyoon/meta-ontology-go/pull/1162)의
선택적 `reuse_probe_outputs`로 연결했습니다. 기존 기록은 원래 계산 방식으로
재현하고, 재사용 기록은 첫 후보 출력부터 다시 계산해 검증합니다.

[측정 조건과 원본](https://github.com/kimjooyoon/gooo-decision-runtime/blob/fdea0fda3c8c2f645d8b7429b515add1a6152518/benchmarks/probe-session-20261003.md).

### 실제 생성 비용을 다시 비교한 결과

자체 소형 모델의 가중치를 고정한 채 96회 생성, 모델 판단 120회, 컴파일된 실행
192회를 추가로 수행했습니다. 같은 과제의 한영 지시를 조건당 여섯 번 반복했습니다.
기준 함수가 있는 두 방식은 288/288 기대값을 충족했고, 24개의 재계산·재사용
비교 쌍에서 생성된 소스와 실행 결과가 같았습니다. 전체 대조군 결과는 396/576입니다.

| 모델을 연결한 조건 | 매번 재계산 | 출력 재사용 |
| --- | ---: | ---: |
| 요청당 후보 평가 | 33회 | 14회 |
| 관측 단계 중앙값 | 0.603ms | 0.333ms |
| 전체 코드 생성 중앙값 | 9.213ms | 9.372ms |
| 프로세스 CPU, 한 코어 기준 | 92.35% | 93.02% |
| 최대 RSS 중앙값 | 18.83MiB | 18.83MiB |

후보 평가 횟수는 줄었고, 전체 생성 시간은 이번 측정에서 소폭 늘었습니다.
모델을 끈 조건도 8.314ms에서 8.502ms로 늘었습니다. 기계 전체 CPU 증가량은
측정하지 않았습니다. 각 행은 12개 프로세스의 중앙값이며 한 과제의 관측입니다.

현재는 후보가 하나가 된 뒤에도 모델 판단과 탐색을 이어갑니다. 다음에는 그 후보를
바로 투영하는 경로를 실험하겠습니다. 후보를 모두 관측한 경우와 예산 때문에
일부만 관측한 경우는 계속 구분합니다. [원본·모든 대조군·독립 재검사](https://github.com/kimjooyoon/gooo-neural-decision-experiments/tree/main/publication/path-observation-reuse-20261003).

## 좁은 범위에서도 유용하게

다음에는 연산 순서가 사라지는 특징 표현을 보완하고, 조건부 보정·범위 제한·누적 같은
조립법 몇 개를 Gooo에서 쉽게 재사용하도록 만듭니다. 먼저 작은 한영 대비 과제로
확인하고, 필요한 경우에 짧은 학습을 추가합니다. 과제를 넓힐 때는 새 범위를 함께 기록합니다.

완전성은 “제공한 기능 중 무엇이 실행됐고 무엇이 남았는가”로 읽습니다.
첫 선택의 정답률, 예시 충족률, 관측 후 남은 후보, 전체 비용을 따로 표시합니다.
다음 작업의 이유가 이 기록에서 드러나도록 만드는 것이 언어의 중요한 역할입니다.

[HN 토론](https://news.ycombinator.com/item?id=49848537)과
[긱뉴스 실측 소개](https://news.hada.io/topic?id=34599)는 사용 중 생기는 문제의 단서로 읽었습니다.
작성자들의 장비·과제·표본은 Gooo의 실험과 다릅니다. 기술 판단에는 원문 논문과 구현,
우리 실행 결과를 연결했습니다.

기존 33,792개 표현 입력은 준비·검사가 완료됐고 모델 호출은 0회입니다.
계획한 811,008회 판단 수집보다 위의 작은 언어 기능을 우선합니다.
대규모 실험 프로토콜과 과거 결과는 그대로 보존합니다.

[원문 자료·채택 이유·후속 측정 계획](https://github.com/kimjooyoon/gooo-neural-decision-experiments/blob/main/docs/agile-language-research-20261003.ko.md)
· [모델과 메타프로그래밍](Models-and-Metaprogramming) · [문서 홈](Home)
