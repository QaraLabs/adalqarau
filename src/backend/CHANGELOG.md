# Changelog

## [4.0.1](https://github.com/QaraLabs/adalqarau/compare/backend-v4.0.0...backend-v4.0.1) (2026-12-23)


### Bug Fixes

* **backend:** correct splitting rules, regional searches and the price refresh ([#10](https://github.com/QaraLabs/adalqarau/issues/10)) ([ba2354c](https://github.com/QaraLabs/adalqarau/commit/ba2354cd378513225824266f82116a34dfbe2768))

## [4.0.0](https://github.com/QaraLabs/adalqarau/compare/backend-v3.0.7...backend-v4.0.0) (2026-12-23)


### ⚠ BREAKING CHANGES

* **analytics:** most indicators change on the next build. Release the backend, publish a build, then release the frontend.

### Features

* **analytics:** flag unusually high prices instead of every deviation from a benchmark ([f19cb43](https://github.com/QaraLabs/adalqarau/commit/f19cb4373ff8f3d002366b986c09f8989a81fbfd))
* **backend:** compute the priority score without contracts whose parties are unknown ([f19cb43](https://github.com/QaraLabs/adalqarau/commit/f19cb4373ff8f3d002366b986c09f8989a81fbfd))
* **backend:** recalculate a build that lacks columns of the running release ([f19cb43](https://github.com/QaraLabs/adalqarau/commit/f19cb4373ff8f3d002366b986c09f8989a81fbfd))
* **frontend:** give every chart a table of its values ([f19cb43](https://github.com/QaraLabs/adalqarau/commit/f19cb4373ff8f3d002366b986c09f8989a81fbfd))
* **frontend:** show the usual range, the median and the boundary of a price ([f19cb43](https://github.com/QaraLabs/adalqarau/commit/f19cb4373ff8f3d002366b986c09f8989a81fbfd))


### Bug Fixes

* **analytics:** count no deleted contract and no withdrawn item ([f19cb43](https://github.com/QaraLabs/adalqarau/commit/f19cb4373ff8f3d002366b986c09f8989a81fbfd))
* **analytics:** link suppliers by real contacts only ([f19cb43](https://github.com/QaraLabs/adalqarau/commit/f19cb4373ff8f3d002366b986c09f8989a81fbfd))
* **analytics:** read the plan items of amended and terminated contracts as signed ([f19cb43](https://github.com/QaraLabs/adalqarau/commit/f19cb4373ff8f3d002366b986c09f8989a81fbfd))
* **backend:** export the rows and the order of the table ([f19cb43](https://github.com/QaraLabs/adalqarau/commit/f19cb4373ff8f3d002366b986c09f8989a81fbfd))
* **backend:** give access to all regions only by an explicit choice ([f19cb43](https://github.com/QaraLabs/adalqarau/commit/f19cb4373ff8f3d002366b986c09f8989a81fbfd))
* **backend:** keep the previous data when the source answers in part ([f19cb43](https://github.com/QaraLabs/adalqarau/commit/f19cb4373ff8f3d002366b986c09f8989a81fbfd))
* **backend:** keep users signed in while the database is unreachable ([f19cb43](https://github.com/QaraLabs/adalqarau/commit/f19cb4373ff8f3d002366b986c09f8989a81fbfd))
* **backend:** limit every indicator to the regions of the user ([f19cb43](https://github.com/QaraLabs/adalqarau/commit/f19cb4373ff8f3d002366b986c09f8989a81fbfd))
* **frontend:** make lists, charts and prints accessible and legible on a phone ([f19cb43](https://github.com/QaraLabs/adalqarau/commit/f19cb4373ff8f3d002366b986c09f8989a81fbfd))
* **frontend:** make the descriptions match the rules ([f19cb43](https://github.com/QaraLabs/adalqarau/commit/f19cb4373ff8f3d002366b986c09f8989a81fbfd))
* **frontend:** refuse calls of server functions from other origins ([f19cb43](https://github.com/QaraLabs/adalqarau/commit/f19cb4373ff8f3d002366b986c09f8989a81fbfd))
* **frontend:** show dates in Kazakhstan's calendar ([f19cb43](https://github.com/QaraLabs/adalqarau/commit/f19cb4373ff8f3d002366b986c09f8989a81fbfd))
* **frontend:** tell a failed load from an empty list ([f19cb43](https://github.com/QaraLabs/adalqarau/commit/f19cb4373ff8f3d002366b986c09f8989a81fbfd))


### Documentation

* describe a release, a failed build and a rollback ([f19cb43](https://github.com/QaraLabs/adalqarau/commit/f19cb4373ff8f3d002366b986c09f8989a81fbfd))

## [3.0.7](https://github.com/QaraLabs/adalqarau/compare/backend-v3.0.6...backend-v3.0.7) (2026-12-13)


### Performance Improvements

* cut redundant queries, parallelise fan-out reads and split heavy frontend chunks ([#3](https://github.com/QaraLabs/adalqarau/issues/3)) ([83b7a48](https://github.com/QaraLabs/adalqarau/commit/83b7a48b6a8323303f4025b5f9d05ff1ffa4a87a))


### Miscellaneous Chores

* prepare repository for publication ([ae153fc](https://github.com/QaraLabs/adalqarau/commit/ae153fc42e240db03f05c7108ac45702a11dd2bd))

## [3.0.6](https://github.com/QaraLabs/adalqarau/compare/backend-v3.0.5...backend-v3.0.6) (2026-11-21)


### Bug Fixes

* **backend:** stop operational Telegram alerts while error notifications are disabled ([#611](https://github.com/QaraLabs/adalqarau/issues/611)) ([c31de8f](https://github.com/QaraLabs/adalqarau/commit/c31de8fc3e5929a8cb3a339a15e87e04694ed0b6))

## [3.0.5](https://github.com/QaraLabs/adalqarau/compare/backend-v3.0.4...backend-v3.0.5) (2026-11-20)


### Bug Fixes

* **backend:** report a rejected Goszakup token once, with the reason the source gave ([#609](https://github.com/QaraLabs/adalqarau/issues/609)) ([5221358](https://github.com/QaraLabs/adalqarau/commit/52213583baa1c8f4edae5e524a1d2d0f09783219))

## [3.0.4](https://github.com/QaraLabs/adalqarau/compare/backend-v3.0.3...backend-v3.0.4) (2026-11-18)


### Bug Fixes

* **backend:** alert on a Goszakup outage only when it outlasts one run ([#605](https://github.com/QaraLabs/adalqarau/issues/605)) ([e27de8b](https://github.com/QaraLabs/adalqarau/commit/e27de8b7516dd641468f9322d87d016d6d42334c))
* **backend:** count each supplier and customer once in the market totals ([#608](https://github.com/QaraLabs/adalqarau/issues/608)) ([a805a0a](https://github.com/QaraLabs/adalqarau/commit/a805a0ad1f77aa80beec6a0dd9ac2aa8828563f3))

## [3.0.3](https://github.com/QaraLabs/adalqarau/compare/backend-v3.0.2...backend-v3.0.3) (2026-11-12)


### Bug Fixes

* **analytics:** choose active tender rows before reading them in full ([46f43c3](https://github.com/QaraLabs/adalqarau/commit/46f43c382dd192042c495daddd02b45fc487099d))
* **analytics:** list each company once in the company search ([#596](https://github.com/QaraLabs/adalqarau/issues/596)) ([4079775](https://github.com/QaraLabs/adalqarau/commit/4079775ebf4a4295993e94dec999d090d8bea17e))
* **backend:** show indicators 10 and 11 on the overview ([#594](https://github.com/QaraLabs/adalqarau/issues/594)) ([89b77e4](https://github.com/QaraLabs/adalqarau/commit/89b77e4e25c3dda89ea21917c16be7bb1805b2e2))
* say when a paid-without-act contract has several ENSTRU codes ([#597](https://github.com/QaraLabs/adalqarau/issues/597)) ([60c1feb](https://github.com/QaraLabs/adalqarau/commit/60c1feb48087218c84e9c928424c6485d27ba211))
* show evidence for every indicator in a company's signals ([#598](https://github.com/QaraLabs/adalqarau/issues/598)) ([b754373](https://github.com/QaraLabs/adalqarau/commit/b754373f1ae657952cd2ced4e72324c6e1a75f6d))


### Performance Improvements

* **backend:** read each export in one pass instead of paging it ([#599](https://github.com/QaraLabs/adalqarau/issues/599)) ([9394cee](https://github.com/QaraLabs/adalqarau/commit/9394cee8dbb99e953740add16a68b54c818d6e02))

## [3.0.2](https://github.com/QaraLabs/adalqarau/compare/backend-v3.0.1...backend-v3.0.2) (2026-11-05)


### Bug Fixes

* **backend:** stop ClickHouse memory spikes that failed page loads ([#588](https://github.com/QaraLabs/adalqarau/issues/588)) ([689d269](https://github.com/QaraLabs/adalqarau/commit/689d26960ef80d53a3554ae885f3ea2cad61f76c))

## [3.0.1](https://github.com/QaraLabs/adalqarau/compare/backend-v3.0.0...backend-v3.0.1) (2026-11-05)


### Bug Fixes

* **backend:** compare link concentration with share bands ([#585](https://github.com/QaraLabs/adalqarau/issues/585)) ([152d319](https://github.com/QaraLabs/adalqarau/commit/152d31987b2dfb84ef24142fe66ca65a5edd9196))

## [3.0.0](https://github.com/QaraLabs/adalqarau/compare/backend-v2.22.0...backend-v3.0.0) (2026-11-05)


### ⚠ BREAKING CHANGES

* remove the anomalous prepayment indicator ([#582](https://github.com/QaraLabs/adalqarau/issues/582))

### Features

* remove the anomalous prepayment indicator ([#582](https://github.com/QaraLabs/adalqarau/issues/582)) ([97ee594](https://github.com/QaraLabs/adalqarau/commit/97ee594e73c2f75dd7ac9414545475ec0e128784))


### Miscellaneous Chores

* turn the repository into the research monorepo ([#580](https://github.com/QaraLabs/adalqarau/issues/580)) ([c781884](https://github.com/QaraLabs/adalqarau/commit/c781884d5190d560c8171b3ca5e2c7ff1ee3ea7f))

## [2.22.0](https://github.com/QaraLabs/adalqarau/compare/backend-v2.21.2...backend-v2.22.0) (2026-11-05)


### Features

* **backend:** run background jobs and exports on River instead of a custom engine ([#577](https://github.com/QaraLabs/adalqarau/issues/577)) ([7a0463e](https://github.com/QaraLabs/adalqarau/commit/7a0463e0259bf012b76dd0ef9e834803e8b38633))

## [2.21.2](https://github.com/QaraLabs/adalqarau/compare/backend-v2.21.1...backend-v2.21.2) (2026-11-03)


### Bug Fixes

* **backend:** key company search cards by BIN and participant ([#573](https://github.com/QaraLabs/adalqarau/issues/573)) ([da83760](https://github.com/QaraLabs/adalqarau/commit/da837609cfaeb3a2ecadd156d506bfb9c70f4706))

## [2.21.1](https://github.com/QaraLabs/adalqarau/compare/backend-v2.21.0...backend-v2.21.1) (2026-11-02)


### Bug Fixes

* **backend:** make exports work end to end at production scale ([#572](https://github.com/QaraLabs/adalqarau/issues/572)) ([936b3d6](https://github.com/QaraLabs/adalqarau/commit/936b3d6c2b50b49de27ef1754f1ecac242e367c5))
* **backend:** retry slow active tender pages with smaller limits ([#568](https://github.com/QaraLabs/adalqarau/issues/568)) ([0743140](https://github.com/QaraLabs/adalqarau/commit/0743140b512daa1738fd88d9a269f08e6b9cd687))


### Documentation

* correct the agent guides and stale comments ([#571](https://github.com/QaraLabs/adalqarau/issues/571)) ([7806c0d](https://github.com/QaraLabs/adalqarau/commit/7806c0d66382663de758851b5dfe02adbdf7ad70))
* describe the backend as it runs now and prune unused configuration ([#570](https://github.com/QaraLabs/adalqarau/issues/570)) ([b4df538](https://github.com/QaraLabs/adalqarau/commit/b4df538ceafee07d566c75ce85963b52e35e2eb7))


### Code Refactoring

* **backend:** build indicator filters through one typed function ([#559](https://github.com/QaraLabs/adalqarau/issues/559)) ([88d35a7](https://github.com/QaraLabs/adalqarau/commit/88d35a767323e1581a663caa71950fb2becd3073))
* **backend:** delete internal/tools ([#565](https://github.com/QaraLabs/adalqarau/issues/565)) ([faab579](https://github.com/QaraLabs/adalqarau/commit/faab579ca40dbb74bfdf6d1e4a07b196ff9011bc))
* **backend:** drop const op and finish the smaller cleanups ([#567](https://github.com/QaraLabs/adalqarau/issues/567)) ([a892f10](https://github.com/QaraLabs/adalqarau/commit/a892f10406a57cc90ac58cca97a58b006b59b9e4))
* **backend:** group auth, admin, exports, Telegram and sync by feature ([#566](https://github.com/QaraLabs/adalqarau/issues/566)) ([0218c7d](https://github.com/QaraLabs/adalqarau/commit/0218c7d8ab2a55cd0c06a6cabb6c5d11c14457f4))
* **backend:** make apperror the only error type and localize errors in the frontend ([#562](https://github.com/QaraLabs/adalqarau/issues/562)) ([4632fcc](https://github.com/QaraLabs/adalqarau/commit/4632fcc60f59c7ec62f15753496e4d377832ce54))
* **backend:** pass loggers and contexts explicitly ([#564](https://github.com/QaraLabs/adalqarau/issues/564)) ([eb2729a](https://github.com/QaraLabs/adalqarau/commit/eb2729a2f4f6694e95e1761a309fe7df87271468))
* **backend:** rename the Argus service to analytics and its database to procurement ([#554](https://github.com/QaraLabs/adalqarau/issues/554)) ([f8456c4](https://github.com/QaraLabs/adalqarau/commit/f8456c4418b07958ce30911cda43a4d0a8287189))
* **backend:** serve table indicators through one generic path ([#560](https://github.com/QaraLabs/adalqarau/issues/560)) ([b6107bc](https://github.com/QaraLabs/adalqarau/commit/b6107bcaf8823a1921d96ee46bbe92271612c267))
* **backend:** wire each API feature in its own function ([#561](https://github.com/QaraLabs/adalqarau/issues/561)) ([30eb2aa](https://github.com/QaraLabs/adalqarau/commit/30eb2aa0a3a885ac20280d7ae0a59a2f169d8c8a))


### Tests

* **backend:** replace large mocks with fakes and fail on goroutine leaks ([#569](https://github.com/QaraLabs/adalqarau/issues/569)) ([8ed6972](https://github.com/QaraLabs/adalqarau/commit/8ed69720eb42296595d113e0beae9b2910ea9074))

## [2.21.0](https://github.com/QaraLabs/adalqarau/compare/backend-v2.20.0...backend-v2.21.0) (2026-11-02)


### Features

* **backend:** keep procurement facts in ClickHouse only ([#550](https://github.com/QaraLabs/adalqarau/issues/550)) ([c922d0d](https://github.com/QaraLabs/adalqarau/commit/c922d0d8c171704f29d3aace836efc2ec8d599ca))


### Bug Fixes

* **backend:** scope contract chains to the caller's regions ([#553](https://github.com/QaraLabs/adalqarau/issues/553)) ([b97fb58](https://github.com/QaraLabs/adalqarau/commit/b97fb58173c1d444d9008af854aa445181986f49))

## [2.20.0](https://github.com/QaraLabs/adalqarau/compare/backend-v2.19.0...backend-v2.20.0) (2026-10-30)


### Features

* **backend:** drop the PostgreSQL indicator and analytics tables ([#549](https://github.com/QaraLabs/adalqarau/issues/549)) ([82f52a1](https://github.com/QaraLabs/adalqarau/commit/82f52a10c4a4ba4ae9cf80938b02b94cb6d82468))


### Bug Fixes

* **backend:** let large exports finish and record their failures ([#551](https://github.com/QaraLabs/adalqarau/issues/551)) ([9182b86](https://github.com/QaraLabs/adalqarau/commit/9182b8666aad521d208da7abf919dfa8b2fb69df))

## [2.19.0](https://github.com/QaraLabs/adalqarau/compare/backend-v2.18.0...backend-v2.19.0) (2026-10-30)


### Features

* **backend:** serve every indicator from Argus and stop computing them in PostgreSQL ([#547](https://github.com/QaraLabs/adalqarau/issues/547)) ([952b238](https://github.com/QaraLabs/adalqarau/commit/952b238ea998b84973c258a9ae1630c79031e29d))


### Bug Fixes

* **backend:** fail instead of falling back on missing config and roles ([#546](https://github.com/QaraLabs/adalqarau/issues/546)) ([5a084b6](https://github.com/QaraLabs/adalqarau/commit/5a084b677ae5403d2318066376de2b3e9e8260f8))

## [2.18.0](https://github.com/QaraLabs/adalqarau/compare/backend-v2.17.3...backend-v2.18.0) (2026-10-29)


### Features

* **backend:** stop the PostgreSQL jobs whose tables Argus now serves ([#535](https://github.com/QaraLabs/adalqarau/issues/535)) ([790295f](https://github.com/QaraLabs/adalqarau/commit/790295f8a10d331b9ab9d4929cbe40f7dae292d2))


### Bug Fixes

* **argus:** divide unit prices in decimals for unit quantity anomalies ([#540](https://github.com/QaraLabs/adalqarau/issues/540)) ([da3984d](https://github.com/QaraLabs/adalqarau/commit/da3984dbc2acd1b5398448e7ba0ecadf358d59da))
* **infra:** stop the deploy from skipping Argus on a SIGPIPE race ([#537](https://github.com/QaraLabs/adalqarau/issues/537)) ([31785ff](https://github.com/QaraLabs/adalqarau/commit/31785ff793fa28ef9c969e6355070ac8eb987f0c))

## [2.17.3](https://github.com/QaraLabs/adalqarau/compare/backend-v2.17.2...backend-v2.17.3) (2026-10-29)


### Bug Fixes

* **backend:** read routed modules only from Argus, exports and company report included ([#533](https://github.com/QaraLabs/adalqarau/issues/533)) ([8bdbc2d](https://github.com/QaraLabs/adalqarau/commit/8bdbc2d44f935626f4917ddd461ede74383371de))

## [2.17.2](https://github.com/QaraLabs/adalqarau/compare/backend-v2.17.1...backend-v2.17.2) (2026-10-29)


### Bug Fixes

* **backend:** accept company_indicator_counts and company_risk in ARGUS_READ_MODULES ([#530](https://github.com/QaraLabs/adalqarau/issues/530)) ([67a7f97](https://github.com/QaraLabs/adalqarau/commit/67a7f97ad211743de299d9965056b25e18c1bff6))

## [2.17.1](https://github.com/QaraLabs/adalqarau/compare/backend-v2.17.0...backend-v2.17.1) (2026-10-29)


### Bug Fixes

* **backend:** clear cached indicator reads when an Argus build publishes ([#528](https://github.com/QaraLabs/adalqarau/issues/528)) ([28cd56f](https://github.com/QaraLabs/adalqarau/commit/28cd56f37ccad19b51c6e290bd67ad90658a5d24))

## [2.17.0](https://github.com/QaraLabs/adalqarau/compare/backend-v2.16.5...backend-v2.17.0) (2026-10-29)


### Features

* **backend:** add Argus, a ClickHouse service to take analytics load off Postgres ([#527](https://github.com/QaraLabs/adalqarau/issues/527)) ([949e27c](https://github.com/QaraLabs/adalqarau/commit/949e27c3cc52267cbc0c9fbb6d962cdf7a814927))
* **backend:** run background jobs on River with a nightly analysis pipeline ([#519](https://github.com/QaraLabs/adalqarau/issues/519)) ([f462b36](https://github.com/QaraLabs/adalqarau/commit/f462b36b6f97166a00f1b4ad690025122eb26ac4))

## [2.16.5](https://github.com/QaraLabs/adalqarau/compare/backend-v2.16.4...backend-v2.16.5) (2026-10-05)


### Bug Fixes

* apply suspicious-contract date and status filters ([600f6f8](https://github.com/QaraLabs/adalqarau/commit/600f6f82c25959743d6baac9e55b734b3cc19fcf))
* **backend:** make admin sync and export cleanup recoverable ([00e5768](https://github.com/QaraLabs/adalqarau/commit/00e5768297ed3fbdc8edef55b07ca265632fd7fb))
* **backend:** preserve unload filters and execution dates ([314a4dc](https://github.com/QaraLabs/adalqarau/commit/314a4dc284b1482088d78532fd3d8ca6e4ba48fe))
* **backend:** round-trip inclusive unload date filters ([7c7c295](https://github.com/QaraLabs/adalqarau/commit/7c7c295b1fa9b75a9ae4bc1eac562cacc42f625b))
* **backend:** version procurement scores and correct source eligibility ([0dc801b](https://github.com/QaraLabs/adalqarau/commit/0dc801b0fee4dc971632741af883f06914cac761))


### Miscellaneous Chores

* **deps:** bump golang from `512690a` to `f44f6e8` in /src/backend in the backend-images group across 1 directory ([#481](https://github.com/QaraLabs/adalqarau/issues/481)) ([f63a142](https://github.com/QaraLabs/adalqarau/commit/f63a1429f35125932500173ff560be5b180adb25))
* **deps:** bump the backend-images group across 1 directory with 2 updates ([01d65d1](https://github.com/QaraLabs/adalqarau/commit/01d65d1c724827702fc595ef39b8b4f1ee5d0a77))


### Code Refactoring

* simplify codebase and dependencies ([#490](https://github.com/QaraLabs/adalqarau/issues/490)) ([77c24b6](https://github.com/QaraLabs/adalqarau/commit/77c24b6456e42efb3dc0bd749688765424f65613))
* simplify development and backend infrastructure ([834c645](https://github.com/QaraLabs/adalqarau/commit/834c645aacd764819bb463a16b026a590ab57ff6))

## [2.16.4](https://github.com/QaraLabs/adalqarau/compare/backend-v2.16.3...backend-v2.16.4) (2026-09-10)


### Miscellaneous Chores

* **deps:** bump golang from 1.27.0 to 1.27.1 in /src/backend in the backend-images group ([#463](https://github.com/QaraLabs/adalqarau/issues/463)) ([88cb060](https://github.com/QaraLabs/adalqarau/commit/88cb0600a6b287f257ffe075762ffdd43da54b20))

## [2.16.3](https://github.com/QaraLabs/adalqarau/compare/backend-v2.16.2...backend-v2.16.3) (2026-09-08)


### Bug Fixes

* **backend:** invalidate joint bidder cache without evidence month ([d488b58](https://github.com/QaraLabs/adalqarau/commit/d488b582be211119c8f3e81d2d95b3e5bdf32312))
* **backend:** load joint bidder years from published counts ([9f0a125](https://github.com/QaraLabs/adalqarau/commit/9f0a1256c31c5a258189175ad5cb469d207cd3ee))

## [2.16.2](https://github.com/QaraLabs/adalqarau/compare/backend-v2.16.1...backend-v2.16.2) (2026-09-08)


### Bug Fixes

* **backend:** correct indicator evidence and accelerate company detail queries ([cc9e690](https://github.com/QaraLabs/adalqarau/commit/cc9e69023a2d9703884977fe93c8b2c8a8ed0ae3))

## [2.16.1](https://github.com/QaraLabs/adalqarau/compare/backend-v2.16.0...backend-v2.16.1) (2026-09-08)


### Bug Fixes

* **backend:** speed up company indicator lookups by BIN ([7ba756e](https://github.com/QaraLabs/adalqarau/commit/7ba756efb4a484e7780bbacebd94e2f22399e8bb))

## [2.16.0](https://github.com/QaraLabs/adalqarau/compare/backend-v2.15.4...backend-v2.16.0) (2026-09-07)


### Features

* **backend:** support all-year company indicators ordered by year ([bcb4c72](https://github.com/QaraLabs/adalqarau/commit/bcb4c72abb291b11255f652e846fcfd183c98e66))

## [2.15.4](https://github.com/QaraLabs/adalqarau/compare/backend-v2.15.3...backend-v2.15.4) (2026-09-07)


### Bug Fixes

* **backend:** preserve active tender lots and bound historical price queries ([1893943](https://github.com/QaraLabs/adalqarau/commit/18939430dd9cf462583626044ba2a6df7d311264))
* **backend:** recover tender customers from consistent lot data ([f914e3f](https://github.com/QaraLabs/adalqarau/commit/f914e3feceadcc19a5c305f19d05a8bd1cbd6568))

## [2.15.3](https://github.com/QaraLabs/adalqarau/compare/backend-v2.15.2...backend-v2.15.3) (2026-09-07)


### Bug Fixes

* **backend:** handle descending OWS cursors and bound active tender scans ([47df10e](https://github.com/QaraLabs/adalqarau/commit/47df10ed750bda916f3e314647e44f64e9ee897f))
* **backend:** restore indexed company search for national access ([26ad4ab](https://github.com/QaraLabs/adalqarau/commit/26ad4ab28987c6b2042124b4310a91d3a28fb5cf))

## [2.15.2](https://github.com/QaraLabs/adalqarau/compare/backend-v2.15.1...backend-v2.15.2) (2026-09-06)


### Bug Fixes

* **backend:** consume OAuth handoff codes atomically ([#443](https://github.com/QaraLabs/adalqarau/issues/443)) ([6360554](https://github.com/QaraLabs/adalqarau/commit/636055460c1967da081a9ed71e3810f39c6b2177))
* **backend:** enforce PostgreSQL integration checks in CI ([#444](https://github.com/QaraLabs/adalqarau/issues/444)) ([36fd0af](https://github.com/QaraLabs/adalqarau/commit/36fd0af0e95ec8f88cdfe93857dd84454b482428))
* **backend:** enforce regional company analytics and report inputs ([#447](https://github.com/QaraLabs/adalqarau/issues/447)) ([9a3a56f](https://github.com/QaraLabs/adalqarau/commit/9a3a56fb54e8328f5c4de0dbaf09a28cb8fa067f))
* **backend:** include shared reports in each requester history ([#455](https://github.com/QaraLabs/adalqarau/issues/455)) ([122f0b3](https://github.com/QaraLabs/adalqarau/commit/122f0b39d87730c239c66e3c0beb1c46e9a4d841))
* **backend:** preserve cron cleanup statement ([27ecbfb](https://github.com/QaraLabs/adalqarau/commit/27ecbfb09536938feb537048daf60700353089af))
* **backend:** prevent gaps in new archival task cursors ([#454](https://github.com/QaraLabs/adalqarau/issues/454)) ([16d422f](https://github.com/QaraLabs/adalqarau/commit/16d422f3899084696050ceb0f160139359d9773a))
* **backend:** reauthorize saved company report access ([#442](https://github.com/QaraLabs/adalqarau/issues/442)) ([471d189](https://github.com/QaraLabs/adalqarau/commit/471d1890b7c6613c85d1fb90427b2f11d9c91be7))
* **backend:** recover legacy tender dead letters on fresh observations ([#441](https://github.com/QaraLabs/adalqarau/issues/441)) ([4dcdbdc](https://github.com/QaraLabs/adalqarau/commit/4dcdbdc8ccf3a43ca8c19557716dbe93b47794d5))
* **backend:** reject stale contract snapshots atomically ([#445](https://github.com/QaraLabs/adalqarau/issues/445)) ([10af0ca](https://github.com/QaraLabs/adalqarau/commit/10af0cabf527a36b6e59e27a4f8ee3daae7f8dd9))
* **backend:** show financial year in company reports ([#448](https://github.com/QaraLabs/adalqarau/issues/448)) ([6e261f4](https://github.com/QaraLabs/adalqarau/commit/6e261f46c774be46aa5982dcef16b4a52b3d8724))


### Miscellaneous Chores

* **backend:** clear scheduled run history ([5718883](https://github.com/QaraLabs/adalqarau/commit/57188836c2fc355fe97b9c49ec817168c878ca6f))


### Tests

* **backend:** investigate active tender scan ceiling ([#453](https://github.com/QaraLabs/adalqarau/issues/453)) ([b041721](https://github.com/QaraLabs/adalqarau/commit/b04172192400e54e049a0548c1c2ebe71866b3ff))

## [2.15.1](https://github.com/QaraLabs/adalqarau/compare/backend-v2.15.0...backend-v2.15.1) (2026-09-04)


### Miscellaneous Chores

* **backend:** remove legacy cron checkpoints ([9815c23](https://github.com/QaraLabs/adalqarau/commit/9815c23a1cc052228550ede96939eddef5b3b21d))

## [2.15.0](https://github.com/QaraLabs/adalqarau/compare/backend-v2.14.6...backend-v2.15.0) (2026-09-04)


### Features

* **backend:** harden production architecture ([88a7ead](https://github.com/QaraLabs/adalqarau/commit/88a7eadb0a765824b3f69dd265b481a6377dab83))
* **backend:** strengthen procurement ingestion and operations ([402f4bf](https://github.com/QaraLabs/adalqarau/commit/402f4bfaae6b5374ec5d7d3d35af256b6ee23210))


### Bug Fixes

* **backend:** preserve migration statement boundaries ([f4ffb38](https://github.com/QaraLabs/adalqarau/commit/f4ffb384c22a4a02e394e06902e985c3b0c33f37))
* **backend:** protect only released migration history ([075142a](https://github.com/QaraLabs/adalqarau/commit/075142a86bd81d7856b431c6a1211c542b827787))

## [2.14.6](https://github.com/QaraLabs/adalqarau/compare/backend-v2.14.5...backend-v2.14.6) (2026-09-01)


### Miscellaneous Chores

* **deps:** bump the backend-images group in /src/backend with 2 updates ([#433](https://github.com/QaraLabs/adalqarau/issues/433)) ([41ea81c](https://github.com/QaraLabs/adalqarau/commit/41ea81c8969454f065a5513558f22c9d92c36533))
* prepare repository for public release ([#431](https://github.com/QaraLabs/adalqarau/issues/431)) ([e4be003](https://github.com/QaraLabs/adalqarau/commit/e4be003a6df545b6ad576a4ed6a4ba54820d4c83))

## [2.14.5](https://github.com/QaraLabs/adalqarau/compare/backend-v2.14.4...backend-v2.14.5) (2026-09-01)


### Bug Fixes

* **backend:** use legacy goszakup links in exports ([040e700](https://github.com/QaraLabs/adalqarau/commit/040e700c1e70b66443f34bf388c14e38c9280fe2))

## [2.14.4](https://github.com/QaraLabs/adalqarau/compare/backend-v2.14.3...backend-v2.14.4) (2026-08-27)


### Bug Fixes

* **backend:** optimize shared contact refresh ([fb5d127](https://github.com/QaraLabs/adalqarau/commit/fb5d127c6cc2c4f1081db953f2d9042c172985e2))

## [2.14.3](https://github.com/QaraLabs/adalqarau/compare/backend-v2.14.2...backend-v2.14.3) (2026-08-26)


### Bug Fixes

* **backend:** restore shared contact contracts ([bf2be99](https://github.com/QaraLabs/adalqarau/commit/bf2be9904821be297f9baa4c77f0cbb2b97ea3c1))

## [2.14.2](https://github.com/QaraLabs/adalqarau/compare/backend-v2.14.1...backend-v2.14.2) (2026-08-25)


### Bug Fixes

* **backend:** remove stale cron definitions ([3bd3e90](https://github.com/QaraLabs/adalqarau/commit/3bd3e909824e80f1ac7c08b45f253c768705697f))

## [2.14.1](https://github.com/QaraLabs/adalqarau/compare/backend-v2.14.0...backend-v2.14.1) (2026-08-25)


### Bug Fixes

* **backend:** handle cron jobs without runs ([67e9fd7](https://github.com/QaraLabs/adalqarau/commit/67e9fd79f72fd425f0fa18b48781f2bdd26d06ec))

## [2.14.0](https://github.com/QaraLabs/adalqarau/compare/backend-v2.13.0...backend-v2.14.0) (2026-08-25)


### Features

* **backend:** use Telegram webhooks and isolate indicator crons ([61e456f](https://github.com/QaraLabs/adalqarau/commit/61e456f8f424c4af3958cd8abfdbacebee8623bd))

## [2.13.0](https://github.com/QaraLabs/adalqarau/compare/backend-v2.12.3...backend-v2.13.0) (2026-08-24)


### Features

* consolidate PostgreSQL indicator runtime ([#416](https://github.com/QaraLabs/adalqarau/issues/416)) ([3cbb0b8](https://github.com/QaraLabs/adalqarau/commit/3cbb0b89516445779f7a574fb265a9f936ee723f))

## [2.12.3](https://github.com/QaraLabs/adalqarau/compare/backend-v2.12.2...backend-v2.12.3) (2026-08-23)


### Bug Fixes

* **backend:** simplify runtime dependencies ([1c9f463](https://github.com/QaraLabs/adalqarau/commit/1c9f463a7097f22b07f384cbb6c767bd7c7c0f4c))

## [2.12.2](https://github.com/QaraLabs/adalqarau/compare/backend-v2.12.1...backend-v2.12.2) (2026-08-23)


### Documentation

* refresh public repository guides ([b7bc6bf](https://github.com/QaraLabs/adalqarau/commit/b7bc6bf1807041f7ac96724c87c02ef8e7410c63))

## [2.12.1](https://github.com/QaraLabs/adalqarau/compare/backend-v2.12.0...backend-v2.12.1) (2026-08-23)


### Bug Fixes

* **backend:** align release image and simplify infrastructure ([bae1434](https://github.com/QaraLabs/adalqarau/commit/bae143459f8fc62e23e1b433130e901d385c645a))

## [2.12.0](https://github.com/QaraLabs/adalqarau/compare/backend-v2.11.1...backend-v2.12.0) (2026-08-23)


### Features

* migrate object storage to RustFS ([8bc4a69](https://github.com/QaraLabs/adalqarau/commit/8bc4a691aaee03cfbfba49387587c93adc8e2365))

## [2.11.1](https://github.com/QaraLabs/adalqarau/compare/backend-v2.11.0...backend-v2.11.1) (2026-08-21)


### Bug Fixes

* **backend:** harden runtime and sync correctness ([e883220](https://github.com/QaraLabs/adalqarau/commit/e883220080af00571ea44c29dfe245f8d9308830))

## [2.11.0](https://github.com/QaraLabs/adalqarau/compare/backend-v2.10.0...backend-v2.11.0) (2026-08-21)


### Features

* **backend:** establish production architecture ([e4aa879](https://github.com/QaraLabs/adalqarau/commit/e4aa879ac4057c76ea53c784a27e0dc10fe02317))

## [2.10.0](https://github.com/QaraLabs/adalqarau/compare/backend-v2.9.2...backend-v2.10.0) (2026-08-21)


### Features

* prepare source-available distribution ([c13b0bb](https://github.com/QaraLabs/adalqarau/commit/c13b0bb60253111ef46c341835f39090493cea97))

## [2.9.2](https://github.com/QaraLabs/adalqarau/compare/backend-v2.9.1...backend-v2.9.2) (2026-08-20)


### Bug Fixes

* **indicators:** align export access and taxonomy ([2e94f37](https://github.com/QaraLabs/adalqarau/commit/2e94f37077433c0aed53f4c1356a1a1def113c98))

## [2.9.1](https://github.com/QaraLabs/adalqarau/compare/backend-v2.9.0...backend-v2.9.1) (2026-08-20)


### Bug Fixes

* **backend:** remove legacy precision score field ([a5a2298](https://github.com/QaraLabs/adalqarau/commit/a5a2298278f4f86be0b3cb4ce0066f9d5775e4bc))

## [2.9.0](https://github.com/QaraLabs/adalqarau/compare/backend-v2.8.6...backend-v2.9.0) (2026-08-14)


### Features

* **frontend:** unify indicator dimensions ([#395](https://github.com/QaraLabs/adalqarau/issues/395)) ([2e0b378](https://github.com/QaraLabs/adalqarau/commit/2e0b37826d61225ae0405d1ccb6b6301aa230227))
* **protobuf:** expose indicator dimensions ([#390](https://github.com/QaraLabs/adalqarau/issues/390)) ([fc1697e](https://github.com/QaraLabs/adalqarau/commit/fc1697e4c1220d42a92806d8c7b037164eafea4b))


### Bug Fixes

* **indicators:** normalize roadmap signal tables ([#391](https://github.com/QaraLabs/adalqarau/issues/391)) ([b691ad4](https://github.com/QaraLabs/adalqarau/commit/b691ad4b54060dffb1fdfd60aeeca000a7f4f3dc))

## [2.8.6](https://github.com/QaraLabs/adalqarau/compare/backend-v2.8.5...backend-v2.8.6) (2026-08-13)


### Bug Fixes

* **ci:** resume active joint bidder deployments ([0188ba3](https://github.com/QaraLabs/adalqarau/commit/0188ba3ee085e57f818ca2c641951acfc671c6e3))

## [2.8.5](https://github.com/QaraLabs/adalqarau/compare/backend-v2.8.4...backend-v2.8.5) (2026-08-13)


### Bug Fixes

* **backend:** include empty roadmap filters ([afce2ee](https://github.com/QaraLabs/adalqarau/commit/afce2ee49765289426650a141613e2e83c6a5642))

## [2.8.4](https://github.com/QaraLabs/adalqarau/compare/backend-v2.8.3...backend-v2.8.4) (2026-08-13)


### Bug Fixes

* **backend:** refresh market stats independently ([f25b5ed](https://github.com/QaraLabs/adalqarau/commit/f25b5ed055c9fdb6002d50b11fd2d38326aa01c4))

## [2.8.3](https://github.com/QaraLabs/adalqarau/compare/backend-v2.8.2...backend-v2.8.3) (2026-08-13)


### Bug Fixes

* **backend:** unblock roadmap indicator refresh ([4362e91](https://github.com/QaraLabs/adalqarau/commit/4362e91d29511c7859086c1fbb6e9314d7886f7a))

## [2.8.2](https://github.com/QaraLabs/adalqarau/compare/backend-v2.8.1...backend-v2.8.2) (2026-08-12)


### Bug Fixes

* **backend:** bound multi-supplier materialization ([6db307b](https://github.com/QaraLabs/adalqarau/commit/6db307bde9eaea6707782c77bd6ffec0f880daa7))

## [2.8.1](https://github.com/QaraLabs/adalqarau/compare/backend-v2.8.0...backend-v2.8.1) (2026-08-11)


### Bug Fixes

* **backend:** expose roadmap indicator access ([8abd16b](https://github.com/QaraLabs/adalqarau/commit/8abd16bbd8b5e89c98b0b84da203c7c35778c8c8))

## [2.8.0](https://github.com/QaraLabs/adalqarau/compare/backend-v2.7.2...backend-v2.8.0) (2026-08-11)


### Features

* **backend:** publish roadmap risk indicators ([e2a7de8](https://github.com/QaraLabs/adalqarau/commit/e2a7de838470a3111ebdf3ebfc655aaf5664e28a))

## [2.7.2](https://github.com/QaraLabs/adalqarau/compare/backend-v2.7.1...backend-v2.7.2) (2026-08-10)


### Bug Fixes

* **backend:** report joint bidder packet progress ([6a87e70](https://github.com/QaraLabs/adalqarau/commit/6a87e70eb14b5b6a46cc067f18dfc96d7f8c8b12))

## [2.7.1](https://github.com/QaraLabs/adalqarau/compare/backend-v2.7.0...backend-v2.7.1) (2026-08-10)


### Bug Fixes

* **backend:** allow roadmap recalculation to finish ([8be3440](https://github.com/QaraLabs/adalqarau/commit/8be3440c0ea7db5b135c873c4f5774b6bcea0c59))
* **company-search:** include published indicator counts ([236b0cf](https://github.com/QaraLabs/adalqarau/commit/236b0cfee94e432ac5d8ab0489ce3134e9b67bf6))

## [2.7.0](https://github.com/QaraLabs/adalqarau/compare/backend-v2.6.1...backend-v2.7.0) (2026-08-09)


### Features

* **backend:** materialize roadmap corruption signals ([1796b9a](https://github.com/QaraLabs/adalqarau/commit/1796b9aea5732718eaca7fdb0e94fef712416a0a))

## [2.6.1](https://github.com/QaraLabs/adalqarau/compare/backend-v2.6.0...backend-v2.6.1) (2026-08-09)


### Bug Fixes

* **backend:** preserve indicator weight during migration ([224d66b](https://github.com/QaraLabs/adalqarau/commit/224d66be273a73df6c79e5f6bcc896c02d4cd5a6))

## [2.6.0](https://github.com/QaraLabs/adalqarau/compare/backend-v2.5.8...backend-v2.6.0) (2026-08-09)


### Features

* **backend:** detect dumping followed by early contract growth ([e9c78e2](https://github.com/QaraLabs/adalqarau/commit/e9c78e26c878a12c70a1f437c7859387a5d26308))


### Bug Fixes

* **frontend:** restore published indicator exports ([b5f81d1](https://github.com/QaraLabs/adalqarau/commit/b5f81d1366d039051cd82767b7afd80bb8191764))

## [2.5.8](https://github.com/QaraLabs/adalqarau/compare/backend-v2.5.7...backend-v2.5.8) (2026-08-03)


### Bug Fixes

* restore indicator pages after filter regressions ([132584b](https://github.com/QaraLabs/adalqarau/commit/132584b69cbacb1c8d86a9c8ba9b85a2e86b57e2))

## [2.5.7](https://github.com/QaraLabs/adalqarau/compare/backend-v2.5.6...backend-v2.5.7) (2026-08-03)


### Bug Fixes

* **backend:** preserve timezone in operational timestamps ([ff24447](https://github.com/QaraLabs/adalqarau/commit/ff244475637cf8269f94145945197a1200cce5d2))

## [2.5.6](https://github.com/QaraLabs/adalqarau/compare/backend-v2.5.5...backend-v2.5.6) (2026-08-03)


### Bug Fixes

* **backend:** restore contract fragmentation results ([f1b1b73](https://github.com/QaraLabs/adalqarau/commit/f1b1b73f9c7e20ec8833dab3e121a1296b2ebd49))

## [2.5.5](https://github.com/QaraLabs/adalqarau/compare/backend-v2.5.4...backend-v2.5.5) (2026-08-03)


### Bug Fixes

* **backend:** honor e2e auth environment ([57cf31f](https://github.com/QaraLabs/adalqarau/commit/57cf31f50494cdb9b6b316ce1110a87c75ed7bd5))

## [2.5.4](https://github.com/QaraLabs/adalqarau/compare/backend-v2.5.3...backend-v2.5.4) (2026-08-03)


### Bug Fixes

* **backend:** speed up fragmentation filter options ([ff0eef0](https://github.com/QaraLabs/adalqarau/commit/ff0eef08a9933b16b19757e7cf192c210545df2f))

## [2.5.3](https://github.com/QaraLabs/adalqarau/compare/backend-v2.5.2...backend-v2.5.3) (2026-08-02)


### Bug Fixes

* **backend:** fix errors with indicators ([567bc0c](https://github.com/QaraLabs/adalqarau/commit/567bc0c4cef97902102a17bb9cd116a3828e1d04))

## [2.5.2](https://github.com/QaraLabs/adalqarau/compare/backend-v2.5.1...backend-v2.5.2) (2026-08-02)


### Bug Fixes

* **backend:** accept numeric contract payment sums ([5f7fbb7](https://github.com/QaraLabs/adalqarau/commit/5f7fbb77ad6e22811e2e71204af4105c83f1cc3f))
* **backend:** allow deploy after workflow removal ([a4a85c5](https://github.com/QaraLabs/adalqarau/commit/a4a85c52070d9db33acf68e9d9c5b9fc77831874))

## [2.5.1](https://github.com/QaraLabs/adalqarau/compare/backend-v2.5.0...backend-v2.5.1) (2026-08-02)


### Bug Fixes

* **backend:** preserve generation operator variable binding ([a57f2e7](https://github.com/QaraLabs/adalqarau/commit/a57f2e7dc07221ccb7eb0f8ed696bc265fff9e28))

## [2.5.0](https://github.com/QaraLabs/adalqarau/compare/backend-v2.4.0...backend-v2.5.0) (2026-08-02)


### Features

* **backend:** ship read-only analytics data plane ([c274fff](https://github.com/QaraLabs/adalqarau/commit/c274fff5a0436f56ae33cf7e9e3739da0d285aa5))

## [2.4.0](https://github.com/QaraLabs/adalqarau/compare/backend-v2.3.1...backend-v2.4.0) (2026-08-01)


### Features

* **backend:** make analytics read-only and durable ([35300e4](https://github.com/QaraLabs/adalqarau/commit/35300e4912942425308a3bfd564b2f86deda9e66))


### Tests

* **backend:** cover forward migration prefixes ([87b5325](https://github.com/QaraLabs/adalqarau/commit/87b53254251479fa60db2060557391eee73648da))

## [2.3.1](https://github.com/QaraLabs/adalqarau/compare/backend-v2.3.0...backend-v2.3.1) (2026-08-01)


### Bug Fixes

* update migrations setup ([1ca507c](https://github.com/QaraLabs/adalqarau/commit/1ca507c5d2f9045c0516a68a83692e0a4e7a4636))

## [2.3.0](https://github.com/QaraLabs/adalqarau/compare/backend-v2.2.0...backend-v2.3.0) (2026-08-01)


### Features

* update auth ([22a0dbd](https://github.com/QaraLabs/adalqarau/commit/22a0dbd8f737012557d5dd8a17631947c5b74005))

## [2.2.0](https://github.com/QaraLabs/adalqarau/compare/backend-v2.1.0...backend-v2.2.0) (2026-07-31)


### Features

* update auth setup ([afb12aa](https://github.com/QaraLabs/adalqarau/commit/afb12aa15a6d284591f30bce462a809b396d07ef))

## [2.1.0](https://github.com/QaraLabs/adalqarau/compare/backend-v2.0.2...backend-v2.1.0) (2026-07-31)


### Features

* publish three risk indicators ([fea5e1e](https://github.com/QaraLabs/adalqarau/commit/fea5e1ee7797523faf19b2a3cae413dcf72c4b9a))

## [2.0.2](https://github.com/QaraLabs/adalqarau/compare/backend-v2.0.1...backend-v2.0.2) (2026-07-26)


### Bug Fixes

* **backend:** remove rollout transition artifacts ([464ae76](https://github.com/QaraLabs/adalqarau/commit/464ae76f087bb402cfe1adfb6aecc1596757783a))

## [2.0.1](https://github.com/QaraLabs/adalqarau/compare/backend-v2.0.0...backend-v2.0.1) (2026-07-26)


### Bug Fixes

* **backend:** preserve custom PostgreSQL image ([17d8926](https://github.com/QaraLabs/adalqarau/commit/17d892689efcc6cca1c19c57cb35aadaad2113df))

## [2.0.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.51.3...backend-v2.0.0) (2026-07-25)


### ⚠ BREAKING CHANGES

* **protobuf:** RiskIndicatorsService no longer exposes the retired pre-payment multiplier RPCs or their dedicated request and response messages.

### Features

* **protobuf:** remove retired pre-payment RPCs ([82bf3df](https://github.com/QaraLabs/adalqarau/commit/82bf3df6768e5ab2df2fd6e5a4254604cedb4175))


### Code Refactoring

* **backend:** isolate persistence behind repositories ([d69ccf9](https://github.com/QaraLabs/adalqarau/commit/d69ccf908fb628706befd8c15ac098dfe1d4742a))

## [1.51.3](https://github.com/QaraLabs/adalqarau/compare/backend-v1.51.2...backend-v1.51.3) (2026-07-23)


### Bug Fixes

* **backend:** document PostgreSQL activation recovery ([#335](https://github.com/QaraLabs/adalqarau/issues/335)) ([b1f6b80](https://github.com/QaraLabs/adalqarau/commit/b1f6b80f955753574fa8d034612e8a93a7120a95))

## [1.51.2](https://github.com/QaraLabs/adalqarau/compare/backend-v1.51.1...backend-v1.51.2) (2026-07-23)


### Performance Improvements

* **backend:** bound PostgreSQL workloads and deployment risk ([#333](https://github.com/QaraLabs/adalqarau/issues/333)) ([947bb1b](https://github.com/QaraLabs/adalqarau/commit/947bb1bcabfad620aa3e63cc250fc77893f9042c))
* bound interactive analysis latency ([#330](https://github.com/QaraLabs/adalqarau/issues/330)) ([5334a4b](https://github.com/QaraLabs/adalqarau/commit/5334a4b8afd420a40b4700ad89d917a87dbcd812))

## [1.51.1](https://github.com/QaraLabs/adalqarau/compare/backend-v1.51.0...backend-v1.51.1) (2026-07-16)


### Bug Fixes

* **backend:** default disabled E2E auth safely ([#328](https://github.com/QaraLabs/adalqarau/issues/328)) ([02d23f0](https://github.com/QaraLabs/adalqarau/commit/02d23f0bb87d7be2ddbf326a77531d72d880ae3c))
* **visualization:** restore protected yearly series ([#325](https://github.com/QaraLabs/adalqarau/issues/325)) ([b8a3fa3](https://github.com/QaraLabs/adalqarau/commit/b8a3fa32541959ec700be1b5275191ea15bf5945))


### Performance Improvements

* **api:** enforce latency SLO guardrails ([#329](https://github.com/QaraLabs/adalqarau/issues/329)) ([def16e6](https://github.com/QaraLabs/adalqarau/commit/def16e66627050078c57d2b876feec2534227226))

## [1.51.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.50.0...backend-v1.51.0) (2026-07-16)


### Features

* **e2e:** add isolated password-auth test harness ([#322](https://github.com/QaraLabs/adalqarau/issues/322)) ([6ab3ed8](https://github.com/QaraLabs/adalqarau/commit/6ab3ed85fb47d6244d780af4fafaaa000c1da7d4))

## [1.50.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.49.2...backend-v1.50.0) (2026-07-16)


### Features

* **visualization:** secure admin-only indicators across analytics ([#319](https://github.com/QaraLabs/adalqarau/issues/319)) ([cc06049](https://github.com/QaraLabs/adalqarau/commit/cc06049e7369c5b9d67ee9b29c56cde05081f434))

## [1.49.2](https://github.com/QaraLabs/adalqarau/compare/backend-v1.49.1...backend-v1.49.2) (2026-07-15)


### Bug Fixes

* **backend:** pass E2E marker configuration ([9629ad6](https://github.com/QaraLabs/adalqarau/commit/9629ad6597520a1acb5b40c866120fec1fac576e))
* **backend:** retain E2E marker configuration ([ee27cad](https://github.com/QaraLabs/adalqarau/commit/ee27cad39819c8583059465ce1ff425907a71b77))


### Miscellaneous Chores

* **frontend:** restore 5.37.0 release metadata ([6e56bc3](https://github.com/QaraLabs/adalqarau/commit/6e56bc38b5c7a4fa625caa4f646237a4b8c1bdf7))

## [1.49.1](https://github.com/QaraLabs/adalqarau/compare/backend-v1.49.0...backend-v1.49.1) (2026-07-15)


### Bug Fixes

* **backend:** apply mixed-role access in middleware ([c0ac760](https://github.com/QaraLabs/adalqarau/commit/c0ac76075475bc94cf08ee6fbe708a708c63e6fd))

## [1.49.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.48.3...backend-v1.49.0) (2026-07-15)


### Features

* **backend:** mark test-account notifications ([dadeaf4](https://github.com/QaraLabs/adalqarau/commit/dadeaf4a59c55e90709c893f99d0c87b0ef1ea89))


### Bug Fixes

* **backend:** preserve write access for mixed roles ([ebae183](https://github.com/QaraLabs/adalqarau/commit/ebae1831f9efaefd449b7e41323beb9b29711147))


### Documentation

* align architecture and test conventions ([fee40c6](https://github.com/QaraLabs/adalqarau/commit/fee40c6d08b1ed0a5ba01aa7aaa10524af96cc6e))


### Styles

* **backend:** normalize cron bootstrap imports ([d1a4310](https://github.com/QaraLabs/adalqarau/commit/d1a4310127c306117286a2dbf69c1d5b6bbf28e9))


### Miscellaneous Chores

* **build:** stop tracking generated and Nix files ([f4386fc](https://github.com/QaraLabs/adalqarau/commit/f4386fca8593a550a3b11e6e752aadf7cb4a8c04))


### Code Refactoring

* **backend:** extract oversized function responsibilities ([97111ec](https://github.com/QaraLabs/adalqarau/commit/97111ec6e8ece14038b4c131ef332667a2c30e60))
* **backend:** isolate command bootstrap adapters ([2b3d602](https://github.com/QaraLabs/adalqarau/commit/2b3d60295f07bf5b4118780009d04c11e36e050f))
* **backend:** keep cron composition in bootstrap ([e8814e1](https://github.com/QaraLabs/adalqarau/commit/e8814e1fa09e535ba4367d0222dc0b5f9852d41c))
* **backend:** move unload wiring to bootstrap ([0a6bf04](https://github.com/QaraLabs/adalqarau/commit/0a6bf0490368f3a01d5f58065b777fe39eecb295))
* **backend:** simplify suspicious contract scoring ([2147aac](https://github.com/QaraLabs/adalqarau/commit/2147aacd5f09abc4816f73cfe8db00a32bc613a2))
* **backend:** split company and unload workflows ([dd8304b](https://github.com/QaraLabs/adalqarau/commit/dd8304bc06514c09fd46952fbcc17644ed96eb22))


### Tests

* tighten service and API probe contracts ([859adf9](https://github.com/QaraLabs/adalqarau/commit/859adf94ddaa3fe40f5d75e2b8d544b6de9334ff))

## [1.48.3](https://github.com/QaraLabs/adalqarau/compare/backend-v1.48.2...backend-v1.48.3) (2026-07-15)


### Bug Fixes

* **backend:** harden startup and deployment ([73b28d6](https://github.com/QaraLabs/adalqarau/commit/73b28d6cd8992cfb8996ea0583a8942bd75c3853))
* **backend:** harden unload job processing ([acbf2ed](https://github.com/QaraLabs/adalqarau/commit/acbf2ed550732511d3b47e71969c30a17b973b3b))


### Continuous Integration

* enforce generation and full test gates ([2605214](https://github.com/QaraLabs/adalqarau/commit/26052149d32cfad5da4aaf74bb6073904c14a3d9))

## [1.48.2](https://github.com/QaraLabs/adalqarau/compare/backend-v1.48.1...backend-v1.48.2) (2026-07-14)


### Code Refactoring

* **backend:** enforce sqlc-only database access ([#311](https://github.com/QaraLabs/adalqarau/issues/311)) ([e55dbd4](https://github.com/QaraLabs/adalqarau/commit/e55dbd46fdebc66481557913b956aa6f7ebde995))

## [1.48.1](https://github.com/QaraLabs/adalqarau/compare/backend-v1.48.0...backend-v1.48.1) (2026-07-14)


### Performance Improvements

* **risk-indicators:** bound comparison query work ([2188e20](https://github.com/QaraLabs/adalqarau/commit/2188e205337acf9b04db44bad3497faceedb7369))

## [1.48.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.47.2...backend-v1.48.0) (2026-07-14)


### Features

* **risk-indicators:** make admin signals explainable ([a4b960e](https://github.com/QaraLabs/adalqarau/commit/a4b960eaf0766db81eadec90a1db640614a99de2))

## [1.47.2](https://github.com/QaraLabs/adalqarau/compare/backend-v1.47.1...backend-v1.47.2) (2026-07-14)


### Bug Fixes

* restore admin indicator sorting and local e2e ([#304](https://github.com/QaraLabs/adalqarau/issues/304)) ([a842477](https://github.com/QaraLabs/adalqarau/commit/a8424770a0465ffcca48bb418614a47e1af31756))

## [1.47.1](https://github.com/QaraLabs/adalqarau/compare/backend-v1.47.0...backend-v1.47.1) (2026-07-13)


### Bug Fixes

* harden admin-only risk indicators ([#301](https://github.com/QaraLabs/adalqarau/issues/301)) ([be585fe](https://github.com/QaraLabs/adalqarau/commit/be585fef74bbdaa2e02e37d83969c618c2f4a4a8))

## [1.47.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.46.1...backend-v1.47.0) (2026-07-09)


### Features

* add admin-gated risk indicators ([6308700](https://github.com/QaraLabs/adalqarau/commit/6308700fcc79621d09bd11a380e59b381237b8dc))


### Bug Fixes

* **backend:** restore contract sync pipeline ([d535441](https://github.com/QaraLabs/adalqarau/commit/d5354415c74a9a9c934fec49ecb06ec6961bebc3))

## [1.46.1](https://github.com/QaraLabs/adalqarau/compare/backend-v1.46.0...backend-v1.46.1) (2026-07-04)


### Bug Fixes

* **backend:** prevent cron scheduler pool starvation ([d47c3d2](https://github.com/QaraLabs/adalqarau/commit/d47c3d28bec659c94c47bad3b8bc4c7c4c673c8b))

## [1.46.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.45.7...backend-v1.46.0) (2026-07-02)


### Features

* update frontend ([e99ab90](https://github.com/QaraLabs/adalqarau/commit/e99ab902a13d77abcda24ab5136efcebf77432bd))

## [1.45.7](https://github.com/QaraLabs/adalqarau/compare/backend-v1.45.6...backend-v1.45.7) (2026-07-01)


### Bug Fixes

* **backend:** keep cron advisory locks session scoped ([323ef83](https://github.com/QaraLabs/adalqarau/commit/323ef838eab001b22ece08a3eac12ccb628ef2c5))

## [1.45.6](https://github.com/QaraLabs/adalqarau/compare/backend-v1.45.5...backend-v1.45.6) (2026-07-01)


### Bug Fixes

* **backend:** stabilize cron scheduling and locks ([313aa28](https://github.com/QaraLabs/adalqarau/commit/313aa28c73fcb1f11f2782afb3ce57fc71d4fc98))

## [1.45.5](https://github.com/QaraLabs/adalqarau/compare/backend-v1.45.4...backend-v1.45.5) (2026-06-30)


### Bug Fixes

* **backend:** scope regional indicator analytics by year ([5258857](https://github.com/QaraLabs/adalqarau/commit/52588579a04dfd4c719211667a6a6418454283af))

## [1.45.4](https://github.com/QaraLabs/adalqarau/compare/backend-v1.45.3...backend-v1.45.4) (2026-06-30)


### Bug Fixes

* **frontend:** hide misleading analytics charts ([1f67033](https://github.com/QaraLabs/adalqarau/commit/1f67033178d8a11cce4d4022c694ab8cfa2f12da))

## [1.45.3](https://github.com/QaraLabs/adalqarau/compare/backend-v1.45.2...backend-v1.45.3) (2026-06-30)


### Bug Fixes

* **backend:** preserve flusher in public cache middleware ([7878611](https://github.com/QaraLabs/adalqarau/commit/7878611e01b7d994e935d648d72b3d3ed889f0b8))

## [1.45.2](https://github.com/QaraLabs/adalqarau/compare/backend-v1.45.1...backend-v1.45.2) (2026-06-30)


### Bug Fixes

* **backend:** return participant distribution for explicit year ([070a093](https://github.com/QaraLabs/adalqarau/commit/070a0935ee8545db0669b327a776df71ff538fb3))

## [1.45.1](https://github.com/QaraLabs/adalqarau/compare/backend-v1.45.0...backend-v1.45.1) (2026-06-30)


### Bug Fixes

* **backend:** call anomalous price processor without column alias ([21baf41](https://github.com/QaraLabs/adalqarau/commit/21baf412378ea903d0a402e96328e9a5ded644ff))

## [1.45.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.44.0...backend-v1.45.0) (2026-06-30)


### Features

* **backend:** support anomalous price thresholds ([b79f2ed](https://github.com/QaraLabs/adalqarau/commit/b79f2ed334ff9f34733246d30ac4884293fcca3c))


### Bug Fixes

* **backend:** run cron jobs from runtime ([4b76129](https://github.com/QaraLabs/adalqarau/commit/4b76129e858a69cd7f35e5ad7cf918dde5c430b1))

## [1.44.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.43.0...backend-v1.44.0) (2026-06-29)


### Features

* **frontend:** explain extreme anomalous prices ([06d8d8b](https://github.com/QaraLabs/adalqarau/commit/06d8d8b7668be5f89d29cd2bf95b7b6153822654))

## [1.43.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.42.20...backend-v1.43.0) (2026-06-29)


### Features

* **backend:** remove realtime indicator recompute ([3acafba](https://github.com/QaraLabs/adalqarau/commit/3acafba3e0631a9f574e62bf4d73150a8e1ca2d8))

## [1.42.20](https://github.com/QaraLabs/adalqarau/compare/backend-v1.42.19...backend-v1.42.20) (2026-06-27)


### Bug Fixes

* **backend:** defer realtime refresh during backfill ([59bf5bf](https://github.com/QaraLabs/adalqarau/commit/59bf5bfcc858b25883d9ee967c323ec1f4eb10da))

## [1.42.19](https://github.com/QaraLabs/adalqarau/compare/backend-v1.42.18...backend-v1.42.19) (2026-06-27)


### Miscellaneous Chores

* **ci:** fix lint and test checks ([e3f59e3](https://github.com/QaraLabs/adalqarau/commit/e3f59e3a072f7fbc4397be59ca274d114d8b7f6b))

## [1.42.18](https://github.com/QaraLabs/adalqarau/compare/backend-v1.42.17...backend-v1.42.18) (2026-06-27)


### Bug Fixes

* **backend:** gate sync worker realtime indicators ([abc0637](https://github.com/QaraLabs/adalqarau/commit/abc0637a08edab150d46cab85a03462a187b1ca1))

## [1.42.17](https://github.com/QaraLabs/adalqarau/compare/backend-v1.42.16...backend-v1.42.17) (2026-06-27)


### Bug Fixes

* **backend:** add anomalous price comparison ([b540111](https://github.com/QaraLabs/adalqarau/commit/b540111c1187c735e540e54daf7484752a300d17))

## [1.42.16](https://github.com/QaraLabs/adalqarau/compare/backend-v1.42.15...backend-v1.42.16) (2026-06-27)


### Bug Fixes

* **backend:** return joint bidder contracts ([1465f42](https://github.com/QaraLabs/adalqarau/commit/1465f42dee50eafcc57c922035344e5ac4bdf2b0))

## [1.42.15](https://github.com/QaraLabs/adalqarau/compare/backend-v1.42.14...backend-v1.42.15) (2026-06-27)


### Bug Fixes

* **backend:** optimize indicator API performance ([8ff3311](https://github.com/QaraLabs/adalqarau/commit/8ff3311bea4e22736973e3922c260709c51556e0))

## [1.42.14](https://github.com/QaraLabs/adalqarau/compare/backend-v1.42.13...backend-v1.42.14) (2026-06-26)


### Bug Fixes

* **backend:** repair realtime indicator processing ([56912eb](https://github.com/QaraLabs/adalqarau/commit/56912eb2db35a2eb69d98427d6da6e72a9f8d694))

## [1.42.13](https://github.com/QaraLabs/adalqarau/compare/backend-v1.42.12...backend-v1.42.13) (2026-06-26)


### Bug Fixes

* **backend:** run joint bidders before heavy indicators ([9c1f4b2](https://github.com/QaraLabs/adalqarau/commit/9c1f4b2148eeae45ad6d496ad31f4620ca2cf690))

## [1.42.12](https://github.com/QaraLabs/adalqarau/compare/backend-v1.42.11...backend-v1.42.12) (2026-06-26)


### Bug Fixes

* **backend:** run suspicious recalculation before heavy indicators ([8f1436e](https://github.com/QaraLabs/adalqarau/commit/8f1436e39b3b7965ca1430065fe8cc18acf018e4))

## [1.42.11](https://github.com/QaraLabs/adalqarau/compare/backend-v1.42.10...backend-v1.42.11) (2026-06-26)


### Bug Fixes

* **backend:** run suspicious recalculation before partnership analytics ([2659db9](https://github.com/QaraLabs/adalqarau/commit/2659db956f2ed6c25360ab2c696e3224259e50c2))

## [1.42.10](https://github.com/QaraLabs/adalqarau/compare/backend-v1.42.9...backend-v1.42.10) (2026-06-26)


### Bug Fixes

* **backend:** recalculate suspicious contracts in sync worker ([520a997](https://github.com/QaraLabs/adalqarau/commit/520a997236195c85a1a28eecb94cf1ed587178aa))

## [1.42.9](https://github.com/QaraLabs/adalqarau/compare/backend-v1.42.8...backend-v1.42.9) (2026-06-26)


### Bug Fixes

* **backend:** disable cache for realtime analytics ([8001f6b](https://github.com/QaraLabs/adalqarau/commit/8001f6b02a851872f668486c71b9526997c88ac1))

## [1.42.8](https://github.com/QaraLabs/adalqarau/compare/backend-v1.42.7...backend-v1.42.8) (2026-06-26)


### Bug Fixes

* **backend:** generate ids for anomalous indicators ([20c8cb2](https://github.com/QaraLabs/adalqarau/commit/20c8cb286d6fa6fe4ce0c8b5280f41106ba7a11d))

## [1.42.7](https://github.com/QaraLabs/adalqarau/compare/backend-v1.42.6...backend-v1.42.7) (2026-06-26)


### Bug Fixes

* **backend:** avoid locking analytics reads during refresh ([e5a8d8d](https://github.com/QaraLabs/adalqarau/commit/e5a8d8d502d0c95ce10f691201d097360679a1f3))

## [1.42.6](https://github.com/QaraLabs/adalqarau/compare/backend-v1.42.5...backend-v1.42.6) (2026-06-26)


### Bug Fixes

* **backend:** refresh analytics aggregates atomically ([d485be8](https://github.com/QaraLabs/adalqarau/commit/d485be8c60cf59d4cad56092c2729682955323b4))

## [1.42.5](https://github.com/QaraLabs/adalqarau/compare/backend-v1.42.4...backend-v1.42.5) (2026-06-26)


### Bug Fixes

* **backend:** run contract sync sources independently ([8d09ee4](https://github.com/QaraLabs/adalqarau/commit/8d09ee499d5fdca259cfc293c604ff42c0051018))

## [1.42.4](https://github.com/QaraLabs/adalqarau/compare/backend-v1.42.3...backend-v1.42.4) (2026-06-25)


### Bug Fixes

* **backend:** process unloads outside sync loop ([1d5d642](https://github.com/QaraLabs/adalqarau/commit/1d5d6428f929fe772eef5f000ae8278996287ac4))

## [1.42.3](https://github.com/QaraLabs/adalqarau/compare/backend-v1.42.2...backend-v1.42.3) (2026-06-25)


### Bug Fixes

* **backend:** allow empty indicator facets ([b0256f2](https://github.com/QaraLabs/adalqarau/commit/b0256f26022864484a23821603a77cff1ecba278))

## [1.42.2](https://github.com/QaraLabs/adalqarau/compare/backend-v1.42.1...backend-v1.42.2) (2026-06-25)


### Bug Fixes

* **backend:** store unload request JSON as text ([b7b72f7](https://github.com/QaraLabs/adalqarau/commit/b7b72f72cc19ede1d3b9a84ed236a198cfe3d7ef))

## [1.42.1](https://github.com/QaraLabs/adalqarau/compare/backend-v1.42.0...backend-v1.42.1) (2026-06-25)


### Bug Fixes

* **backend:** correct analytics indicator region labels ([bb028f3](https://github.com/QaraLabs/adalqarau/commit/bb028f340e6c9e4d068c6945c23daf6f1e1eb92e))

## [1.42.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.41.2...backend-v1.42.0) (2026-06-25)


### Features

* **backend:** process analytics and exports in sync worker ([47e7d87](https://github.com/QaraLabs/adalqarau/commit/47e7d87fb59d6c95aaa274f94aa331ffb6e30f46))

## [1.41.2](https://github.com/QaraLabs/adalqarau/compare/backend-v1.41.1...backend-v1.41.2) (2026-06-25)


### Bug Fixes

* **backend:** populate company risk views without concurrent refresh ([463a681](https://github.com/QaraLabs/adalqarau/commit/463a681c3d33add1f9b198a74b6884d992252896))

## [1.41.1](https://github.com/QaraLabs/adalqarau/compare/backend-v1.41.0...backend-v1.41.1) (2026-06-25)


### Bug Fixes

* **backend:** guard task and risk view queries against schema/runtime issues ([093dd78](https://github.com/QaraLabs/adalqarau/commit/093dd7815f59de5cfd4cbfc81552b3e1fde1659a))

## [1.41.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.40.0...backend-v1.41.0) (2026-06-25)


### Features

* **backend:** process archival contracts in single sync worker loop ([9485b7e](https://github.com/QaraLabs/adalqarau/commit/9485b7e90f8f2b144373c14b0f545491aecc98ec))

## [1.40.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.39.1...backend-v1.40.0) (2026-06-25)


### Features

* **backend:** rebuild contract sync runtime ([039c6c0](https://github.com/QaraLabs/adalqarau/commit/039c6c0a0af28355a34725d2b854031060ca9bbf))

## [1.39.1](https://github.com/QaraLabs/adalqarau/compare/backend-v1.39.0...backend-v1.39.1) (2026-06-24)


### Bug Fixes

* **backend:** release guarded hatchet deploy ([13a6b57](https://github.com/QaraLabs/adalqarau/commit/13a6b575a4185e493f8e7ceee6047f77b8dbd023))

## [1.39.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.38.1...backend-v1.39.0) (2026-06-24)


### Features

* **backend:** consolidate production runtime ([a97d5d6](https://github.com/QaraLabs/adalqarau/commit/a97d5d6f06ea5ba808b5ba9770758301f81e4a68))

## [1.38.1](https://github.com/QaraLabs/adalqarau/compare/backend-v1.38.0...backend-v1.38.1) (2026-06-24)


### Bug Fixes

* **auth:** issue Authula session cookie after OAuth ([3dc407e](https://github.com/QaraLabs/adalqarau/commit/3dc407edd43aa532a1facefb9b0651bcf2f77a36))

## [1.38.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.37.7...backend-v1.38.0) (2026-06-24)


### Features

* **auth:** make Authula sessions authoritative ([d486366](https://github.com/QaraLabs/adalqarau/commit/d486366a69e4a10b8ae804cc2ee8a1b5b1aee63a))

## [1.37.7](https://github.com/QaraLabs/adalqarau/compare/backend-v1.37.6...backend-v1.37.7) (2026-06-24)


### Bug Fixes

* **frontend:** simplify auth session handling ([af9de19](https://github.com/QaraLabs/adalqarau/commit/af9de19c19713e5966d6db73a68562e89687deec))

## [1.37.6](https://github.com/QaraLabs/adalqarau/compare/backend-v1.37.5...backend-v1.37.6) (2026-06-24)


### Miscellaneous Chores

* **backend:** sync generated protobuf artifacts ([93b6c35](https://github.com/QaraLabs/adalqarau/commit/93b6c355edc85a5bb23f8d3b34fb6616e8f2608a))

## [1.37.5](https://github.com/QaraLabs/adalqarau/compare/backend-v1.37.4...backend-v1.37.5) (2026-06-24)


### Bug Fixes

* **auth:** preserve google user roles on login ([24bc500](https://github.com/QaraLabs/adalqarau/commit/24bc50096072a18db1d60656c2c737e79a1320c9))
* **auth:** restore google viewer onboarding ([e59583b](https://github.com/QaraLabs/adalqarau/commit/e59583b49dbd202607adf455ec7cc0b2c8ea7374))

## [1.37.4](https://github.com/QaraLabs/adalqarau/compare/backend-v1.37.3...backend-v1.37.4) (2026-06-24)


### Miscellaneous Chores

* remove duplicate ([85881ff](https://github.com/QaraLabs/adalqarau/commit/85881ff4811b7391939dfc5999fa8f00ce74c673))

## [1.37.3](https://github.com/QaraLabs/adalqarau/compare/backend-v1.37.2...backend-v1.37.3) (2026-06-24)


### Bug Fixes

* **frontend:** use worker-safe connect transport ([f75d31c](https://github.com/QaraLabs/adalqarau/commit/f75d31cf3dc9ba94c0385339e0486f8a15bb5172))

## [1.37.2](https://github.com/QaraLabs/adalqarau/compare/backend-v1.37.1...backend-v1.37.2) (2026-06-24)


### Bug Fixes

* allow all regions by default ([b94c36b](https://github.com/QaraLabs/adalqarau/commit/b94c36bf453afc7c80ae0394ff6c6fbb60e8e482))

## [1.37.1](https://github.com/QaraLabs/adalqarau/compare/backend-v1.37.0...backend-v1.37.1) (2026-06-24)


### Bug Fixes

* **auth:** support google-only viewer accounts ([ff03e09](https://github.com/QaraLabs/adalqarau/commit/ff03e09722da67dc907c8e9afbed148ec0bdd6a8))

## [1.37.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.36.0...backend-v1.37.0) (2026-06-23)


### Features

* **auth:** add Authula Google OAuth and server-side API session bridge ([0fee17b](https://github.com/QaraLabs/adalqarau/commit/0fee17b5c4b9df062fd5855b9f4b3ca8cabbb4ad))

## [1.36.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.35.4...backend-v1.36.0) (2026-06-23)


### Features

* **frontend:** expand public analytics period ([7a2b8a2](https://github.com/QaraLabs/adalqarau/commit/7a2b8a2ddc20937095c79ccf2fc8612b10722cd8))

## [1.35.4](https://github.com/QaraLabs/adalqarau/compare/backend-v1.35.3...backend-v1.35.4) (2026-06-22)


### Bug Fixes

* **backend:** speed up archival contract sync ([a6e1736](https://github.com/QaraLabs/adalqarau/commit/a6e173629ac9d6de9a901c8ec661d80cc4342b36))

## [1.35.3](https://github.com/QaraLabs/adalqarau/compare/backend-v1.35.2...backend-v1.35.3) (2026-06-22)


### Bug Fixes

* **backend:** serialize archival contract sync ([e1cc76d](https://github.com/QaraLabs/adalqarau/commit/e1cc76d5cf96826c8e967ea406d997f742347fee))

## [1.35.2](https://github.com/QaraLabs/adalqarau/compare/backend-v1.35.1...backend-v1.35.2) (2026-06-22)


### Bug Fixes

* **backend:** sync archival contracts ([ab63788](https://github.com/QaraLabs/adalqarau/commit/ab63788d1d538f209b5d3b694eac76899a94475d))

## [1.35.1](https://github.com/QaraLabs/adalqarau/compare/backend-v1.35.0...backend-v1.35.1) (2026-06-22)


### Bug Fixes

* **backend:** resync contracts by financial year ([0b80a97](https://github.com/QaraLabs/adalqarau/commit/0b80a97ecf36d2ccc79f81180220fd0779b4b9ad))

## [1.35.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.34.9...backend-v1.35.0) (2026-06-20)


### Features

* **backend:** add durable contract sync pipeline ([b44fffc](https://github.com/QaraLabs/adalqarau/commit/b44fffca6a6587feda1ab26424574f6c590c2eb2))


### Bug Fixes

* **backend:** cast enstru price payload to jsonb ([915ac13](https://github.com/QaraLabs/adalqarau/commit/915ac13dbf75eece677debc02c576fa2455b9a17))
* **backend:** decode enstru price json bytes ([dc87419](https://github.com/QaraLabs/adalqarau/commit/dc87419acc02609bf0e48a3c652a7f9af430ac5f))
* **backend:** increase contract backfill throughput ([53327c6](https://github.com/QaraLabs/adalqarau/commit/53327c695937ef46a7bbc717585c60375e0808eb))
* **backend:** move maintenance crons to hatchet ([3518821](https://github.com/QaraLabs/adalqarau/commit/35188214fb317e86a097bb1aad7fbed4b1547242))
* **backend:** repair pre-rebuild migrations ([299a52c](https://github.com/QaraLabs/adalqarau/commit/299a52c7495daf97f63d8474b9f3675b95b175ae))
* **backend:** retry goszakup contract batch fetch ([5cb6fb0](https://github.com/QaraLabs/adalqarau/commit/5cb6fb0d6ecc19001744ee1740be3afac98b5cb3))
* **backend:** retry transient goszakup price errors ([16034db](https://github.com/QaraLabs/adalqarau/commit/16034db4b088593c83ce7ce64b76cc910c56d337))
* **backend:** stabilize contract backfill scheduling ([6182d44](https://github.com/QaraLabs/adalqarau/commit/6182d441920c121f5367d13d171ecbaac20bb844))


### Miscellaneous Chores

* **release:** restore backend production image [skip ci] ([2dfad91](https://github.com/QaraLabs/adalqarau/commit/2dfad916aea724881d729ff3085857cc0b137cf5))
* **trunk:** release backend 1.32.10 ([#206](https://github.com/QaraLabs/adalqarau/issues/206)) ([df7eadd](https://github.com/QaraLabs/adalqarau/commit/df7eadd812bce0d012470f64388b10879cfb1f0d))
* **trunk:** release backend 1.32.9 ([#203](https://github.com/QaraLabs/adalqarau/issues/203)) ([893dd96](https://github.com/QaraLabs/adalqarau/commit/893dd96d97abfaf952a7ff384b0e04d16eda9afa))
* **trunk:** release backend 1.33.0 ([#207](https://github.com/QaraLabs/adalqarau/issues/207)) ([0c05bd3](https://github.com/QaraLabs/adalqarau/commit/0c05bd30b5ab598c9988931d96e40471a5aa839c))
* **trunk:** release backend 1.34.0 ([#208](https://github.com/QaraLabs/adalqarau/issues/208)) ([f7cbd99](https://github.com/QaraLabs/adalqarau/commit/f7cbd99a0843bdb6a10ae7c6c60860367704de16))
* **trunk:** release backend 1.34.0 ([#209](https://github.com/QaraLabs/adalqarau/issues/209)) ([755549d](https://github.com/QaraLabs/adalqarau/commit/755549d66b2a5a30c003d737f170bb1f78c84547))


### Code Refactoring

* **backend:** use sqlc in services ([30a1394](https://github.com/QaraLabs/adalqarau/commit/30a13940e69f7acc3ce2c77401b12e3e47dd6eb7))

## [1.34.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.33.0...backend-v1.34.0) (2026-06-20)


### Features

* **backend:** add durable contract sync pipeline ([b44fffc](https://github.com/QaraLabs/adalqarau/commit/b44fffca6a6587feda1ab26424574f6c590c2eb2))
* **backend:** collect kazakh procurement text ([6946ea9](https://github.com/QaraLabs/adalqarau/commit/6946ea9f2186879ef77cc2e019596713d1fe4fe7))
* **backend:** expose kazakh trade method analytics ([d207709](https://github.com/QaraLabs/adalqarau/commit/d207709a214ac184ebd99c2663423c4d2c30a1ea))


### Bug Fixes

* **backend:** align Go style guide linting ([c6083c2](https://github.com/QaraLabs/adalqarau/commit/c6083c2c820684b5d6db4421f774eeb35a1c90d9))
* **backend:** cast enstru price payload to jsonb ([915ac13](https://github.com/QaraLabs/adalqarau/commit/915ac13dbf75eece677debc02c576fa2455b9a17))
* **backend:** decode enstru price json bytes ([dc87419](https://github.com/QaraLabs/adalqarau/commit/dc87419acc02609bf0e48a3c652a7f9af430ac5f))
* **backend:** increase contract backfill throughput ([53327c6](https://github.com/QaraLabs/adalqarau/commit/53327c695937ef46a7bbc717585c60375e0808eb))
* **backend:** move maintenance crons to hatchet ([3518821](https://github.com/QaraLabs/adalqarau/commit/35188214fb317e86a097bb1aad7fbed4b1547242))
* **backend:** prevent trade method identity exhaustion ([e3726c8](https://github.com/QaraLabs/adalqarau/commit/e3726c8157a1b98249ff92eef7e17df0a6393836))
* **backend:** repair pre-rebuild migrations ([299a52c](https://github.com/QaraLabs/adalqarau/commit/299a52c7495daf97f63d8474b9f3675b95b175ae))
* **backend:** retry goszakup contract batch fetch ([5cb6fb0](https://github.com/QaraLabs/adalqarau/commit/5cb6fb0d6ecc19001744ee1740be3afac98b5cb3))
* **backend:** retry transient goszakup price errors ([16034db](https://github.com/QaraLabs/adalqarau/commit/16034db4b088593c83ce7ce64b76cc910c56d337))
* **backend:** return nil after contract detail inserts ([d395407](https://github.com/QaraLabs/adalqarau/commit/d3954073820d9643c7cc04b67a3ba2602c50cd20))
* **backend:** return nil after partnership count scan ([27b72a4](https://github.com/QaraLabs/adalqarau/commit/27b72a47ce9a2023e733732164dc29671c1c6e85))
* **backend:** split frequent cobidders jobs ([dd0a251](https://github.com/QaraLabs/adalqarau/commit/dd0a251b2f5954fdd11df32331906ad1758dad18))
* **backend:** stabilize contract backfill scheduling ([6182d44](https://github.com/QaraLabs/adalqarau/commit/6182d441920c121f5367d13d171ecbaac20bb844))
* **backend:** stabilize hatchet heavy jobs ([e433964](https://github.com/QaraLabs/adalqarau/commit/e433964ade545a40d2ac46bc7d0b9747a4708aa4))
* **backend:** stabilize kazakh text migration ([23ec66d](https://github.com/QaraLabs/adalqarau/commit/23ec66d6fa81292dc9cc379f7d6ef11171ed4acf))
* **backend:** stop treating successful hatchet jobs as failed ([2149080](https://github.com/QaraLabs/adalqarau/commit/214908092043a67894ab708c7bc5a1c5626d9f42))


### Documentation

* improve agent instructions ([c2cce7a](https://github.com/QaraLabs/adalqarau/commit/c2cce7a6b6467212465290f4cca6dc2c8f5ecb08))


### Miscellaneous Chores

* **release:** restore backend production image [skip ci] ([2dfad91](https://github.com/QaraLabs/adalqarau/commit/2dfad916aea724881d729ff3085857cc0b137cf5))
* **trunk:** release backend 1.30.3 ([#149](https://github.com/QaraLabs/adalqarau/issues/149)) ([4dde382](https://github.com/QaraLabs/adalqarau/commit/4dde38245190833f6174dc5f53971a938dcd5f01))
* **trunk:** release backend 1.31.0 ([#150](https://github.com/QaraLabs/adalqarau/issues/150)) ([bbe19a4](https://github.com/QaraLabs/adalqarau/commit/bbe19a4d721150b5497cbc8cec926e7e17a96069))
* **trunk:** release backend 1.31.1 ([#152](https://github.com/QaraLabs/adalqarau/issues/152)) ([29650a1](https://github.com/QaraLabs/adalqarau/commit/29650a1566c13a337ca666cf8e8ae7d7b45dcca7))
* **trunk:** release backend 1.32.0 ([#153](https://github.com/QaraLabs/adalqarau/issues/153)) ([607081d](https://github.com/QaraLabs/adalqarau/commit/607081d5c0fa34510d724bec815710c2923c4d66))
* **trunk:** release backend 1.32.1 ([#156](https://github.com/QaraLabs/adalqarau/issues/156)) ([2049ef3](https://github.com/QaraLabs/adalqarau/commit/2049ef3faee10f62f075c6bdd3d354a8b47fe8f9))
* **trunk:** release backend 1.32.10 ([#206](https://github.com/QaraLabs/adalqarau/issues/206)) ([df7eadd](https://github.com/QaraLabs/adalqarau/commit/df7eadd812bce0d012470f64388b10879cfb1f0d))
* **trunk:** release backend 1.32.2 ([#157](https://github.com/QaraLabs/adalqarau/issues/157)) ([63d993a](https://github.com/QaraLabs/adalqarau/commit/63d993a7220d11a2f5f897bef26e8cfd86bcbb7b))
* **trunk:** release backend 1.32.3 ([#163](https://github.com/QaraLabs/adalqarau/issues/163)) ([d726e9b](https://github.com/QaraLabs/adalqarau/commit/d726e9b17fc8fed71de7b22bd00f533c1a7abd59))
* **trunk:** release backend 1.32.4 ([#165](https://github.com/QaraLabs/adalqarau/issues/165)) ([1cbc357](https://github.com/QaraLabs/adalqarau/commit/1cbc357d63803fc9caf3d33a4679827a049d6319))
* **trunk:** release backend 1.32.5 ([#166](https://github.com/QaraLabs/adalqarau/issues/166)) ([c01d88f](https://github.com/QaraLabs/adalqarau/commit/c01d88f23b41868f61a4301fe5a5166dd4e7e19e))
* **trunk:** release backend 1.32.6 ([#172](https://github.com/QaraLabs/adalqarau/issues/172)) ([bd46991](https://github.com/QaraLabs/adalqarau/commit/bd46991f0906d05a6c541eac4cd75cbe596cb5c7))
* **trunk:** release backend 1.32.7 ([#173](https://github.com/QaraLabs/adalqarau/issues/173)) ([b898672](https://github.com/QaraLabs/adalqarau/commit/b8986728ca336fdc9751e0b6f1af23e652cbb7ac))
* **trunk:** release backend 1.32.8 ([#174](https://github.com/QaraLabs/adalqarau/issues/174)) ([fde778f](https://github.com/QaraLabs/adalqarau/commit/fde778f8ac60a9bedbad15a559141517b5cfbfa9))
* **trunk:** release backend 1.32.9 ([#203](https://github.com/QaraLabs/adalqarau/issues/203)) ([893dd96](https://github.com/QaraLabs/adalqarau/commit/893dd96d97abfaf952a7ff384b0e04d16eda9afa))
* **trunk:** release backend 1.33.0 ([#207](https://github.com/QaraLabs/adalqarau/issues/207)) ([0c05bd3](https://github.com/QaraLabs/adalqarau/commit/0c05bd30b5ab598c9988931d96e40471a5aa839c))
* **trunk:** release backend 1.34.0 ([#208](https://github.com/QaraLabs/adalqarau/issues/208)) ([f7cbd99](https://github.com/QaraLabs/adalqarau/commit/f7cbd99a0843bdb6a10ae7c6c60860367704de16))


### Code Refactoring

* **backend:** add package docs and lint-related fixes ([012cbb8](https://github.com/QaraLabs/adalqarau/commit/012cbb889d2bb29ac7e6d754a7212b2e594dccf9))
* **backend:** use sqlc in services ([30a1394](https://github.com/QaraLabs/adalqarau/commit/30a13940e69f7acc3ce2c77401b12e3e47dd6eb7))


### Build System

* **backend:** generate artifacts during deploy ([d3c12ab](https://github.com/QaraLabs/adalqarau/commit/d3c12ab2d125de9042f0674e8a688684a1cd8125))

## [1.33.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.32.10...backend-v1.33.0) (2026-06-19)


### Features

* **backend:** add durable contract sync pipeline ([b44fffc](https://github.com/QaraLabs/adalqarau/commit/b44fffca6a6587feda1ab26424574f6c590c2eb2))


### Code Refactoring

* **backend:** use sqlc in services ([30a1394](https://github.com/QaraLabs/adalqarau/commit/30a13940e69f7acc3ce2c77401b12e3e47dd6eb7))

## [1.32.10](https://github.com/QaraLabs/adalqarau/compare/backend-v1.32.9...backend-v1.32.10) (2026-06-19)


### Bug Fixes

* **backend:** retry goszakup contract batch fetch ([5cb6fb0](https://github.com/QaraLabs/adalqarau/commit/5cb6fb0d6ecc19001744ee1740be3afac98b5cb3))

## [1.32.9](https://github.com/QaraLabs/adalqarau/compare/backend-v1.32.8...backend-v1.32.9) (2026-06-18)


### Bug Fixes

* **backend:** cast enstru price payload to jsonb ([915ac13](https://github.com/QaraLabs/adalqarau/commit/915ac13dbf75eece677debc02c576fa2455b9a17))
* **backend:** decode enstru price json bytes ([dc87419](https://github.com/QaraLabs/adalqarau/commit/dc87419acc02609bf0e48a3c652a7f9af430ac5f))
* **backend:** increase contract backfill throughput ([53327c6](https://github.com/QaraLabs/adalqarau/commit/53327c695937ef46a7bbc717585c60375e0808eb))
* **backend:** repair pre-rebuild migrations ([299a52c](https://github.com/QaraLabs/adalqarau/commit/299a52c7495daf97f63d8474b9f3675b95b175ae))
* **backend:** retry transient goszakup price errors ([16034db](https://github.com/QaraLabs/adalqarau/commit/16034db4b088593c83ce7ce64b76cc910c56d337))
* **backend:** stabilize contract backfill scheduling ([6182d44](https://github.com/QaraLabs/adalqarau/commit/6182d441920c121f5367d13d171ecbaac20bb844))

## [1.32.8](https://github.com/QaraLabs/adalqarau/compare/backend-v1.32.7...backend-v1.32.8) (2026-06-10)


### Bug Fixes

* **backend:** return nil after contract detail inserts ([d395407](https://github.com/QaraLabs/adalqarau/commit/d3954073820d9643c7cc04b67a3ba2602c50cd20))

## [1.32.7](https://github.com/QaraLabs/adalqarau/compare/backend-v1.32.6...backend-v1.32.7) (2026-06-10)


### Bug Fixes

* **backend:** stop treating successful hatchet jobs as failed ([2149080](https://github.com/QaraLabs/adalqarau/commit/214908092043a67894ab708c7bc5a1c5626d9f42))

## [1.32.6](https://github.com/QaraLabs/adalqarau/compare/backend-v1.32.5...backend-v1.32.6) (2026-06-10)


### Code Refactoring

* **backend:** add package docs and lint-related fixes ([012cbb8](https://github.com/QaraLabs/adalqarau/commit/012cbb889d2bb29ac7e6d754a7212b2e594dccf9))

## [1.32.5](https://github.com/QaraLabs/adalqarau/compare/backend-v1.32.4...backend-v1.32.5) (2026-06-08)


### Bug Fixes

* **backend:** return nil after partnership count scan ([27b72a4](https://github.com/QaraLabs/adalqarau/commit/27b72a47ce9a2023e733732164dc29671c1c6e85))

## [1.32.4](https://github.com/QaraLabs/adalqarau/compare/backend-v1.32.3...backend-v1.32.4) (2026-06-06)


### Bug Fixes

* **backend:** align Go style guide linting ([c6083c2](https://github.com/QaraLabs/adalqarau/commit/c6083c2c820684b5d6db4421f774eeb35a1c90d9))
* **backend:** split frequent cobidders jobs ([dd0a251](https://github.com/QaraLabs/adalqarau/commit/dd0a251b2f5954fdd11df32331906ad1758dad18))


### Documentation

* improve agent instructions ([c2cce7a](https://github.com/QaraLabs/adalqarau/commit/c2cce7a6b6467212465290f4cca6dc2c8f5ecb08))

## [1.32.3](https://github.com/QaraLabs/adalqarau/compare/backend-v1.32.2...backend-v1.32.3) (2026-06-06)


### Build System

* **backend:** generate artifacts during deploy ([d3c12ab](https://github.com/QaraLabs/adalqarau/commit/d3c12ab2d125de9042f0674e8a688684a1cd8125))

## [1.32.2](https://github.com/QaraLabs/adalqarau/compare/backend-v1.32.1...backend-v1.32.2) (2026-06-01)


### Bug Fixes

* **backend:** stabilize hatchet heavy jobs ([e433964](https://github.com/QaraLabs/adalqarau/commit/e433964ade545a40d2ac46bc7d0b9747a4708aa4))

## [1.32.1](https://github.com/QaraLabs/adalqarau/compare/backend-v1.32.0...backend-v1.32.1) (2026-06-01)


### Bug Fixes

* **backend:** prevent trade method identity exhaustion ([e3726c8](https://github.com/QaraLabs/adalqarau/commit/e3726c8157a1b98249ff92eef7e17df0a6393836))

## [1.32.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.31.1...backend-v1.32.0) (2026-05-29)


### Features

* **backend:** expose kazakh trade method analytics ([d207709](https://github.com/QaraLabs/adalqarau/commit/d207709a214ac184ebd99c2663423c4d2c30a1ea))

## [1.31.1](https://github.com/QaraLabs/adalqarau/compare/backend-v1.31.0...backend-v1.31.1) (2026-05-29)


### Bug Fixes

* **backend:** stabilize kazakh text migration ([23ec66d](https://github.com/QaraLabs/adalqarau/commit/23ec66d6fa81292dc9cc379f7d6ef11171ed4acf))

## [1.31.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.30.3...backend-v1.31.0) (2026-05-29)


### Features

* **backend:** collect kazakh procurement text ([6946ea9](https://github.com/QaraLabs/adalqarau/commit/6946ea9f2186879ef77cc2e019596713d1fe4fe7))

## [1.30.3](https://github.com/QaraLabs/adalqarau/compare/backend-v1.30.2...backend-v1.30.3) (2026-05-27)


### Bug Fixes

* **backend:** expose partnership intensity year ([5194259](https://github.com/QaraLabs/adalqarau/commit/51942596a1084c3efda0b1adcda362f602e41bec))

## [1.30.2](https://github.com/QaraLabs/adalqarau/compare/backend-v1.30.1...backend-v1.30.2) (2026-05-25)


### Bug Fixes

* **backend:** default anomalous price status explicitly ([d279317](https://github.com/QaraLabs/adalqarau/commit/d279317f954f994f168c156c372859c51ae3f676))

## [1.30.1](https://github.com/QaraLabs/adalqarau/compare/backend-v1.30.0...backend-v1.30.1) (2026-05-25)


### Bug Fixes

* **backend:** skip cache for anomalous price lists ([a1f8c23](https://github.com/QaraLabs/adalqarau/commit/a1f8c23ca58787b7940946c31997baf97fd17af2))

## [1.30.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.29.2...backend-v1.30.0) (2026-05-25)


### Features

* **backend:** migrate scheduled jobs to hatchet ([#95](https://github.com/QaraLabs/adalqarau/issues/95)) ([ad511de](https://github.com/QaraLabs/adalqarau/commit/ad511ded3a9e414bc067f1554925dfb7bb4731ed))
* **frontend:** add e2e status workflow coverage ([bcf706c](https://github.com/QaraLabs/adalqarau/commit/bcf706c948060a952b4ad5782c72ac36f1028f19))
* **frontend:** expose linked contracts in risk indicators ([c93ce28](https://github.com/QaraLabs/adalqarau/commit/c93ce285763cbb0c66065edcf6c0a1d2c0125bbf))


### Bug Fixes

* align anomalous price deviation source ([63632a1](https://github.com/QaraLabs/adalqarau/commit/63632a11b6099ef9065ed71dd3c14e217d8a0318))
* **backend:** allow long running hatchet indicator jobs ([861af68](https://github.com/QaraLabs/adalqarau/commit/861af68d8e3efd888f60640607cac209913cbe3f))
* **backend:** avoid pg cron function in telemetry drop migration ([1db0fb5](https://github.com/QaraLabs/adalqarau/commit/1db0fb5e609569eec068118ad522931520c66e35))
* **backend:** backfill contract region ids ([0c8822f](https://github.com/QaraLabs/adalqarau/commit/0c8822f5447fa767375922840b1a7c9965aa6a3f))
* **backend:** cap status notification latency ([ae6a1d3](https://github.com/QaraLabs/adalqarau/commit/ae6a1d39315bf9cdd92ee9cb3a8c4af21af13102))
* **backend:** chunk hatchet contract sync ([c7a5cdb](https://github.com/QaraLabs/adalqarau/commit/c7a5cdb68c3600827dc915d3af0a71da55fcfe67))
* **backend:** correct hatchet singleton expression ([f8e54a6](https://github.com/QaraLabs/adalqarau/commit/f8e54a63ae7b8879fac12a6acbf8c1c57fda7845))
* **backend:** drop telemetry table without cron cleanup ([2b14839](https://github.com/QaraLabs/adalqarau/commit/2b148395e7b602349c81e4153294d349319031f8))
* **backend:** enforce hatchet singleton concurrency ([efee2f2](https://github.com/QaraLabs/adalqarau/commit/efee2f24bf1752fe3f834283a70afced8d2a364e))
* **backend:** extend hatchet worker statement timeout ([8b91a0c](https://github.com/QaraLabs/adalqarau/commit/8b91a0c44dfbc1fe49a4655d89ff19952761bff0))
* **backend:** ignore telegram notification failures ([0e83855](https://github.com/QaraLabs/adalqarau/commit/0e83855f97d0fdc7cbdb87517304cbd544ac0829))
* **backend:** insert unload requests as json text ([64381c9](https://github.com/QaraLabs/adalqarau/commit/64381c984c7768fd40f4538fd1710b4650c820ec))
* **backend:** keep search requests under one second ([cbbca43](https://github.com/QaraLabs/adalqarau/commit/cbbca4393df1287bfd9fd3d899d1837611d6dfb9))
* **backend:** let hatchet manage cron runs ([8701d44](https://github.com/QaraLabs/adalqarau/commit/8701d441944ded41ae800aa8118f1efe80824dc2))
* **backend:** make trade method migration goose-safe ([28f0288](https://github.com/QaraLabs/adalqarau/commit/28f028823c31477ec3e63930ed2bdd7aa55c9387))
* **backend:** optimize status workflow endpoints ([c5cbd32](https://github.com/QaraLabs/adalqarau/commit/c5cbd3264851084a68ab1f14a67371d2b6171273))
* **backend:** process unloads in background ([f2df08f](https://github.com/QaraLabs/adalqarau/commit/f2df08f02d08a7de13a46a77f5cec0fbebfa1088))
* **backend:** recover failed hatchet indicator jobs ([fcd55f3](https://github.com/QaraLabs/adalqarau/commit/fcd55f326549fb01bb1936990454fe73303e1786))
* **backend:** reduce e2e workflow latency ([fba53dc](https://github.com/QaraLabs/adalqarau/commit/fba53dc2f80d19c7a7c03d6d40953ef722e0939c))
* **backend:** relax hatchet worker lock timeout ([44c7364](https://github.com/QaraLabs/adalqarau/commit/44c7364940470a64e6c269b70cf3e4ac34b4561b))
* **backend:** remove job telemetry usage ([228cdf4](https://github.com/QaraLabs/adalqarau/commit/228cdf4b2bcdc4c3d712a2751b633607d27f10d4))
* **backend:** repair contract fragmentation and region flows ([7634a31](https://github.com/QaraLabs/adalqarau/commit/7634a31549a17837fdfbbf517427883102480ffc))
* **backend:** return trade method for related contracts ([790e9a5](https://github.com/QaraLabs/adalqarau/commit/790e9a55087ee1128780b167583cfeb95f74d1de))
* **backend:** speed up background unload polling ([9865213](https://github.com/QaraLabs/adalqarau/commit/986521398d21a99390857cd8d80ecfcedec278a1))
* **backend:** stabilize hatchet jobs and unload dispatch ([a0695ec](https://github.com/QaraLabs/adalqarau/commit/a0695ec8bf591cfacc04667a1f7b1ced7a0f80ba))
* **backend:** stabilize joint bidder contracts release ([e0c7bdf](https://github.com/QaraLabs/adalqarau/commit/e0c7bdfdd216db7e7e1f9c479569095e751183e2))
* **backend:** stop writing hatchet job telemetry ([749f161](https://github.com/QaraLabs/adalqarau/commit/749f16183f3d67b91c4fb5c34fb1da8e3a118de6))
* **backend:** sync only contracts updated in the last day ([1ef1ba4](https://github.com/QaraLabs/adalqarau/commit/1ef1ba4b301824a91118e3fa7df8ae869886b2ce))
* **backend:** use string concurrency keys in hatchet sync ([aaa71ca](https://github.com/QaraLabs/adalqarau/commit/aaa71ca702ce43ae1122ba5425244152314b32ab))


### Performance Improvements

* **backend:** cache company risk summaries ([d208a71](https://github.com/QaraLabs/adalqarau/commit/d208a7157a00822b96afc8ea5e98077a3809309b))
* **backend:** parallelize anomalous prices in hatchet ([8a15066](https://github.com/QaraLabs/adalqarau/commit/8a150669344e8759493c802a5bae073a08e54e4f))
* **backend:** speed up company indicator summaries ([744bdd6](https://github.com/QaraLabs/adalqarau/commit/744bdd60119abd517e59a322d576488211d5f26e))
* **backend:** speed up top company search ([ad2dcae](https://github.com/QaraLabs/adalqarau/commit/ad2dcaebdf19013ded6f719ce187248b4b3621f9))


### Styles

* **backend:** format remaining backend files ([95a0b61](https://github.com/QaraLabs/adalqarau/commit/95a0b61011f17311274d2debc0d844517d0638b8))


### Miscellaneous Chores

* **trunk:** release backend 1.26.2 ([#93](https://github.com/QaraLabs/adalqarau/issues/93)) ([e25e6fc](https://github.com/QaraLabs/adalqarau/commit/e25e6fc1c409e9e12ecdb4b656aba0d0e3ce5a1b))
* **trunk:** release backend 1.27.0 ([#97](https://github.com/QaraLabs/adalqarau/issues/97)) ([d33d4b2](https://github.com/QaraLabs/adalqarau/commit/d33d4b2f7ec9bbc7bae4ac14df85d6245d2cb6a6))
* **trunk:** release backend 1.27.1 ([#98](https://github.com/QaraLabs/adalqarau/issues/98)) ([1818ef4](https://github.com/QaraLabs/adalqarau/commit/1818ef4b5c73cb50b2e5b36bced5bc483abdcf06))
* **trunk:** release backend 1.27.10 ([#109](https://github.com/QaraLabs/adalqarau/issues/109)) ([b274129](https://github.com/QaraLabs/adalqarau/commit/b274129872597560363b3b7c5a7e9ee253c09d71))
* **trunk:** release backend 1.27.2 ([#99](https://github.com/QaraLabs/adalqarau/issues/99)) ([80bce28](https://github.com/QaraLabs/adalqarau/commit/80bce28a4d2244aa6e3600b241a62369c5fcdca0))
* **trunk:** release backend 1.27.3 ([#100](https://github.com/QaraLabs/adalqarau/issues/100)) ([8e6ddf2](https://github.com/QaraLabs/adalqarau/commit/8e6ddf2d9c7b7c5368b373c6235cdc7706d73f71))
* **trunk:** release backend 1.27.4 ([#101](https://github.com/QaraLabs/adalqarau/issues/101)) ([c4de033](https://github.com/QaraLabs/adalqarau/commit/c4de033c355921359956505e8c7bebfad219d181))
* **trunk:** release backend 1.27.5 ([#102](https://github.com/QaraLabs/adalqarau/issues/102)) ([0abc011](https://github.com/QaraLabs/adalqarau/commit/0abc011adbde4a2e559428b825fcfc67b78f81d8))
* **trunk:** release backend 1.27.6 ([#104](https://github.com/QaraLabs/adalqarau/issues/104)) ([6a625e4](https://github.com/QaraLabs/adalqarau/commit/6a625e4ac33e35ac3c510388788d8302c9dfe9b4))
* **trunk:** release backend 1.27.7 ([#105](https://github.com/QaraLabs/adalqarau/issues/105)) ([d7ace9b](https://github.com/QaraLabs/adalqarau/commit/d7ace9b0703b73d9965e9e0ccb6edd3e93e6efcb))
* **trunk:** release backend 1.27.8 ([#107](https://github.com/QaraLabs/adalqarau/issues/107)) ([b2294c7](https://github.com/QaraLabs/adalqarau/commit/b2294c78c41c903247ec25f41557a98785b26109))
* **trunk:** release backend 1.27.9 ([#108](https://github.com/QaraLabs/adalqarau/issues/108)) ([06f2f49](https://github.com/QaraLabs/adalqarau/commit/06f2f49b6337ccf1cc49820695c8165f67d2ce8e))
* **trunk:** release backend 1.28.0 ([#111](https://github.com/QaraLabs/adalqarau/issues/111)) ([1e36136](https://github.com/QaraLabs/adalqarau/commit/1e36136825bb3dc0106c51a7191406a730b3a3bb))
* **trunk:** release backend 1.28.1 ([#112](https://github.com/QaraLabs/adalqarau/issues/112)) ([e304af7](https://github.com/QaraLabs/adalqarau/commit/e304af703dc9c45672c08bd4a09167c55abd6896))
* **trunk:** release backend 1.28.10 ([#126](https://github.com/QaraLabs/adalqarau/issues/126)) ([e766626](https://github.com/QaraLabs/adalqarau/commit/e7666266030fd5106f37448a2a6f786d1e48a704))
* **trunk:** release backend 1.28.11 ([#129](https://github.com/QaraLabs/adalqarau/issues/129)) ([a5f4eca](https://github.com/QaraLabs/adalqarau/commit/a5f4eca66508fc07ebd4d3b82c693b4ff411d38b))
* **trunk:** release backend 1.28.12 ([#132](https://github.com/QaraLabs/adalqarau/issues/132)) ([ff87d5e](https://github.com/QaraLabs/adalqarau/commit/ff87d5e9fd43caf7bf0c8f1c446f41007e2af867))
* **trunk:** release backend 1.28.12 ([#133](https://github.com/QaraLabs/adalqarau/issues/133)) ([e1cdbcf](https://github.com/QaraLabs/adalqarau/commit/e1cdbcf625824206d2104f63d2a53a83e6674e30))
* **trunk:** release backend 1.28.13 ([#135](https://github.com/QaraLabs/adalqarau/issues/135)) ([25f75d9](https://github.com/QaraLabs/adalqarau/commit/25f75d971a2fdb4f8a6a70a62281973fc2f2df4e))
* **trunk:** release backend 1.28.2 ([#114](https://github.com/QaraLabs/adalqarau/issues/114)) ([bad58bf](https://github.com/QaraLabs/adalqarau/commit/bad58bfb7bb2d4b5dc6507be6d97b231405ce8de))
* **trunk:** release backend 1.28.3 ([#115](https://github.com/QaraLabs/adalqarau/issues/115)) ([90a60a5](https://github.com/QaraLabs/adalqarau/commit/90a60a5edcb501eb022c7f220d1ecb99e454eb5a))
* **trunk:** release backend 1.28.4 ([#116](https://github.com/QaraLabs/adalqarau/issues/116)) ([a19dd70](https://github.com/QaraLabs/adalqarau/commit/a19dd70b88fde4ea004300e2c44f0eb2334ff145))
* **trunk:** release backend 1.28.5 ([#118](https://github.com/QaraLabs/adalqarau/issues/118)) ([da95e7d](https://github.com/QaraLabs/adalqarau/commit/da95e7d8ac797cb117c5248765bc18048b157d97))
* **trunk:** release backend 1.28.6 ([#119](https://github.com/QaraLabs/adalqarau/issues/119)) ([e5e912b](https://github.com/QaraLabs/adalqarau/commit/e5e912ba279103a5337a70d167127b0b73497c4c))
* **trunk:** release backend 1.28.7 ([#121](https://github.com/QaraLabs/adalqarau/issues/121)) ([212e850](https://github.com/QaraLabs/adalqarau/commit/212e8501de670332ea6842e73b412aeb30bfbc68))
* **trunk:** release backend 1.28.8 ([#122](https://github.com/QaraLabs/adalqarau/issues/122)) ([cb158c7](https://github.com/QaraLabs/adalqarau/commit/cb158c76462fb2b8f0179e1074a07bccac015c43))
* **trunk:** release backend 1.28.9 ([#124](https://github.com/QaraLabs/adalqarau/issues/124)) ([e0adc39](https://github.com/QaraLabs/adalqarau/commit/e0adc3905f3c3856e6f9ec4ea232adf59ad97c02))
* **trunk:** release backend 1.29.0 ([76a2853](https://github.com/QaraLabs/adalqarau/commit/76a2853edb5f7d308c7d1a96c1a2187e89d41af3))
* **trunk:** release backend 1.29.1 ([b399c2a](https://github.com/QaraLabs/adalqarau/commit/b399c2a61fd0b18a3be41e9f3e7aa11e73cf49c6))
* **trunk:** release backend 1.29.2 ([4a4804c](https://github.com/QaraLabs/adalqarau/commit/4a4804c7bf54754f2a321aa0db9b3a78422a2d42))


### Build System

* **backend:** update go to 1.26.1 ([6e09a04](https://github.com/QaraLabs/adalqarau/commit/6e09a048538c682590e26764e2b2a131b606f7a9))
* rename GitHub org and repo to QaraLabs/adalqarau ([7abd8ef](https://github.com/QaraLabs/adalqarau/commit/7abd8efad4111c44fc51899c8f92da0b818edb4f))

## [1.29.2](https://github.com/QaraLabs/adalqarau/compare/backend-v1.29.1...backend-v1.29.2) (2026-05-25)


### Bug Fixes

* **backend:** return trade method for related contracts ([0837d76](https://github.com/QaraLabs/adalqarau/commit/0837d7626ab359aa26388bb9672c29939648c429))

## [1.29.1](https://github.com/QaraLabs/adalqarau/compare/backend-v1.29.0...backend-v1.29.1) (2026-05-25)


### Bug Fixes

* **backend:** stabilize joint bidder contracts release ([179c34d](https://github.com/QaraLabs/adalqarau/commit/179c34d4e5e48e04af095f9c31fd21077c7af03a))

## [1.29.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.28.13...backend-v1.29.0) (2026-05-25)


### Features

* **frontend:** expose linked contracts in risk indicators ([bcee234](https://github.com/QaraLabs/adalqarau/commit/bcee2343739ee332a3114919fff5d22d92b6410b))


### Bug Fixes

* **backend:** allow long running hatchet indicator jobs ([56cdc47](https://github.com/QaraLabs/adalqarau/commit/56cdc47a20b303dc27cb624654dd3be85141c22d))
* **backend:** avoid pg cron function in telemetry drop migration ([7c53c5f](https://github.com/QaraLabs/adalqarau/commit/7c53c5f326a5f0a9a8eedd93fffc9bbb38743d25))
* **backend:** backfill contract region ids ([b6b9c81](https://github.com/QaraLabs/adalqarau/commit/b6b9c81a15371926c5881192f9421b2d7f801a71))
* **backend:** drop telemetry table without cron cleanup ([fab71e1](https://github.com/QaraLabs/adalqarau/commit/fab71e1686add02b5aca1ef242e74d2b347db3e9))
* **backend:** extend hatchet worker statement timeout ([ab1775e](https://github.com/QaraLabs/adalqarau/commit/ab1775ea86b64860207095a73f357aa417b26500))
* **backend:** recover failed hatchet indicator jobs ([619af0b](https://github.com/QaraLabs/adalqarau/commit/619af0ba5d07f449ef1ecdfce47f88e07cf350f9))
* **backend:** relax hatchet worker lock timeout ([1b255e9](https://github.com/QaraLabs/adalqarau/commit/1b255e951b4e70754606c659a07ea9350db2febe))
* **backend:** remove job telemetry usage ([16aab2b](https://github.com/QaraLabs/adalqarau/commit/16aab2b36de72bb87d94a2c2c738043eb2b5a9a4))
* **backend:** stop writing hatchet job telemetry ([ed98e75](https://github.com/QaraLabs/adalqarau/commit/ed98e7568c996389725d0d69d604762a9b5d08d4))

## [1.28.13](https://github.com/QaraLabs/adalqarau/compare/backend-v1.28.12...backend-v1.28.13) (2026-05-19)


### Miscellaneous Chores

* **trunk:** release backend 1.28.12 ([#133](https://github.com/QaraLabs/adalqarau/issues/133)) ([2736a91](https://github.com/QaraLabs/adalqarau/commit/2736a918e91ad198643b699aa1fdb26ef7acb437))

## [1.28.12](https://github.com/QaraLabs/adalqarau/compare/backend-v1.28.11...backend-v1.28.12) (2026-05-19)


### Bug Fixes

* **backend:** insert unload requests as json text ([b156948](https://github.com/QaraLabs/adalqarau/commit/b156948ccf698149368a1393b2cfb34d668854a5))
* **backend:** repair contract fragmentation and region flows ([ebfd311](https://github.com/QaraLabs/adalqarau/commit/ebfd3114e8b6252e3190bf4e4e822776848b859d))

## [1.28.11](https://github.com/QaraLabs/adalqarau/compare/backend-v1.28.10...backend-v1.28.11) (2026-04-29)


### Performance Improvements

* **backend:** cache company risk summaries ([db30188](https://github.com/QaraLabs/adalqarau/commit/db30188238be52ff590060e8101406117fb2d5e8))

## [1.28.10](https://github.com/QaraLabs/adalqarau/compare/backend-v1.28.9...backend-v1.28.10) (2026-04-29)


### Styles

* **backend:** format remaining backend files ([caa0884](https://github.com/QaraLabs/adalqarau/commit/caa0884b1c5d5d75e9d02c9a3ac009071788d6c0))

## [1.28.9](https://github.com/QaraLabs/adalqarau/compare/backend-v1.28.8...backend-v1.28.9) (2026-04-29)


### Performance Improvements

* **backend:** speed up top company search ([f83f6db](https://github.com/QaraLabs/adalqarau/commit/f83f6db2c95da5c19f0bec80088e0f31db1b0976))

## [1.28.8](https://github.com/QaraLabs/adalqarau/compare/backend-v1.28.7...backend-v1.28.8) (2026-04-29)


### Performance Improvements

* **backend:** speed up company indicator summaries ([2248363](https://github.com/QaraLabs/adalqarau/commit/2248363a770b5fc182abf29e6e5aeafb93288e92))

## [1.28.7](https://github.com/QaraLabs/adalqarau/compare/backend-v1.28.6...backend-v1.28.7) (2026-04-28)


### Bug Fixes

* **backend:** keep search requests under one second ([6be5e8e](https://github.com/QaraLabs/adalqarau/commit/6be5e8e82968904d1983c01ca81776923f4ddfea))

## [1.28.6](https://github.com/QaraLabs/adalqarau/compare/backend-v1.28.5...backend-v1.28.6) (2026-04-28)


### Bug Fixes

* **backend:** speed up background unload polling ([7f89126](https://github.com/QaraLabs/adalqarau/commit/7f89126e54b328314a05f420aabb7b6152454920))

## [1.28.5](https://github.com/QaraLabs/adalqarau/compare/backend-v1.28.4...backend-v1.28.5) (2026-04-28)


### Bug Fixes

* **backend:** cap status notification latency ([633b0b9](https://github.com/QaraLabs/adalqarau/commit/633b0b99450caf36ca8aa6318099d5bfcb7003f3))

## [1.28.4](https://github.com/QaraLabs/adalqarau/compare/backend-v1.28.3...backend-v1.28.4) (2026-04-28)


### Bug Fixes

* **backend:** reduce e2e workflow latency ([9428d5a](https://github.com/QaraLabs/adalqarau/commit/9428d5a1932392c7efef10aab88478d3ed0f3de4))

## [1.28.3](https://github.com/QaraLabs/adalqarau/compare/backend-v1.28.2...backend-v1.28.3) (2026-04-28)


### Bug Fixes

* **backend:** ignore telegram notification failures ([29be5fe](https://github.com/QaraLabs/adalqarau/commit/29be5fecad839247c2f54a40377689ce7d54f3d1))

## [1.28.2](https://github.com/QaraLabs/adalqarau/compare/backend-v1.28.1...backend-v1.28.2) (2026-04-28)


### Build System

* **backend:** update go to 1.26.1 ([347e1ac](https://github.com/QaraLabs/adalqarau/commit/347e1ac3c3903630930aaeac53392610380ad5d1))

## [1.28.1](https://github.com/QaraLabs/adalqarau/compare/backend-v1.28.0...backend-v1.28.1) (2026-04-28)


### Bug Fixes

* **backend:** optimize status workflow endpoints ([2510632](https://github.com/QaraLabs/adalqarau/commit/2510632eb2f4ff30958aeff3114573e4e6db285d))

## [1.28.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.27.10...backend-v1.28.0) (2026-04-28)


### Features

* **frontend:** add e2e status workflow coverage ([83de0c6](https://github.com/QaraLabs/adalqarau/commit/83de0c676d0659a00e7c6aaf43386e68c2fc119c))

## [1.27.10](https://github.com/QaraLabs/adalqarau/compare/backend-v1.27.9...backend-v1.27.10) (2026-04-22)


### Bug Fixes

* **backend:** process unloads in background ([1f0b4e9](https://github.com/QaraLabs/adalqarau/commit/1f0b4e965623dcb5ecf9ea8361800e9349c5f315))

## [1.27.9](https://github.com/QaraLabs/adalqarau/compare/backend-v1.27.8...backend-v1.27.9) (2026-04-21)


### Bug Fixes

* **backend:** sync only contracts updated in the last day ([57566c0](https://github.com/QaraLabs/adalqarau/commit/57566c0199979c7199347cd35730fc9cc0cd183a))

## [1.27.8](https://github.com/QaraLabs/adalqarau/compare/backend-v1.27.7...backend-v1.27.8) (2026-04-21)


### Bug Fixes

* **backend:** use string concurrency keys in hatchet sync ([94fb41a](https://github.com/QaraLabs/adalqarau/commit/94fb41afbbb9a93b42f04dfab7e47b5110e78ef0))

## [1.27.7](https://github.com/QaraLabs/adalqarau/compare/backend-v1.27.6...backend-v1.27.7) (2026-04-21)


### Bug Fixes

* **backend:** let hatchet manage cron runs ([3e3b1a1](https://github.com/QaraLabs/adalqarau/commit/3e3b1a1f3f555f562305c3265559c57c30118885))


### Build System

* rename GitHub org and repo to QaraLabs/adalqarau ([a54e510](https://github.com/QaraLabs/adalqarau/commit/a54e51046cd791f186831bf2ff7d0e2f81635bd0))

## [1.27.6](https://github.com/QaraLabs/adalqarau/compare/backend-v1.27.5...backend-v1.27.6) (2026-04-20)


### Bug Fixes

* **backend:** chunk hatchet contract sync ([d0a1c15](https://github.com/QaraLabs/adalqarau/commit/d0a1c15310f9e9072002a40c94c43a9aadb1261c))

## [1.27.5](https://github.com/QaraLabs/adalqarau/compare/backend-v1.27.4...backend-v1.27.5) (2026-04-12)


### Bug Fixes

* **backend:** correct hatchet singleton expression ([22be734](https://github.com/QaraLabs/adalqarau/commit/22be734251f83528b3d931a372bc75c87959956b))

## [1.27.4](https://github.com/QaraLabs/adalqarau/compare/backend-v1.27.3...backend-v1.27.4) (2026-04-12)


### Bug Fixes

* **backend:** enforce hatchet singleton concurrency ([6bc794c](https://github.com/QaraLabs/adalqarau/commit/6bc794cdd0f12228787e9ee8ba09e895571346a1))

## [1.27.3](https://github.com/QaraLabs/adalqarau/compare/backend-v1.27.2...backend-v1.27.3) (2026-04-11)


### Performance Improvements

* **backend:** parallelize anomalous prices in hatchet ([a377b51](https://github.com/QaraLabs/adalqarau/commit/a377b51a51939679d9dbb48a5f18d5b068e7e991))

## [1.27.2](https://github.com/QaraLabs/adalqarau/compare/backend-v1.27.1...backend-v1.27.2) (2026-04-11)


### Bug Fixes

* **backend:** stabilize hatchet jobs and unload dispatch ([f0d0305](https://github.com/QaraLabs/adalqarau/commit/f0d0305b85d5aeff5db1ac7ab4aeedfd7d4b9433))

## [1.27.1](https://github.com/QaraLabs/adalqarau/compare/backend-v1.27.0...backend-v1.27.1) (2026-04-10)


### Bug Fixes

* **backend:** make trade method migration goose-safe ([50dfe00](https://github.com/QaraLabs/adalqarau/commit/50dfe0088182786ad6e05f0837efdb2a7ed83eb6))

## [1.27.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.26.2...backend-v1.27.0) (2026-04-10)


### Features

* **backend:** migrate scheduled jobs to hatchet ([#95](https://github.com/QaraLabs/adalqarau/issues/95)) ([7daafc0](https://github.com/QaraLabs/adalqarau/commit/7daafc05a0675c00904e1f12234b9f2de20f2b1f))

## [1.26.2](https://github.com/QaraLabs/adalqarau/compare/backend-v1.26.1...backend-v1.26.2) (2026-04-10)


### Bug Fixes

* **backend:** use typed status filters and JSONB unload payloads ([#92](https://github.com/QaraLabs/adalqarau/issues/92)) ([17fb012](https://github.com/QaraLabs/adalqarau/commit/17fb012a268fa2c0334c7190018478f7d1dde594))

## [1.26.1](https://github.com/QaraLabs/adalqarau/compare/backend-v1.26.0...backend-v1.26.1) (2026-04-07)


### Bug Fixes

* **backend:** convert Regions to int32s before SQL query to fix SimpleProtocol encoding ([412d9e9](https://github.com/QaraLabs/adalqarau/commit/412d9e9751e06ef6cd824ab498f0d60215636dce))

## [1.26.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.25.0...backend-v1.26.0) (2026-04-06)


### Features

* **backend:** add PgBouncer connection pooling and pg_cron support ([c5bec0d](https://github.com/QaraLabs/adalqarau/commit/c5bec0dea6ef3d41d537047ea64f41fc29b1ca57))

## [1.25.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.24.1...backend-v1.25.0) (2026-04-06)


### Features

* **backend:** add procurement method filter to suspicious contracts ([5a19426](https://github.com/QaraLabs/adalqarau/commit/5a194265b183f97e16d9f1fa20379a7c7a862509))
* **backend:** add suspicious contract feedback learning ([#77](https://github.com/QaraLabs/adalqarau/issues/77)) ([75c3a3a](https://github.com/QaraLabs/adalqarau/commit/75c3a3a89bddc21eee1b94f3e3bbb15431bce7bd))
* **backend:** extend access token to 1h, make refresh token indefinite, remove remember me ([1289450](https://github.com/QaraLabs/adalqarau/commit/1289450e4e8d397e6c7b3a54af26ec697d6707f0))
* **backend:** harden suspicious contracts access and enrich case data ([6ef65b1](https://github.com/QaraLabs/adalqarau/commit/6ef65b13d2ea9806247a6829a640f75051132b7e))
* **frontend:** add company risk score ([#74](https://github.com/QaraLabs/adalqarau/issues/74)) ([ed86c5e](https://github.com/QaraLabs/adalqarau/commit/ed86c5e3ba6ec4bb6474c9804522c43e32f12505))
* **frontend:** add public 2016-2019 analytics workspace ([#81](https://github.com/QaraLabs/adalqarau/issues/81)) ([0a6f4df](https://github.com/QaraLabs/adalqarau/commit/0a6f4dfd72eff72544680cea0f3e5458de2c0a71))
* suspicious contracts — region access, 12h cron, standard export, improved UI ([#58](https://github.com/QaraLabs/adalqarau/issues/58)) ([6b6b8c3](https://github.com/QaraLabs/adalqarau/commit/6b6b8c356140db88d0cf70ebd308a805407cbf48))


### Bug Fixes

* **backend:** cache public analytics responses in memory ([b5e8d10](https://github.com/QaraLabs/adalqarau/commit/b5e8d1070b2bce2288af7bce74177c5210ca09e7))
* **backend:** correct suspicious history cleanup interval query ([63841f3](https://github.com/QaraLabs/adalqarau/commit/63841f3c393d888ff17c5749b3048c49d0eba8e0))
* **backend:** disable statement timeout for anomalous price refresh ([98b10a3](https://github.com/QaraLabs/adalqarau/commit/98b10a32d1784719d2a96ade1a8496df4c40f68b))
* **backend:** filter unreliable anomalous price medians and restore id search ([eef8a64](https://github.com/QaraLabs/adalqarau/commit/eef8a64c0e4394c311b903fffc3efac1c0bf3874))
* **backend:** fix nil pointer panic in RequestIDConnectInterceptor on error responses ([031c4ab](https://github.com/QaraLabs/adalqarau/commit/031c4ab39095d81a9a7a571fa53b1c49451c4377))
* **backend:** fix swagger path in Dockerfile ([f0be5f7](https://github.com/QaraLabs/adalqarau/commit/f0be5f7d2a29cce94fc87f06bcb594236f798ead))
* **backend:** register process_suspicious_contracts in cron job registry switches ([b80177e](https://github.com/QaraLabs/adalqarau/commit/b80177e145b6f387cba0f61469ae70b9e68eb4af))
* **backend:** restrict suspicious contracts to preventive statuses ([8986bfc](https://github.com/QaraLabs/adalqarau/commit/8986bfc7da78a49d69ddeff20723b8132fe5abd7))
* **backend:** return auth token errors as unauthenticated ([2d18695](https://github.com/QaraLabs/adalqarau/commit/2d186957c438cad662cf8fd8ad19fbcf037b7ef9))
* update backend indicator queries ([5c34f25](https://github.com/QaraLabs/adalqarau/commit/5c34f25443ecbe55ea4187ec7cce93e749b9c85b))


### Performance Improvements

* **backend:** cap suspicious recalculation batch size ([842b319](https://github.com/QaraLabs/adalqarau/commit/842b319a22907e0ad35528e5fc3f779dd5ef0dca))
* **backend:** optimize postgres queries and caching ([2ce632e](https://github.com/QaraLabs/adalqarau/commit/2ce632e4a70c5cb2cb4c34a9985fd6ad445d8834))
* **backend:** optimize suspicious recalculation with candidate CTE ([2e89894](https://github.com/QaraLabs/adalqarau/commit/2e89894c883a1afd3b689d22d7b8598384eef0ad))


### Documentation

* add readme for backend ([013904e](https://github.com/QaraLabs/adalqarau/commit/013904e26ae7dccde71df7e9ae0e1e3581a8c02c))
* trigger release ([a091976](https://github.com/QaraLabs/adalqarau/commit/a0919760e8b6043e6ec6af24693fc9bf3bc937c6))


### Styles

* **backend:** format connect_interceptors_test.go ([b28f12f](https://github.com/QaraLabs/adalqarau/commit/b28f12f1cc9cabc36a3de70fae926622df971445))


### Miscellaneous Chores

* **backend:** remove leftover swagger config ([8333bf6](https://github.com/QaraLabs/adalqarau/commit/8333bf66c026e47c710f34133715e1f6ed23ebb4))
* move protobuf definitions outside backend ([#68](https://github.com/QaraLabs/adalqarau/issues/68)) ([44ba4cf](https://github.com/QaraLabs/adalqarau/commit/44ba4cf7af97dcf439fd1a32c3ad223e5af86ce6))
* remove leftovers ([65d9fbe](https://github.com/QaraLabs/adalqarau/commit/65d9fbe9c334d37a741b82859d8b912e07afbc4e))
* **trunk:** release backend 1.18.1 ([#56](https://github.com/QaraLabs/adalqarau/issues/56)) ([5797583](https://github.com/QaraLabs/adalqarau/commit/5797583cf89b84b94181014bcc905886c45065ae))
* **trunk:** release backend 1.19.0 ([#59](https://github.com/QaraLabs/adalqarau/issues/59)) ([11b2170](https://github.com/QaraLabs/adalqarau/commit/11b217042f038d2135967488c6a609bb7f5f276e))
* **trunk:** release backend 1.20.0 ([#60](https://github.com/QaraLabs/adalqarau/issues/60)) ([b9626b9](https://github.com/QaraLabs/adalqarau/commit/b9626b97dfe7390ca24456a5bfc802ae3cdd7fdd))
* **trunk:** release backend 1.21.0 ([#63](https://github.com/QaraLabs/adalqarau/issues/63)) ([d1a74c0](https://github.com/QaraLabs/adalqarau/commit/d1a74c01e49feb99e63de1d49ca5e6792c3a416e))
* **trunk:** release backend 1.21.1 ([#64](https://github.com/QaraLabs/adalqarau/issues/64)) ([3c6c974](https://github.com/QaraLabs/adalqarau/commit/3c6c974fc958923b9c87a14487023a21f0600059))
* **trunk:** release backend 1.22.0 ([#67](https://github.com/QaraLabs/adalqarau/issues/67)) ([73135af](https://github.com/QaraLabs/adalqarau/commit/73135af92644aca9f70d1691ffaf86eb028b0da2))
* **trunk:** release backend 1.23.0 ([#76](https://github.com/QaraLabs/adalqarau/issues/76)) ([3482a89](https://github.com/QaraLabs/adalqarau/commit/3482a893723fa2c77bb0f9ad1b7fb5e0bc25a60f))
* **trunk:** release backend 1.23.1 ([#83](https://github.com/QaraLabs/adalqarau/issues/83)) ([231adb0](https://github.com/QaraLabs/adalqarau/commit/231adb0f1f5baaf1763b0da2c690636badfff905))
* **trunk:** release backend 1.23.2 ([#84](https://github.com/QaraLabs/adalqarau/issues/84)) ([3daa9fc](https://github.com/QaraLabs/adalqarau/commit/3daa9fcb9df860077ed1362964570b226453d4db))
* **trunk:** release backend 1.24.0 ([#85](https://github.com/QaraLabs/adalqarau/issues/85)) ([2b47bb5](https://github.com/QaraLabs/adalqarau/commit/2b47bb556b9a47f7343e0a33bb5f1b84430894b7))
* **trunk:** release backend 1.24.1 ([#88](https://github.com/QaraLabs/adalqarau/issues/88)) ([ba0ed49](https://github.com/QaraLabs/adalqarau/commit/ba0ed496d5675de06a23272f1006e8fb70e8290f))
* update grpc gen ([8a7fce6](https://github.com/QaraLabs/adalqarau/commit/8a7fce6fa28c76fd6a759c525cd1edcc258f67c8))


### Code Refactoring

* **backend:** optimize indicator reads and add sqlc query generation ([#73](https://github.com/QaraLabs/adalqarau/issues/73)) ([9e0b8db](https://github.com/QaraLabs/adalqarau/commit/9e0b8dbd850c6153fa637dd77605ebdafe49dfc6))
* **backend:** remove inline nolint directives ([84aa1ab](https://github.com/QaraLabs/adalqarau/commit/84aa1ab85e33de40e7a8bbd35cc68d1eb3fca676))
* **backend:** remove obvious inline comments ([6e4ac69](https://github.com/QaraLabs/adalqarau/commit/6e4ac69fce34cecf32f083affed334cebf9fe251))
* streamline repository and service interactions, enhance error handling, and improve code clarity ([c02afb0](https://github.com/QaraLabs/adalqarau/commit/c02afb05184b87236c306e2fb3216af14d8d7bdf))

## [1.24.1](https://github.com/QaraLabs/adalqarau/compare/backend-v1.24.0...backend-v1.24.1) (2026-04-06)


### Performance Improvements

* **backend:** optimize postgres queries and caching ([2ce632e](https://github.com/QaraLabs/adalqarau/commit/2ce632e4a70c5cb2cb4c34a9985fd6ad445d8834))

## [1.24.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.23.2...backend-v1.24.0) (2026-04-01)


### Features

* **frontend:** add public 2016-2019 analytics workspace ([#81](https://github.com/QaraLabs/adalqarau/issues/81)) ([0a6f4df](https://github.com/QaraLabs/adalqarau/commit/0a6f4dfd72eff72544680cea0f3e5458de2c0a71))


### Bug Fixes

* **backend:** cache public analytics responses in memory ([b5e8d10](https://github.com/QaraLabs/adalqarau/commit/b5e8d1070b2bce2288af7bce74177c5210ca09e7))

## [1.23.2](https://github.com/QaraLabs/adalqarau/compare/backend-v1.23.1...backend-v1.23.2) (2026-03-30)


### Documentation

* trigger release ([a091976](https://github.com/QaraLabs/adalqarau/commit/a0919760e8b6043e6ec6af24693fc9bf3bc937c6))

## [1.23.1](https://github.com/QaraLabs/adalqarau/compare/backend-v1.23.0...backend-v1.23.1) (2026-03-30)


### Documentation

* add readme for backend ([013904e](https://github.com/QaraLabs/adalqarau/commit/013904e26ae7dccde71df7e9ae0e1e3581a8c02c))

## [1.23.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.22.0...backend-v1.23.0) (2026-03-24)


### Features

* **backend:** add suspicious contract feedback learning ([#77](https://github.com/QaraLabs/adalqarau/issues/77)) ([75c3a3a](https://github.com/QaraLabs/adalqarau/commit/75c3a3a89bddc21eee1b94f3e3bbb15431bce7bd))
* **frontend:** add company risk score ([#74](https://github.com/QaraLabs/adalqarau/issues/74)) ([ed86c5e](https://github.com/QaraLabs/adalqarau/commit/ed86c5e3ba6ec4bb6474c9804522c43e32f12505))


### Code Refactoring

* **backend:** optimize indicator reads and add sqlc query generation ([#73](https://github.com/QaraLabs/adalqarau/issues/73)) ([9e0b8db](https://github.com/QaraLabs/adalqarau/commit/9e0b8dbd850c6153fa637dd77605ebdafe49dfc6))

## [1.22.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.21.1...backend-v1.22.0) (2026-03-21)


### Features

* **backend:** extend access token to 1h, make refresh token indefinite, remove remember me ([1289450](https://github.com/QaraLabs/adalqarau/commit/1289450e4e8d397e6c7b3a54af26ec697d6707f0))


### Bug Fixes

* **backend:** disable statement timeout for anomalous price refresh ([98b10a3](https://github.com/QaraLabs/adalqarau/commit/98b10a32d1784719d2a96ade1a8496df4c40f68b))
* **backend:** filter unreliable anomalous price medians and restore id search ([eef8a64](https://github.com/QaraLabs/adalqarau/commit/eef8a64c0e4394c311b903fffc3efac1c0bf3874))
* **backend:** fix nil pointer panic in RequestIDConnectInterceptor on error responses ([031c4ab](https://github.com/QaraLabs/adalqarau/commit/031c4ab39095d81a9a7a571fa53b1c49451c4377))
* **backend:** fix swagger path in Dockerfile ([f0be5f7](https://github.com/QaraLabs/adalqarau/commit/f0be5f7d2a29cce94fc87f06bcb594236f798ead))
* update backend indicator queries ([5c34f25](https://github.com/QaraLabs/adalqarau/commit/5c34f25443ecbe55ea4187ec7cce93e749b9c85b))


### Miscellaneous Chores

* **backend:** remove leftover swagger config ([8333bf6](https://github.com/QaraLabs/adalqarau/commit/8333bf66c026e47c710f34133715e1f6ed23ebb4))
* move protobuf definitions outside backend ([#68](https://github.com/QaraLabs/adalqarau/issues/68)) ([44ba4cf](https://github.com/QaraLabs/adalqarau/commit/44ba4cf7af97dcf439fd1a32c3ad223e5af86ce6))
* remove leftovers ([65d9fbe](https://github.com/QaraLabs/adalqarau/commit/65d9fbe9c334d37a741b82859d8b912e07afbc4e))
* update grpc gen ([8a7fce6](https://github.com/QaraLabs/adalqarau/commit/8a7fce6fa28c76fd6a759c525cd1edcc258f67c8))


### Code Refactoring

* **backend:** remove inline nolint directives ([84aa1ab](https://github.com/QaraLabs/adalqarau/commit/84aa1ab85e33de40e7a8bbd35cc68d1eb3fca676))
* **backend:** remove obvious inline comments ([6e4ac69](https://github.com/QaraLabs/adalqarau/commit/6e4ac69fce34cecf32f083affed334cebf9fe251))
* streamline repository and service interactions, enhance error handling, and improve code clarity ([c02afb0](https://github.com/QaraLabs/adalqarau/commit/c02afb05184b87236c306e2fb3216af14d8d7bdf))

## [1.21.1](https://github.com/QaraLabs/adalqarau/compare/backend-v1.21.0...backend-v1.21.1) (2026-03-10)


### Bug Fixes

* **backend:** restrict suspicious contracts to preventive statuses ([8986bfc](https://github.com/QaraLabs/adalqarau/commit/8986bfc7da78a49d69ddeff20723b8132fe5abd7))

## [1.21.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.20.0...backend-v1.21.0) (2026-03-10)


### Features

* **backend:** add procurement method filter to suspicious contracts ([5a19426](https://github.com/QaraLabs/adalqarau/commit/5a194265b183f97e16d9f1fa20379a7c7a862509))

## [1.20.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.19.0...backend-v1.20.0) (2026-03-10)


### Features

* **backend:** harden suspicious contracts access and enrich case data ([6ef65b1](https://github.com/QaraLabs/adalqarau/commit/6ef65b13d2ea9806247a6829a640f75051132b7e))


### Bug Fixes

* **backend:** register process_suspicious_contracts in cron job registry switches ([b80177e](https://github.com/QaraLabs/adalqarau/commit/b80177e145b6f387cba0f61469ae70b9e68eb4af))

## [1.19.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.18.1...backend-v1.19.0) (2026-03-10)


### Features

* suspicious contracts — region access, 12h cron, standard export, improved UI ([#58](https://github.com/QaraLabs/adalqarau/issues/58)) ([6b6b8c3](https://github.com/QaraLabs/adalqarau/commit/6b6b8c356140db88d0cf70ebd308a805407cbf48))


### Styles

* **backend:** format connect_interceptors_test.go ([b28f12f](https://github.com/QaraLabs/adalqarau/commit/b28f12f1cc9cabc36a3de70fae926622df971445))

## [1.18.1](https://github.com/QaraLabs/adalqarau/compare/backend-v1.18.0...backend-v1.18.1) (2026-03-01)


### Bug Fixes

* **backend:** correct suspicious history cleanup interval query ([63841f3](https://github.com/QaraLabs/adalqarau/commit/63841f3c393d888ff17c5749b3048c49d0eba8e0))
* **backend:** handle missing customer supplier pairs in scoring ([a4b9ff2](https://github.com/QaraLabs/adalqarau/commit/a4b9ff223dc37990e9de2d2ef1a38e764e75a4ef))
* **backend:** make suspicious refresh fail fast and fallback on empty ([ca60079](https://github.com/QaraLabs/adalqarau/commit/ca60079ed03dfeec8304aafc70f1d996f131577f))
* **backend:** return auth token errors as unauthenticated ([2d18695](https://github.com/QaraLabs/adalqarau/commit/2d186957c438cad662cf8fd8ad19fbcf037b7ef9))


### Performance Improvements

* **backend:** cap suspicious recalculation batch size ([842b319](https://github.com/QaraLabs/adalqarau/commit/842b319a22907e0ad35528e5fc3f779dd5ef0dca))
* **backend:** limit suspicious recalculation to recent contracts ([796b546](https://github.com/QaraLabs/adalqarau/commit/796b54693a7d0d82863fd1287ed2cda9c7978648))
* **backend:** optimize suspicious recalculation with candidate CTE ([2e89894](https://github.com/QaraLabs/adalqarau/commit/2e89894c883a1afd3b689d22d7b8598384eef0ad))

## [1.18.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.17.0...backend-v1.18.0) (2026-02-24)


### Features

* **admin:** add suspicious contracts manual refresh target ([db7fe69](https://github.com/QaraLabs/adalqarau/commit/db7fe69248798f089606d569fb0a2ec96f665c90))

## [1.17.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.16.3...backend-v1.17.0) (2026-02-24)


### Features

* **backend:** implement suspicious contracts backend pipeline ([#50](https://github.com/QaraLabs/adalqarau/issues/50)) ([eef7c00](https://github.com/QaraLabs/adalqarau/commit/eef7c004232ba57df4d5bf992c65990ddd74a532))

## [1.16.3](https://github.com/QaraLabs/adalqarau/compare/backend-v1.16.2...backend-v1.16.3) (2026-02-19)


### Build System

* **backend,frontend:** update Go to 1.25.5, bump all dependencies ([e854fdd](https://github.com/QaraLabs/adalqarau/commit/e854fdd3e15c9eeaab0f89097dd40d0098ab6a3d))

## [1.16.2](https://github.com/QaraLabs/adalqarau/compare/backend-v1.16.1...backend-v1.16.2) (2026-02-19)


### Bug Fixes

* **backend,frontend:** ignore stale running jobs and show last update date ([dc1cb83](https://github.com/QaraLabs/adalqarau/commit/dc1cb83051091ed0b7ce97bf082ece698dfea6e8))

## [1.16.1](https://github.com/QaraLabs/adalqarau/compare/backend-v1.16.0...backend-v1.16.1) (2026-02-19)


### Bug Fixes

* **backend:** replace unbounded isFetchAll export with paginated limit ([3358034](https://github.com/QaraLabs/adalqarau/commit/33580345cabfcc14db71722930e2e47c4949d758))

## [1.16.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.15.1...backend-v1.16.0) (2026-02-16)


### Features

* **backend:** add admin-triggered refresh status flow for indicators ([02c573f](https://github.com/QaraLabs/adalqarau/commit/02c573f3e6773900e86c54ad06fe68b340dd1e96))
* **backend:** add sync-contracts service and reset yearly sync ([466373c](https://github.com/QaraLabs/adalqarau/commit/466373c18a7030487eb8cc4ec870bc2c25062f18))
* **backend:** migrate auth token lifecycle to postgres ([1d30b48](https://github.com/QaraLabs/adalqarau/commit/1d30b481d3ce24bb40b4248d9cdcec823f5f2795))


### Code Refactoring

* **backend:** replace valkey with postgres key-value storage ([3265c48](https://github.com/QaraLabs/adalqarau/commit/3265c48b18b313904440cec88bb2d91b4f404f6e))

## [1.15.1](https://github.com/QaraLabs/adalqarau/compare/backend-v1.15.0...backend-v1.15.1) (2026-02-15)


### Performance Improvements

* **backend:** optimize analytics refresh and postgres tuning ([f7722f0](https://github.com/QaraLabs/adalqarau/commit/f7722f01eaa8ee61598603a9a6ea2ed03b7bf8be))

## [1.15.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.14.0...backend-v1.15.0) (2026-02-14)


### Features

* **backend:** add admin export cleanup endpoints ([7b364c5](https://github.com/QaraLabs/adalqarau/commit/7b364c50b9b4ea67814c8bc5e414a8ac74cee88f))


### Bug Fixes

* **backend:** enforce viewer role restrictions on exports and reports ([8e8b1ad](https://github.com/QaraLabs/adalqarau/commit/8e8b1ad0bcf2dbd61ae0c69205e7765088662fd8))
* **backend:** make contract sync cyclical and exhaust pagination ([915b40c](https://github.com/QaraLabs/adalqarau/commit/915b40c800991bc28bb3750b1f03b08000123dde))

## [1.14.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.13.0...backend-v1.14.0) (2026-02-13)


### Features

* **backend:** include company names and indicator counts in unload reports ([4fd77a0](https://github.com/QaraLabs/adalqarau/commit/4fd77a0160c1a84c229642ff27674a95ff845591))
* **backend:** include company reports in unload list response ([89ee0e9](https://github.com/QaraLabs/adalqarau/commit/89ee0e9b836e6dc67dcffa665de30e102ee70a6e))
* **backend:** send company report completion notifications to users ([1184c8a](https://github.com/QaraLabs/adalqarau/commit/1184c8a13cc11c8fe900da62f63b7472b830eef4))
* **frontend:** unify unloads and reports in a single polling view ([3c873d0](https://github.com/QaraLabs/adalqarau/commit/3c873d099aa7f2687f13fa60fde2e1502e76d157))


### Bug Fixes

* **backend:** version company report links and validate cached files ([02ad886](https://github.com/QaraLabs/adalqarau/commit/02ad886b13cf3764965db3aeb657a066b17dd986))
* **frontend:** restore download actions and single-page unload option ([bc59a03](https://github.com/QaraLabs/adalqarau/commit/bc59a03687749e95db08c5db0535e79c8521305f))
* **frontend:** show full indicator count breakdown in report modal ([1a93f59](https://github.com/QaraLabs/adalqarau/commit/1a93f598712b51b8030566efce45c1cb9af4ce1d))

## [1.13.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.12.3...backend-v1.13.0) (2026-02-13)


### Features

* **backend:** add ListMyCompanyReports RPC for server-backed reports ([56928fc](https://github.com/QaraLabs/adalqarau/commit/56928fc9515df32475dbed1f96d0b4af66a4a6df))
* **backend:** remove report row limit and add report generation UX ([22a3acf](https://github.com/QaraLabs/adalqarau/commit/22a3acffc1078d0d63549fbefa8241e3e067da8f))


### Miscellaneous Chores

* **backend:** regenerate protobuf, openapi and frontend types ([c815e99](https://github.com/QaraLabs/adalqarau/commit/c815e99e98694272b6823dff367f1c3b3efd2a4f))

## [1.12.3](https://github.com/QaraLabs/adalqarau/compare/backend-v1.12.2...backend-v1.12.3) (2026-02-13)


### Bug Fixes

* **frontend:** show BIN instead of company name on graph nodes ([e24a084](https://github.com/QaraLabs/adalqarau/commit/e24a0849a369f29348dd435b910ee38b382ed9d0))

## [1.12.2](https://github.com/QaraLabs/adalqarau/compare/backend-v1.12.1...backend-v1.12.2) (2026-02-11)


### Bug Fixes

* **backend:** convert partnership percentages from fractions to 0-100 ([82e44bc](https://github.com/QaraLabs/adalqarau/commit/82e44bcd064052ae8a41c9e3152bb448b1ace190))

## [1.12.1](https://github.com/QaraLabs/adalqarau/compare/backend-v1.12.0...backend-v1.12.1) (2026-02-11)


### Bug Fixes

* **backend:** let frontend control minPercentage default ([50a5b5a](https://github.com/QaraLabs/adalqarau/commit/50a5b5ae810e1b2281293e8518d5bffe31936f54))

## [1.12.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.11.0...backend-v1.12.0) (2026-02-11)


### Features

* **backend:** add percentage filtering for partnership graph ([ae2e355](https://github.com/QaraLabs/adalqarau/commit/ae2e3557e208ada2442c962215eb11a4d7f85d90))


### Bug Fixes

* **frontend:** prevent browser freeze on large company graphs ([3b62111](https://github.com/QaraLabs/adalqarau/commit/3b621110ca444e0c4ef3eb03286da5acf147d10b))

## [1.11.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.10.0...backend-v1.11.0) (2026-02-11)


### Features

* **backend:** add company relationship graph visualization API ([a14c29b](https://github.com/QaraLabs/adalqarau/commit/a14c29bbea830663803dc4537317aa93fa513f93))

## [1.10.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.9.6...backend-v1.10.0) (2026-02-11)


### Features

* **backend:** generate company reports as DOCX using godocx ([8c0195a](https://github.com/QaraLabs/adalqarau/commit/8c0195aba71ce81d44f3953096a3c010d62ed9a2))

## [1.9.6](https://github.com/QaraLabs/adalqarau/compare/backend-v1.9.5...backend-v1.9.6) (2026-02-11)


### Bug Fixes

* **backend:** include build type in release-please changelog config ([c539a05](https://github.com/QaraLabs/adalqarau/commit/c539a05d2a4de7812920da7b499408e22295ee85))

## [1.9.5](https://github.com/QaraLabs/adalqarau/compare/backend-v1.9.4...backend-v1.9.5) (2026-02-07)


### Miscellaneous Chores

* cleanup backend and add codeowners ([f8c3ed8](https://github.com/QaraLabs/adalqarau/commit/f8c3ed87192200cb265b4ce70c34348b23e0824a))
* consolidate monorepo and update backend stack ([41d4cd8](https://github.com/QaraLabs/adalqarau/commit/41d4cd818c2322228e97bcffbb7c74021b09a09d))

## [1.9.4](https://github.com/QaraLabs/adalqarau/compare/backend-v1.9.3...backend-v1.9.4) (2026-02-07)


### Miscellaneous Chores

* update docs ([c639005](https://github.com/QaraLabs/adalqarau/commit/c639005373ffa791615af74ae0f7e6fd666dedf4))

## [1.9.3](https://github.com/QaraLabs/adalqarau/compare/backend-v1.9.2...backend-v1.9.3) (2026-02-07)


### Miscellaneous Chores

* update docker compose ([106fe21](https://github.com/QaraLabs/adalqarau/commit/106fe2106c4996dd4a44d775844a87097b8e889b))

## [1.9.2](https://github.com/QaraLabs/adalqarau/compare/backend-v1.9.1...backend-v1.9.2) (2026-02-07)


### Documentation

* update README to clarify project focus ([#6](https://github.com/QaraLabs/adalqarau/issues/6)) ([4fdc045](https://github.com/QaraLabs/adalqarau/commit/4fdc045e6c66b8664099431042e77f56e0a94219))

## [1.9.1](https://github.com/QaraLabs/adalqarau/compare/backend-v1.9.0...backend-v1.9.1) (2026-02-07)


### Documentation

* change project title from 'DACA API' to 'DACA' ([8d6afff](https://github.com/QaraLabs/adalqarau/commit/8d6afffa6312c758882cd10cf96b9c13c2ebe816))

## [1.7.0](https://github.com/QaraLabs/adalqarau-api/compare/v1.6.0...v1.7.0) (2026-01-30)


### Features

* add .dockerignore file and update migration scripts to include NO TRANSACTION directive ([d14a945](https://github.com/QaraLabs/adalqarau-api/commit/d14a945e7bd5e113dc3118d755caf204c822f38a))
* add analytics cache tables and cron job ([e90e067](https://github.com/QaraLabs/adalqarau-api/commit/e90e067fcc372020d59f4d8efbe6809d601f581f))
* add analytics endpoints and regional filtering for anomalous_prices ([2eaa56d](https://github.com/QaraLabs/adalqarau-api/commit/2eaa56d3280a5a489904624288f4656bd25a53a5))
* add cache reading for analytics endpoints ([f48fb1f](https://github.com/QaraLabs/adalqarau-api/commit/f48fb1f4b61e17821536c7f6d06b9cfe40dd23e8))
* add company search API endpoint ([ad48805](https://github.com/QaraLabs/adalqarau-api/commit/ad488052558cb1b3345203aed348cdd55e6796c8))
* Add Connect service implementations for Telegram, Unload Excel, and Visualization ([3d02ecf](https://github.com/QaraLabs/adalqarau-api/commit/3d02ecf3a3bdd3cc3f946747727446e59f7abfaf))
* add deploy target to Makefile for streamlined deployment process ([457cd00](https://github.com/QaraLabs/adalqarau-api/commit/457cd0074303754b712ffed12d4e7380ad540c0d))
* add docker-compose files for application and database services ([b1a86d3](https://github.com/QaraLabs/adalqarau-api/commit/b1a86d399ed20b566f962fa24dbf729b1e9e2ae2))
* add fair normalization bases for indicators ([7e6b6b5](https://github.com/QaraLabs/adalqarau-api/commit/7e6b6b5d07506cc73bbcbef12569ffcd5944b98e))
* add Frequent Co-bidders indicator and service_config for thresholds ([1ea2249](https://github.com/QaraLabs/adalqarau-api/commit/1ea22494b141641b952b7b6629770e30009edcd6))
* add FrequentCobidders support and Excel export improvements ([fcd8c56](https://github.com/QaraLabs/adalqarau-api/commit/fcd8c56e9eba8f0d32343b68462db2907e151fce))
* add FrequentCobidders support to CompanyIndicators and Export ([fb4547f](https://github.com/QaraLabs/adalqarau-api/commit/fb4547fc4bc55a76e492ecedcef1676f9cddb138))
* add gap fill workers to scan for missing contracts ([552a132](https://github.com/QaraLabs/adalqarau-api/commit/552a1328a1431ef7a2cff7bd38619e640be083f9))
* add lint-full target and force-deps command in Makefile ([80b02d8](https://github.com/QaraLabs/adalqarau-api/commit/80b02d8f2f0dcf86451cf5e456607d05cb1cffbc))
* add logging middleware for gRPC and HTTP requests ([65d6340](https://github.com/QaraLabs/adalqarau-api/commit/65d634006c0eaf3b5885861e01c199b8c5de173f))
* add market statistics and analytics endpoints for Article figures ([fbd5f99](https://github.com/QaraLabs/adalqarau-api/commit/fbd5f99def200893642a2d7abba01056bcb3c6f5))
* add materialized views for analytics query optimization ([1cc4e0d](https://github.com/QaraLabs/adalqarau-api/commit/1cc4e0d3a2f8ddd6e659090b8da0bdb2e30a4016))
* Add minimal dumping contracts functionality ([a0dd015](https://github.com/QaraLabs/adalqarau-api/commit/a0dd015fd9ae61e4a19209085f76c4c6280a001c))
* add missing columns to contracts and contract_diffs tables for improved data tracking ([0241dc3](https://github.com/QaraLabs/adalqarau-api/commit/0241dc3387033a275e00356d08ade45e93e9f073))
* add mock implementation for admin repository and update service methods ([991f4e7](https://github.com/QaraLabs/adalqarau-api/commit/991f4e7726dea034fb7f2bbc608b87dce11142f3))
* add month-level data and direct procurement filtering ([d2d1673](https://github.com/QaraLabs/adalqarau-api/commit/d2d16739c2ef1a027f39c3cbcc22b7093519b314))
* add status filtering to various repository methods and update related protobuf definitions ([d0d1cbc](https://github.com/QaraLabs/adalqarau-api/commit/d0d1cbce092fea2ca807c9da0e5cbb2033afe97b))
* add support for 3 and 4 participant cobidder groups ([bedde79](https://github.com/QaraLabs/adalqarau-api/commit/bedde797c3e87b4cca3a927f22018fe35b081562))
* Add tagging functionality to Makefile and improve error handling in RPC stub generation ([a0442a0](https://github.com/QaraLabs/adalqarau-api/commit/a0442a0ca69aa5e30198b9f18c3948c95bf22817))
* add TRU code filter, multi-BIN cobidders, remove fakt sums ([dc505cf](https://github.com/QaraLabs/adalqarau-api/commit/dc505cf1119fd27e607647ea79946b12fd95e502))
* add username and name fields to auth messages and responses ([f15ca69](https://github.com/QaraLabs/adalqarau-api/commit/f15ca69a4aecdaeb2bb081d77c21bb60ff12f70b))
* add Valkey caching for indicator and visualization services ([d0594c0](https://github.com/QaraLabs/adalqarau-api/commit/d0594c094358d87e2269b09563562d67b32ebc9f))
* add year filter support for multi-BIN joint participation ([f274621](https://github.com/QaraLabs/adalqarau-api/commit/f274621cc86cbeb59fe5deca1c4ccadf08e170e5))
* **admin:** add GetRecentUserActions API endpoint ([4450299](https://github.com/QaraLabs/adalqarau-api/commit/445029936a00862dac0243c48ccc2c2807cfeac1))
* allow empty query in company search to return top companies ([9629b6b](https://github.com/QaraLabs/adalqarau-api/commit/9629b6b2f943d8d119bbd4745bb04636bcdeecb4))
* anomalous prices indicator, user management, and CI/CD improvements ([fcb7cf8](https://github.com/QaraLabs/adalqarau-api/commit/fcb7cf8b55838311c0c1f3ddd2ddd55da7d1fada))
* **anomalous_prices:** add dual median prices (ENS-TRU and Goszakup) ([57e1217](https://github.com/QaraLabs/adalqarau-api/commit/57e12179a4a8eb16202518d868920a8646675fd2))
* **anomalous-prices:** implement anomalous prices indicator API ([61462fe](https://github.com/QaraLabs/adalqarau-api/commit/61462fe7dc9ca38af3a75c19b4d4328c53446302))
* **api:** add assigned_to field to all indicator update requests ([08a6c78](https://github.com/QaraLabs/adalqarau-api/commit/08a6c780cdc08d69356755686230f71583c1eed7))
* **auth:** add remember me functionality for 1-week JWT tokens ([0d26540](https://github.com/QaraLabs/adalqarau-api/commit/0d2654097583daafb8506037019623cfa470f627))
* **auth:** add UpdateUserName and SearchUsers endpoints ([3c42661](https://github.com/QaraLabs/adalqarau-api/commit/3c4266179f2e3db260652349f56b8b5aa68a21a1))
* **auth:** add user management endpoints ([4795e9b](https://github.com/QaraLabs/adalqarau-api/commit/4795e9b6ea67a77755cfaf15db683c67d8d54f43))
* **auth:** add user region management functionality ([868d8ed](https://github.com/QaraLabs/adalqarau-api/commit/868d8ed92854b4e390d13ee5d1bdb8e335d84488))
* **auth:** extend user model to include telegram_id and update related queries ([e4fa4ae](https://github.com/QaraLabs/adalqarau-api/commit/e4fa4ae0a927fa8f59f098a43f34b19a5b785494))
* **auth:** implement token blacklist with Valkey ([6393811](https://github.com/QaraLabs/adalqarau-api/commit/6393811fbed03706fd97054cfd39177e52277a87))
* **company_indicators:** add detailed summary counts for partnerships ([0f9056a](https://github.com/QaraLabs/adalqarau-api/commit/0f9056abff25f5ebd0f5b0e9c11782479e1ead5e))
* **company_indicators:** add pid field to CompanyInfo ([fa5748d](https://github.com/QaraLabs/adalqarau-api/commit/fa5748dc7363b61893ba09bc84137a94ba557d26))
* **company_indicators:** add TENDER_PARTICIPANT role for frequent cobidders ([b2ebd26](https://github.com/QaraLabs/adalqarau-api/commit/b2ebd264f9cfae0709acb00b7f23a1410941cbe0))
* **config:** add config generator script ([7862f92](https://github.com/QaraLabs/adalqarau-api/commit/7862f923fa87191da93dbf40c1e570dd63071df3))
* **contract_fragmentation:** add ref_enstru_desc and ref_enstru_extra_desc fields ([b99c673](https://github.com/QaraLabs/adalqarau-api/commit/b99c6730c6564a7eaf38171bef54ef629fd6c187))
* **contract_fragmentation:** add TRU code filter and improve ref_enstru_name format ([0893960](https://github.com/QaraLabs/adalqarau-api/commit/08939606cfa64fd77fa7ff65d8a45d14b93a5d85))
* **contract_fragmentation:** improve indicator with TRU name tooltip and year calculation ([985bbf0](https://github.com/QaraLabs/adalqarau-api/commit/985bbf05bea76b8b3a187a299d98a1540819aa34))
* **contract_fragmentation:** store ref_enstru_name in table ([fc5acba](https://github.com/QaraLabs/adalqarau-api/commit/fc5acbabd099715609a0832f20bc6bef69356cec))
* **contract:** add Excel export for dumping contracts ([a9551f7](https://github.com/QaraLabs/adalqarau-api/commit/a9551f72d75a5891da342d68e1f3f977ed752ee7))
* **cron:** add run_at_startup support for all scheduled jobs ([71eca4d](https://github.com/QaraLabs/adalqarau-api/commit/71eca4df85a03e49a9c75300763266c42817900e))
* **cron:** add scalability improvements for cronjobs ([4b46835](https://github.com/QaraLabs/adalqarau-api/commit/4b46835b6e68951b0e0b0c58b5ceec67fc37af26))
* **cron:** increase all job timeouts to 1 hour ([a1ca80c](https://github.com/QaraLabs/adalqarau-api/commit/a1ca80cda28f717ad180c18e53a0d7b7953606bc))
* **cronjobs:** add refresh_analytics_cache job ([a9ce25c](https://github.com/QaraLabs/adalqarau-api/commit/a9ce25c61b09b8a2f02fb3c15f0c90940c9bea9f))
* **cronjobs:** populate all visualization cache tables ([9d375b9](https://github.com/QaraLabs/adalqarau-api/commit/9d375b982d38b65ee681580849bd607b8987a319))
* **db:** add city keywords to regions for better contract matching ([b016158](https://github.com/QaraLabs/adalqarau-api/commit/b0161584fcd914f387acfb2547987e8cbed95000))
* Enhance documentation for Telegram and Vault integrations ([85b6447](https://github.com/QaraLabs/adalqarau-api/commit/85b64478895521da53417d8f492454bc721e09e7))
* Enhance gRPC service documentation and improve code structure ([9647766](https://github.com/QaraLabs/adalqarau-api/commit/9647766a2dbabca0864ef54db294147ef37c1767))
* **excel:** display region name and status text instead of IDs ([29fea3c](https://github.com/QaraLabs/adalqarau-api/commit/29fea3cb74364b0e8879f2fe4ec7b9b4732a7c60))
* expand user data insertion in migration for comprehensive user records ([7b12f22](https://github.com/QaraLabs/adalqarau-api/commit/7b12f2275bbdb1a0f61ea580e7101e44381ae9ae))
* **export:** add INDICATOR_FREQUENT_COBIDDERS to export proto ([96906ee](https://github.com/QaraLabs/adalqarau-api/commit/96906ee93f19161d919a659b5f6cda7de91f0608))
* **export:** multi-sheet Excel export for Partnership Intensity and Joint Bidders ([ad46d21](https://github.com/QaraLabs/adalqarau-api/commit/ad46d213a91392ed6ab6b5d04dfc3bfc5c253bdd))
* Frequent Co-bidders indicator with cron job processing ([#68](https://github.com/QaraLabs/adalqarau-api/issues/68)) ([ee3fc54](https://github.com/QaraLabs/adalqarau-api/commit/ee3fc54c21670cf1f52b7accc1fe712dd69283a3))
* **home:** add Home Service for analyst workbench ([a0b0350](https://github.com/QaraLabs/adalqarau-api/commit/a0b0350b2d653205d62963f336f49228945ee2b5))
* implement auto-deploy workflow and enhance Makefile deployment process ([daeef4d](https://github.com/QaraLabs/adalqarau-api/commit/daeef4d1338893ebf60373798126ca7e29af036b))
* Implement dumping contracts service and repository ([#38](https://github.com/QaraLabs/adalqarau-api/issues/38)) ([416d4fd](https://github.com/QaraLabs/adalqarau-api/commit/416d4fde40cf3e0d18354d877a151f2d8699bc71))
* Implement graceful shutdown for gRPC and HTTP servers ([2bf7b00](https://github.com/QaraLabs/adalqarau-api/commit/2bf7b00ccedfa7e91740acaac3a8f17591a4f85b))
* implement include_early_year_data for indicator endpoint ([59ddffc](https://github.com/QaraLabs/adalqarau-api/commit/59ddffcc6ecb116ea4648ef05553d6f95b92aec8))
* Implement Telegram integration for user connection and notifications ([b019e9a](https://github.com/QaraLabs/adalqarau-api/commit/b019e9a61d0daf1b488b3aced2c9de1fcf0102d0))
* implement user name handling in login, refresh token, and register processes ([f15ca69](https://github.com/QaraLabs/adalqarau-api/commit/f15ca69a4aecdaeb2bb081d77c21bb60ff12f70b))
* improve indicator history tracking ([f3e878c](https://github.com/QaraLabs/adalqarau-api/commit/f3e878cbfada7d83164209e4c4504fb156268a6f))
* indicator improvements with config centralization and retry logic ([4aeb550](https://github.com/QaraLabs/adalqarau-api/commit/4aeb5509c9a06e01b0a7d7d1c5059b4314ca2566))
* **indicators:** add anomalous prices indicator with deviation filter ([e90d2ee](https://github.com/QaraLabs/adalqarau-api/commit/e90d2eeb34f5a38f231037fbd3504afc4560f19d))
* **indicators:** add assigned_to support for take-in-work feature ([89d5e67](https://github.com/QaraLabs/adalqarau-api/commit/89d5e67e29f41aae00e4b01399b6ee0c9c1d2f95))
* **indicators:** add soft delete (hidden) for historical data preservation ([bd51342](https://github.com/QaraLabs/adalqarau-api/commit/bd513421e52e169a8a0e5b658c27ca45d4a4349e))
* **indicators:** add status, reason, assignedTo fields to all indicators ([6104542](https://github.com/QaraLabs/adalqarau-api/commit/6104542662cf6acfb30c28980280b1489ae29e6b))
* **lint:** add deprecated comment linter ([7862f92](https://github.com/QaraLabs/adalqarau-api/commit/7862f923fa87191da93dbf40c1e570dd63071df3))
* migrate from MinIO to AWS SDK v2 for S3 integration ([c451d4d](https://github.com/QaraLabs/adalqarau-api/commit/c451d4dc86003e587e4cd2304c45b0f64570cd7d))
* move migration and swagger to different files ([0235201](https://github.com/QaraLabs/adalqarau-api/commit/0235201e4b2fd6b56b486c4eb788c181a20a1dbd))
* remove deprecated monitoring files and add OpenAPI generation scripts ([f201264](https://github.com/QaraLabs/adalqarau-api/commit/f20126478615608324907e20d0445548caddfd02))
* **rpc:** implement RPC stubs generation script ([7862f92](https://github.com/QaraLabs/adalqarau-api/commit/7862f923fa87191da93dbf40c1e570dd63071df3))
* **security:** add security headers middleware ([6760c59](https://github.com/QaraLabs/adalqarau-api/commit/6760c59181a3d04608da6345626acf9c1c7bf6f4))
* separate aggregated indicators with all-time and per-year calculations ([53c5aa9](https://github.com/QaraLabs/adalqarau-api/commit/53c5aa9a7f3e855124d89d511141e5564d5398fa))
* **sync:** add parallel contract sync with 6 workers ([7f4ddec](https://github.com/QaraLabs/adalqarau-api/commit/7f4ddec0920075d95f51bbfc139f7cde8a0ddd6f))
* **telegram:** add topic support and fix bot command handling ([3d63e6f](https://github.com/QaraLabs/adalqarau-api/commit/3d63e6f16b5289087132103b9a681ae148540c24))
* **unload_excel:** add contract fragmentation Excel export ([326f601](https://github.com/QaraLabs/adalqarau-api/commit/326f6012667993fb320131906f5ca2ff65b58c7f))
* **unload:** add anomalous prices export indicator ([84d75ae](https://github.com/QaraLabs/adalqarau-api/commit/84d75ae1f0c9afa153f67322c8999cc982beafab))
* **unload:** implement anomalous prices Excel export ([3a39a63](https://github.com/QaraLabs/adalqarau-api/commit/3a39a6362562b580a7b1984ed5efd411e072e24f))
* Update API version and add Telegram notification service ([cff1e59](https://github.com/QaraLabs/adalqarau-api/commit/cff1e5904ed290f01611ff12387373518769b28b))
* update auth interceptor to use v1 in service routes for consistency ([a1f1ce8](https://github.com/QaraLabs/adalqarau-api/commit/a1f1ce8e334830d6522c6fb517934c435718e88c))
* update AuthInterceptor and AuthHTTPInterceptor to include user name in context ([c0f17ef](https://github.com/QaraLabs/adalqarau-api/commit/c0f17ef9cce1f491d5bf1b391107284bac671833))
* update CORS settings to allow all origins and methods for improved accessibility ([4756062](https://github.com/QaraLabs/adalqarau-api/commit/4756062ed9a5ffba89b8977cfaaffab5fd0d0544))
* update CORS settings to allow requests from specific origin and enhance allowed headers ([8f6e224](https://github.com/QaraLabs/adalqarau-api/commit/8f6e2249fbe2f3999a2f10b87ba69be462c78116))
* update SetupHTTPMux to accept servers parameter for improved service registration ([bafd345](https://github.com/QaraLabs/adalqarau-api/commit/bafd345348ee6c984afc5eecc6d5898c0f06b634))
* update statistics and excel export for cobidder groups ([eb86347](https://github.com/QaraLabs/adalqarau-api/commit/eb86347bfbc13104b77bdd40cc58825a8d9b8e8f))
* **visualization:** add visualization API for analytics dashboards ([40170b7](https://github.com/QaraLabs/adalqarau-api/commit/40170b7e0c830e6c7f137d1afb8f53a40267987c))


### Bug Fixes

* Add listen_addresses for Docker networking ([646e168](https://github.com/QaraLabs/adalqarau-api/commit/646e168a9fb94da4b6a76cd83ffbff23a3dc300b))
* add missing docker pull command in deploy target for updated image retrieval ([f508b97](https://github.com/QaraLabs/adalqarau-api/commit/f508b97ad325fe5823e27896f2af4ca62a5cb06e))
* add missing newlines at the end of configuration files for consistency ([3e77abb](https://github.com/QaraLabs/adalqarau-api/commit/3e77abbbfea69690a0b633fb88dc7dfbed4ad393))
* add missing permissions section in ci-pipeline.yaml ([fbf7030](https://github.com/QaraLabs/adalqarau-api/commit/fbf703011f850e3507b1bd23678b5bdc74137e23))
* add missing ports configuration for db service in docker-compose ([f1e3d6d](https://github.com/QaraLabs/adalqarau-api/commit/f1e3d6d2f2beef99f73accbfa6eb6419be97e9ba))
* add NO TRANSACTION for concurrent index migration ([431d1c4](https://github.com/QaraLabs/adalqarau-api/commit/431d1c4c34acc3c5570b76754479bec0aece5492))
* add nolint:dupl for similar dumping contract structs ([a857b5b](https://github.com/QaraLabs/adalqarau-api/commit/a857b5b1e9c111667f7ac2d32a47e4fa9b27ae9f))
* add protoc-gen-connect-go to Makefile and regenerate pb ([45ba6ee](https://github.com/QaraLabs/adalqarau-api/commit/45ba6ee4419cd4c925acb054fcc62ae040f9080b))
* add RefreshAnalyticsCache to job registry type switches ([b694646](https://github.com/QaraLabs/adalqarau-api/commit/b694646253a6cd4f16f4a22041766dc06808591d))
* add sleep commands in deploy target for improved stability during deployment ([28849e6](https://github.com/QaraLabs/adalqarau-api/commit/28849e6b74d049c0ae9c98ac4ffa0aaa5623edf5))
* add sort field mapping for all indicators ([e880516](https://github.com/QaraLabs/adalqarau-api/commit/e88051633d4d80423c51f662d1f1424e8853119a))
* add squawk ignore comments to migration ([c9428ec](https://github.com/QaraLabs/adalqarau-api/commit/c9428ec2851511797e8159b7ef476c3451988e08))
* address lint errors after anomalous prices removal ([71f1082](https://github.com/QaraLabs/adalqarau-api/commit/71f1082956f15bd2c255654ca8633e2362f0050a))
* adjust calculation for dumping percentage in ProcessDumpingContracts ([23ba17a](https://github.com/QaraLabs/adalqarau-api/commit/23ba17a17e8894a066240e500ec3dd5969ff90ad))
* **admin:** filter ghost tables from stats query ([f9c6fee](https://github.com/QaraLabs/adalqarau-api/commit/f9c6feeecaafba5b11f4ddacbf2ac180d598d744))
* **anomalous_prices:** concat desc_ru + extra_desc_ru for ref_enstru_name ([d331579](https://github.com/QaraLabs/adalqarau-api/commit/d331579f40f0d7e6691d8cc394df979bf7eb87c9))
* **anomalous_prices:** map sort field names to database columns ([8ebbb87](https://github.com/QaraLabs/adalqarau-api/commit/8ebbb873ab4fdbc3e16953fd6c5fd5946a4aa1fe))
* **anomalous_prices:** require both medians (ENS-TRU and Goszakup) ([5cb1183](https://github.com/QaraLabs/adalqarau-api/commit/5cb1183cf2fdb4a82df04d65a46e9bd874ecd4f4))
* **anomalous_prices:** use units_name for enstru_price_data join ([46e990a](https://github.com/QaraLabs/adalqarau-api/commit/46e990af9d460c93bf3859dac4bd113f49c86b17))
* **api:** register anomalous prices service in API server ([3e1f06d](https://github.com/QaraLabs/adalqarau-api/commit/3e1f06d8078f6bd27539fbb14ac016047bf05053))
* **auth:** add Dims to pgtype.Array for proper PostgreSQL array handling ([d9c86aa](https://github.com/QaraLabs/adalqarau-api/commit/d9c86aad892af897c87183f379a27ee32131cf65))
* **auth:** add nil checks for token blacklist service ([29a848f](https://github.com/QaraLabs/adalqarau-api/commit/29a848f32e29dba1d989373090e35ec451309776))
* **auth:** add role delegation validation ([5792d52](https://github.com/QaraLabs/adalqarau-api/commit/5792d527ec33618841cea78b91ab84189a9dcc43))
* **auth:** use proper JWT error types instead of string matching ([46fa9e9](https://github.com/QaraLabs/adalqarau-api/commit/46fa9e9726e1b08bdca4b2482499d10c38ada6c2))
* **ci:** cache vendor.protogen for buf lint dependencies ([3b3817c](https://github.com/QaraLabs/adalqarau-api/commit/3b3817cd372a3a165490d80ce44eefc5c7c83520))
* **ci:** correct test paths - remove non-existent models directory ([8982ec4](https://github.com/QaraLabs/adalqarau-api/commit/8982ec47f95a0552d757b344d772b6ea0bd0fdf9))
* **ci:** exclude problematic migration from squawk due to parser bug with array functions ([f2315af](https://github.com/QaraLabs/adalqarau-api/commit/f2315af05c0bf7daee29989180969bfba34cd5b4))
* **ci:** exclude problematic migration from squawk linting ([e79b1a0](https://github.com/QaraLabs/adalqarau-api/commit/e79b1a0528439d5f7f3ae02f95e14e08df071636))
* **ci:** lint entire project, remove exclusions ([e0dd065](https://github.com/QaraLabs/adalqarau-api/commit/e0dd065e6a29e06c8179310d79f522420109d227))
* **ci:** prevent push workflow from being cancelled by PR workflow ([c36d172](https://github.com/QaraLabs/adalqarau-api/commit/c36d1729f0ff819d3b6b02d8c27ea1ec8fc1b7e1))
* **ci:** run tests across entire project ([8db6569](https://github.com/QaraLabs/adalqarau-api/commit/8db6569012a9188f5ff67a341ee889fcad383475))
* **company_indicators:** add status and hidden filters to match indicator pages ([1e1102a](https://github.com/QaraLabs/adalqarau-api/commit/1e1102afc4d96931548fa9f5b301b92960838950))
* **company_indicators:** add status and hidden filters to summary counts ([e9d7341](https://github.com/QaraLabs/adalqarau-api/commit/e9d7341577636ce09cbf297fc9fd08980a9870fd))
* **company_indicators:** convert customer/supplier percentages to 0-100 range ([402e3ce](https://github.com/QaraLabs/adalqarau-api/commit/402e3ce26cbdbdb1273209ac3fb36e35de7346bd))
* **company_indicators:** fix joint_bidders year column error ([c960ca3](https://github.com/QaraLabs/adalqarau-api/commit/c960ca3de45efb5255cd52d17ced33fa27250580))
* **company_indicators:** fix partnership_intensity year column error ([88153e8](https://github.com/QaraLabs/adalqarau-api/commit/88153e877c0b6bd1a4f4fb8ce686bed9bf1d7674))
* **company_indicators:** query joint_bidders _years tables for counts ([5e1285f](https://github.com/QaraLabs/adalqarau-api/commit/5e1285fa4a019a629c3cdb2338e81d9fd73b9138))
* **company_indicators:** query partnership_intensity_years for all-time counts ([b7af546](https://github.com/QaraLabs/adalqarau-api/commit/b7af546fca3942d4d84b0c2b0b9f8f6c7d6d0779))
* **company_indicators:** update table references to new schema names ([734c0f3](https://github.com/QaraLabs/adalqarau-api/commit/734c0f39a59804c5f058ffbafba7b2ad9bb6d98c))
* **company_indicators:** use _years tables for joint_bidders and partnership_intensity ([34b18b4](https://github.com/QaraLabs/adalqarau-api/commit/34b18b4140a6e94a535cd370831f00481f20d801))
* **config:** increase unload job timeout from 10s to 30m ([98e061c](https://github.com/QaraLabs/adalqarau-api/commit/98e061c0db4b7d2d7eca5edbc9ade637654b47a0))
* **contract_fragmentation:** add ref_contract_type_id filter and contract_count &gt;= 2 ([48fb66d](https://github.com/QaraLabs/adalqarau-api/commit/48fb66d7128022a37fcffc2fcbf4f92fc9e6ec14))
* **contract_fragmentation:** add sort field mapping for COUNT to contract_count ([a297cba](https://github.com/QaraLabs/adalqarau-api/commit/a297cba273e680d4e9fbe2e5dee2d8a3a874d117))
* **contract_fragmentation:** select longest TRU description instead of alphabetically first ([2b663bd](https://github.com/QaraLabs/adalqarau-api/commit/2b663bd9228e587fd6fd56d96e68fc673a28ccc5))
* **contract_fragmentation:** show full TRU description with extra_desc_ru ([f4a4ab3](https://github.com/QaraLabs/adalqarau-api/commit/f4a4ab3625f65a652926e200a926ec7fe699fe4a))
* **contract_sum_increase:** filter only by contract_sum_diff_percent ([a93774b](https://github.com/QaraLabs/adalqarau-api/commit/a93774b3b6b837c54dc8aa368dcc45909ac1e043))
* correct formatting of publicMethods in AuthInterceptor for consistency ([9b7a8d3](https://github.com/QaraLabs/adalqarau-api/commit/9b7a8d366272f56bbca1cf80b7240fad42680336))
* correct joint_bidders table names in performance indexes migration ([d16caae](https://github.com/QaraLabs/adalqarau-api/commit/d16caaed11778019a062397b984e6a2cd05b9dd7))
* correct JSON field name for CompletedAt in Unload marshaling tests ([07e0195](https://github.com/QaraLabs/adalqarau-api/commit/07e0195aa7007a2a93937d0eda7b2a3299adbcbf))
* correct percentage calculation in ProcessDumpingContracts query ([d7afe47](https://github.com/QaraLabs/adalqarau-api/commit/d7afe47f6786615db5a86760fd568a1a0ce39644))
* correct SQL queries for triples percentages calculation ([c228b15](https://github.com/QaraLabs/adalqarau-api/commit/c228b15686455e7041314da120c0518dbd7d84a0))
* **critical:** resolve three critical security and logic issues ([aeee51d](https://github.com/QaraLabs/adalqarau-api/commit/aeee51d1cd3392a14d6d7216f8c1b22c698de32b))
* **cron:** add grace period for graceful job shutdown ([db332cb](https://github.com/QaraLabs/adalqarau-api/commit/db332cbe9d846448a06184bfa18154a0e0951624))
* **cron:** add missing schedule/timeout handlers for enstru and anomalous prices jobs ([e2eb145](https://github.com/QaraLabs/adalqarau-api/commit/e2eb145184d78d1794a1a2cc80b557c22b40f2e3))
* **cronjobs:** fix SQL queries in analytics cache refresh ([c6344c1](https://github.com/QaraLabs/adalqarau-api/commit/c6344c1e32e9b93cf5b2f26a2429b84c5acbac64))
* **cronjobs:** handle empty region names in analytics cache ([d7bfab8](https://github.com/QaraLabs/adalqarau-api/commit/d7bfab8e5b67ff0c493d2bcf80e94c2d3957ff80))
* **cron:** optimize enstru price collection schedule ([b444da7](https://github.com/QaraLabs/adalqarau-api/commit/b444da7e1ea491f07c0954001695e3f7bc5ea83c))
* **cron:** persist ENSTRU price collection offset in cron_info ([6aef817](https://github.com/QaraLabs/adalqarau-api/commit/6aef8176949988d066e59a0483c6b3117a60135d))
* customer_supplier_pairs now groups data by year ([c7060ef](https://github.com/QaraLabs/adalqarau-api/commit/c7060ef9aabc8c9cd15e94ee81f6d7b0190575f1))
* **db:** increase PostgreSQL shm_size to 1gb ([5fd6bbf](https://github.com/QaraLabs/adalqarau-api/commit/5fd6bbfae74f2d53718b4198d4cf83351775c759))
* **docker:** use 127.0.0.1 in swagger healthcheck to avoid IPv6 issues ([2b663bd](https://github.com/QaraLabs/adalqarau-api/commit/2b663bd9228e587fd6fd56d96e68fc673a28ccc5))
* **enstru:** reduce batch size to 100 to prevent DB timeouts ([65d8c27](https://github.com/QaraLabs/adalqarau-api/commit/65d8c27274b2aed0f7fa8e93363103d0c4ec2067))
* ensure force removal of docker volume in deploy script ([e168bf5](https://github.com/QaraLabs/adalqarau-api/commit/e168bf550ce8d752c193e123713592b79e090b3d))
* ensure golangci-lint runs during the generate target in Makefile ([06be0d7](https://github.com/QaraLabs/adalqarau-api/commit/06be0d7a939355a4998f6080bdf5abf3053d6c35))
* **excel:** correct hyperlink limit constant for anomalous prices ([198f670](https://github.com/QaraLabs/adalqarau-api/commit/198f670cfb03167b1eb2df31e5d53224ea34d544))
* **excel:** correct hyperlink limit constant for anomalous prices ([dbf39cc](https://github.com/QaraLabs/adalqarau-api/commit/dbf39cce4c9377189507878dd56c852c0d2660f2))
* **excel:** replace hyperlinks with text URL columns ([766e7ca](https://github.com/QaraLabs/adalqarau-api/commit/766e7ca8daeded83e268811d86a88c3a74221dc5))
* **excel:** replace hyperlinks with text URL columns ([3d9af79](https://github.com/QaraLabs/adalqarau-api/commit/3d9af79c035dca3442525d88fa2a33e0fd5255ad))
* exclude squawk rules for safe constraint operations ([d89d8e9](https://github.com/QaraLabs/adalqarau-api/commit/d89d8e95ccfa9741a0769eaee66159490a157001))
* extend refresh_analytics_cache job timeout to 2 hours ([8c4e5e3](https://github.com/QaraLabs/adalqarau-api/commit/8c4e5e36a6407f1830400e5580fcbd51a9567bd9))
* extend statement timeout for analytics cache refresh ([cafb326](https://github.com/QaraLabs/adalqarau-api/commit/cafb32660d786663024aa4cbf11a54962009daa4))
* filter hidden records in visualization queries ([83d1a6e](https://github.com/QaraLabs/adalqarau-api/commit/83d1a6e78cec353a6921e2635131060c070d448e))
* **filters:** remove fc. prefix from frequent_cobidders sort field ([79663e0](https://github.com/QaraLabs/adalqarau-api/commit/79663e0cb4a5ad9eff13d153e618061b8ea3aa0f))
* handle NULL values in company indicators and populate details ([de72c77](https://github.com/QaraLabs/adalqarau-api/commit/de72c77b41561cce34ce88015b64d88f3328034f))
* **home:** correct column names for MyTasks query ([58c3553](https://github.com/QaraLabs/adalqarau-api/commit/58c355373638a8451942942581c2f1765f582c4c))
* **home:** rename deviation_percentage to enstru_deviation_pct ([e78c366](https://github.com/QaraLabs/adalqarau-api/commit/e78c36634f4e21aa5f582783309eae7c79c1e9df))
* improve context handling and logging consistency ([e07eb2f](https://github.com/QaraLabs/adalqarau-api/commit/e07eb2f839882106730d8620c8793b2665adc530))
* improve password validation and code quality ([c175f42](https://github.com/QaraLabs/adalqarau-api/commit/c175f4261e93855577a55b1428a7825a2ffc0b50))
* improve security and validation ([f5f05e9](https://github.com/QaraLabs/adalqarau-api/commit/f5f05e917874c9be91e8aedbcfc40e76a4913d1d))
* include PlanSum in contract filtering logic ([c78d9f7](https://github.com/QaraLabs/adalqarau-api/commit/c78d9f7e0c70d4d2764bffb50191f7b8df2cfb5c))
* increase process_pairs timeout to 15 minutes ([cb480f9](https://github.com/QaraLabs/adalqarau-api/commit/cb480f95dfabd340b6d215a247a59d2584eb4b58))
* **indicators:** reset assigned_to and reason when returning to IN_REVIEW status ([ae9856d](https://github.com/QaraLabs/adalqarau-api/commit/ae9856d3f3a8e82ecb1fe98357b9602a8796d784))
* lint errors and add skip_ci workflow dispatch option ([5d6a7f6](https://github.com/QaraLabs/adalqarau-api/commit/5d6a7f64e0c470904d51a89558e05641c44626f5))
* **lint:** add missing return statements after exhaustive switches ([9df873d](https://github.com/QaraLabs/adalqarau-api/commit/9df873d0d91bca43242987ae2ce415c3c1b1feff))
* **lint:** add nolint directive for funlen in getCustomerSupplierPairAppearances ([42fed99](https://github.com/QaraLabs/adalqarau-api/commit/42fed99e0ca31cd60c6f8eae0640613a69512b38))
* **lint:** add nolint directive for registerHTTPServices funlen ([90b600c](https://github.com/QaraLabs/adalqarau-api/commit/90b600cbe115f26a15919322d81da5e1c9f3adf5))
* **lint:** add nolint:funlen for ProcessContractDiffs ([e4dc68e](https://github.com/QaraLabs/adalqarau-api/commit/e4dc68ef7f6559205ab6e6d384fddae46ed9f480))
* **lint:** address all linter issues in anomalous prices implementation ([debba31](https://github.com/QaraLabs/adalqarau-api/commit/debba31d54ea41bbe39fe39f58f4e5a363671f9f))
* **lint:** address linter issues in anomalous prices implementation ([2e5208f](https://github.com/QaraLabs/adalqarau-api/commit/2e5208fb710cbe9a02fbe3f9dbc3e9189b483bdb))
* **lint:** address linting issues in tests and update buf config ([24d99e1](https://github.com/QaraLabs/adalqarau-api/commit/24d99e1030068c06e27c9c57f35151d7f912b1a4))
* **lint:** fix protogetter issues and add funlen nolint directives ([3991a81](https://github.com/QaraLabs/adalqarau-api/commit/3991a81205d94dcff650b12c6a672a01b1c9a3a3))
* **lint:** refactor long function and single-case switch ([6ef3b46](https://github.com/QaraLabs/adalqarau-api/commit/6ef3b46d9a27792c0dfed3fde5e744473ac3d0c0))
* **lint:** remove unused id field from frequentCobidderRow ([e161cb6](https://github.com/QaraLabs/adalqarau-api/commit/e161cb6cfff1c2ab0ceed66a92c55180e69f87ff))
* **lint:** resolve all linter issues for full project scan ([7a745b7](https://github.com/QaraLabs/adalqarau-api/commit/7a745b70cfedd0c1241982a11252bdf9450b1964))
* **lint:** resolve linting errors and improve code generator ([5397336](https://github.com/QaraLabs/adalqarau-api/commit/5397336a79d46e3b2d38d89a495a42e3353de1f1))
* **lint:** revert to DEFAULT for buf lint CI compatibility ([e4c61cb](https://github.com/QaraLabs/adalqarau-api/commit/e4c61cb2d9d6df1f92fb9fc934873ff145efa547))
* **lint:** update nolint directives for deprecated legacy fields ([a4bc427](https://github.com/QaraLabs/adalqarau-api/commit/a4bc4278c66a4144b9f65908ca2ea15e2dedaa60))
* **lint:** use DEFAULT instead of STANDARD for buf lint compatibility ([7a5e611](https://github.com/QaraLabs/adalqarau-api/commit/7a5e61131dcc116d0834c41ca5df3ae6ca776c02))
* **lint:** use nolint for protogetter where type mismatch exists ([5d0820e](https://github.com/QaraLabs/adalqarau-api/commit/5d0820e579bd199f1f0d679ef9f6126141440fd6))
* make query field optional in SearchCompanies to allow empty queries ([8239d6b](https://github.com/QaraLabs/adalqarau-api/commit/8239d6bc66fa160360f45cbf1937bf79d755f936))
* **migration:** correct SQL syntax for renaming columns and adding new columns in anomalous_prices table ([d91ded1](https://github.com/QaraLabs/adalqarau-api/commit/d91ded1a8ba2670d88c399bf210ce85b6b79087a))
* **migration:** drop NOT NULL constraint on enstru_deviation_pct ([e54780a](https://github.com/QaraLabs/adalqarau-api/commit/e54780a0cfa20c91a1ccc849fe519ffff7635b79))
* **migration:** remove non-existent is_active column from index ([edbe88f](https://github.com/QaraLabs/adalqarau-api/commit/edbe88f170f3472522083e22eab4e3c836f2efb2))
* **migrations:** add goose StatementBegin/End markers back for squawk compatibility ([cd72e98](https://github.com/QaraLabs/adalqarau-api/commit/cd72e98b399e13664e2b651981b6fca519d523af))
* **migrations:** add missing columns to _years tables ([787c81d](https://github.com/QaraLabs/adalqarau-api/commit/787c81d37a4302c2870724a8bce0f3ebe6302742))
* **migrations:** frequent_cobidders_3/4 don't have assigned_at column ([c060cf8](https://github.com/QaraLabs/adalqarau-api/commit/c060cf89648db3c50520331c06e1fed986481fcb))
* **migrations:** handle sequence ownership and add month column ([b9e746f](https://github.com/QaraLabs/adalqarau-api/commit/b9e746f5902623e2b1ec2e29c4c9d1b3f6bdb7b2))
* **migration:** simplify index migration, remove redundant indexes ([83ed792](https://github.com/QaraLabs/adalqarau-api/commit/83ed79290f66d82981ab999bda7039a5fbfd3141))
* **migrations:** remove goose StatementBegin/End markers causing squawk lint errors ([839bacf](https://github.com/QaraLabs/adalqarau-api/commit/839bacffd953ac3c78b6dc75f2dda28ef7a18840))
* **migrations:** remove references to non-existent created_at/updated_at columns ([33b3726](https://github.com/QaraLabs/adalqarau-api/commit/33b3726e7514044168abb8d1ba549f305653c015))
* **migrations:** unnest array_remove calls to fix squawk parser ([5eefff6](https://github.com/QaraLabs/adalqarau-api/commit/5eefff69e1e073e8226ff3b1cbf252db9784613d))
* **migration:** use correct join for tender_participants ([810c658](https://github.com/QaraLabs/adalqarau-api/commit/810c658d176a9900cb78c64569a58da246d7e757))
* **migration:** use NO TRANSACTION for concurrent index creation ([ff9472b](https://github.com/QaraLabs/adalqarau-api/commit/ff9472b4113e3cc31d7b4156338b0682c9670752))
* **mocks:** regenerate S3 mocks with GetBucket method ([e551627](https://github.com/QaraLabs/adalqarau-api/commit/e5516271be7682a2b67b38b4142f6add2c3065e9))
* remove non-existent month column from customer_supplier_pairs ON CONFLICT ([7b4d06b](https://github.com/QaraLabs/adalqarau-api/commit/7b4d06b61ee84a097dc6d7167a5ce1a4d78d5162))
* remove unnecessary blank lines in publish.yaml ([43966b9](https://github.com/QaraLabs/adalqarau-api/commit/43966b9de57955ebce6f0c409d81a0f8cb6cd822))
* remove unnecessary newline in HTTP server handler for cleaner code ([297b2bb](https://github.com/QaraLabs/adalqarau-api/commit/297b2bbf25f86ea5eb1929034de4a6c7ae88e459))
* remove unused context parameter in createSheetContractDiff function ([afef7c1](https://github.com/QaraLabs/adalqarau-api/commit/afef7c1326177097ec82bda926685aad8d11e2d7))
* remove updated_at references from customer_supplier_pairs query ([2b8182a](https://github.com/QaraLabs/adalqarau-api/commit/2b8182a438dbd040c301e0154dea60c594cd0c14))
* **repo:** fix indicator search to only filter by non-empty search fields ([47b5f2a](https://github.com/QaraLabs/adalqarau-api/commit/47b5f2a75c8c99346e67483111e3772ada6027d2))
* **repository:** add explicit type casts to SQL parameters ([5ac4dd1](https://github.com/QaraLabs/adalqarau-api/commit/5ac4dd188719cf4a793b1895b08c490e8cba2fad))
* resolve ambiguous ORDER BY in participant distribution query ([acfc009](https://github.com/QaraLabs/adalqarau-api/commit/acfc009ed6648c87338d00a879f5f394ac502d50))
* resolve CI lint issues for squawk and protolint ([4e1a972](https://github.com/QaraLabs/adalqarau-api/commit/4e1a9723e8be91de0a2c55e092f8310b4ce535e8))
* resolve golangci-lint errors ([c102e94](https://github.com/QaraLabs/adalqarau-api/commit/c102e94e10f71cc4963988a5efa1e1b3d19ce3b5))
* resolve lint errors and add fail-fast to CI pipeline ([c04b974](https://github.com/QaraLabs/adalqarau-api/commit/c04b974cfbca164b1b5147e731ac5b70c8035f32))
* resolve lint errors for magic numbers and protogetter ([fa9c563](https://github.com/QaraLabs/adalqarau-api/commit/fa9c5639588386814748ddcd335dcbb3bbd90fbb))
* resolve lint errors in analytics repository ([9d2482b](https://github.com/QaraLabs/adalqarau-api/commit/9d2482b38f704a6a995492662f0b5f6cbe42c29f))
* resolve lint issues in visualization and related code ([3900bf6](https://github.com/QaraLabs/adalqarau-api/commit/3900bf6993cc43ad897fce84e1af06032db12412))
* resolve linter errors in analytics cache refresh ([9e87651](https://github.com/QaraLabs/adalqarau-api/commit/9e87651ca4415d09f01f3b813b71a86a824ea9d8))
* resolve linting errors and test failures ([7ce0565](https://github.com/QaraLabs/adalqarau-api/commit/7ce0565211d3c16b601302109fde4461677c40fc))
* resolve protobuf line length warnings and configure squawk ([9eef3d0](https://github.com/QaraLabs/adalqarau-api/commit/9eef3d087de3ad4c5b8842f4c00f152f225b9aec))
* resolve squawk warnings in anomalous prices migrations ([492eec2](https://github.com/QaraLabs/adalqarau-api/commit/492eec21ba421ae0cf5d20fbc9da921426607fed))
* resolve variable shadowing in getParticipantTotals ([bbffe67](https://github.com/QaraLabs/adalqarau-api/commit/bbffe67de37258e27708d5243ac914f3fae90d11))
* restore original network name in docker-compose ([876f479](https://github.com/QaraLabs/adalqarau-api/commit/876f47963e15d897291bd1c86834daf36b811bdb))
* **s3:** use configured bucket instead of hardcoded value ([9ca0680](https://github.com/QaraLabs/adalqarau-api/commit/9ca0680e5966c53b86d7828e2449c31179e1dbc8))
* set correct version 1.6.0 in release-please manifest ([f62b435](https://github.com/QaraLabs/adalqarau-api/commit/f62b435823df63f268523278e49de1f0cbb82e8f))
* specify output binary names in go build commands for clarity ([3359341](https://github.com/QaraLabs/adalqarau-api/commit/3359341e0538297088e0ac6e4ba13dc5bea088ec))
* split market_stats normalization query to avoid timeout ([f6e70e8](https://github.com/QaraLabs/adalqarau-api/commit/f6e70e86a0ce2e5c100aeb201cdd3299b25e7e55))
* **sql:** prevent SQL injection in CAST concatenation ([4ceaf70](https://github.com/QaraLabs/adalqarau-api/commit/4ceaf70aafb73fddf5c50548a7bbaf35a9af2d9f))
* **sql:** use deterministic region selection in customer-supplier pairs ([05b19d5](https://github.com/QaraLabs/adalqarau-api/commit/05b19d57ed1e58d809665b94cbd956fd199e9e08))
* **sql:** use interval multiplication instead of string concatenation for paymentDays ([f916a5d](https://github.com/QaraLabs/adalqarau-api/commit/f916a5d4d8d09d67c5dd1420934b5b7ed961163b))
* suppress Telegram notifications for client-canceled requests and fix regional indicators cache ([e538110](https://github.com/QaraLabs/adalqarau-api/commit/e5381102f730908b1447417dac14abbd988f343f))
* **test:** remove unused name field from testCase struct ([f3f90b4](https://github.com/QaraLabs/adalqarau-api/commit/f3f90b4fdc15ee06b9bacc976a2c19780bea0e68))
* **tests:** update tests for token blacklist integration ([64f847d](https://github.com/QaraLabs/adalqarau-api/commit/64f847debe024be33ebddccf554ce2aadff7c72b))
* **unload_excel:** update test calls to match new constructor signature ([7c7457e](https://github.com/QaraLabs/adalqarau-api/commit/7c7457ed42dfb9b412ae5fcbdd82bd0da7c05978))
* update auth service methods to handle new user structure with username and name ([f15ca69](https://github.com/QaraLabs/adalqarau-api/commit/f15ca69a4aecdaeb2bb081d77c21bb60ff12f70b))
* update branch references from master to main in CI pipeline and publish workflow ([82b2277](https://github.com/QaraLabs/adalqarau-api/commit/82b2277ac97c73d8977ed82809320939449ab394))
* update deploy target to remove docker volume more reliably ([29984d2](https://github.com/QaraLabs/adalqarau-api/commit/29984d2bc03990aa63717ad5b60fd18d314cd1b8))
* update deployment environment to use only self-hosted runners ([60cb297](https://github.com/QaraLabs/adalqarau-api/commit/60cb297d56ac7c7986214d2fca1494680c6f0f10))
* update golangci-lint installation script to use version 2.1.6 ([4510423](https://github.com/QaraLabs/adalqarau-api/commit/451042342476bc9c38383409d2d120fae6796674))
* update nolint comment for clarity on MinimalDumpingContract structure ([98f96d2](https://github.com/QaraLabs/adalqarau-api/commit/98f96d20e8b70633747fd7c2735a3c6ba7f9d01a))
* update sort field from c_last.contract_sum to cd.last_contract_sum ([f26aff8](https://github.com/QaraLabs/adalqarau-api/commit/f26aff8b194562044af365980473155695a835f8))
* update squawk to v2.34.0 for require-timeout-settings rule ([9d34ae3](https://github.com/QaraLabs/adalqarau-api/commit/9d34ae3fa9cc7bfe72fa5eb81cc07b898db75b52))
* update TAGNAME assignment and environment variable usage in publish workflow ([9ca5cc7](https://github.com/QaraLabs/adalqarau-api/commit/9ca5cc779b768c58fba87bc5999816e584b4913b))
* use ALTER TABLE DROP CONSTRAINT instead of DROP INDEX ([f6023cd](https://github.com/QaraLabs/adalqarau-api/commit/f6023cd2302c10fece08ec42d08c266326c4ee96))
* Use edoburu/pgbouncer image instead of bitnami ([ecd72b8](https://github.com/QaraLabs/adalqarau-api/commit/ecd72b8462722f9e39b522469c955c5504cec630))
* Use edoburu/pgbouncer:latest tag ([b9df31a](https://github.com/QaraLabs/adalqarau-api/commit/b9df31aac487fc98eb254ccc5827f9163203acb1))
* Use internal pgbouncer port 5432 ([726ebfa](https://github.com/QaraLabs/adalqarau-api/commit/726ebfacb14ad6e711feeded4938cde51d3ec852))
* use NO TRANSACTION for CONCURRENTLY index migration ([072816e](https://github.com/QaraLabs/adalqarau-api/commit/072816e2323c4c28bde2569e3967dd8f4b4fc61d))
* use pgx.ErrNoRows instead of sql.ErrNoRows for unload requests ([59f21fd](https://github.com/QaraLabs/adalqarau-api/commit/59f21fd2ecdff17549aafb74f0f1c2ab31ca0f5f))
* use postgres:latest to match existing data ([7e57762](https://github.com/QaraLabs/adalqarau-api/commit/7e577629bda1f0f737c71e44aa466ad2b11ca564))
* use postgres:latest to match existing data directory ([d8c224e](https://github.com/QaraLabs/adalqarau-api/commit/d8c224efaf820b0e82441496bacd87d381b39985))
* Use SCRAM-SHA-256 auth for PgBouncer ([8f74ff5](https://github.com/QaraLabs/adalqarau-api/commit/8f74ff5116e94e37edc866b2a5ec20f06ea39771))
* **visualization:** only add hidden filter for aggregated indicator tables ([756abc9](https://github.com/QaraLabs/adalqarau-api/commit/756abc98785f3580f24ccb325eea3b80ae506405))
* **visualization:** recreate analytics cache tables ([378cc25](https://github.com/QaraLabs/adalqarau-api/commit/378cc25addfb0ac635a81b609f812288b8c796b7))
* **visualization:** use _years tables for aggregated indicators in regional analysis ([1c9b2e3](https://github.com/QaraLabs/adalqarau-api/commit/1c9b2e363fa6db9b56d596a20638b11991a4952f))
* **visualization:** use _years tables for year-based indicator queries ([73f2b5a](https://github.com/QaraLabs/adalqarau-api/commit/73f2b5a1bd6646fe7dc4a1452f2aaed8bbe3fea8))


### Performance

* add cache table for GetRegionalTrends ([da9c08a](https://github.com/QaraLabs/adalqarau-api/commit/da9c08abda61e4cfc837966a5a7866b8ef4a1230))
* add company indicator counts cache for fast search ([2a9e742](https://github.com/QaraLabs/adalqarau-api/commit/2a9e74231f7316a3000da708e513bde3708f5d9e))
* add indexes and denormalize contract_sum_increase ([b840cb2](https://github.com/QaraLabs/adalqarau-api/commit/b840cb21a2e810f370609e280b9005125945623b))
* **ci:** optimize pipeline with parallel lint, test, and docker build ([01a9073](https://github.com/QaraLabs/adalqarau-api/commit/01a90731d1e3494e031368afa2d23187aa19cf55))
* **db:** add indexes for month-level customer_supplier_pairs query ([7f966e1](https://github.com/QaraLabs/adalqarau-api/commit/7f966e1df33bf1a6eca54ee6bc6ac7432f7e4718))
* **enstru:** increase batch size from 100 to 800 ([3912485](https://github.com/QaraLabs/adalqarau-api/commit/39124851b58c5c76c9e9cc275475cf69542a67fe))
* optimize CONTRACT_FRAGMENTATION with generated column ([a50862f](https://github.com/QaraLabs/adalqarau-api/commit/a50862fad2e92016fbbddae8b2dadebf5f590864))
* optimize customer_supplier_pairs processing with multi-step approach ([fe1afa6](https://github.com/QaraLabs/adalqarau-api/commit/fe1afa69d2c1d239ea53f53171c3d7fa40b41f97))
* optimize database queries and cronjob scheduling ([7b436de](https://github.com/QaraLabs/adalqarau-api/commit/7b436de79cbb115c7643f9c7c49193d384a8c3a6))
* optimize frequent_cobidders_3 with multi-step approach ([2ff44f8](https://github.com/QaraLabs/adalqarau-api/commit/2ff44f89a3da888cbff054281057eb9dd864d779))
* optimize frequent_cobidders_4 with multi-step approach ([dc46845](https://github.com/QaraLabs/adalqarau-api/commit/dc46845d5da2074d6bb506cdba5adcb65ebc180a))
* remove slow subquery for ref_enstru_name lookup ([585b8ef](https://github.com/QaraLabs/adalqarau-api/commit/585b8ef3f65f6bbe968bb3c2e13438a69843134e))


### Refactoring

* add progress logging for contract fetching and resyncing operations ([941a20e](https://github.com/QaraLabs/adalqarau-api/commit/941a20e5a21abbd1fdbe35610ffa94648cfd2f29))
* **anomalous_prices:** format function signatures and improve query readability ([9b7fc63](https://github.com/QaraLabs/adalqarau-api/commit/9b7fc63b8c4837d1074db6caa13276911f3232a5))
* **auth:** reduce complexity in ValidateToken ([9341ce7](https://github.com/QaraLabs/adalqarau-api/commit/9341ce7bfe9805a8579880e72cc3d1cef1a9351d))
* build on server instead of using ghcr.io ([17b2a21](https://github.com/QaraLabs/adalqarau-api/commit/17b2a210d77309d665591b76a1df178bd619bfb6))
* centralize MinFinYear and region IDs helpers ([28a8557](https://github.com/QaraLabs/adalqarau-api/commit/28a85577b026c06841fcc24e65ac23f7cbf3d46f))
* **company_indicators:** remove quadruples from joint bidders summary ([d4c05b1](https://github.com/QaraLabs/adalqarau-api/commit/d4c05b121a934612da4b5a722c00dae3d3c82e67))
* enhance ProcessDumpingContracts with upsert logic and logging for deleted and upserted counts ([41f4d53](https://github.com/QaraLabs/adalqarau-api/commit/41f4d5393d6e2c11c681ba0b0a78a2d80a4d4a79))
* extract helper for frequent cobidders processing ([57991a8](https://github.com/QaraLabs/adalqarau-api/commit/57991a83dae055983d454cadc1567eec6c5834b0))
* extract helper functions from GetMultiBINJointParticipation ([79ea8e4](https://github.com/QaraLabs/adalqarau-api/commit/79ea8e4dab1d6f35cddf6ef8b3f33f628274380b))
* extract triple step execution to reduce funlen ([5193dbc](https://github.com/QaraLabs/adalqarau-api/commit/5193dbcf4941c5b14352efd121bd2814c9b14193))
* fix function length linting errors in anomalous_prices ([fa8c381](https://github.com/QaraLabs/adalqarau-api/commit/fa8c381106ff864d2598c3a6ec6e36c9c9678970))
* **indicators:** centralize config, add retry logic, optimize SQL ([925bffa](https://github.com/QaraLabs/adalqarau-api/commit/925bffaf075d8791d8e67d3b1ec694ef2e55fb49))
* **makefile:** simplify lint to run on all files ([105c05d](https://github.com/QaraLabs/adalqarau-api/commit/105c05d176add057c72c7f39582d2c483d1d24c3))
* modify repository methods to return user details including name ([f15ca69](https://github.com/QaraLabs/adalqarau-api/commit/f15ca69a4aecdaeb2bb081d77c21bb60ff12f70b))
* professional Makefile and build configs ([efd2708](https://github.com/QaraLabs/adalqarau-api/commit/efd270841471242ef1ade9d48ab7ca3b1b1d311d))
* professional Makefile and build configs ([#66](https://github.com/QaraLabs/adalqarau-api/issues/66)) ([0c7dff2](https://github.com/QaraLabs/adalqarau-api/commit/0c7dff25d12dd84543c231252c5cecfaeab2f8a4))
* remove analytics, restructure indicator tables ([945b36e](https://github.com/QaraLabs/adalqarau-api/commit/945b36efe8d91733f8d6188b2f70042ae040b832))
* remove code formatting step from documentation and streamline linting instructions ([6092268](https://github.com/QaraLabs/adalqarau-api/commit/6092268f1e7cdba7a560a50b95055ce50bcc9874))
* remove parallel contract sync workers ([ba196c2](https://github.com/QaraLabs/adalqarau-api/commit/ba196c200d8d189fe0c8772475de46357ce8e8df))
* remove unnecessary indexes and add drop table statements in migration files ([31af6db](https://github.com/QaraLabs/adalqarau-api/commit/31af6db59ed6d0207daca584db2fd42339abf8f0))
* remove Vault dependency, use Valkey for Telegram connect codes ([cb8e48e](https://github.com/QaraLabs/adalqarau-api/commit/cb8e48ea6f9fdd7afcefdb20fae2b0f1af37314e))
* remove version and ports from docker-compose files, set network mode to host ([33161f5](https://github.com/QaraLabs/adalqarau-api/commit/33161f555df0e0a433d22541e691525b91701b3c))
* rename API endpoints and packages to new naming convention ([00dcc78](https://github.com/QaraLabs/adalqarau-api/commit/00dcc786ae4a808ebf0371a506b546d2b208fd47))
* rename legacy indicator enum values to new naming convention ([bf43af4](https://github.com/QaraLabs/adalqarau-api/commit/bf43af4d477afbccaa65af6c41bda07f12d3370d))
* rename Дробление договора to Фрагментация договора ([207c6e2](https://github.com/QaraLabs/adalqarau-api/commit/207c6e2c79cf28309f18503d8d54ff162cb46336))
* reorganize docker-compose.yaml for improved readability and structure ([4068792](https://github.com/QaraLabs/adalqarau-api/commit/40687923603e4ff391602cf89cfcc60957e6a9dc))
* reorganize GraphQL query structure and move filter types for clarity ([2f05a98](https://github.com/QaraLabs/adalqarau-api/commit/2f05a9883366590dad8dc85537ddb8b6bfac050f))
* **repository:** reduce cognitive complexity in indicator repositories ([f08a718](https://github.com/QaraLabs/adalqarau-api/commit/f08a71801b87ef372ceac4bade60081bfffe7ebd))
* restructure GetAnomalousPrices to separate parameter building logic ([651553d](https://github.com/QaraLabs/adalqarau-api/commit/651553dde50c3b6d3695cc762eb9461e77629ec4))
* simplify handling of contract sum difference percentages in GetContractDiffsByRootContractIds ([0b10a3f](https://github.com/QaraLabs/adalqarau-api/commit/0b10a3f673367a4cbd8b197d9f45b12d8c0e9c9d))
* streamline deploy target in Makefile for improved readability and efficiency ([251ad85](https://github.com/QaraLabs/adalqarau-api/commit/251ad855cbcdc3abe69864b5170f0599ccb001aa))
* streamline deployment workflow by consolidating login steps and improving code clarity ([3bad1a4](https://github.com/QaraLabs/adalqarau-api/commit/3bad1a45f26c7309760f79a838a0e7c0ffbbc168))
* streamline dumping contracts processing with combined query and add sorting criteria for dumping percentage ([321a8d6](https://github.com/QaraLabs/adalqarau-api/commit/321a8d6523ad9be04e586b62db69d179fb4efbd8))
* streamline migration scripts by removing unnecessary goose statements and adding primary keys to new tables ([98fcc23](https://github.com/QaraLabs/adalqarau-api/commit/98fcc234c37bafe19b8164252e60ba96fc60e2de))
* update deployment scripts to specify docker-compose files for applications and databases, remove taskfile.yaml ([096187d](https://github.com/QaraLabs/adalqarau-api/commit/096187de675ad32c5918f47b4b1b231398163e5c))
* update docker-compose files to use networks instead of host mode and improve healthcheck commands ([c7fccc6](https://github.com/QaraLabs/adalqarau-api/commit/c7fccc6ef994ee6adedbaf0a050baec3ed180da4))
* update ProcessDumpingContracts to use separate delete and insert queries ([daf4cee](https://github.com/QaraLabs/adalqarau-api/commit/daf4ceeaed5dd7fef7e59d56ac6679155024ea97))
* use fixed start year 2016 for frequent cobidders ([5ca6c3d](https://github.com/QaraLabs/adalqarau-api/commit/5ca6c3d1f9fd5317735d0138bc1a0277c0e01aff))
