# 계획 조회의 원본 CI·병합·설치 관측

게시: 2026-10-10 KST. 후보의 다섯 실제 실험은 2026-10-09 KST에 수행했습니다.
[PR1427](https://github.com/kimjooyoon/meta-ontology-go/pull/1427).

## 원본 검사와 병합

- 기준 dev: 485ef8ed572882206d79680aa5ab87744e52738a.
- 제출 후보: 6a0d64277309e8a49f74aee2c00c7cbc2b4bd13e.
- 정상 squash dev: a15b413412ad7b465a0567fb1db4de5706a8c2a8.
  단일 부모는 기준 dev이며, 파일 트리는 후보와 정확히 같습니다.
- 원본 PR CI: 37947177323 attempt1, SUCCESS. 전체 12개 job과 여섯 필수
  검사(gofmt, vet, unit, race, semantic, policy)가 모두 통과했습니다.
  원본 check suite102816285517에서도 후보와 여섯 결과를 대조했습니다.
- v5 proof: artifact11625041940, ZIP11,195바이트,
  sha256:25defca067bda10071b2586454d2cd822c593daddbd6c6441e32ba80d96cf883.
  원격 지문과 다운로드 바이트를 대조하고 PASS·PR·기준/후보·run·attempt를 확인했습니다.
- PR 본문은 생성 당시와 병합 직전 바이트가 같습니다. 원본 CI를 취소하거나
  재시작하지 않았습니다. 큰 실행 파일 artifact는 다운로드하지 않았습니다.

원본 run/jobs/check-runs, 작은 proof와 provenance receipt, 원격 artifact
메타데이터, 병합 상태와 고정한 PR 본문을 함께 보관합니다. 원본 전체 unit과
race 로그는 각각 original-unit.log.gz, original-race.log.gz입니다.

| 로그 | 원본 크기 | gzip 크기 | gzip SHA-256 |
| --- | ---: | ---: | --- |
| unit job113876362098 | 214,370 | 33,942 | bd7e39bb9d04329d6b427daaeeee9c169240e78f5b2fae420f80665b0e6962bd |
| race job113876362261 | 214,395 | 34,339 | c73e83bc52e45a570d55f0ad4abcabbaac01ad60e6d42038c13948031ccfc320 |

## 로컬 검사

새 기능의 TDD red를 먼저 기록했습니다. focused race는 실행기4.333초,
CLI4.261초로 통과했습니다. 관련 두 패키지의 전체 검사를 순서대로 실행한
원본 run도 실행기100.678초·CLI80.884초로 통과했습니다. 최종 vet, format,
diff, billing 검사를 통과했습니다.

별도의 로컬 `go test ./...` 병렬 실행은 FAIL입니다. 기존 macOS namespace
교체와 경로 오류 문구, source-splitter 검사 및 native child의 2초 WAIT
초과가 기록됐습니다. 해당 결과를 원본 전체 Linux CI와 구분합니다.
전체 로컬 원본 로그는 작업 공간에 보존하고, 공개 원본 CI 로그와 좁힌 검사
로그를 여기에 연결합니다. 검사 제한을 바꾸거나 실패 검사를 생략하지 않았습니다.

## 설치본과 실제 사용

accepted dev를 GOWORK=off, Go1.27.2·SDK0.2.26으로 빌드해 gooo-dev에
설치하고 바이트를 비교했습니다. installed-build.json은 CLEAN_VCS·소스 a15b4134를
확인합니다. 설치 파일23,287,714바이트, SHA-256은
e56da27bb509cf106b55e0cce5736e192dfaaf168814faf746b61b8affc1d59d입니다.
기존 공개 gooo는 d3b44fc6·v0.6.22-dev이며 public-0622-build.json에 관측했습니다.

설치본에서 실제 세 명령을 이어 실행했습니다:

1. body-plan으로 세 입력 키·계획·양식을 읽음: 모델·후보 검사·실행 각각0회.
2. 자체 모델로 양식의 입력을 조립·실행: 초기 모델1회, 소스 사례4/4·필드12/12,
   호출 기대값0/0 UNKNOWN. 조회 계획과 실제 생성 계획이 정확히 같음.
3. 저장한 생성물에 기존 네 호출 기대값을 제공해 재생: 4/4, 새 생성false,
   새 모델 호출0회. 9007199254740993과 음수·한글·Unicode를 원본 JSON에서 유지함.

installed-observation.json은 경로를 제외한 실제 결과의 projection입니다.
원본 native 출력과 각 단계의 파일은 로컬에 보존합니다. candidate-go-files.sha256은
다섯 변경된 production Go 파일이 후보 실험 당시와 accepted 설치 당시 같음을
확인한 목록입니다. 전체 프로세스 RAM·분리된 지연·학습 노출·일반화 성능은
이 관측의 범위에 포함되지 않습니다.

[다섯 예제의 원래 자료](https://github.com/kimjooyoon/meta-ontology-go/blob/a15b413412ad7b465a0567fb1db4de5706a8c2a8/docs/research/composition-plan-dogfood-20261009.json)에는
조인49/49·자체 모델4/4·검색15/15·다중 fill15/15와 호출 예산 계산1/4가 있습니다.
구조 조회와 native 실행 결과를 기능의 정답과 구분해 보관합니다.
