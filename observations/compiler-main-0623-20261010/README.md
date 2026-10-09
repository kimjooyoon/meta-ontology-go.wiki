# Gooo 0.6.23 dev 파일 트리의 main 승격

[PR1430](https://github.com/kimjooyoon/meta-ontology-go/pull/1430)을 GitHub 정상 예상-head squash 병합으로 반영했습니다.

- 원본 PR CI: [37969441891](https://github.com/kimjooyoon/meta-ontology-go/actions/runs/37969441891), attempt1, SUCCESS
- 원본 check suite: 102879194490, 동일 head의 여섯 필수 검사 SUCCESS
- 후보: `5976d074bdb6ac0fd26f97888061e0431f540c1b`
- 병합 당시 dev: `2b17c4879d0bb2cd1e48ccc23b8743c0fb564267`
- 병합 전 main: `340982bb6ee7342d70984aa8ea4fb6387d562126`
- 정상 병합된 main: `ab4bb1b64d4b66342fd50e6966fa65beddecf132`
- 원본 proof ZIP SHA256: `d92bcce4e086b58bf4fc90bda3eac4f4f2b34bfa0b505804e6c61c4e10d754b5`

v5 proof의 promotion_authorization은 PASS, source dev, target main, operation fast_forward입니다.
후보의 파일 트리가 당시 dev와 같고, 유일한 부모가 당시 main임을 확인했습니다.
원본 CI와 여섯 검사, 내려받은 proof의 digest·provenance, 현재 PR과 main/dev tuple을 병합 직전에 확인했습니다.
PR 본문은 생성 뒤 같은 바이트였고 병합 후에도 같았습니다.

병합 후 실제 main ref와 accepted commit을 다시 확인했습니다. accepted commit도 dev와 같은 파일 트리이고
유일한 부모가 위 main340982입니다. 강제 ref 변경이나 기존 커밋 변경 없이 정상 병합했습니다.
현재 공개 실행 파일의 생산자는 immutable tag가 가리키는 dev2b이며 mainab4로 바꿔 적지 않습니다.

`ci-proof.json`, 압축한 `provenance-receipt.jsonl`, 원본 CI·check suite·병합 PR과 병합 명령 결과를 보관합니다.
병합 후 원본 main push 검사 [37972198046](https://github.com/kimjooyoon/meta-ontology-go/actions/runs/37972198046)도
attempt1, source `ab4bb1b64d4b66342fd50e6966fa65beddecf132`에서 SUCCESS로 완료했습니다.
`accepted-push-original-ci.json`에 그 결과를 별도로 보관하며, 승격을 승인한 원본 PR CI와 구분합니다.
