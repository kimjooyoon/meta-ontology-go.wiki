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
현재 SDK API와 예제까지 구현했으며 컴파일러 CLI의 자동 관측 연결은 후속 작업입니다.
[코드와 실행 예제](https://github.com/kimjooyoon/gooo-decision-runtime/tree/main/examples/probe-ranking).

이 예제는 후보 2개를 1개로 좁혔고, 실제 main 컴파일러로 생성한 Go도 다섯 입력의
실행 검사를 통과했습니다. [원본 기록과 범위](https://github.com/kimjooyoon/gooo-neural-decision-experiments/tree/main/publication/agile-probes-20261003)를 공개했습니다.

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
