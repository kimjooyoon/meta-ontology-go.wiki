# 0.6.13 후보의 네 플랫폼 실행

2026-10-09 KST. PR 1389의 후보 소스
`29394956c18dd03475350e62d3d1e634b6f62e84`를 검사한 원본입니다.
공개 배포·설치 기록은 후속 단계에서 따로 남깁니다.

[readiness 실행 37806100970](https://github.com/kimjooyoon/meta-ontology-go/actions/runs/37806100970)은
Linux amd64, macOS amd64·arm64, Windows amd64와 집계·eligibility까지 성공했습니다.
각 플랫폼 원본 ZIP의 SHA-256을 GitHub artifact digest와 대조한 뒤 필요한
원본 JSON만 보관했습니다. 큰 실행 파일 ZIP은 로컬에서 삭제했습니다.
원본 metadata와 digest는 `artifacts.json`에 있습니다.

`search-observations.tar.gz`에는 네 플랫폼의 새 계산식 조립·저장 재실행 8개와
각 플랫폼 receipt, 로컬 후보의 비교 기준 1개가 들어 있습니다. 로컬 기준의
소스는 `141b38d64c41f2a799db2c708652de2adc4864ac`입니다. 비교 프로그램은 JSON
정수를 손실 없이 읽어, 선택된 소스·생성 코드 해시, 세 조합의 계산식·검사 값,
중간 거절 이유, 실제 호출 결과와 마지막 네 평가 값을 대조합니다. 재실행의 새
추론 0회와 입력 분리도 확인했습니다.

모두 같은 결과였습니다. 세 조합 중 하나는 실행 전 거절됐고 두 프로그램이
실행됐습니다. 네 입력을 플랫폼·실행 방식별로 반복한 관측이므로 독립된 새
문제 32개를 풀었다는 뜻으로 세지 않습니다. 모델 추천은 이 플랫폼 사례에서
사용하지 않았습니다. 자체 모델을 사용한 별도 혼합 사례는 컴파일러의
`docs/research/release-0613-20261009`에 있습니다.

재집계하려면 이 압축 파일을 빈 폴더에 풀고 다음처럼 실행합니다.

```sh
go run compare-platforms.go /tmp/extracted-0613-observations \
  linux-amd64 darwin-amd64 darwin-arm64 windows-amd64
```

`eligibility.json`의 26개 배포 사례·39개 지표 연결과 이 추가 언어 입력 수는
각각 별개입니다. `comparison.txt`가 실제 재집계 출력입니다.
