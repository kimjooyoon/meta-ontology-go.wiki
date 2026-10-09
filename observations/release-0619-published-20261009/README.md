# 공개 0.6.19 원본 관측

실험 배포 [v0.6.19-dev](https://github.com/kimjooyoon/meta-ontology-go/releases/tag/v0.6.19-dev).
소스 `68a5de0ea15f3a19b6fea182712f7a71cb442852`, Go 1.27.2,
decision runtime `v0.2.26-experimental`.

릴리스 후보 PR 1413은 필수 CI·네 플랫폼·별도 ledger·저장소 투영 검사를 통과했습니다.
검사한 후보와 dev 병합 결과의 파일 트리가 같습니다. 병합 뒤 exact dev의
readiness run 37893352044를 검증하고 publication run 37893873688을 한 번 요청했습니다.
게시 결과는 9/9, 미확인·반증 조건 0, checksum 8개입니다. 원본 ZIP은 API digest와
대조했고 공개 tag의 commit·manifest·버전·다운로드한 macOS ARM64 파일과 설치 바이트를
검증했습니다. 나머지 플랫폼 바이너리는 공개 metadata와 네 플랫폼 검사로 확인했습니다.

설치본으로 작업장 API 예제를 고정 순서와 기존 자체 QAT 모델 각각 실행했습니다.
Gooo 분류 3건이 같고, 작성된 정책 17개 사례의 필드 51/51과 정답 없는 실제 입력
0/0을 유지했습니다. 새 모델 호출은 고정 0·모델 1, 저장 재생은 0입니다.
모델·소스·설치 실행 파일의 전후 지문이 같습니다. 이 관측으로 일반화 정답률을 추정하지 않습니다.

원본 readiness/publication ZIP·검증 기록, tag와 manifest·build identity·SHA256SUMS,
API 분류 집계·타이밍을 함께 보관합니다. 전체 native 실행 기록은 별도 로컬 원본으로
남겼습니다. main 반영 PR 1414의 필수 CI와 원본 검증·승격 조건을 확인한 뒤
정상 병합으로 main `79ea68b4f6c55d3f782307766fb8ee374fcd9d40`에 반영했습니다.
파일 트리는 검사한 dev와 같고 부모는 이전 main입니다. main-proof에 원본 기록이
있습니다. 병합 뒤 CI는 별도로 확인합니다.
