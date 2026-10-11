# 0.6.30: 실패를 기록하며 조립을 이어가기

업데이트: 2026-10-11 KST.

[Gooo 0.6.30 개발판](https://github.com/kimjooyoon/meta-ontology-go/releases/tag/v0.6.30-dev)은
작은 함수를 먼저 조립하고, 그 함수를 이용해 다음 함수의 빈칸을 채우는 범위를 넓혔습니다.
레코드 후보가 실행 중 실패하면 도달한 호출을 기록하고, 정해진 예산 안에서 다음 후보를 시도합니다.

부품을 시험하다가 문제가 나면 어떤 조합에서 어디까지 작동했는지 적어 두는 것과 비슷합니다.
나중에 완성한 프로그램의 결과를 읽을 때, 그 입력을 이미 부품 검사에 썼는지도 함께 봅니다.

## 이번에 바뀐 세 가지

- 빈칸에 들어갈 표현식이 같은 Gooo 소스의 순수 보조 함수를 호출할 수 있습니다.
- 표현식 후보 목록을 만들 때 쓴 함수와, 각 후보를 평가할 때 쓴 함수의 소스를 따로 기록합니다.
- 사전 검사·후보 평가·실패 중간의 함수 입력을 저장하고, 저장 재실행에서 확인합니다.

후보 목록은 원래 만든 유한 집합을 유지합니다. 보조 함수가 바뀌면 그 집합을 현재 함수로
다시 평가합니다. 다른 함수라면 새로 생겼을 후보까지 자동으로 늘리는 동작은 연구 범위 밖입니다.

## 두 예제로 읽는 확인 범위

| 예제 | 조립 과정 | 나중 출력 확인 | 조립 중 입력과의 관계 |
| --- | --- | --- | --- |
| 실패한 본문 채우기 | 첫 후보의 실패한 호출까지 보존한 뒤 다음 후보 선택 | 3/3 | 겹침 2개, 미확인 1개 |
| 보조 함수에 의존하는 탐색 | 원래 보조 함수로 만든 후보 목록을 유지 | 3/3 | 미확인 3개 |

두 예제는 모델 호출 없이 동작하고, 고른 프로그램의 저장 재실행도 확인합니다.
Linux amd64, macOS amd64·arm64, Windows amd64 검사에서 같은 조건을 확인합니다.
`3/3`의 분모는 각 예제에 적은 세 입력입니다. 네 플랫폼에서 실행해도 새로운 언어 과제 수가
네 배가 되지는 않습니다. 기록하지 못한 경계와 모델 학습 데이터 중복은 계속 미확인입니다.

[본문 채우기 원본](https://github.com/kimjooyoon/meta-ontology-go/tree/d75cbb23db560c334301035a7243eaea167aad53/examples/caller-fill-history) ·
[후보 목록 예제](https://github.com/kimjooyoon/meta-ontology-go/tree/d75cbb23db560c334301035a7243eaea167aad53/examples/caller-search-checkpoint).

## 자체 작은 모델은 어디에 쓰나

기존 [Hugging Face 관계 모델](https://huggingface.co/asketeddy/gooo-canonical-decision-tiny-v1)은
Gooo 소스가 허용한 분기와 배치의 시도 순서를 제안합니다. 가중치는 이번 릴리스에서 바뀌지 않았습니다.
Go로 실행하며, 연결을 생략하면 정해진 순서를 사용합니다.

[원래 모델 연결 관측](https://github.com/kimjooyoon/meta-ontology-go/tree/d75cbb23db560c334301035a7243eaea167aad53/examples/caller-model-fill)은
첫 제안이 출력 사례 `0/4`를 만족했고, 다음 후보가 `4/4`를 만족했습니다.
그 뒤 보조 함수를 이용하는 빈칸을 결정론적으로 채웠습니다. 첫 선택의 성적과 조립 후의 성적을
함께 남겼습니다. 같은 조건의 고정 순서 비교는 그 관측에서 수행하지 않았습니다.

이 결과와 실행 시간은 당시 개발 소스 `deb93c0a`에 속합니다. 새 공개 바이너리의 성능이나
새 학습의 성적으로 옮겨 적지 않습니다. 원래 관측의 미기록 입력도 그대로 남깁니다.

## 설치와 배포 근거

[시작하기](Getting-Started)에서 모델 없이 진단 도구 하나를 실행할 수 있습니다.
보조 함수 예제는 [영문 릴리스 안내](https://github.com/kimjooyoon/meta-ontology-go/blob/dev/docs/releases/0.6.30-dev.md)의
소스와 입력 파일을 사용합니다.

- 소스: `d75cbb23db560c334301035a7243eaea167aad53`
- 컴파일러: `0.6.30-dev`, Go: `go1.27.2`, 판단 SDK: `v0.2.41-experimental`
- [병합된 소스의 CI](https://github.com/kimjooyoon/meta-ontology-go/actions/runs/38138576156)
- [네 플랫폼 준비 검사](https://github.com/kimjooyoon/meta-ontology-go/actions/runs/38138575981)
- [실제 배포 실행](https://github.com/kimjooyoon/meta-ontology-go/actions/runs/38140655223)
- [공개 파일 9개와 체크섬](https://github.com/kimjooyoon/meta-ontology-go/releases/tag/v0.6.30-dev)

실제 macOS arm64 공개 파일을 받아 체크섬·소스·Go·SDK 버전을 확인하고 설치했습니다.
이 설치 단계에서는 모델 학습·추론이나 원래 네이티브 연구를 반복하지 않았습니다.
[이전 0.6.29의 설치 관측](Source-Relative-Release-0.6.29)은 별도 기록으로 보존합니다.
