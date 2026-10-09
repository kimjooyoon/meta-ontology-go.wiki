# Gooo 0.6.23 공개·설치 원본

2026-10-10 KST에 실제 공개 파일을 설치하고 입력 흐름을 다시 실행했습니다.

- 태그: [v0.6.23-dev](https://github.com/kimjooyoon/meta-ontology-go/releases/tag/v0.6.23-dev)
- 소스: `2b17c4879d0bb2cd1e48ccc23b8743c0fb564267`
- 원본 push 준비 검사: [37968304797](https://github.com/kimjooyoon/meta-ontology-go/actions/runs/37968304797), attempt 1
- 원본 공개 배포: [37969978435](https://github.com/kimjooyoon/meta-ontology-go/actions/runs/37969978435), attempt 1, SUCCESS
- 게시 영수증: `PUBLISHED/EXACT`, 9개 원본·8개 체크섬, 9 CLOSED·0 UNKNOWN·0 REFUTED
- 설치한 macOS arm64 묶음 SHA256: `0658f1c5f1c710a52f6f6d4d0437b78ac24df77f9d2cab35cea3db20d62fdb04`
- 설치 실행 파일 SHA256: `2f61d22f0505eea1a61272901e3ef0a7f4bad40d894f453a2ef2cce7ce3b26b0`

공개 API의 9개 파일 이름과 상태, 원본 배포 완료, 실제 annotated tag가 가리키는 소스,
내려받은 6개 파일의 API digest와 체크섬을 확인했습니다. 설치는 검증한 공개 파일 바이트로 진행했습니다.
`public-release.json`, `public-annotated-tag.json`, `release-manifest.json`, `publication.json`에 원본이 있습니다.
다른 운영체제 묶음은 네 플랫폼 준비·배포 영수증에서 읽고, 이 로컬 설치 검사는 macOS arm64를 다룹니다.

## 설치한 파일로 확인한 입력 흐름

`public-native-inputs.stdout`은 실제 설치 경로를 넘긴 네이티브 검사 결과입니다.
네 프로그램의 CLI 보고서 20개를 `native-inputs/`에 gzip으로 보관합니다.
압축을 해제한 바이트를 원본 stdout 파일과 비교했고 `native-inputs-SHA256SUMS`를 기록했습니다.

| 프로그램 | 원본 보고서 | 나중에 제공한 기대값 |
| --- | --- | --- |
| 한글 레코드·자체 모델 | 계획, 템플릿, 반복 입력, 저장 입력 재생, 기대값 재생 | 4 |
| 영어 레코드·고정 순서 | 같은 다섯 단계 | 4 |
| 일곱 활동·여러 입력 | 같은 다섯 단계 | 49 |
| 중첩된 보조 함수 | 같은 다섯 단계 | 2 |

입력 실행 단계의 정답률은 0/0·UNKNOWN입니다. 소스에 적힌 조립용 사례와 나중의 호출 기대값은 따로 셉니다.
조회는 모델 호출·후보 검사·실행 각각 0회이고, 저장 재생의 새 모델 호출도 0회입니다.
반복 입력의 두 번째 요청은 이미 만든 실행 파일을 사용합니다. 네 프로그램의 점수를 하나의 일반 정답률로 합치지 않습니다.

이 자료는 공개·설치·제공한 입력 흐름의 관측입니다. 앞선 후보90, 개발판a15와 과거0.6.22의 생산자 값은
각 원본 폴더에서 그대로 유지합니다. 무거운 실행 묶음은 공개 릴리스에서 내려받습니다.
