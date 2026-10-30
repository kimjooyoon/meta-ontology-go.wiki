# 최근 연구에서 가져온 것과 다음 작업

## 현재 개발 상태 · 2026-10-31

Gooo에서는 원하는 동작과 바꿔 볼 선택지를 소스에 남기고, 실행한 결과에서 그 기원을 찾아 다음 작업을 이어가려 합니다. 도면과 작업 지시서는 Gooo가 갖고, 작은 모델은 먼저 맞춰 볼 부품의 순서를 제안하는 그림입니다. 모델을 생략하면 정해진 순서로 진행합니다.

| 구분 | 현재 확인할 곳 |
| --- | --- |
| 공개 설치판 | [v0.6.39-dev](https://github.com/kimjooyoon/meta-ontology-go/releases/tag/v0.6.39-dev), 소스 4bfb8164, Go 1.27.3 |
| main에 반영 | [PR #1867](https://github.com/kimjooyoon/meta-ontology-go/pull/1867): 실행 필드의 설명, 소속 Go 모듈을 따라가는 검사, import 실패의 원래 진단 보존 |
| dev에 반영 | [PR #1868](https://github.com/kimjooyoon/meta-ontology-go/pull/1868)의 해시 안내와 [PR #1869](https://github.com/kimjooyoon/meta-ontology-go/pull/1869)의 원래 작업·이번 실행 역할 설명 |
| 검증 중 | [PR #1870](https://github.com/kimjooyoon/meta-ontology-go/pull/1870): Go 도구가 공유할 실행 기록 타입과 원본 작업의 바인딩 계산 |
| 공개 개발 초안 | [nativeobservation 소스](https://github.com/kimjooyoon/meta-ontology-go/tree/e9de84534604dd3ade0e94cbb9025e72ff8839d5/nativeobservation): 도구가 공유할 Go 실행 기록 타입과 바인딩 계산. 로컬 검사를 마쳤으며 병합·배포는 후속 단계 |

처음 사용한다면 [시작 안내](https://github.com/kimjooyoon/meta-ontology-go/blob/ddf9e492c3f857b5b118ff4416994b7721d6e4d9/docs/getting-started.md)에서 설치와 예제를 따라갈 수 있습니다. 아래 개발 기능은 공개 설치판 이후의 변경입니다.

### 에이전트가 해시의 뜻을 물어볼 수 있게

같은 파일도 원본 바이트, JSON 문자열, 생성된 코드 중 무엇을 읽었는지에 따라 해시가 달라집니다. 실제 연동에서 이 표현을 혼동한 일을 작은 [Gooo 안내 프로그램](https://github.com/kimjooyoon/meta-ontology-go/tree/ddf9e492c3f857b5b118ff4416994b7721d6e4d9/examples/source-digest-guide)으로 옮겼습니다.

명령 이름과 필드의 전체 경로를 주면 원문의 어느 표현을 읽어야 하는지 답합니다. 알려진 조합 여덟 개와 알 수 없는 조합 네 개를 같은 열두 입력으로 확인했습니다. 모르는 이름은 미확인으로 남깁니다. 이 프로그램은 뜻을 안내하고, 실제 원본과 기록의 검사는 기존 판독기가 맡습니다.

### 원래 작업과 이번 실행을 함께 읽기

개발 소스에서는 다음 조회를 제공합니다.

~~~sh
go run ./cmd/gooo version --build --json --describe-runtime
~~~

설명은 [Gooo 원문](https://github.com/kimjooyoon/meta-ontology-go/blob/023cc75ec5869bf3aa6118ae2b5c73f298e797cb/internal/meta/runtimeidentity/fields.gooo)에서 Go 함수로 생성하며, 이 조회를 요청할 때 값을 만듭니다. [확장 중인 필드 설명](https://github.com/kimjooyoon/meta-ontology-go/blob/023cc75ec5869bf3aa6118ae2b5c73f298e797cb/docs/language/runtime-identity-fields.md)에는 원래 버전 확인과 빌드, 이번 요청에서 한 작업, 두 가지 재사용 여부를 구분했습니다.

처음 요청에서는 원래 빌드와 이번 빌드가 같은 작업일 수 있습니다. 다음 요청은 그 실행 파일을 이어 쓰면서 새로운 입력을 실행합니다. 같은 입력 사례의 해시가 유지돼도 새 실행은 따로 기록합니다. 작업물의 이름표와 이번 작업 일지를 함께 읽는 방식입니다.

### 도구마다 반복되던 연결 줄이기

실행 결과를 읽는 도구마다 같은 Go 타입과 해시 계산을 복사하고 있었습니다. 순서나 바이트 표현 하나가 달라지면 정상적인 기록도 다르게 해석할 수 있습니다. 공개 개발 초안은 네 타입을 한곳에 두고 컴파일러도 같은 타입을 참조하게 합니다. 역할 설명은 Gooo 선언에 두고, 기존 Go 직렬화 경계는 작은 Go 패키지에서 공유합니다.

기존 생산자 소스의 선언과 이동한 네 선언이 정확히 같음을 확인했고, 원래 기록의 해시와 이동 전에 고정한 바이트를 검사에 남겼습니다. 공개 패키지의 race 검사와 기존 실행 패키지의 통합 검사를 마쳤습니다. 이 패키지는 Go 표준 라이브러리를 사용합니다. 실제 소비자에 적용할 때는 버전을 고정하고, 입력 키·출처·부모 기록·이번 실행의 검사를 그대로 이어갑니다.

[등록 원문](https://github.com/kimjooyoon/meta-ontology-go/blob/ddf9e492c3f857b5b118ff4416994b7721d6e4d9/internal/meta/syntaxregistration/contract.gooo)의 ComposeCase와 ComposeRegistrationAppend도 사례 값과 다음 분모 값을 계산합니다. 의미 역할은 아홉 가지이며 실제 수정 파일 수는 선언 위치에 따라 달라집니다. 수작업과 연결 비용을 줄이는 작업은 [#1695](https://github.com/kimjooyoon/meta-ontology-go/issues/1695)에서 이어갑니다.

### 피드백과 다음 작업

사용성의 첫 대상은 결과를 읽고 다음 작업을 수행하는 에이전트입니다. 사람은 같은 소스와 기원을 따라 요약을 읽을 수 있게 구성합니다. 자체 소형 결정 모델은 한·영 설명과 Gooo 구조를 정해진 후보에 연결하는 방향으로 연구합니다.

- [실제 검증 도구의 세션 연결 PR #265](https://github.com/kimjooyoon/gooo-go-ports/pull/265)가 원본 CI를 통과해 main에 병합됐습니다. 명시적으로 고르는 experimental276 경로이며, 컴파일러의 [세션 연결 여섯 요구사항](https://github.com/kimjooyoon/meta-ontology-go/issues/1855#issuecomment-6527711272)을 확인해 마쳤습니다. 공개 기본 경로의 CI와 원래 소스 fe4의 별도 전체 세션 실행을 각각 기록합니다. 기본205/native17은 유지하고, Linux 전체 실험 경로와 새 공통 API 도입은 후속으로 진행합니다.
- [변경 영향과 CI 작업 범위](https://github.com/kimjooyoon/meta-ontology-go/issues/1696)에서는 큐 대기, 실제 작업, 재사용할 수 있는 검증을 구분하고 생략할 검사의 영향 범위를 확인합니다.
- [SnowOps의 요청 수정과 독립 확인](https://github.com/sagar2395/snowopslabs/pull/153#pullrequestreview-5712522617), [pflag의 검토 부담에 대한 비판](https://github.com/spf13/pflag/pull/529#issuecomment-6495441754)을 함께 반영합니다. 실제 요청과 사용 문제를 우선하며 검토에 드는 시간도 비용으로 다룹니다. 다른 프로젝트의 기여 수용과 Gooo 채택은 각각 기록합니다.

아래는 10월 12일까지의 연구·실험 메모입니다. 당시 버전과 관측, 참고 자료를 보존합니다. 이번 작업은 실행 출처와 도구 연동에 집중했습니다.

---

## 이전 연구 메모 · 2026-10-12


최신 개발 반영: **2026-10-12 KST**. 아래 외부 자료 조사는10월10일에 수행했습니다.
Hacker News·GeekNews·GitHub에서 사례를 찾아
원문 문서와 구현을 읽었습니다. Gooo가 지금 쓸 수 있는 작은 연결을 골라 적용합니다.
처음 Trending 조회에는 목록이 없었고, 이후 주간 HTML에서 저장소 목록을 확인했습니다.
주간 HTML에는 3주 전 캐시가 섞여 있어 최신 순위를 확인한 자료로 해석하지 않습니다.
목록을 조사 출발점으로 삼고, 순위와 별 수를 언어 기능의 근거로 쓰지는 않습니다.

## 10월12일: 관계 입력을 공개 실행 경로로 연결

[공개0.6.34](V3-Output-Relations-Release-0.6.34)에는 Go SDK0.2.44와 V3 소스·출력
관계 입력이 포함됐습니다. 조건식의 구간마다 소스 상수와 원하는 결과의 관계를
48개 값으로 정리합니다. 작은 모델이 먼저 확인할 비교·반환 조합을 고르고,
Gooo는 선언된 사례와 실행 결과를 검사하며 나머지 후보를 이어서 확인합니다.
입력 조회0예측, 조립의 최초 판단1회, 모델 파일 없는 저장 재실행을 구분했습니다.

새 미사용 평가64문서에서 V2 첫 성공21/64·V3 18/64, 한·영 조합 일치11/32·5/32였습니다.
검사 후에는 둘 다64/64였지만 V3 후보 검사 수는 더 많았습니다. 입력 정보를 더하는 것만으로
첫 판단이 나아지지는 않았습니다. 그래서 기본 모델을 유지하고 결과와 실패를 공개합니다.
64문서는 여덟 계약의 표현·배치 반복이며100개의 독립적인 방식으로 세지 않습니다.

다음 모델 실험은 한·영 설명, 변수·본문 배치, 매개변수를 따로 변화시켜 입력 효과를
구분하는 방향입니다. 같은 부품에 반대 요구를 주는 사례와 구조 입력만 읽는 비교도 필요합니다.
원래 미사용 평가를 다시 학습하거나 튜닝하는 대신 새 계획·새 계약으로 준비합니다.
[전체 원본](https://huggingface.co/asketeddy/gooo-canonical-decision-tiny-v1/tree/089c7b3200ee80c55a721f16580985054ce997e1/research/output-relations-v3-learning-20261012/result) ·
[새 실행 없이 나눈 세부 관찰](https://huggingface.co/asketeddy/gooo-canonical-decision-tiny-v1/tree/028ad98923f3d05a5404604bf33d89adde454c64/research/output-relations-v3-learning-20261012/audit).

## 이번 사용성 정리에서 적용한 것

첫 화면을 작업별 안내로 줄였습니다. 설치, 입력 계획, 실행, 실패 뒤 재조립을 골라
바로 들어갈 수 있습니다. 예전 홈의 릴리스 설명은 [원문 페이지](Home-History-through-2026-10-10)에
바이트 그대로 보존했습니다. [지표 설명](Metrics-and-Evidence)은 현재 예제부터 읽게 하고,
모델 입력 가능 여부·실제 기능 사례·탐색 범위·저장 재생을 나눴습니다.

10월 9일의 [No Man Is an Island](https://borretti.me/article/no-man-is-an-island)는
AI 시대에도 다른 사람이 읽고 이어 쓸 공통 작업이 필요하다는 저자의 관점을 설명합니다.
그 글에서 사용자에게 바로 쓸 진입점과 연구 출처를 남기는 방향을 참고했습니다.
Gooo가 만드는 작은 공구를 소개할 때 실행 명령과 실제 한계를 먼저 보여줍니다.

HN에서 본 [once](https://github.com/alex0ptr/once)는 같은 명령의 표준 출력을
일정 시간 메모리에 보관합니다. 반복 사용의 편의는 참고할 만합니다.
Gooo에서는 생성물을 저장하고 입력·기대값·소스 지문으로 재생을 확인하는 기존 경로를
먼저 씁니다. 새 캐시 데몬은 추가하지 않았습니다. 컴파일·평가·CI의 결과는
생산자와 입력이 함께 맞는지 확인해야 하므로 시간만으로 유효성을 정하지 않습니다.

| 가져오거나 이어서 볼 것 | 현재 반영과 후속 범위 |
| --- | --- |
| 작은 고정 선택의 점수 | typed 모델 입력 사전 확인을 구현했습니다. 실제 선택과 사례 만족도는 조립에서 확인합니다. |
| 점수의 보정과 표현 안정성 | 보정이 된 성공 확률로 표시할 근거를 별도로 마련합니다. 새 본문 계열과 한·영 표현 변경의 평가가 후속 범위입니다. |
| 짧은 첫 사용 | 홈의 버전 이력을 옮기고 작업별 시작점과 결과별 다음 단계를 공개했습니다. |
| 같은 생성물 이어 쓰기 | 기존 저장 재생과 반례 재조립을 안내합니다. 원래 실행과 재생의 새 예측 수를 따로 셉니다. |

기존 세 레코드 가중치에 일반 분기 선택을 억지로 세 개 채우는 방식은 적용하지 않습니다.
새 일반 경로 모델은 변수·대입·피연산자·순서의 소스 특징을 사용하는 별도 학습 단위로
설계합니다. 오늘의 변경은 사용성·입력 계약·현재 관측을 정리한 범위이며 새 학습을 수행한 결과는 없습니다.

## 10월 10일 추가로 본 작은 판단과 도구 연결

[Microsoft-Decision-1의 10월 9일 발표](https://commandline.microsoft.com/microsoft-decision-1-model-foundry/)는
정해진 선택지의 점수, 표현·순서 변화에 대한 안정성, 확률 보정을 함께 설명합니다.
Gooo에는 후보 ID를 보존하고 실제 실행 점수와 모델 확률을 따로 읽는 기준으로 참고합니다.
자체 모델의 숫자를 성공 확률로 읽으려면 별도 보정 실험이 필요합니다.
현재 새 분기 조립은 소스의 한도 안에서 결정론적으로 이어갑니다.

긱뉴스에서 본 [pg-jev 원문](https://github.com/realZachi/pg-jev)은 자연어 판단을
기존 SQL의 필터·분류에 연결하고, 배치 크기와 행 위치의 표현 문제도 기록합니다.
Gooo도 작은 판단을 조건·할당·분기의 후보 선택에 연결합니다.
배치를 크게 합치거나 자연어 결과를 검사된 값처럼 취급하는 변경은 보류합니다.
소스의 후보 범위와 실제 실행·재생을 함께 남기는 방식부터 넓힙니다.

GitHub 주간 목록의 [RAD Debugger](https://github.com/EpicGames/raddebugger)는
별도 디버그 정보 형식과 변환 도구를 제공합니다. Gooo에서는 이미 내보내는
계획·선택·중간 결과를 다른 도구가 읽게 하는 방향을 참고합니다.
현재 우선순위는 익숙한 표현과 짧은 실행 예제이며 새 그래픽 디버거 도입은 보류합니다.

## 공개 파일로 이어가는 첫 사용

[PR1433](https://github.com/kimjooyoon/meta-ontology-go/pull/1433)에서는 분기·변수의 모델 입력을
조립 전에 확인하도록 만들었습니다. 기존 자체 모델로 사전 확인·실제 조립·저장 재생을 이어
실제 입력 원문·지문과 거절 이유가 같음을 확인했습니다. 새 모델 학습량을 늘리지 않았고,
레코드1예측·분기0예측의 마지막 별도 입력은3/3이었습니다. 첫 CI의 실패를 보존하고
수정 소스 bff의 원본 여섯 검사·증거·네 플랫폼 준비 검사를 통과해 dev426에 병합·설치했습니다.
설치본의 새 실행에서도 처음 함수별 사례2/2·전체 호출0/1, 마지막 별도 입력3/3을 확인했습니다.
[사용 예제와 관측](Typed-Model-Preflight).

[Gooo 0.6.23](https://github.com/kimjooyoon/meta-ontology-go/releases/tag/v0.6.23-dev)을 공개·설치했습니다.
계획을 읽고 입력을 넣은 뒤, 같은 프로그램에 테스트를 나중에 붙이는 흐름을 공개 파일로 진행합니다.
설치본의 네 입력 흐름과 원본 보고서 20개를 확인했습니다. [사용 흐름](Native-Input-Planning).

[작업장 PR55](https://github.com/kimjooyoon/gooo-ecosystem-workbench/pull/55)도 정상 병합·설치했습니다.
construct는 평가 단계를 짧게 보여주고 Gooo가 낸 다음 작업 문장을 이어줍니다.
전체 JSON 연동은 --json을 사용합니다. [출력 읽기](Construction-Summary).
[Michael Lynch의 10월 7일 글](https://refactoringenglish.com/blog/anti-patterns-software-blogging/)에서
독자가 처음부터 얻을 결과를 알게 하는 설명을 참고했습니다. 개발 소스 준비 단계도
공개 설치 파일로 줄였습니다. [채택·보류 이유와 관측](https://github.com/kimjooyoon/gooo-ecosystem-workbench/blob/main/docs/research-public-workbench-2026-10-10.md).

[실험 PR1431](https://github.com/kimjooyoon/meta-ontology-go/pull/1431)은 typed_paths 본문을
전체 호출의 반례 조립에 연결했습니다. 후보 ID·타입·지역 사례·전체 호출과 저장 재생을
함께 검사합니다. 첫 CI의 자동 분할 실패를 보존하고, 수정본의 원본 여섯 검사·증거와
네 플랫폼 준비 검사를 통과해 dev `26c4e315`에 정상 병합했습니다.
[예제와 현재 관측](Typed-Path-Caller-Construction).

이어 [PR1432](https://github.com/kimjooyoon/meta-ontology-go/pull/1432)의 변수 음수 표현도
원본 검사·증거를 통과해 dev `035e4447`에 정상 병합했습니다. 익숙한 `-input`을 그대로 쓰고,
정규화된 정수 연산의 의미와 원래 선택 위치를 검사합니다.
[작업장 PR56](https://github.com/kimjooyoon/gooo-ecosystem-workbench/pull/56)은 typed 본문을
일괄 차단하던 규칙을 걷어내고 최신 컴파일러의 지원 범위를 읽습니다.
원본 PR/push CI를 통과해 작업장 main `8302cd7b`에 병합·설치했습니다.
실제 고정·자체 모델 후속 실험의 별도 입력은 각각 3/3입니다.
후속 시도 수는 25·26으로 작은 모델의 개선을 과장하지 않고 원본을 공개합니다.
[이번 채택·보류와 연결 검사](https://github.com/kimjooyoon/gooo-ecosystem-workbench/blob/094b4b5980f2dfba002248f7008252d72244f2bb/docs/research-typed-path-feedback-2026-10-10.md).
[설치본으로 다시 쓴 과정](Typed-Graph-Feedback)에서는 자체 모델로 처음 조립하고
실패 입력을 고정 후속 조립에 넘겨, 마지막 별도 입력 3/3을 다시 확인했습니다.

## 앞선 연결과 원본 관측

10월 9일에는 HN의 [Meadows](https://github.com/lorezzed/meadows)와 GeekNews의
[Dan Cohen의 Zotero 회고](https://newsletter.dancohen.org/archive/the-slow-formation-of-durable-software/)를
읽었습니다. 언어가 도구에서 읽을 구조 계획을 내보내는 방식과, 기존 작업을
연결해 사용 흐름을 구체화하는 원리를 참고했습니다. `body-plan`은 실행 없이
입력 키·연결·조립 본문을 보여주고 편집할 양식을 만듭니다.
[PR1427](https://github.com/kimjooyoon/meta-ontology-go/pull/1427)은 원본 여섯 검사와
v5 증거를 통과해 10월 10일 dev a15b4134에 병합·설치됐습니다.
다섯 계획을 실제 생성과 비교했고, 예산 계산의 호출 기대값 1/4도 보존했습니다.
[사용법과 관측](Composition-Plan-Inspection).

작업장 [PR54](https://github.com/kimjooyoon/gooo-ecosystem-workbench/pull/54)는
이 계획을 여러 본문의 조립과 저장 반례 반복에 연결했습니다. 원본 전체 CI의
38단계와 별도 push 검사를 통과해 main 0d7d30a9에 병합·설치했습니다. 원래 실패 호출 행을
Gooo가 고르고, 본문 자체 사례는 소스에 유지합니다. [Once](https://github.com/alex0ptr/once)의
명령 결과 재사용도 살펴봤습니다. Gooo에는 저장 생성물 재생을 이어 쓰는 원리를
적용하고 시간 기준 캐시는 보류했습니다. 추가 프레임워크나 큰 모델 연결도 보류했습니다.
고정 순서와 기존 자체 모델은 같은 작은 예제에서 최종 별도 호출 2/2를 얻었습니다.
반복 시도 127·111, 후보 예산 16의 실패, 입력만 넣은 0/0도 따로 공개합니다.
[사용법](Full-Graph-Assembly-Feedback) ·
[도입·보류 이유](https://github.com/kimjooyoon/gooo-ecosystem-workbench/blob/2211037ce4d6c5aaf48778253c943667589286c5/docs/research-full-graph-2026-10-10.md).

이번 [작업장 PR53](https://github.com/kimjooyoon/gooo-ecosystem-workbench/pull/53)은
작은 도구를 이어 쓰는 구성을 연결 활동의 반례에 적용했습니다. 원본 전체 CI의
38단계를 통과해 main 7d64f529에 병합·설치했습니다. 마지막 활동의 기대값과
원래 루트 입력을 그대로 넘기고, 실제 native 계획의 단일·다중 인자 차이도 확인합니다.
[Matt Pocock의 조합 가능한 도구](https://github.com/mattpocock/skills),
[Michael Lynch의 첫 설명 구성](https://refactoringenglish.com/blog/anti-patterns-software-blogging/),
[Deno의 10월 9일 발표](https://deno.com/blog/cloudflare)를 읽고 기존 도구·Go 실행
경로와 재생을 연결하는 범위로 가져왔습니다.
[사용법과 유한 관측](Bound-Assembly-Feedback) ·
[채택·보류 이유](https://github.com/kimjooyoon/gooo-ecosystem-workbench/blob/7d64f52905e16d150baaa9c685c0ad5740a860a6/docs/research-graph-feedback-2026-10-09.md).

이번 [컴파일러 PR1426](https://github.com/kimjooyoon/meta-ontology-go/pull/1426)은
입력만으로 시작하고 저장한 생성물에 기대값 검사를 나중에 붙이는 경로를
개발 소스 485ef8ed에 병합했습니다. 모델을 생략한 고정 순서, 실제 중간 값과
0/0 미측정 표시는 같은 native 실행기를 사용합니다.
[사용법과 원본 관측](Input-Only-Composition).

HN에서 소개된 [Carson Gross의 2026-02-27 글](https://htmx.org/essays/yes-and/)은
생성 코드의 이해와 복잡도 관리를 강조합니다. Gooo에는 소스와 중간 값을 함께
읽는 경험으로 적용합니다. 긱뉴스의
[Michael Lynch 2026-10-07 글](https://refactoringenglish.com/blog/anti-patterns-software-blogging/)에서
실행할 명령과 얻을 결과를 먼저 설명하는 문서 원리를 참고했습니다.
[이번 조사·적용 범위](https://github.com/kimjooyoon/meta-ontology-go/blob/b717091801d518e0a709966b32bba5bca3d35062/docs/research/usability-input-observation-20261009.md).

[작업장 PR52](https://github.com/kimjooyoon/gooo-ecosystem-workbench/pull/52)은 원본
전체 CI를 통과해 main 83cbe449에 병합·설치했습니다. 작은 기능을 이어 쓰고 원본
실패 자료를 다음 단계에서 읽는 원리를 `construct --assembly`에 적용했습니다.
모델 설정의 숨은 상속과 파일 재지정 절차를 줄였습니다.
[실험과 사용 범위](Assembly-Feedback) ·
[추가 조사와 적용·보류 기준](https://github.com/kimjooyoon/gooo-ecosystem-workbench/blob/33b662894e789d0cd53dda5dca8c5f9a4dc1a00d/docs/research-feedback-2026-10-09.md).

## 이번에 사용 흐름으로 이어진 원리

| 원리 | Gooo에 적용한 부분 | 현재 근거 |
| --- | --- | --- |
| 실행 전에 지원 범위 확인 | 소스와 모델 입력을 연결하는 body-context --model | 컴파일러 PR1423 병합, 조회 예측·후보 검사 0회 |
| 작은 색인에서 원본 찾아가기 | 짧은 보고서와 파일·지문·크기·JSON 위치 | 작업장 PR48 병합, PR49의 약 3.2KB 후속 context |
| 실패 결과를 다음 규칙의 입력으로 사용 | Gooo가 실제 개수를 읽고 다음 작업을 제안 | PR49에서 4/4와 합성 3/4를 구분, 제안과 저장 재생 확인 |
| 첫 명령과 결과를 먼저 설명 | 조립 명령, 선택 이유, 생성 코드 위치와 후속 경로 | [한 명령 사용법](https://github.com/kimjooyoon/gooo-ecosystem-workbench/blob/07c273a829a0feb6439bff331df30329a6905d6f/examples/model-assembly/README.md) |

[tinyjs의 원문](https://github.com/tarwin/tinyjsapp)은 capabilities()와
requirements()로 실행 환경의 지원 범위를 알아보게 합니다. Gooo에서는 이 원리를
소스 선택 구조와 현재 모델의 입력 규격을 연결하는 데 사용했습니다.
지원 범위 밖이면 표시된 이유에 따라 소스의 고정 순서로 이어갑니다.
모델 파일 오류는 원래 오류 기록과 함께 남습니다.
[소스·모델 사전 확인](Source-and-Model-Preflight).

[claude-mem의 progressive disclosure](https://docs.claude-mem.ai/progressive-disclosure)는
작은 색인을 보고 필요한 원본을 더 읽는 구조입니다. Gooo의 보고서에는 결과를,
별도 파일에는 전체 입력과 실행을 남기는 기준으로 참고했습니다.
검사 기록 전체를 펼치기 전에 현재 소견에서 당시 기록을 찾는 방식입니다.
새 외부 서비스를 설치하는 대신 기존 Go 연결과 Gooo 규칙으로 구현했습니다.

## 조립한 뒤 무엇을 볼까?

[작업장 PR49](https://github.com/kimjooyoon/gooo-ecosystem-workbench/pull/49)의
assembly-next.gooo는 실제 호출·필드·조립용 사례의 개수를 받아 제안합니다.

- 호출 기대값이 일부 다름 → 원래 입력·기대값을 확인하고 반례를 조립 조건에 추가.
- 조립용 필드가 일부 다름 → 소스의 후보와 작성 조건을 확인.
- 기대값이 없음 → 호출 기대값을 추가.
- 주어진 호출 기대값을 충족 → 다른 입력을 관측.

각 제안은 실제 입력의 정답을 붙이지 않은 Gooo 실행입니다. 해당 점수는 0/0으로
남기고 저장한 제안을 다시 실행해 같은 결과인지 확인합니다. 다음 모델 호출이나 코드
변경의 실행은 후속 단계입니다. [실제 세 명령의 기록](https://github.com/kimjooyoon/gooo-ecosystem-workbench/tree/07c273a829a0feb6439bff331df30329a6905d6f/publication/assembly-next-20261009).

기존 자체 모델을 쓴 원래 예제는 4/4였습니다. 기대 문자열 하나를 바꾼 합성 관측은
3/4·필드 11/12로 남았습니다. 소스의 조립용 필드는 여전히 12/12입니다.
서로 다른 분모를 합치거나 반복 실행을 새로운 평가 자료로 세지 않습니다.

[Self-Harness 논문](https://arxiv.org/abs/2606.09498v3)은 실행 흔적에서 약점을
찾고 작은 정책 변경을 회귀 검사로 확인하는 접근을 다룹니다. 6월 제출·8월 수정본을
이번에 참고했습니다. Gooo는 자신의 관측을 작은 규칙의 입력으로 연결하는 실험을
진행하며, 논문의 성과와 현재 모델의 범위는 각각의 자료로 읽습니다.

## 줄인 단계와 보류한 연결

GitHub의 작업 단위 명령 안내도 살펴봤습니다.
[Addy Osmani의 agent-skills](https://github.com/addyosmani/agent-skills)는 사용자가 하려는
일과 명령을 함께 보여줍니다. 작업장 [PR51](https://github.com/kimjooyoon/gooo-ecosystem-workbench/pull/51)은
12개 기존 명령을 시작·결과 읽기·반복 실험으로 안내하고, 도움말이 오류 종료하던
경로를 고칩니다. 먼저 실패를 재현하고 새 CLI race 검사에서 정상 종료를 확인했습니다.
원본 전체 CI 37926712743을 통과해 main 38289940에 병합했습니다.
설치본의 도움말과 기존 자체 모델 조립도 실제 확인했습니다.
[별도 사용성 연구](https://github.com/kimjooyoon/gooo-ecosystem-workbench/blob/811b4be96c30d0e128db50558c7c93f276231ec2/docs/research-usability-2026-10-09.md).

[Matt Pocock의 skills](https://github.com/mattpocock/skills)에서 공유 용어와 작은 테스트
피드백을 참고했습니다. Gooo는 조립용 사례·실제 호출·저장 재생의 분모를 나눠 읽는
기준을 유지합니다. [Whistle의 10월 2일 원문](https://cactuscompute.com/blog/whistle)은
범위가 작은 모델을 하나의 CPU 엔진과 명시적인 입력으로 연결합니다. Gooo도 작은
선택 모델의 입력 범위를 먼저 설명하는 원리로 참고합니다. 해당 음성 벤치마크의
크기·속도를 Gooo 측정값으로 옮기지 않습니다. 추가 패키지나 모델을 설치하는 단계는
이번 사용성 변경에 넣지 않았습니다.

모델 입력 규격 문자열을 직접 고르는 단계와 짧은 보고서에 전체 그래프를 넣는
단계를 줄였습니다. 경로·후속 상태처럼 이미 정해진 조건을 다루는 곳은 Gooo 규칙으로
실행합니다. 작은 모델의 추론은 대상 본문의 후보 순서를 정하는 곳에 붙입니다.

[OpenTelemetry 10월 8일 원문](https://opentelemetry.io/blog/2026/otel-native-by-design/)의
도구 간 관측 공유는 참고하고 있습니다. 현재는 Gooo JSON과 원본 참조를 공개합니다.
OTLP 연결은 이 데이터를 실제로 소비할 도구가 생길 때 추가할 계획입니다.
[OSC 7501 제안, 10월 6일](https://mitchellh.com/writing/program-status-osc7501)의 터미널
상태 전달도 보류했습니다. 먼저 선택 이유와 결과 위치를 기본 출력에 담았습니다.

[Michael Lynch의 10월 7일 글](https://refactoringenglish.com/blog/anti-patterns-software-blogging/)은
독자가 얻을 내용을 초반에 보여주도록 권합니다. 위키의 현재 상태와 연구 페이지도
최신 명령·결과·다음 작업부터 읽도록 정리했습니다.

새 연결에서는 원래 소스와 기대값을 유지한 채 후속 제안을 실제 조립에 전달했습니다.
여러 본문의 루트 입력과 중간 입력을 구분한 연결은 PR54에 구현했습니다.
타입 경로의 native 전체 프로그램 재조립은 [실험 PR1431](https://github.com/kimjooyoon/meta-ontology-go/pull/1431)로
공개했습니다. 함수별 예제와 실제 호출을 따로 유지하면서 분기를 다시 고릅니다.
모델 생략과 자체 모델 혼합의 별도 입력은 각3/3, 저장 재생의 새 모델 호출은0회였습니다.
PR1431은 원본 검사를 통과해 dev `26c4e315`에 정상 병합했고, 변수 음수 확장은
PR1432/dev `035e4447`에 이어졌습니다. [선택 순서와 원본](Typed-Path-Caller-Construction).
새 조회·입력 기능은 공개0.6.23과 실제 설치본에서 확인했습니다.
이미 본 기대값, 새 평가 입력과 저장 재생은 각각 기록합니다.
[현재 공개판과 개발 상태](Current-Status).

## 이번 배포에서 적용하는 접근

이번에는 [0.6.24 개발 후보](Typed-Construction-Release-0.6.24)에서 기존 기능을
모델 입력 확인·혼합 분기 구성·저장 재실행의 흐름으로 묶었습니다. Microsoft의
유한한 결정 접근, Lynch의 실행 예제를 앞에 두는 문서 조언과
[Zotero 개발 회고](https://newsletter.dancohen.org/archive/the-slow-formation-of-durable-software/)를 참고했습니다.
새 대형 모델이나 캐시 계층은 추가하지 않았고, 실제 사용 중인 작은 모델과
원본 사례·실패·완성 범위를 배포 검사까지 연결합니다. 코드·로컬 검사·원본은
[PR1434](https://github.com/kimjooyoon/meta-ontology-go/pull/1434)에 공개했습니다.

## 작은 판단 모델과 명시한 중간 조건

최근 자체 모델 실험에서는 최종 출력이 맞아도 내부 비교가 힌트와 반대인 경우를
확인했습니다. 이를 이어 받아 `condition_case` 문법을 구현하고, 실제 조건값이
맞는 후보를 선택하도록 연결했습니다. 같은 모델·출력 사례의 새 비교에서 중간
조건은1/3→3/3, 최종 native 출력은 양쪽11/11입니다. 판단 모델의 새 학습은 없고
컴파일러 PR1439가 CI 중입니다. [과정·원본·현재 범위](Source-Condition-Cases).

## 이전 자료

이 페이지의 이전 1,097줄은 [연구 이력](Research-History-through-2026-10-09)에
원문 그대로 보관했습니다. 과거 실험·뉴스 날짜·소스 링크와 관측 기록을 유지합니다.
