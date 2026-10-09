# 공개 Gooo와 조립 요약 작업장의 병합·설치

- [PR55](https://github.com/kimjooyoon/gooo-ecosystem-workbench/pull/55)
- 후보: d7e063f01025108cc8f9ffe6bf90272ee782be45
- 원본 PR 검사: [37972542048](https://github.com/kimjooyoon/gooo-ecosystem-workbench/actions/runs/37972542048), attempt1, SUCCESS
- 원본 feature push: [37972533634](https://github.com/kimjooyoon/gooo-ecosystem-workbench/actions/runs/37972533634), attempt1, SUCCESS
- 이전 main: 0d7d30a9e89576b4963e18b0967a71836849c234
- 정상 병합·설치 main: 06445a4ff7d3577f08810a312c5e6159e3515157
- 설치 SHA256: a1c4a4dffecb363ddfaa041a31da19ef71eea1417588d4a6975822effb793894
- 연결한 공개 컴파일러: Gooo0.6.23, source2b17c487, Go1.27.2, SDK0.2.26

원본 검사 결과와 frozen PR 본문·현재 소스를 병합 직전에 확인하고 정상 예상-head squash 병합했습니다.
accepted main의 파일 트리가 후보와 같고 유일한 부모가 기존 main0d임을 확인한 뒤 로컬main을 fast-forward했습니다.
깨끗한 accepted source로 빌드한 파일을 설치했고 source06445a4/Go1.27.2/clean VCS를 확인했습니다.
도움말의 간단한 출력과 --json도 실제 설치 경로에서 확인했습니다.

원래 후보292의 실제 공개 컴파일러 관측과 앞선433c 환경 오류는
[작업장 원본 폴더](https://github.com/kimjooyoon/gooo-ecosystem-workbench/tree/main/publication/public-input-workbench-20261010)에 남습니다.
병합 뒤 원본 main push [37973606399](https://github.com/kimjooyoon/gooo-ecosystem-workbench/actions/runs/37973606399)도
attempt1, source `06445a4ff7d3577f08810a312c5e6159e3515157`에서 SUCCESS로 완료했습니다.
`accepted-push-original-ci.json`에 별도로 남겼습니다. 병합 전 원본 PR 검사와 구분합니다.
