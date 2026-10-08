# Gooo: 작은 프로그램을 조립하고 이어 쓰기

업데이트: 2026-10-08 KST.

Gooo는 **코드에 바꿀 수 있는 부분과 확인할 예시를 함께 적는 실험적
메타프로그래밍 언어**입니다. 조건문, 변수 계산, 함수 호출과 기록값을 표현하고,
선언한 선택지에서 프로그램을 구성합니다. 컴파일러와 실행 연결은 Go로 만듭니다.

작업대에 부품과 도면을 펼쳐 둔다고 생각하면 쉽습니다. 작은 자체 모델이
먼저 끼워 볼 조합을 추천하고, Gooo가 실제 결과를 확인합니다. 모델을 빼면
정해진 순서로 진행합니다. 선택한 코드는 저장해 다음 입력에도 사용할 수 있습니다.

**처음이라면:** [흐름도로 보기](Gooo-in-a-Flowchart) → [시작하기](Getting-Started)
→ [진단 도구 만들고 재사용하기](Reusable-Diagnostic-Tools).

## 지금 어디까지 왔나

[0.6.12 개발판](https://github.com/kimjooyoon/meta-ontology-go/releases/tag/v0.6.12-dev)을
공개했습니다. 정수 계산·재시도 판단·문자열 처리와 자체 모델의 후보 추천을
실행하고, 저장한 조립을 새 모델 호출 없이 재사용합니다.

패키지 이름과 import를 Gooo 소스에서 읽어 작업공간의 반복 설정을 줄였습니다.
네 플랫폼 배포 검사와 필수 CI를 통과했고, 공개 macOS 파일을 설치해 표준 라이브러리와
자체 모델을 다시 사용했습니다. 저장 재실행에서도 같은 값과 생성 코드를 확인했습니다.
0.6.12의 기본 브랜치 반영도 [PR 1386](https://github.com/kimjooyoon/meta-ontology-go/pull/1386)으로
완료했습니다. main과 공개 배포 소스의 파일 내용이 같습니다.
[버전·설치·지원 범위와 원본 기록](Current-Status)에서 완료 여부를 확인할 수 있습니다.

[패키지 설정 예제](Source-Owned-Workspace)에서 새 형식을 볼 수 있습니다.
표준 라이브러리 0.1.1에서 이 설정을 사용합니다. 생태계 작업장은 0.6.12 소스와
새 자동 조립 명령을 연결하고 CI를 통과했습니다.

[부품은 맞는데 전체가 틀릴 때 다시 조립하기](Caller-Guided-Construction)를 개발 브랜치에
병합했습니다. 호출자의 실제 실패를 받아 앞선 함수 선택을 다시 고릅니다. PR 1384의
필수 CI를 통과했고, 이를 묶은 0.6.12 후보도 네 플랫폼에서 실행했습니다.
0.6.12에 포함해 공개했습니다. `workbench construct`에서는 Gooo 규칙이 검사 결과를
읽고 다음 시도 한도를 계산합니다. 정해둔 상한까지 사람이 명령을 다시 넣지 않아도
진행하며, 남은 조건과 중단 이유를 저장합니다.

## Gooo로 무엇을 만들고 있나

| 작은 도구 | 하는 일 | 직접 보기 |
| --- | --- | --- |
| 진단 도구 | 덜 맞은 결과와 관측 부족을 구분하고 다음 작업을 반환 | [프로젝트 생성과 재사용](Reusable-Diagnostic-Tools) |
| 소스 수정 도구 | 원문 확인 → 조각 교체 → 바뀐 길이 계산 | [Gooo로 Gooo 소스 바꾸기](Editing-Gooo-with-Gooo) |
| 가져다 쓰는 함수 | 숫자·논리·문자열의 Gooo 함수 17개와 세 패키지를 쓰는 예제 | [작은 표준 라이브러리](Standard-Library) |
| 재시도 정책 | 실패 종류와 사용한 횟수에 따라 다음 시도와 대기 시간 결정 | [지역값과 후보 조립](Candidate-Locals) |
| 개발 공구 | 기본 함수, 새 프로젝트, API 문서, 조립 결과 설명 | [생태계 작업장](Ecosystem-Workbench) |
| 조립 정책 | 실제 검사 결과를 읽고 계속할지 멈출지 결정 | [보조 함수와 정책 연결](Constructed-Helpers-and-Policies) |

소스 수정 도구가 반환한 Gooo 함수를 다시 컴파일해 실행했습니다. 기존 모델은
네 번째 후보, 고정 순서는 여덟 번째 후보에서 조립 예시를 모두 맞혔고,
완성된 두 결과는 별도 입력 542개와 저장 재실행에서도 일치했습니다.
모델의 첫 후보는 실패했습니다. 하나의 새 프로그램에서 관측한 결과이며,
입력 수·맞춘 필드·시도 횟수와 실패를 [같은 기록](Editing-Gooo-with-Gooo)에 남겼습니다.

## 작은 모델은 무엇을 배우나

모델에는 소스의 연산자, 값의 관계와 한·영 의도를 전달합니다. 현재 그래프
판단기는 직접 초기화한 2,072개 매개변수를 Go로 학습했습니다. 삼진 가중치는
446바이트이며, 실행 시 텐서와 부가 메모리가 더 필요합니다.

파일명·나눗셈·재시도 프로그램으로 학습한 첫 모델은 학습에서 제외한
프로그램의 첫 선택을 잘 맞히지 못했습니다. 그래서 추천 하나의 정답률과
정해진 시도 안에 조립을 끝냈는지를 나눠 봅니다.
[학습 분할·낮은 전이 성능·가중치·실행 결과](First-Graph-Chooser-Training)를 공개했습니다.
최신 그래프 가중치는 GitHub에 있으며 Hugging Face 업로드는 아직 완료하지 않았습니다.

초기 Laya 실험에서 작은 판단을 코드 조립에 연결하는 방법을 살펴봤습니다.
현재 모델은 Gooo 자료와 자체 초기화한 가중치로 개발합니다.
SKETCH, DeepCoder, DreamCoder, BitNet b1.58, PROV-O 등에서 참고한 내용은
[연구 연결](Research-Connections)에 정리했습니다.

## 어떤 방향으로 키우나

코드를 고치면서 의도와 검사 결과, 선택한 이유를 다음 작업에도 이어 쓰고 싶습니다.
Gooo 소스와 중간 표현, 생성 코드와 실행 기록을 연결하는 이유입니다.
직접 쓸 작은 공구를 Gooo로 만들고, 그 과정에서 표현이 부족한 부분을 컴파일러에 추가합니다.

`5/5`는 적어둔 다섯 사례를 맞혔다는 뜻입니다. 남은 입력에 대한 동작과 전체 후보 중
얼마나 살펴봤는지는 따로 확인합니다. 다른 언어와의 정량 비교는 공통 과제와 완료
기준을 준비하는 단계입니다. [지표 읽기](Metrics-and-Evidence)
· [다음 개발 과제](Growing-Gooo-Through-Useful-Tools).

## 공개 저장소

- [언어·컴파일러](https://github.com/kimjooyoon/meta-ontology-go): 선언, 의미 IR, 코드 생성과 실행
- [생태계 작업장](https://github.com/kimjooyoon/gooo-ecosystem-workbench): Gooo 도구, 그래프 모델 학습과 실제 사용
- [작은 표준 라이브러리](https://github.com/kimjooyoon/gooo-standard-library): 재사용하는 Gooo 함수와 패키지 호출 예제
- [Go 추론 SDK](https://github.com/kimjooyoon/gooo-decision-runtime): 작은 모델의 실행 연결
- [초기 학습·비교 실험](https://github.com/kimjooyoon/gooo-neural-decision-experiments): 이전 학습과 관측 원본
- [공개 필드 모델](https://huggingface.co/asketeddy/gooo-record-shared-field-tiny-v1): 앞선 가중치와 측정 범위

[언어 둘러보기](Language-Tour) · [현재 상태](Current-Status) · [과거 기록](Archive).
