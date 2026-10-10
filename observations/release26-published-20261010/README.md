# Gooo 0.6.26 공개 파일 설치 관측

2026-10-10. 소스 `8a759cba557b6c6e22aeea57040e8e1c69e6ec68`, 공개 `v0.6.26-dev`.
원래 배포 run38060037700 / attempt1 / suite103123820642가 성공했습니다.
공개 release409002830은 9개 파일을 포함한 prerelease입니다.

`publication-original.zip`은 artifact11672149203의 835바이트 원본입니다.
SHA256 `dd0373dac72a6eb07fcaaf1df12075387ceeee922b0066c8ed79e4ca4a009df9`를
API digest와 비교한 뒤 압축을 해제했습니다. `publication.json`은 PUBLISHED/EXACT와 9/9를 기록합니다.

`eligibility-original.zip`은 readiness38058289407의 artifact11672171363, 1,056바이트 원본입니다.
SHA256 `dedbff241a186fc39e7df5045ace98eeb74ec37d275f1c3f4f8f8eca6731b368`를 확인했고
준비 조건은 7/7입니다. 네 플랫폼 준비 보고서의 조건은 26/26입니다.

실제 공개 macOS arm64 파일과 체크섬·보고서·버전 등 6개 파일을 내려받아 API digest와
비교했습니다. 압축 파일 SHA256은 `2b982650518604ca5a05603eea07abde3b9c8799486a947ea92a0240f035e490`입니다.
설치 실행 파일 SHA256은 `77c3f1a332df6ae265f66334e500213438025fd335638b463ee21622897f5ef5`이며
`installed-build.json`이 버전·소스·Go 1.27.2·SDK 0.2.37을 기록합니다.

`model-preflight.json`은 기존 공개 모델과 실제 공개 실행 파일로 새로 읽은 입력입니다.
READY_FOR_RANKING을 확인했고 예측·후보 검사는 각각 0회입니다. 이 릴리스 확인에서
과거 학습이나 후보 조립 실험을 반복하지 않았습니다.

API JSON은 `gzip -n`으로 보관했고 압축 해제 결과와 원본 바이트를 비교했습니다.
대용량 실행 파일은 위키에 중복 보관하지 않습니다. 원본은 GitHub Release에서 받을 수 있습니다.
