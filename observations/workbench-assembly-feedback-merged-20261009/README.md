# Workbench PR52: 원본 CI, 병합과 설치

후보 33b662894e789d0cd53dda5dca8c5f9a4dc1a00d, 기준 main
382899409e6b31698adaab92d167e2f3ffd74eca. 원본 pull_request 실행
37930939295 / attempt1 / check suite102770075714 / job113821198598을 확인했습니다.
native-examples의 모든 단계가 성공했습니다. 독립 push 실행도 성공했습니다.

원본 본문, 열린 PR의 소스·대상 리비전과 모든 현재 체크를 확인한 뒤 예상한 소스
리비전으로 정상 squash 병합했습니다. 2026-10-09T12:43:37Z에 main
83cbe4493c7791a1313bdecfeecac75aefc6aa93에 반영됐습니다.
검사한 파일 트리가 같고 부모는 기준 main 하나인 것을 확인했습니다.

정리한 main을 Go1.27.2·SDKv0.2.26으로 빌드해 VCS modified=false를 확인했습니다.
설치본의 바이트가 같고 실제 construct 도움말이 정상 종료했습니다.
기본 gooo 경로로 기존 모델 조립 결과에서 반례를 넘겨 4회차·13번 시도,
최종 필드 6/6·다른 입력 2개를 확인했습니다. 후속 생성의 모델 호출은 4회,
원본 재생과 최종 평가의 새 추론은 0회입니다. 같은 사례의 재실행입니다.

| 보관 자료 | 의미 |
| --- | --- |
| run.json, jobs.json | 원본 전체 실행과 단계 상태 |
| artifacts.json | 원본 artifact11616930520, 13300925B와 GitHub 지문 |
| original-job.log.gz, original-job.sha256 | 반환된 원본 로그를 압축 보관; sha256은 압축 전 바이트의 지문 |
| premerge-pr.json, pr-body-original.md | 병합 전에 확인한 리비전과 고정 본문 |
| merge.json, tested-tree.txt, accepted-sha.txt, verification.txt | 실제 병합과 파일 트리·부모 확인 |
| accepted-build.txt | 설치한 작업장 소스와 Go 빌드 기록 |
| installed-model-continuation.json | 설치본의 실제 후속 조립과 별도 최종 입력 |
| installed-functional-verification.txt, installed-construct-help.txt | 실제 결과와 도움말 확인 |

처음 원본 로그를 읽을 때 CLI가 터미널 제어 문자를 출력하지 않아 빈 결과가
생겼습니다. 원본 보관용 파일로 다시 수집했고 0바이트 자료를 원본 로그로 쓰지 않았습니다.
전체 artifact ZIP은 로컬에 추가로 복사하지 않고 원본 메타데이터와 지문을 보관했습니다.
관측 입력과 기대값, 원래 세 경로의 실행은
[고정 소스의 공개 자료](https://github.com/kimjooyoon/gooo-ecosystem-workbench/tree/33b662894e789d0cd53dda5dca8c5f9a4dc1a00d/publication/assembly-feedback-20261009)에 있습니다.
