# Gooo

## 프로그램의 의미와, 변경을 받아들일 근거를 함께 다루는 언어

Gooo는 **무엇을 만들지 선언한 원본을 Go 코드, 실행 결과, 검증 근거와 연결하는 실험적 메타프로그래밍 언어**입니다.

Go가 실제 계산과 서비스 구현을 맡는다면, Gooo는 그 주변의 질문을 프로그램으로 표현합니다.

> 이 작업은 무엇을 사용해 무엇을 만드는가? 어떤 변경이 의도를 보존하는가? 지금 확인한 근거로 어디까지 받아들일 수 있는가?

[첫 프로그램 따라가기](https://github.com/kimjooyoon/meta-ontology-go/wiki/Getting-Started) · [언어 둘러보기](https://github.com/kimjooyoon/meta-ontology-go/wiki/Language-Tour) · [지원 범위](https://github.com/kimjooyoon/meta-ontology-go/wiki/Current-Status)

## 작은 예제로 시작합니다

```gooo
package billing
namespace billing

entity Order id "billing://entity/order"
entity PaymentMethod id "billing://entity/payment-method"
entity Payment id "billing://entity/payment"

activity PayOrder(Order, PaymentMethod) -> Payment
```

이 코드는 “결제 작업은 주문과 결제 수단을 사용해 결제 결과를 만든다”를 선언합니다. 컴파일러는 이 관계를 읽고, 정규화된 의미와 Go 구조로 연결합니다. **카드 결제를 실행했다는 선언은 아닙니다.** 실제 외부 호출은 별도의 구현과 실행 근거가 필요합니다. [예제 원본](https://github.com/kimjooyoon/meta-ontology-go/blob/cf967409f8462934dee56e159ae7e530da1347a9/examples/billing/main.gooo)

## 왜 이런 언어를 만드는가

코드를 생성하고 고치기 쉬워질수록, 결과만 보고는 놓치기 쉬운 것이 있습니다. 원래 의도, 사람이 작성한 구현의 경계, 사용한 입력, 실패한 시도, 변경을 받아들인 이유입니다.

Gooo는 이 연결을 다시 사람의 기억이나 에이전트의 추측으로 조립하는 일을 줄이려 합니다.

| 겪는 문제 | Gooo의 접근 |
| --- | --- |
| 생성된 코드와 원래 의도가 어긋난다 | 선언, 안정적 ID, 의미 모델을 연결한다 |
| 다시 생성할 때 수작업 구현이 사라진다 | 생성 영역과 구현 슬롯을 구분한다 |
| “검증 성공”이 무엇에 대한 성공인지 모른다 | 입력·계약·실행·판정 범위를 함께 읽는다 |
| 수정 후보가 자기 기준을 낮춰 통과한다 | 후보 생성과 평가·채택의 권위를 분리한다 |

모든 도구와 비교해 우월하다는 주장은 아닙니다. **의미와 변경 근거의 연결이 반복해서 필요한 작업**에 집중하는 선택입니다. [원리와 경계](https://github.com/kimjooyoon/meta-ontology-go/wiki/Principles-and-Boundaries)

## 필요한 깊이로 읽으세요

| 지금 궁금한 것 | 읽을 문서 |
| --- | --- |
| 무엇을 설치하고 어떤 명령을 쓰나? | [시작하기](https://github.com/kimjooyoon/meta-ontology-go/wiki/Getting-Started) |
| Entity, Activity, ID는 어떤 의미인가? | [언어 둘러보기](https://github.com/kimjooyoon/meta-ontology-go/wiki/Language-Tour) |
| 생성·실행·수정 작업은 어떻게 이어지나? | [사용 흐름](https://github.com/kimjooyoon/meta-ontology-go/wiki/Working-with-Gooo) |
| 어떤 코드가 실제로 바뀌며 어디까지 안전한가? | [코드 변환과 효과](https://github.com/kimjooyoon/meta-ontology-go/wiki/Source-Transformations) |
| Gooo가 오류 처리 코드를 실제로 생성할 수 있나? | [실습: Gooo로 오류 처리 코드 생성](https://github.com/kimjooyoon/meta-ontology-go/wiki/Compiler-Generated-Repairs) |
| 내 수정 선택을 Gooo 프로그램으로 어떻게 쓰나? | [Gooo 수정 프로그램 작성하기](https://github.com/kimjooyoon/meta-ontology-go/wiki/Writing-a-Repair-Program) |
| 오류가 나거나 검증이 오래 걸리면 어디를 읽나? | [문법 오류와 UNKNOWN](https://github.com/kimjooyoon/meta-ontology-go/wiki/Reading-Syntax-Failures) · [테스트·실행 비용·재사용](https://github.com/kimjooyoon/meta-ontology-go/wiki/Testing-and-Reuse) |
| 무엇을 믿고, 무엇은 아직 믿지 않는가? | [원리와 경계](https://github.com/kimjooyoon/meta-ontology-go/wiki/Principles-and-Boundaries) |
| 결과와 개발 결정을 어떻게 추적하나? | [Provenance와 결정](https://github.com/kimjooyoon/meta-ontology-go/wiki/Provenance-and-Decisions) |
| 기능과 검증 규칙은 어떻게 바뀌나? | [거버넌스와 기여](https://github.com/kimjooyoon/meta-ontology-go/wiki/Governance-and-Contributing) |
| 복잡한 내부를 어떻게 사용하기 쉽게 만드나? | [개발자 경험 설계](https://github.com/kimjooyoon/meta-ontology-go/wiki/Design-and-Developer-Experience) |
| 숫자와 구현을 직접 찾아보고 싶다 | [지표와 증거](https://github.com/kimjooyoon/meta-ontology-go/wiki/Metrics-and-Evidence) · [용어와 참고 자료](https://github.com/kimjooyoon/meta-ontology-go/wiki/Glossary-and-Reference) |

## 지금의 위치

작동하는 연구용 언어·컴파일러 기반입니다. 범용 Go 대체재, 모든 프로그램의 의미를 증명하는 체계, 임의의 저장소를 자율적으로 개선하는 완성품으로 소개하지 않습니다.

개발 브랜치, 공개 프리릴리스, PR의 실험 결과는 서로 다릅니다. 처음부터 개발 이력을 모두 읽을 필요는 없습니다. 필요한 시점에 [현재 상태](https://github.com/kimjooyoon/meta-ontology-go/wiki/Current-Status)와 [보관된 기록](https://github.com/kimjooyoon/meta-ontology-go/wiki/Archive)으로 내려가면 됩니다.

[소스 저장소](https://github.com/kimjooyoon/meta-ontology-go) · [공개 배포물](https://github.com/kimjooyoon/meta-ontology-go/releases) · [공식 사이트](https://kimjooyoon.github.io/gooo-site/)
