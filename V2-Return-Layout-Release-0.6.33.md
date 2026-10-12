# 작은 모델로 비교식과 반환 가지를 조립하기

확인: 2026-10-12 KST. [Gooo0.6.33-dev](https://github.com/kimjooyoon/meta-ontology-go/releases/tag/v0.6.33-dev)는
V2 반환 경로 모델을 입력 조회·본문 조립·실제 실행에 연결합니다.
컴파일러 소스는 `44118d5fa5130912493862d389c28dec67f8e034`, Go는1.27.2,
포함된 판단 SDK는0.2.42입니다. 실제 공개 macOS arm64 파일을 확인해 설치했습니다.

## 어떤 선택을 맡기나

Gooo 소스에는 비교식의 양쪽 순서, 반환 계산을 놓을 가지, 변수 선언·대입과
검사할 출력·Boolean 조건을 적습니다. 작은 모델이 먼저 확인할 조합을 고르면,
Gooo가 그 조합으로 코드를 조립하고 사례를 검사합니다. 부품이 정해진 작업대에서
어느 조합부터 끼울지 정하는 역할입니다. 모델을 생략하면 정해진 순서로 진행합니다.

[나눗셈 예제와 명령](https://github.com/kimjooyoon/meta-ontology-go/blob/44118d5fa5130912493862d389c28dec67f8e034/docs/source-relative-v2-contract-model.md)은
입력이23 미만이면3으로 나눈 정수 몫을, 그 외에는7을 더한 값을 요구합니다.
여섯 출력과 세 중간 조건, 호출자의 요구, 이후 실행 입력을 따로 둡니다.
정수 나눗셈은 Go처럼0 방향으로 버립니다.

## 설치와 사용 순서

배포 페이지에서 운영체제에 맞는 파일과 체크섬을 받습니다. Go에서 직접 설치하려면:

```sh
GOBIN="$PWD/.gooo-bin" GOWORK=off GOTOOLCHAIN=go1.27.2 \
  go install github.com/kimjooyoon/meta-ontology-go/cmd/gooo@v0.6.33-dev
export PATH="$PWD/.gooo-bin:$PATH"
gooo version --build --json
```

배포 파일과 직접 빌드한 파일의 VCS 표시는 다를 수 있으므로 모듈 버전도 확인합니다.
[고정 모델 파일과 SHA256](https://github.com/kimjooyoon/meta-ontology-go/blob/44118d5fa5130912493862d389c28dec67f8e034/docs/source-relative-v2-contract-model.md#모델과-소스)을
확인한 뒤 같은 안내의 `body-context`, `body-construct`, 저장 결과 재실행 순서를 따릅니다.
입력 조회는 예측·후보 실행0회입니다. 조립은 후보 검사 전에 한 번 판단하고,
다음 후보와 저장 결과 재실행에서는 모델을 다시 호출하지 않습니다.

## 확인한 범위

| 기록 | 분모와 의미 |
| --- | --- |
| 원래 새 모델 학습 | 25계약×4변형=100문서, 학습60·검증20·미사용 평가20 |
| 미사용 평가의 첫 완성 | 모델12/20, 고정 순서5/20; 독립 계약은5개 |
| 첫 조건 판단 | Boolean 조건60/60; 반환 가지는8문서에서 틀림 |
| 보존된 후보 검사 후 | 20/20 및 추가 입력160/160; 첫 선택률과 별도 |
| 새 릴리스의 V2 회귀 | 새 영 가중치 모델로 최초 판단1회, 호출자1/1, 네이티브8/8 |
| 저장된 V2 조립 | 모델 파일을 지운 뒤 같은 프로그램8/8, 새 모델 호출0회 |

릴리스 회귀는 네 플랫폼에서 같은 입력을 확인했습니다. 플랫폼 수가 독립 입력 수를
늘리지는 않습니다. 원래 학습·예측·시제품 실행 기록과 가중치는 그대로 보존했습니다.

[원래 학습 기록](https://huggingface.co/asketeddy/gooo-canonical-decision-tiny-v1/tree/ece9b3a7934fa5aae5ca7faecb3bc035a05ba917/research/return-layout-learning-20261012/result)은
19,034개 FP32 값,76,136B 텐서 배열을 사용합니다. 당시 CPU 학습은0.736초,
단일 예측 중앙값은0.094ms, 전체 학습 프로세스 최대 메모리는18.4MB였습니다.
임의 자연어 이해와1.58비트 품질은 이 기록에서 측정하지 않았습니다.

## Go에서 직접 연결하기

[SDK0.2.43](https://github.com/kimjooyoon/gooo-decision-runtime/releases/tag/v0.2.43-experimental)은
V2 입력 조회와 조립 예제를 제공합니다. 빈 조건은`[]`로 표시하고,
지원하지 않는 중첩 구조는 요구와 이유를 보존합니다. 포함된 JSON은 SDK용으로
작성한 작은 예제입니다. Gooo 소스 연결은 컴파일러 안내와 실행 기록에서 확인합니다.

## 배포 증거

[같은 소스의 핵심 CI](https://github.com/kimjooyoon/meta-ontology-go/actions/runs/38189273717),
[네 플랫폼 준비 검사](https://github.com/kimjooyoon/meta-ontology-go/actions/runs/38189273669),
[공개 발행](https://github.com/kimjooyoon/meta-ontology-go/actions/runs/38190968963)이 성공했습니다.
공개9파일·체크섬8항목·출처 목록7항목·최종 발행 기록과 설치 파일을 대조했습니다.
별도 main 자동 승격의 App 설정 문제는 남아 있으며 이 배포가 해결한 범위에 포함하지 않습니다.
