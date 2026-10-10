# 중간 조건을 확인하는 Gooo 0.6.25

2026-10-10. [0.6.25-dev 공개 배포](https://github.com/kimjooyoon/meta-ontology-go/releases/tag/v0.6.25-dev)를
게시하고 macOS arm64 공개 파일을 이 PC에 설치했습니다. 소스는 `66895f128a31ae8515d960e413f62fb1adda6395`,
Go는1.27.2, 포함된 decision runtime은0.2.28입니다.

## 이번에 포함된 것

`condition_case`로 선택한 `if` 조건이 어떤 입력에서 참·거짓이어야 하는지 적을 수 있습니다.
최종 출력 사례와 함께 후보 선택, 호출자 사례에 따른 재조립, 저장 재실행에 적용합니다.
서로 다른 비교식도 분기를 함께 뒤집으면 같은 최종 답을 만들 수 있어서 중간 조건을
별도 사례로 확인합니다. 실행되지 않은 조건은 미관측으로 남습니다.

실행이 중단될 때 시간 초과나 취소 원인을 운영체제의 실행 오류와 함께 전달하도록
수정했습니다. 기존 실행 시간 예산은 유지합니다.

## 공개·설치 확인

- 병합 후 CI38019779559와 네 플랫폼 준비38019779639 통과.
- 배포38021172532 통과, 공개 파일9/9, 준비 조건7/7 확인.
- 공개한 macOS arm64 압축 파일 해시를 API 기록과 비교하고 설치한 실행 파일의 소스·버전·Go 버전을 확인.
- 기존 자체 모델의 세 입력 사전 확인이 개발판 기록과 같고, 새 모델 판단과 후보 사례 실행은0회.

공개 실행 파일 SHA256:
`cfa06e7fb19d533eeedb3e76ee1a6d18cd41dc9ca9ec68af727ef16b69321ef4`.

[원본 배포·설치 관측](https://raw.githubusercontent.com/wiki/kimjooyoon/meta-ontology-go/observations/release25-published-20261010/README.md)을
함께 보관합니다. 원래 릴리스 파일은 GitHub Release에서 받을 수 있습니다.

## 자체 모델 연결의 다음 단계

[SDK0.2.30](https://github.com/kimjooyoon/gooo-decision-runtime/releases/tag/v0.2.30-experimental)은
6,218개 매개변수 조건 모델과 실제 후보 탐색 연결을 제공합니다. 이 새 모델 파일을 일반
CLI에서 직접 읽는 연결은 현재 로컬 개발 소스에서 검증 중이며0.6.25 공개 파일에는 포함되지
않습니다. [자체 모델의 학습·탐색 기록](Condition-Candidate-Decision-Model)을 참고하면 됩니다.
