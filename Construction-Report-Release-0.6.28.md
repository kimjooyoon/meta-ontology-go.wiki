# Gooo 0.6.28에서 결과 읽기와 자체 모델 사용하기

2026-10-11에 [0.6.28-dev](https://github.com/kimjooyoon/meta-ontology-go/releases/tag/v0.6.28-dev)를
공개했습니다. 조립 결과를 짧은 표로 읽고, 첫 후보가 실패한 조건을 확인하며,
Hugging Face의 자체 소형 판단 모델을 연결할 수 있습니다. Go 1.27.2로 빌드한 개발판입니다.

## 저장 결과부터 읽기

조립할 때 전체 표준 출력을 JSON으로 남겼다면 다음과 같이 읽습니다.

```sh
gooo body-construct --report result.json
gooo body-construct --report result.json --format markdown
```

소스·모델 파일이나 Go 도구 없이 당시 기록을 표시합니다. 프로그램을 다시 실행하지 않습니다.
첫 후보와 최종 후보의 결과, 조립에 쓴 사례와 이후 평가, 실패한 조건을 나눠 보여줍니다.
`--format json`은 원래 바이트를 반환합니다. 조회 성공은 저장 파일을 읽었다는 의미입니다.
당시 조립이 실패한 경우에도 그 실패가 그대로 보입니다.

`--out` 폴더에 나뉘어 저장된 `construction.json`과 `evaluation.json`은 전체 조회 입력이 아닙니다.
전체 결과를 저장하는 방법과 비율의 분모는 [조립 결과 읽기](Reading-Construction-Results)에 설명합니다.

## 작은 판단 모델 연결

[공개 HF 모델](Canonical-Decision-Hub)은 소스에 표시한 비교식 순서와 분기 배치를 추천합니다.
SDK 0.2.40의 정규화한 입력으로 직접 반환과 변수 대입 표현을 같은 계산으로 읽습니다.
사용 순서는 `gooo help models`와 [버전별 연결 안내](https://github.com/kimjooyoon/meta-ontology-go/blob/ee24a413d311b0be117bb8a7e260bd1ca35994bd/docs/canonical-contract-model.md)에서 볼 수 있습니다.
모델을 생략하면 고정 순서로 후보를 확인합니다.

실제 공개 macOS arm64 실행 파일로 HF 극값 모델을 읽고 `READY_FOR_RANKING`을 확인했습니다.
사전 확인은 모델 예측 0회·후보 검사 0회였으며, 가중치 배열은 76,136바이트입니다.
이 결과가 확인하는 것은 모델 파일과 소스 입력의 연결입니다.
이번 HF 가중치의 네이티브 전체 조립 품질과 시간은 아직 별도 측정하지 않았습니다.
[SDK 연구의 첫 선택·후보 수·시간](Case-Pooling-Comparison)은 원래 측정 범위로 남겨 둡니다.

## 배포에서 확인한 범위

| 항목 | 확인 결과 |
| --- | --- |
| 컴파일러 소스 | `ee24a413d311b0be117bb8a7e260bd1ca35994bd` |
| 도구와 SDK | Go 1.27.2, decision runtime 0.2.40-experimental |
| 소스 검사 | [병합 후 핵심 CI 통과](https://github.com/kimjooyoon/meta-ontology-go/actions/runs/38095398052) |
| 플랫폼 준비 | [네 플랫폼과 준비 항목 7/7](https://github.com/kimjooyoon/meta-ontology-go/actions/runs/38095398116) |
| 공개 | [원래 배포 실행 통과](https://github.com/kimjooyoon/meta-ontology-go/actions/runs/38097013464), 공개 파일 9개 |
| 실제 설치 | 공개 macOS arm64 파일의 체크섬·소스·도구·SDK 일치 |
| 저장 결과 조회 | 보관된 두 결과 × 세 형식의 여섯 출력이 기존 결과와 일치 |

설치와 보고서 조회 기록은 [공개 원본 묶음](https://raw.githubusercontent.com/wiki/kimjooyoon/meta-ontology-go/observations/release-0628-published-20261011/README.md)에 있습니다.
조회 과정에서 모델 예측이나 저장 프로그램 실행을 새로 수행하지 않았습니다.

## 남아 있는 운영 문제

[자동 main 반영](https://github.com/kimjooyoon/meta-ontology-go/actions/runs/38096729711)은
App 설정 누락으로 실패했고, [변환 기록 복구](https://github.com/kimjooyoon/meta-ontology-go/actions/runs/38096729683)는
`ROLLBACK_FIXED_POINT_REJECTED`로 실패했습니다. 배포 검사는 통과했지만 이 두 작업은 해결되지 않았습니다.
검증된 개발 소스를 기본 브랜치에 반영하는 [PR1454](https://github.com/kimjooyoon/meta-ontology-go/pull/1454)는
원래 PR 검사와 v5 증거를 통과해 `50fa474a`로 병합했습니다. 병합 후 검사와 운영 문제는
[현재 상태와 지원 범위](Current-Status)에 남깁니다.
