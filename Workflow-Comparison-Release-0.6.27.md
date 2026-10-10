# 0.6.27: 규칙을 바꾼 뒤 결과 비교하기

2026-10-11 KST. [0.6.27-dev 개발판](https://github.com/kimjooyoon/meta-ontology-go/releases/tag/v0.6.27-dev)을
공개하고 실제 macOS arm64 배포 파일을 설치했습니다. Go 1.27.2와 SDK 0.2.37을 사용합니다.

## 새로 사용할 수 있는 명령

```sh
gooo body-outcomes-delta --before before.json --after after.json
gooo body-outcomes-delta --before before.json --after after.json --json
```

저장한 실행 결과 두 개를 같은 입력으로 맞춰 봅니다. 예를 들어 배치 한도를 16에서 32로
늘렸다면, 입력 17의 결과와 기대값이 함께 바뀐 사실을 보여줍니다. 같은 기대값에서
새로 실패한 입력은 회귀로 따로 표시합니다. 미관측과 충돌한 중복 기록도 남깁니다.
비교는 모델을 호출하거나 생성된 프로그램을 실행하지 않습니다.

[사용법과 원래 배치 기록](Workflow-Outcome-Delta) ·
[공개 파일과 체크섬](https://github.com/kimjooyoon/meta-ontology-go/releases/tag/v0.6.27-dev).

## 이번 공개 파일에서 확인한 것

- 소스: `34eb72d69a4d4e19c5dbcdd1bcd3e366293e655a`.
- [병합 후 핵심 CI](https://github.com/kimjooyoon/meta-ontology-go/actions/runs/38073304679): 여섯 검사와 검사 기록 통과.
- [네 플랫폼 준비](https://github.com/kimjooyoon/meta-ontology-go/actions/runs/38073304694): 배포 사례 26/26, 준비 조건 7/7.
- [원래 공개 실행](https://github.com/kimjooyoon/meta-ontology-go/actions/runs/38074993548): 공개 파일 9/9, 개발판으로 게시.
- macOS arm64 파일의 체크섬·소스·Go·SDK 버전을 대조해 설치했습니다.
- 설치 파일의 결과 비교 JSON은 원래 저장한 기대 보고서와 바이트 단위로 같았습니다.
- 기존 모델 입력 확인은 예측 0회·후보 검사 0회였습니다. 새 모델 정확도 실험은 하지 않았습니다.

[설치와 공개 근거](https://raw.githubusercontent.com/wiki/kimjooyoon/meta-ontology-go/observations/release0627-published-20261011/README.md).

## 이후 변경과 남은 부분

[PR1449](https://github.com/kimjooyoon/meta-ontology-go/pull/1449)에 팀 공유용 Markdown 보고서와
동일한 입력 20개를 쓰는 짧은 Go 비교 구현을 올렸습니다. 원래 핵심 CI와 준비 검사를 통과해
개발 브랜치 `22ac71e0`에 병합했고, 병합된 소스의 별도 검사가 진행 중입니다.
이 기능은 공개 0.6.27 파일에 포함되지 않습니다. 자체 상호작용 모델의 일반 컴파일러 연결도
별도 후속 소스로 개발 중입니다. [공개 SDK 모델](Interaction-Model-Release-0.2.39)은 따로 사용할 수 있습니다.

기본 브랜치 자동 승격은 [App 설정 누락](https://github.com/kimjooyoon/meta-ontology-go/actions/runs/38074728745),
변환 효과 기록의 복구 단계는 [롤백 고정점 판정 실패](https://github.com/kimjooyoon/meta-ontology-go/actions/runs/38074728748)가 남았습니다.
핵심 CI·배포 준비·공개 실행의 통과와 구분해 기록합니다. 실제 고객의 도입 효과는 아직 관측하지 않았습니다.
