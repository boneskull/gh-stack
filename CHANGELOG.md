# Changelog

## [1.3.2](https://github.com/boneskull/gh-stack/compare/v1.3.1...v1.3.2) (2026-12-11)


### Bug Fixes

* **deps:** update module github.com/charmbracelet/huh to v1.0.1 ([#179](https://github.com/boneskull/gh-stack/issues/179)) ([b97de2c](https://github.com/boneskull/gh-stack/commit/b97de2c717618151040333b63bde377d97ceadeb))
* **deps:** update module github.com/cli/go-gh/v2 to v2.15.0 ([#157](https://github.com/boneskull/gh-stack/issues/157)) ([3e5a341](https://github.com/boneskull/gh-stack/commit/3e5a3419d12dc0b31b22b60364f17647f9e4c511))
* **deps:** update module github.com/cli/go-gh/v2 to v2.16.0 ([#159](https://github.com/boneskull/gh-stack/issues/159)) ([f338efa](https://github.com/boneskull/gh-stack/commit/f338efa6a40cb776f34321ccd64257a4f22fe32f))
* **deps:** update module github.com/cli/go-gh/v2 to v2.16.1 ([#162](https://github.com/boneskull/gh-stack/issues/162)) ([4c2ac06](https://github.com/boneskull/gh-stack/commit/4c2ac0656641d293c7d4a23fbcda7b9a2c757985))
* **deps:** update module github.com/cli/go-gh/v2 to v2.16.2 ([#165](https://github.com/boneskull/gh-stack/issues/165)) ([7962e2f](https://github.com/boneskull/gh-stack/commit/7962e2f7567c0a2b5ff562347f0d816da9ac1ac6))

## [1.3.1](https://github.com/boneskull/gh-stack/compare/v1.3.0...v1.3.1) (2026-07-21)


### Bug Fixes

* --web opens a browser tab for every PR when submitting a multi-branch stack ([#135](https://github.com/boneskull/gh-stack/issues/135)) ([6550109](https://github.com/boneskull/gh-stack/commit/655010993806b77d5c7950616da6d8d6e0c2f56d))

## [1.3.0](https://github.com/boneskull/gh-stack/compare/v1.2.0...v1.3.0) (2026-07-12)


### Features

* **sync:** add -y/--yes flag ([#136](https://github.com/boneskull/gh-stack/issues/136)) ([f7cf20c](https://github.com/boneskull/gh-stack/commit/f7cf20c48856412a18d224dc8b5cca6649de5d62))

## [1.2.0](https://github.com/boneskull/gh-stack/compare/v1.1.0...v1.2.0) (2026-07-08)


### Features

* batch push branches ([#125](https://github.com/boneskull/gh-stack/issues/125)) ([2250f2b](https://github.com/boneskull/gh-stack/commit/2250f2bb81bf9bd3c7bce85a08d470d40cb36a92))


### Bug Fixes

* **orphan:** allow orphaning branches whose parent link is invalid ([#123](https://github.com/boneskull/gh-stack/issues/123)) ([370efb1](https://github.com/boneskull/gh-stack/commit/370efb106acc038447d4699004cefbdadfdc1a71))

## [1.1.0](https://github.com/boneskull/gh-stack/compare/v1.0.0...v1.1.0) (2026-05-08)


### Features

* **adopt:** allow re-adoption of branches ([2b49c2b](https://github.com/boneskull/gh-stack/commit/2b49c2b4c8a2f55d6242417c30a4019bb4d3cb4f))
* **adopt:** allow re-adoption of branches ([#117](https://github.com/boneskull/gh-stack/issues/117)) ([2b49c2b](https://github.com/boneskull/gh-stack/commit/2b49c2b4c8a2f55d6242417c30a4019bb4d3cb4f))
* **style:** hyperlink PR numbers in submit output ([#107](https://github.com/boneskull/gh-stack/issues/107)) ([32a9534](https://github.com/boneskull/gh-stack/commit/32a95340d9657b3116aeb0a28af316570a8a5824))


### Bug Fixes

* **restack:** pass --update-refs to git rebase by default ([#119](https://github.com/boneskull/gh-stack/issues/119)) ([bc8a746](https://github.com/boneskull/gh-stack/commit/bc8a74680b404db2523f648b8288d65cb920b13b))

## [1.0.0](https://github.com/boneskull/gh-stack/compare/v0.6.3...v1.0.0) (2026-04-20)


### ⚠ BREAKING CHANGES

* Some flags have changed. `restack`: `--only` is now `-c, --current`; `submit`: `--current-only` is now `-c, --current`, `--update-only` is now `-u, --update`, `--push-only` is now `-s, --skip-prs`, removed `-w` shorthand from `--web`.

### Bug Fixes

* normalize flags ([#97](https://github.com/boneskull/gh-stack/issues/97)) ([91a896d](https://github.com/boneskull/gh-stack/commit/91a896d092afb5a90147bc10339d05b1ec4aa597))
* **submit:** only prompt to publish draft when base transitions to trunk ([#100](https://github.com/boneskull/gh-stack/issues/100)) ([c47ca16](https://github.com/boneskull/gh-stack/commit/c47ca167d25b1ed0235e2a376a7a0efed7dd871e))

## [0.6.3](https://github.com/boneskull/gh-stack/compare/v0.6.2...v0.6.3) (2026-04-18)


### Bug Fixes

* **cmd:** defer submit push until PR intent is known ([96fb5b9](https://github.com/boneskull/gh-stack/commit/96fb5b9e981137fa2ab8bc8f21afca670ca86bf6))
* **cmd:** only push stack branches when submit will touch PRs ([#89](https://github.com/boneskull/gh-stack/issues/89)) ([96fb5b9](https://github.com/boneskull/gh-stack/commit/96fb5b9e981137fa2ab8bc8f21afca670ca86bf6))
* **deps:** update module github.com/charmbracelet/bubbles to v0.21.1 ([#87](https://github.com/boneskull/gh-stack/issues/87)) ([37e572a](https://github.com/boneskull/gh-stack/commit/37e572a5f513c5379fa565eb3e424190b6d01332))
* **prompt:** support ESC to skip PR creation ([#85](https://github.com/boneskull/gh-stack/issues/85)) ([bfce25d](https://github.com/boneskull/gh-stack/commit/bfce25d3d04ed6201a40344a7d25a5425bb38765))
* **prompt:** support ESC to skip PR creation in huh form ([bfce25d](https://github.com/boneskull/gh-stack/commit/bfce25d3d04ed6201a40344a7d25a5425bb38765)), closes [#78](https://github.com/boneskull/gh-stack/issues/78)
* rename cascade to restack more generally ([#94](https://github.com/boneskull/gh-stack/issues/94)) ([115ce65](https://github.com/boneskull/gh-stack/commit/115ce650a8621eca5c070b1a034b0fa8788085e4))
* **restack:** prevent stale fork points from triggering incorrect --onto rebases ([#83](https://github.com/boneskull/gh-stack/issues/83)) ([a9af01a](https://github.com/boneskull/gh-stack/commit/a9af01a1e7f39896023bd5d7cecfbcb2a9744668))

## [0.6.2](https://github.com/boneskull/gh-stack/compare/v0.6.1...v0.6.2) (2026-04-08)


### Bug Fixes

* **git:** auto-accept commit message when continuing rebase ([#71](https://github.com/boneskull/gh-stack/issues/71)) ([4e4fbb8](https://github.com/boneskull/gh-stack/commit/4e4fbb8ac7ab3b9bcf48991125101ce24e7fbb3b)), closes [#49](https://github.com/boneskull/gh-stack/issues/49)
* revert "feat: auto-detect parent branches for untracked local branches ([#53](https://github.com/boneskull/gh-stack/issues/53))" ([f436da4](https://github.com/boneskull/gh-stack/commit/f436da47c82af2129e02d36db5f2877d454bf8fa))

## [0.6.1](https://github.com/boneskull/gh-stack/compare/v0.6.0...v0.6.1) (2026-04-08)


### Bug Fixes

* **deps:** update module github.com/cli/safeexec to v1.0.1 ([#66](https://github.com/boneskull/gh-stack/issues/66)) ([39c1565](https://github.com/boneskull/gh-stack/commit/39c1565fb4a9968419463df4d5e88529af705458))

## [0.6.0](https://github.com/boneskull/gh-stack/compare/v0.5.0...v0.6.0) (2026-04-08)


### Features

* auto-detect parent branches for untracked local branches ([#53](https://github.com/boneskull/gh-stack/issues/53)) ([0f62bdf](https://github.com/boneskull/gh-stack/commit/0f62bdf8b9d2941dca38c0bc0d103b91a6cc598c))
* **cmd:** add unambiguous prefix shortcut expansion for subcommands ([#56](https://github.com/boneskull/gh-stack/issues/56)) ([6e7329f](https://github.com/boneskull/gh-stack/commit/6e7329f7332ecaf39785a082fa68507bfe8afe79))
* **submit:** allow ESC to skip PR creation for individual branches ([#60](https://github.com/boneskull/gh-stack/issues/60)) ([94dd6d7](https://github.com/boneskull/gh-stack/commit/94dd6d7b2afc7b2bb47e8bcd42ca225f58709314))


### Bug Fixes

* **ci:** address review comments on Claude workflows ([bccc2d2](https://github.com/boneskull/gh-stack/commit/bccc2d20a37783edea3836e47ec1076cd35f0104))
* **git:** flip `first` flag immediately in `ListWorktrees` ([1d1cd6a](https://github.com/boneskull/gh-stack/commit/1d1cd6a114f81c67a5f7123733de7e9e3b8ab5ae))
* **submit:** check for existing PR before prompting for details ([#52](https://github.com/boneskull/gh-stack/issues/52)) ([9d01b0c](https://github.com/boneskull/gh-stack/commit/9d01b0c3b99d9be1ede392fea6824149b39a2b1e))
* **sync:** return to original branch after sync completes ([#61](https://github.com/boneskull/gh-stack/issues/61)) ([e9a3f7a](https://github.com/boneskull/gh-stack/commit/e9a3f7aacd12fd1da27153d27b4613bd727768ae))

## [0.5.0](https://github.com/boneskull/gh-stack/compare/v0.4.1...v0.5.0) (2026-02-14)


### Features

* add --worktrees flag for restack and sync ([#48](https://github.com/boneskull/gh-stack/issues/48)) ([6117a53](https://github.com/boneskull/gh-stack/commit/6117a53697d9f7eee6f5afa8d7ec9aa20b30907d)), closes [#33](https://github.com/boneskull/gh-stack/issues/33)


### Bug Fixes

* **submit:** submit the entire stack by default ([#42](https://github.com/boneskull/gh-stack/issues/42)) ([4b907b1](https://github.com/boneskull/gh-stack/commit/4b907b1edea69c855c093ff907d809fd1ba2e07b)), closes [#38](https://github.com/boneskull/gh-stack/issues/38)
* **submit:** unwrap hard-wrapped list items in PR descriptions ([#43](https://github.com/boneskull/gh-stack/issues/43)) ([60366b2](https://github.com/boneskull/gh-stack/commit/60366b2345e77e31527705a7bb32fc04adcccb1f))

## [0.4.1](https://github.com/boneskull/gh-stack/compare/v0.4.0...v0.4.1) (2026-02-14)


### Bug Fixes

* **github:** omit local-only branches from PR stack comments ([#37](https://github.com/boneskull/gh-stack/issues/37)) ([f4afa45](https://github.com/boneskull/gh-stack/commit/f4afa455cfa51f4f8ac2cd4433a448730a8f19ac))
* **github:** scope PR stack comment to current stack only ([#36](https://github.com/boneskull/gh-stack/issues/36)) ([c31fa5c](https://github.com/boneskull/gh-stack/commit/c31fa5cc30f45a96a58f55fc7ff19b8e6d18941e))
* suppress help output on runtime errors ([#41](https://github.com/boneskull/gh-stack/issues/41)) ([07f807b](https://github.com/boneskull/gh-stack/commit/07f807b5c1a94b198717c8ec51726eb54c2e094a)), closes [#35](https://github.com/boneskull/gh-stack/issues/35)

## [0.4.0](https://github.com/boneskull/gh-stack/compare/v0.3.0...v0.4.0) (2026-02-12)


### Features

* add ANSI color output following GitHub CLI conventions ([#30](https://github.com/boneskull/gh-stack/issues/30)) ([dbfe73f](https://github.com/boneskull/gh-stack/commit/dbfe73f9f1f7bcec47ee6b96b84f45e9534889b7))
* rename cascade command to restack, keep cascade as alias ([#32](https://github.com/boneskull/gh-stack/issues/32)) ([3d3f524](https://github.com/boneskull/gh-stack/commit/3d3f524f4118f25859415b9d32a7bdfeda8e64ff))
* **submit:** unwrap hard line breaks in generated PR descriptions ([#34](https://github.com/boneskull/gh-stack/issues/34)) ([15edb71](https://github.com/boneskull/gh-stack/commit/15edb719a28cae70d91f50c6089f92f667a8cf97))


### Bug Fixes

* **github:** make PR comment heading less obtuse ([f23002e](https://github.com/boneskull/gh-stack/commit/f23002e1929c61286c72ffcc9546589d46f86c77))

## [0.3.0](https://github.com/boneskull/gh-stack/compare/v0.2.0...v0.3.0) (2026-02-04)


### Features

* **submit:** add --push-only flag ([#25](https://github.com/boneskull/gh-stack/issues/25)) ([c14dabb](https://github.com/boneskull/gh-stack/commit/c14dabb2c281a3bef14415bd928bd1aa589a6872))
* **submit:** add --push-only flag to skip PR creation ([c14dabb](https://github.com/boneskull/gh-stack/commit/c14dabb2c281a3bef14415bd928bd1aa589a6872))


### Bug Fixes

* **submit:** move draft-to-ready prompt to Phase 3 (PRs) ([#28](https://github.com/boneskull/gh-stack/issues/28)) ([0afdba7](https://github.com/boneskull/gh-stack/commit/0afdba7d273d26af56102566f048ad75283af51f))
* **submit:** use first commit as default PR title ([#27](https://github.com/boneskull/gh-stack/issues/27)) ([9bc1881](https://github.com/boneskull/gh-stack/commit/9bc188154bf6b1539768741c75e5130e3c442e0b))
* **undo:** auto-prune snapshots to prevent unbounded growth ([#23](https://github.com/boneskull/gh-stack/issues/23)) ([d298e99](https://github.com/boneskull/gh-stack/commit/d298e997729469b3afc88816a598506b24ec465c))

## [0.2.0](https://github.com/boneskull/gh-stack/compare/v0.1.2...v0.2.0) (2026-02-04)


### Features

* add undo command ([#20](https://github.com/boneskull/gh-stack/issues/20)) ([2ad9b1b](https://github.com/boneskull/gh-stack/commit/2ad9b1bd284b599d393c6787387b98058116a040))

## [0.1.2](https://github.com/boneskull/gh-stack/compare/v0.1.1...v0.1.2) (2026-02-03)


### Miscellaneous Chores

* re-enable attestations; disable release immutability ([532a906](https://github.com/boneskull/gh-stack/commit/532a9066c3a51b04eeb1443d3d5214af41c40aa6))

## [0.1.1](https://github.com/boneskull/gh-stack/compare/v0.1.0...v0.1.1) (2026-02-03)


### Miscellaneous Chores

* give up on attestations ([1c8320a](https://github.com/boneskull/gh-stack/commit/1c8320a793c30c059250d42427e77e7592a0efc3))

## [0.1.0](https://github.com/boneskull/gh-stack/compare/v0.1.0-rc.4...v0.1.0) (2026-02-03)


### Miscellaneous Chores

* re-enable attestations ([3d89ea8](https://github.com/boneskull/gh-stack/commit/3d89ea8b4fa15e2de40999a5d257d5a7b6318004))

## [0.1.0-rc.4](https://github.com/boneskull/gh-stack/compare/v0.1.0-rc.3...v0.1.0-rc.4) (2026-02-03)


### Features

* **submit:** add interactive PR prompts and adopt existing PRs ([b03322d](https://github.com/boneskull/gh-stack/commit/b03322de694b283727037b37fa04cbcbb109f585))
* **sync:** detect parent branches missing from remote ([a992648](https://github.com/boneskull/gh-stack/commit/a992648a157e35695a52b66dfbec9a38f2f80495))
* **sync:** detect squash-merged branches and prompt for cleanup ([93484df](https://github.com/boneskull/gh-stack/commit/93484dfb867e1d7fe97e6e119f35f2e79d90b6bf))


### Bug Fixes

* address PR review comments ([2c9ae3f](https://github.com/boneskull/gh-stack/commit/2c9ae3fa4960b7597d43945386798648d373a445))
* clear macOS extended attributes in gh-install ([99923e8](https://github.com/boneskull/gh-stack/commit/99923e873034c0f4e9d90bc5d1be4f8204f08584))
* improve error message for untracked branches ([40b00d5](https://github.com/boneskull/gh-stack/commit/40b00d5dddc0c7e1f5623fbaca9c4ece5ef0f575))


### Miscellaneous Chores

* set release to v0.1.0-rc.4 ([ee92cc2](https://github.com/boneskull/gh-stack/commit/ee92cc2fe4126c9671e43158c89f6e69e3c8048f))

## [0.1.0-rc.3](https://github.com/boneskull/gh-stack/compare/v0.1.0-rc.2...v0.1.0-rc.3) (2026-02-01)


### Features

* **cmd:** add submit command for unified cascade, push, and PR workflow ([#11](https://github.com/boneskull/gh-stack/issues/11)) ([5d18fad](https://github.com/boneskull/gh-stack/commit/5d18fad87bfc77d7172c28111f8d16ebe7d89539))
* **cmd:** improve adopt command ergonomics ([#8](https://github.com/boneskull/gh-stack/issues/8)) ([10a604e](https://github.com/boneskull/gh-stack/commit/10a604e48b49af37fd11afd8a3ac13c6e06e8f79))
* handle squash-merged parent PRs with --onto rebase ([#10](https://github.com/boneskull/gh-stack/issues/10)) ([85a9cc5](https://github.com/boneskull/gh-stack/commit/85a9cc5ad18c13d578dd0183fb7bee4c2c4e8f28))


### Bug Fixes

* log display for first-level children ([c7cba03](https://github.com/boneskull/gh-stack/commit/c7cba03f62fed1949642989185687bbc85460a42))


### Miscellaneous Chores

* set next release to 0.1.0-rc.3 ([4ddf92d](https://github.com/boneskull/gh-stack/commit/4ddf92d2b52661c2d1d316db73936cce9b9ed895))

## [0.1.0-rc.2](https://github.com/boneskull/gh-stack/compare/v0.1.0-rc.1...v0.1.0-rc.2) (2026-01-27)


### Miscellaneous Chores

* **ci:** disable attestation ([6069681](https://github.com/boneskull/gh-stack/commit/6069681fa9a8324a280eecf127bf48525f0e4eed))

## [0.1.0-rc.1](https://github.com/boneskull/gh-stack/compare/v0.1.0-rc.0...v0.1.0-rc.1) (2026-01-26)


### Bug Fixes

* **ci:** try to fix release workflow ([bf86c42](https://github.com/boneskull/gh-stack/commit/bf86c427b05edc790941b86126a884e91a67d625))
* **release:** release 0.1.0-rc.1 ([108baac](https://github.com/boneskull/gh-stack/commit/108baaca44bc426de08c2176088843fbb42b142d))

## 0.1.0-rc.0 (2026-01-26)


### Features

* **cmd:** add abort command ([6311401](https://github.com/boneskull/gh-stack/commit/631140180ff8359c7deb4336a650c575ba94f853))
* **cmd:** add adopt command ([3ac8345](https://github.com/boneskull/gh-stack/commit/3ac8345974ba0d8db1be020c0558ee114a71d3ab))
* **cmd:** add cascade command ([c8d5ac9](https://github.com/boneskull/gh-stack/commit/c8d5ac9f587820342cc4eafd61a4ec0afcdfcbe5))
* **cmd:** add continue command ([d9ab43d](https://github.com/boneskull/gh-stack/commit/d9ab43d2a0473f98835dd43366617d520dd89345))
* **cmd:** add create command ([d709d01](https://github.com/boneskull/gh-stack/commit/d709d019de639b7f609aa90a62e353ed5d1a55e7))
* **cmd:** add init command ([11e2f69](https://github.com/boneskull/gh-stack/commit/11e2f693cba3b0a91520ade2ebe1b91edb5f7f96))
* **cmd:** add link command ([d2f31e6](https://github.com/boneskull/gh-stack/commit/d2f31e65933236293b90e68c6c48db2fd57e4a0e))
* **cmd:** add log command with tree visualization ([619c023](https://github.com/boneskull/gh-stack/commit/619c0230c30e6f075cdb2436abd99e6a549241aa))
* **cmd:** add orphan command ([902dd45](https://github.com/boneskull/gh-stack/commit/902dd4576c1bdff14ceda821fb9f885bfc83ac48))
* **cmd:** add pr command with GitHub integration ([9dcd6cf](https://github.com/boneskull/gh-stack/commit/9dcd6cfb83bcf0142828c22ad590f8e71ad181b9))
* **cmd:** add push command ([272214f](https://github.com/boneskull/gh-stack/commit/272214f9055842f9bca130dd383f60f41fe491a0))
* **cmd:** add sync command ([d5d652f](https://github.com/boneskull/gh-stack/commit/d5d652fce9f7b0297dd7b2c0a3021a44ed95262b))
* **cmd:** add unlink command ([3ffd9a0](https://github.com/boneskull/gh-stack/commit/3ffd9a004a36d5fe992d0b385a552a5ca1979874))
* **cmd:** add version flag ([6b6b123](https://github.com/boneskull/gh-stack/commit/6b6b1230c4599a9c8ed31e99d67a2b061bd237a4))
* **config:** add Config type with GetTrunk ([15b69ec](https://github.com/boneskull/gh-stack/commit/15b69ece536404107a58957fd3050d44ba44e212))
* **config:** add ListTrackedBranches ([394a614](https://github.com/boneskull/gh-stack/commit/394a614a9f5cf72bf396e63595c576b39c6c0ab7))
* **config:** add parent branch operations ([9693ab8](https://github.com/boneskull/gh-stack/commit/9693ab8fe33d026b19585a1cdb9e1f7685c8c1b1))
* **config:** add PR number operations ([9f71a45](https://github.com/boneskull/gh-stack/commit/9f71a45af05e24dd71727ca1f006aef44ac2945c))
* **config:** add SetTrunk ([c80429a](https://github.com/boneskull/gh-stack/commit/c80429a8439091c10f0318dd58f9d37b71b087db))
* **git:** add branch existence and creation ([6b889da](https://github.com/boneskull/gh-stack/commit/6b889dae73619803036561f7b84cffc2ace4c0b4))
* **git:** add Git type with CurrentBranch ([253f1bf](https://github.com/boneskull/gh-stack/commit/253f1bf6eb097978be5a6644bdf9f0b5a2e55863))
* **git:** add rebase operations ([12f20cb](https://github.com/boneskull/gh-stack/commit/12f20cb45ee2c8018bbda712409d1447d5df5541))
* **git:** add working tree status checks ([1e4c286](https://github.com/boneskull/gh-stack/commit/1e4c2861a75804e516bb45aeee57a0b02a917540))
* **github:** add CreateComment method ([eb96644](https://github.com/boneskull/gh-stack/commit/eb966449fa936695a03c747142cd44622e545215))
* **github:** add draft PR support ([c09b29a](https://github.com/boneskull/gh-stack/commit/c09b29a00c715469c2c8071931ef8dfcbfc68abf))
* **github:** add ListComments and UpdateComment methods ([891f333](https://github.com/boneskull/gh-stack/commit/891f3332638914ee91df4280000b0f9e30e698af))
* **github:** add stack comment generator ([f9748ec](https://github.com/boneskull/gh-stack/commit/f9748ece4a49f0dc43c72a291da7112f8c732530))
* **pr:** create drafts for stacked PRs and post comments ([bb144b2](https://github.com/boneskull/gh-stack/commit/bb144b2c4924b0a6073f67c5c9f0fc7772c689b9))
* **state:** add cascade state persistence ([0ee0d8e](https://github.com/boneskull/gh-stack/commit/0ee0d8eca4a610283922f1c4759185b61d4980c3))
* **sync:** update stack comments and manage draft status ([54e75a7](https://github.com/boneskull/gh-stack/commit/54e75a7fcb71f99ac619f61186f25a519aa86d91))
* **tree:** add traversal helpers ([ea3f67a](https://github.com/boneskull/gh-stack/commit/ea3f67a2bea00e57a5d7a9a1ad2216e8851c61f9))
* **tree:** add tree building from config ([c9f7b41](https://github.com/boneskull/gh-stack/commit/c9f7b41891acd7a63c84f1ad79c61daaef675bdc))


### Bug Fixes

* **ci:** trigger release workflow on main branch push ([21141bf](https://github.com/boneskull/gh-stack/commit/21141bfc1eec1ebb7c9464c375ef8877f76fb2b3))
* **ci:** upgrade to golangci-lint v2 for Go 1.25 support ([156b8df](https://github.com/boneskull/gh-stack/commit/156b8df3282140afe1424c0a6790fa03a7489d48))
* **lint:** resolve errcheck warnings, disable gosec ([c23fa81](https://github.com/boneskull/gh-stack/commit/c23fa8135d9e96e0bf42eb7cd6d5e5babc3095e6))
