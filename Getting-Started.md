# 1. 시작하기

**목표:** 작은 선언을 검사하고, Go 구조를 생성하고, 실행 결과가 무엇을 뜻하는지 읽습니다. 결제 서버를 만드는 튜토리얼은 아닙니다.

이 안내는 [개발 스냅샷 `cf967409f846`](https://github.com/kimjooyoon/meta-ontology-go/tree/cf967409f8462934dee56e159ae7e530da1347a9)을 기준으로 합니다. 해당 [`go.mod`](https://github.com/kimjooyoon/meta-ontology-go/blob/cf967409f8462934dee56e159ae7e530da1347a9/go.mod)는 Go 1.27.0을 요구합니다. 공개 프리릴리스와 개발 브랜치는 기능이 같지 않을 수 있습니다.

## 실행 환경을 준비합니다

이미 저장소가 있다면 그 저장소의 루트에서 아래 예제를 읽으면 됩니다. 별도의 재현 가능한 개발 체크아웃이 필요하다면 다음 경로를 사용할 수 있습니다.

```sh
git clone --branch dev --single-branch https://github.com/kimjooyoon/meta-ontology-go.git
cd meta-ontology-go
git switch --detach cf967409f8462934dee56e159ae7e530da1347a9
```

이는 개발 소스를 사용하는 방법입니다. 운영 도입이나 최신 배포물 설치가 보장되는 경로라는 뜻은 아닙니다. [배포 상태 확인](https://github.com/kimjooyoon/meta-ontology-go/wiki/Current-Status)

## 선언을 검사합니다

`examples/billing/main.gooo`에는 주문과 결제 수단을 받아 결제 결과를 만드는 `PayOrder` 선언이 있습니다.

```sh
go run ./cmd/gooo check examples/billing/main.gooo
```

기존 [적합성 안내](https://github.com/kimjooyoon/meta-ontology-go/blob/cf967409f8462934dee56e159ae7e530da1347a9/docs/conformance.md)는 성공 시 종료 코드 0과 `ok:`로 시작하는 출력을 설명합니다. 여기서 성공은 **그 선언을 읽고 의미 관계를 검사했다**는 뜻입니다. 외부 결제 성공이나 전체 저장소의 테스트 통과가 아닙니다.

이 선언에서 읽을 핵심 관계는 세 개입니다.

| 관계 | 뜻 |
| --- | --- |
| `PayOrder used Order` | 작업이 주문을 입력으로 사용한다 |
| `PayOrder used PaymentMethod` | 작업이 결제 수단을 입력으로 사용한다 |
| `Payment wasGeneratedBy PayOrder` | 결과가 해당 작업의 출력이다 |

관계는 선언에서 도출됩니다. 실제 결제 시점의 관측 로그는 아닙니다.

## Go 구조를 생성합니다

저장소가 제공하는 별도의 작은 conformance 예제를 임시 디렉터리에 생성합니다.

```sh
out="$(mktemp -d)"
go run ./cmd/gooo generate examples/conformance/main.gooo --out "$out"
```

결과는 `$out/semantic.gooo.go`입니다. 이 경로는 원본을 덮어쓰지 않는 예제 출력 위치입니다. 생성된 구조와 구현 슬롯의 역할은 [사용 흐름](https://github.com/kimjooyoon/meta-ontology-go/wiki/Working-with-Gooo)에서 설명합니다.

## `run`을 해석합니다

```sh
go run ./cmd/gooo run --entry PayOrder --json examples/billing/main.gooo
```

이 경로의 계약은 `gooo/source-execution-receipt/v1`이며, 범위는 `DECLARATION_RESOLUTION_ONLY`입니다. **선언된 입력과 출력 전이를 해석한 기록**이지 수작업 Go 본문을 실행한 기록이 아닙니다.

실제 값 연산은 별도로 등록된 값 연산 경로와 그 결과를 확인해야 합니다. `run`이라는 명령 이름 하나로 실행 범위를 추측하지 않습니다. [실행 계약 원문](https://github.com/kimjooyoon/meta-ontology-go/blob/cf967409f8462934dee56e159ae7e530da1347a9/docs/language/language-source-execution.md)

## 문제가 생겼을 때

| 보이는 상황 | 먼저 확인할 것 |
| --- | --- |
| Go 도구체인 오류 | 이 스냅샷의 Go 요구 버전과 자신의 실행 환경 |
| 문법·이름·ID 오류 | 파일 위치, 선언, namespace와 참조 대상 |
| 찾을 수 없는 entry | 실제 선언된 Activity 이름 |
| 명령은 성공했는데 외부 결과가 없다 | 해당 결과의 실행 범위와 제외된 효과 |
| `UNKNOWN` 또는 `FAIL_CLOSED` | 이유와 입력·실행 범위; 성공으로 바꾸지 않는다 |

위 명령은 기존 문서와 소스에 근거한 사용 안내입니다. 이번 위키 편집 중에 로컬에서 재실행한 결과를 붙인 것은 아닙니다. 실제 실행 증거를 확인하는 방법은 [지표와 증거](https://github.com/kimjooyoon/meta-ontology-go/wiki/Metrics-and-Evidence)를 참고하세요.

---

[문서 홈](https://github.com/kimjooyoon/meta-ontology-go/wiki/) · 다음: [언어 둘러보기](https://github.com/kimjooyoon/meta-ontology-go/wiki/Language-Tour)
