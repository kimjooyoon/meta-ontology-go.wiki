# 2. 언어 둘러보기

Gooo의 첫 질문은 “어떤 반복문을 쓸까?”보다 **“무엇이 있고, 어떤 작업으로 연결되는가?”**에 가깝습니다.

## Entity: 작업에서 다루는 것

```gooo
entity Order id "billing://entity/order"
```

`Order`는 읽기 쉬운 이름이고, `billing://entity/order`는 안정적으로 참조할 정체성입니다. 이름이 비슷하다고 같은 대상은 아니며, 이름을 바꾼다는 이유로 ID가 바뀌어서는 안 됩니다.

Entity가 있다는 선언과 그 Entity에 해당하는 실제 데이터가 있다는 관측도 다릅니다. 주문의 존재를 표현하는 타입 선언이 주문 한 건의 생성 기록은 아닙니다.

## Activity: 입력과 출력을 연결하는 작업

```gooo
activity PayOrder(Order, PaymentMethod) -> Payment
```

입력과 출력이 함께 드러납니다. 이 선언을 통해 “이 결과는 무엇을 사용한 어떤 작업의 결과인가?”를 추적할 구조가 생깁니다.

괄호 안 입력의 위치와 출력 관계를 무조건 정렬해 없애서는 안 됩니다. 결정론적으로 표현한다는 말이 의미 있는 순서를 무시한다는 뜻은 아닙니다. [전체 예제](https://github.com/kimjooyoon/meta-ontology-go/blob/cf967409f8462934dee56e159ae7e530da1347a9/examples/billing/main.gooo)

## Agent: 행동의 주체

Agent는 작업에 관여하는 사람이나 서비스 같은 주체를 표현하는 개념입니다. Activity와 Agent의 연결은 “누가 관여했는가?”를 설명합니다.

다만 선언에 적힌 이름과 실제 인증된 실행 주체는 다릅니다. `authored_by`라는 문자열이 있다고 서로 다른 자격증명을 사용했다는 사실까지 증명하지는 않습니다. 인증과 집행 경계는 별도 근거가 필요합니다.

## 관계: 객체 목록을 프로그램의 의미로 연결하기

| 관계 | 쉬운 뜻 |
| --- | --- |
| `used` | 작업이 무엇을 사용했는가 |
| `wasGeneratedBy` | 결과가 어떤 작업에서 나왔는가 |
| `wasDerivedFrom` | 어떤 원본에서 파생되었는가 |
| `wasAssociatedWith` | 작업에 어떤 주체가 연결되는가 |

프로파일은 이런 의미를 어떤 문법·타깃·연산으로 다룰지 제한합니다. 한 프로파일에서 가능하다고 모든 프로파일에서 같은 방식으로 사용할 수 있는 것은 아닙니다.

## 정책: 변경의 판정도 원본으로 표현하기

정책 컴파일 경로에는 `policy`, `state`, `transition`, `case`, `evidence`, `resolution`을 다루는 구현이 있습니다. 정책의 특정 조건에서 판정이 어떻게 바뀌는지를 원본에 연결할 수 있습니다.

중요한 점은 후보를 만드는 것과 그 후보를 채택하는 것이 다른 연산이라는 것입니다. 반례에서 수정 요청을 만들었다고 그 요청이 옳다는 검증까지 끝나지는 않습니다.

완전한 문법을 추측해서 확장하기보다 [정책 예제](https://github.com/kimjooyoon/meta-ontology-go/tree/cf967409f8462934dee56e159ae7e530da1347a9/examples/meta-policy-compilation)와 [해당 컴파일 구현](https://github.com/kimjooyoon/meta-ontology-go/tree/cf967409f8462934dee56e159ae7e530da1347a9/internal/meta/policycompilation)을 함께 읽으세요.

## 값과 구현: Go와 역할 나누기

Gooo는 모든 Go 표현식을 다시 구현하려는 언어가 아닙니다. 업무 의미, 생성 구조, 등록된 연산, 수작업 구현을 나누는 방향입니다.

| 층 | 주로 맡는 일 |
| --- | --- |
| Gooo 선언 | 업무의 대상·관계·작업·정책 의도 |
| 의미 모델 | 선언을 정규화하고 비교할 중간 표현 |
| 생성된 Go | 타깃 언어의 구조 |
| 수작업 Go | 별도로 구현해야 하는 로직과 외부 연동 |
| 실행·검증 도구 | 무엇을 실행·관측·판정했는지 기록 |

데이터 필드, 값 실행, 패키지 실행의 지원 범위는 각각의 계약을 확인해야 합니다. 언어의 큰 그림이 개별 기능의 지원표를 대신하지 않습니다.

---

이전: [시작하기](https://github.com/kimjooyoon/meta-ontology-go/wiki/Getting-Started) · [문서 홈](https://github.com/kimjooyoon/meta-ontology-go/wiki/) · 다음: [사용 흐름](https://github.com/kimjooyoon/meta-ontology-go/wiki/Working-with-Gooo)
