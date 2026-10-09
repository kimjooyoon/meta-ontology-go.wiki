# 분기에 모델을 붙이기 전에 확인하기

Gooo 소스의 분기·변수 선택을 작은 모델이 받을 수 있는지 미리 읽는 기능을 만들었습니다.
어떤 선택지가 있는지 보고, 모델 입력이 맞지 않으면 고정 순서로 이어갈 이유를 확인합니다.
[공개 PR1433](https://github.com/kimjooyoon/meta-ontology-go/pull/1433)의 개발 기능이며
수정 소스 `bff57e7e`의 새 원본 CI는 진행 중입니다. 공개 0.6.23/source2b의 사전 확인은 레코드용입니다.

첫 후보의 네 플랫폼 준비 검사는 통과했고, 원본 CI의
[의미 일관성 검사](https://github.com/kimjooyoon/meta-ontology-go/actions/runs/37990072227/job/114021669927)는
늘어난 도움말 선언의 자동 분할에서 실패했습니다. 도움말과 CLI 처리를 나눈 로컬 수정의
추출·전체 race 검사는 통과했습니다. 모델 로드를0으로 표시하던 시간 항목도 로컬에서 수정했습니다.
첫 원본 CI는 실패로 정상 종료했습니다. 실패한 의미 검사를 성공 증거로 사용할 수 없어
증거·proof 단계도 실패했습니다. [당시 원본과 기록](https://github.com/kimjooyoon/meta-ontology-go/tree/bff57e7ecb612272190504145d4b9384cfe87020/docs/research/typed-model-preflight-20261010/ci-4be)을
보존한 뒤, 수정 소스의 [새 CI](https://github.com/kimjooyoon/meta-ontology-go/actions/runs/37995667254)와
[네 플랫폼 준비 검사](https://github.com/kimjooyoon/meta-ontology-go/actions/runs/37995667634)를 시작했습니다.

깨끗한 로컬 후속 소스 `3def7c5d`의 한 번의 사전 확인에서 실제 로드0.638167ms,
전체1.294917ms를 기록했습니다. 예측·후보 검사0회, 도움말의 기존 출력과 바이트 동일을
확인했습니다. 첫 생산자의 시간 기록은 그대로 보관하며 속도 개선의 비교로 해석하지 않습니다.

## 한 명령으로 보기

위 PR의 소스를 준비한 컴파일러 폴더에서 실행합니다.

```sh
go run ./cmd/gooo body-context --activity Choose --include-plan \
  --model examples/scalar-identity/model/model.json \
  examples/caller-typed-paths/unary.gooo.fixture
```

이 예제는 음수 여부에 따라 두 분기 중 하나를 고릅니다. 동봉 모델은 세 레코드 필드에
맞춰 학습한 모델이라 선택 하나에는 `THREE_DECISION_COUNT_UNSUPPORTED`가 나옵니다.
명령은 그 이유를 정상 결과로 돌려주며 조립은 결정론적으로 진행할 수 있습니다.

`model_compatibility`에 실제 읽은 모델 지문과 입력 가능 여부가 있습니다.
`expanded_plan`에는 원래 선택 ID·후보·기본값과 별도 유한 사례가 있습니다.
입력 가능한 두 선택·세 선택 모델은 실제로 받는 전체 입력도 함께 내보냅니다.
사전 확인의 모델 예측과 후보 검사 수는 0입니다. 타입과 소스를 검사하는 비용은 있습니다.

## 직접 이어서 쓴 결과

깨끗한 개발 생산자 `2ee8e0e1`과 기존 자체 모델을 사용했습니다. 레코드 입력의 원문·지문,
분기의 거절 이유가 사전 확인과 실제 초기 생성에서 같았습니다. 레코드 예측1회·분기0회로
진행했고, 프로그램11시도에서 마지막 별도 입력3/3과 새 예측 없는 저장 재생3/3을 확인했습니다.
모델 텐서는2,096바이트, 한 번의 예측 시간은25,208ns였습니다. 학습 노출은 UNKNOWN입니다.
새 학습 품질이나 시도 수 개선을 측정한 실험으로 해석하지 않습니다.

[실행 안내와 입력 계약](https://github.com/kimjooyoon/meta-ontology-go/blob/bff57e7ecb612272190504145d4b9384cfe87020/docs/typed-model-preflight.md) ·
[실제 실행·실패·검사 원본](https://github.com/kimjooyoon/meta-ontology-go/tree/bff57e7ecb612272190504145d4b9384cfe87020/docs/research/typed-model-preflight-20261010).

## 결과에 따라 이어가기

| 결과 | 읽는 뜻과 다음 단계 |
| --- | --- |
| `READY_FOR_RANKING` | 이 소스를 모델 입력으로 표현할 수 있습니다. 조립을 실행해서 실제 결과를 확인합니다. |
| `DECLINED_TO_DETERMINISTIC` | 입력 규격이 맞지 않은 이유가 기록됩니다. 조립을 고정 순서로 진행할 수 있습니다. |
| 파일·모델·소스 검사 오류 | 명령이 실패로 끝납니다. 지목한 파일이나 소스·계획 불일치를 먼저 고칩니다. |

사전 확인은 모델을 한 번 읽지만 예측은 하지 않습니다. `--include-plan`은 후보의 ID와
내용을 더 보여주는 옵션입니다. 조립용 사례와 나중에 평가할 입력은 별도로 준비합니다.
확인 명령의 정상 종료가 이후 프로그램의 완성을 뜻하지는 않습니다.

## 이번에 가져온 아이디어

[Microsoft의 작은 판단 작업 설명](https://commandline.microsoft.com/microsoft-decision-1-model-foundry/)과
[pg-jev의 연산 연결](https://github.com/realZachi/pg-jev)에서 정해진 선택지·관측 가능한 입력을
참고했습니다. Gooo 소스가 후보를 정의하고 실제 생성이 받은 입력을 확인하도록 적용했습니다.
다음 일반 경로 모델은 이미 지원하는 경로별 입력 규격으로 분기·변수·대입·피연산자·순서를
다룰 수 있습니다. 기존 레코드 가중치를 다른 입력으로 재해석하는 작업은 추가하지 않았습니다.
