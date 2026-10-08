# 부품을 조립하고 Gooo 도구로 다음 작업 정하기

업데이트: 2026-10-08 KST. 공개 0.6.6 개발판의 흐름을 설명합니다.

Gooo 앱에서 진단 함수를 호출하면, 컴파일러가 먼저 그 함수의 본문을
소스에 적힌 선택지로 조립합니다. 그다음 앱을 만들고 실제 입력으로 실행합니다.
공방에서 필요한 부품을 먼저 만든 뒤 완성품에 끼우는 순서와 비슷합니다.
부품 검사표와 완성품의 작동 기록을 함께 남깁니다.

## 현재 어디까지 반영됐나

| 위치 | 포함된 내용 | 확인할 자료 |
| --- | --- | --- |
| 공개 0.6.6 배포판 | 진단 템플릿, 패키지 함수 호출, Gooo 조립 정책, 보조 함수 본문 조립과 인자 관측 | [배포 파일](https://github.com/kimjooyoon/meta-ontology-go/releases/tag/v0.6.6-dev) |
| 고정 소스 `86d218f0` | 공개 실행 파일과 같은 예제와 구현 | [소스](https://github.com/kimjooyoon/meta-ontology-go/tree/86d218f05d1b6a48ad295ac8eea7c58165386292) |
| 공개 파일의 실제 사용 관측 | 생성, 자체 모델, 이전 기록 재실행, 부분 결과와 설명의 여덟 실행 | [측정 원본](https://raw.githubusercontent.com/wiki/kimjooyoon/meta-ontology-go/observations/release-066-20261008/summary.json) |

## 실제 연결

1. **Gooo 소스:** 타입, 조건, 대입, 후보, 검사할 사례를 선언합니다.
2. **선택 순서:** 기본 경로는 결정론적이며, 선택적으로 자체 소형 모델이 순위를 제안합니다.
3. **Gooo 정책:** 후보의 실제 점수와 남은 예산을 읽어 계속 탐색할지 멈출지 정합니다.
4. **호출과 실행:** 선택된 보조 함수로 앱을 만들고, 입력·반환값·기대값을 기록합니다.
5. **다음 도구:** 다른 Gooo 패키지가 조립 기록을 읽고 다음 작업을 제안합니다.

모델을 바꾸는 비교에서도 소스의 선택지와 검사 기준을 고정합니다.
Gooo 정책의 분기 조건과 메시지도 소스에서 읽고 수정할 수 있습니다.
저장된 프로그램을 재실행할 때는 새 모델 호출이 필요하지 않습니다.

## 공개 실행 파일로 관측한 결과

| 실행 | 조립 사례 | 앱의 기대 출력 | 새 모델 호출 |
| --- | --- | --- | ---: |
| 새 진단 템플릿, 자체 모델 | 5/5 | 8/8 | 1 |
| 보조 함수 호출 앱, 자체 모델 | 5/5 | 4/4 | 1 |
| 이전 컴파일러의 호출 앱 기록 재실행 | 5/5 유지 | 4/4 | 0 |
| 조립을 일찍 멈춘 호출 앱 | 3/5 | 2/4 | 1 |

두 과제 모두 결정론 경로는 네 후보, 모델 경로는 두 후보를 시도했고,
같은 프로그램과 출력을 만들었습니다. 부분 조립 기록을 Gooo 설명 도구에 넣으면
`PROGRESS / CONTINUE_CANDIDATES`를 반환합니다. 이 실행은 제안까지 관측했습니다.

각 수의 분모가 다릅니다. 부품 사례의 3/5는 앱의 2/4와 별도로 읽습니다.
기대값 없이 새 입력을 실행하면 실제 값은 남지만 정답률은 미관측입니다.
모델이 학습 중 본 자료인지와, 선언된 조립 사례에 겹치는 입력인지도 구분합니다.

### 시간과 메모리

macOS 26.5.2, Apple M4, 16 GiB RAM, Go 1.27.1에서 각 명령을 한 번씩 순차 실행했습니다.

| 과제와 순서 | 시도 후보 | 전체 명령 시간 | 모델 판단 | BSD time 최대 RSS |
| --- | ---: | ---: | ---: | ---: |
| 진단 템플릿 결정론 | 4 | 0.86 s | 호출 0회 | 86,687,744 B |
| 진단 템플릿 자체 모델 | 2 | 0.33 s | 19.250 µs | 86,704,128 B |
| 호출 앱 결정론 | 4 | 0.52 s | 호출 0회 | 86,933,504 B |
| 호출 앱 자체 모델 | 2 | 0.35 s | 17.833 µs | 86,081,536 B |

모델 경로의 적재 시간은 각각 0.740084 ms와 0.164333 ms,
복원한 텐서는 2,096 B입니다. 전체 명령 시간에는 검사와 Go 빌드·실행이 들어갑니다.
CPU 시간은 진단 템플릿 두 경로에서 0.27 s·0.25 s, 호출 앱 두 경로에서 모두 0.28 s였습니다.
모델 경로의 평균 CPU는 `(user + sys) / real`로 계산하면 한 코어 기준 약 76%·80%입니다.
이 값은 자식 작업을 포함한 명령 계측이며 호스트 전체 사용률이나 모델 추가 사용량을 뜻하지 않습니다.
RSS는 macOS BSD time의 자원 계측값이며 동시 프로세스의 메모리를 합한 값은 아닙니다.
캐시와 다른 작업을 통제하지 않은 단일 관측이므로 후보 수와 시간 차이는 별도로 읽습니다.

[전체 요약](https://raw.githubusercontent.com/wiki/kimjooyoon/meta-ontology-go/observations/release-066-20261008/summary.json) · [원본 묶음](https://raw.githubusercontent.com/wiki/kimjooyoon/meta-ontology-go/observations/release-066-20261008/raw-observations.zip)
· [재현 스크립트](https://raw.githubusercontent.com/wiki/kimjooyoon/meta-ontology-go/observations/release-066-20261008/validate-delivery.sh).
이 원본 묶음에는 실행 파일 없이 결과·시간·시작 파일·배포 기록만 담았습니다.
스크립트의 여섯 인자는 실행 파일, 소스 SHA, 모델 JSON, 새 출력 폴더, 소스 체크아웃, Go 실행 파일입니다.
공개 태그의 소스를 사용하며 Bash·jq·macOS `/usr/bin/time -lp`가 필요합니다.
모델은 [고정된 QAT 파일](https://huggingface.co/asketeddy/gooo-record-shared-field-tiny-v1/tree/5800946afb35506d66357ee3ea6f956f506795b9/models/qat_ternary)을 사용했습니다.
추가 학습은 0회이며 외부 재현은 후속 과제입니다.

## 이 배포 이후의 구현

[보조 함수 후속 조립](Continuing-Constructed-Helpers)은 공개 0.6.6 이후의 개발 소스에
추가됐습니다. 보조 함수를 먼저 이어 만들고, 변경된 함수에 의존하는 기존 후보를
재검사하며 과거 정책과 점수는 당시 소스로 재현합니다. 위 배포 관측과 별도로
고정 소스와 아홉 실행의 원본을 공개했습니다.

## 다음 언어 과제

위의 0.6.6 관측 이후 레코드 후속 조립을 `package resume`에 연결했습니다.
[저장한 패키지 이어 만들기](https://github.com/kimjooyoon/meta-ontology-go/blob/fd91a3f099f7c65f3fed19d6c7e11b87b8d9b300/examples/called-body-construction/README.md#continue-a-saved-package-checkpoint)에서
실행 명령과 정책·예산·과거 기록의 보존 범위를 확인할 수 있습니다.
다른 후보를 평가하는 동안 발생한 간접 호출 인자 이력도 추가로 관측해야 합니다.
그 범위는 현재 `UNKNOWN`으로 남깁니다. 재귀 호출은 지원하지 않습니다.

이런 실제 도구에서 발견한 표현의 부족과 실패가 다음 언어 기능과 학습 자료가 됩니다.
다른 개발자의 재현 가능한 작업을 받아 같은 흐름을 넓히려 합니다.
[언어 방향·성장 기준](https://github.com/kimjooyoon/meta-ontology-go/blob/86d218f05d1b6a48ad295ac8eea7c58165386292/docs/research/verified-construction-thesis.md).

[진단 도구 시작하기](Reusable-Diagnostic-Tools) · [현재 상태](Current-Status) · [문서 홈](Home)
