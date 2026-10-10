# 작은 모델과 함께 조립하는 Gooo 0.6.26

2026-10-10. [0.6.26-dev](https://github.com/kimjooyoon/meta-ontology-go/releases/tag/v0.6.26-dev)를
공개하고 실제 macOS arm64 배포 파일을 이 PC에 설치했습니다. 소스는 `8a759cba`,
Go는 1.27.2, 포함된 decision runtime은 0.2.37입니다.

## 어디가 편해졌나요?

`gooo help models`에서 모델 받기, 입력 확인, 본문 조립, 저장한 프로그램 재실행까지
한 흐름으로 볼 수 있습니다. `body-context --model`은 소스와 사례를 읽어 모델이
사용할 수 있는 입력인지 알려줍니다. 이 확인 단계에서는 예측이나 후보 실행을 하지 않습니다.

모델은 Gooo 소스에 적힌 분기·비교·반환 선택지를 읽고 먼저 시도할 순서를 정합니다.
컴파일러는 그 순서로 본문을 조립해 출력 예시와 중간 조건을 확인합니다. 처음 고른
본문이 실패하면 남은 후보를 검사합니다. 모델 옵션을 생략하면 고정된 순서를 사용합니다.
저장한 프로그램을 다시 실행할 때는 모델 파일이 없어도 됩니다.

## 바로 시작하기

릴리스와 같은 소스 체크아웃에서 실행합니다. 모델 파일을 받는 명령과 전체 native
실행 예시는 [배포판 사용 안내](https://github.com/kimjooyoon/meta-ontology-go/blob/8a759cba557b6c6e22aeea57040e8e1c69e6ec68/docs/releases/0.6.26-dev.md)에 있습니다.

```sh
gooo help models

# 소스에 있는 선택지와 사례를 먼저 읽기
gooo body-context --activity Choose \
  examples/body-codegen/source-condition-cases.gooo.fixture

# 같은 소스를 모델 없이 조립하기
gooo body-codegen --json --activity Choose \
  examples/body-codegen/source-condition-cases.gooo.fixture

# 받은 모델로 먼저 시도할 경로를 고르기
gooo body-codegen --json --activity Choose \
  --path-model out/choice-model/model-choice-v1.json --path-step-attempts 1 \
  examples/body-codegen/source-condition-cases.gooo.fixture
```

`READY_FOR_RANKING`은 모델 입력을 구성할 수 있다는 뜻입니다. 완성 여부는 조립한
본문의 출력·조건 검사 결과로 읽습니다. 소스에 쓰지 않은 입력은 별도 평가가 필요합니다.

## 어느 정도 도움이 됐나요?

이 릴리스에 연결한 모델은 선택 지점마다 소스와 출력 사례를 함께 읽습니다.
가중치는 12,818개, 배열 크기는 51,272바이트이며 Go CPU에서 동작합니다.
개발 중 기존 예제 세 개를 관찰했을 때 전체 후보 시도는 5→4회였고 첫 성공은
두 방식 모두 2/3이었습니다. 한 예제는 오히려 1→2회로 늘었습니다. 작은 예제에서는
모델 파일 읽기까지 포함한 구성이 고정 순서보다 느렸습니다.
[실측·한계·원본](Condition-Candidate-Decision-Model).

계산의 좌우 순서와 중간 조건까지 함께 학습하는 새 모델은 SDK 개발 코드에 있습니다.
0.6.26의 기본 모델은 위의 공개 0.2.37 모델입니다.

## 공개 파일 확인

- 병합 후 필수 CI `38058289375`, 네 플랫폼 준비 `38058289407` 통과.
- 원래 배포 `38060037700`의 첫 실행 통과, 공개 파일 9/9·준비 조건 7/7.
- macOS arm64 파일의 체크섬·버전·소스·Go 1.27.2·SDK 0.2.37을 확인하고 설치.
- 설치본의 모델 도움말과 입력 사전 확인 통과. 사전 확인의 모델 예측·후보 검사는 각각 0회.

자동 승격 App 설정 누락과 변환 효과 기록의 기존 보조 작업 실패는 남아 있습니다.
필수 CI와 이번 공개 배포의 결과는 위 실행으로 구분해 기록했습니다.
[공개·설치 관측 파일](https://raw.githubusercontent.com/wiki/kimjooyoon/meta-ontology-go/observations/release26-published-20261010/README.md).
