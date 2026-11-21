# Changelog

## [3.0.6](https://github.com/QaraLabs/adalqarau/compare/backend-v3.0.5...backend-v3.0.6) (2026-11-21)


### Bug Fixes

* **backend:** stop operational Telegram alerts while error notifications are disabled ([#611](https://github.com/QaraLabs/adalqarau/issues/611)) ([dc7b732](https://github.com/QaraLabs/adalqarau/commit/dc7b7328e90c38719a52d65b8bb13cb09f7550e6))

## [3.0.5](https://github.com/QaraLabs/adalqarau/compare/backend-v3.0.4...backend-v3.0.5) (2026-11-20)


### Bug Fixes

* **backend:** report a rejected Goszakup token once, with the reason the source gave ([#609](https://github.com/QaraLabs/adalqarau/issues/609)) ([d41b350](https://github.com/QaraLabs/adalqarau/commit/d41b3508162df8bd355b23cbd7ebbe486e62a126))

## [3.0.4](https://github.com/QaraLabs/adalqarau/compare/backend-v3.0.3...backend-v3.0.4) (2026-11-18)


### Bug Fixes

* **backend:** alert on a Goszakup outage only when it outlasts one run ([#605](https://github.com/QaraLabs/adalqarau/issues/605)) ([41182de](https://github.com/QaraLabs/adalqarau/commit/41182decf32a7f4bb0526e60dfb59f4ca4606261))
* **backend:** count each supplier and customer once in the market totals ([#608](https://github.com/QaraLabs/adalqarau/issues/608)) ([7e120d0](https://github.com/QaraLabs/adalqarau/commit/7e120d009a3a6fe19cacbe3b768f0ac3213cc397))

## [3.0.3](https://github.com/QaraLabs/adalqarau/compare/backend-v3.0.2...backend-v3.0.3) (2026-11-12)


### Bug Fixes

* **analytics:** choose active tender rows before reading them in full ([c7e3982](https://github.com/QaraLabs/adalqarau/commit/c7e3982767c585054415d7bd78631ad4d2592f1a))
* **analytics:** list each company once in the company search ([#596](https://github.com/QaraLabs/adalqarau/issues/596)) ([7f9baf2](https://github.com/QaraLabs/adalqarau/commit/7f9baf2d9f26d321db2283ebefba86632cc0ed05))
* **backend:** show indicators 10 and 11 on the overview ([#594](https://github.com/QaraLabs/adalqarau/issues/594)) ([9d58bc1](https://github.com/QaraLabs/adalqarau/commit/9d58bc11bb1d7828f4551bfa1ae7f9ca131593b4))
* say when a paid-without-act contract has several ENSTRU codes ([#597](https://github.com/QaraLabs/adalqarau/issues/597)) ([eec79e0](https://github.com/QaraLabs/adalqarau/commit/eec79e08f51fddbd045d62bd5ef4a1450a7328a2))
* show evidence for every indicator in a company's signals ([#598](https://github.com/QaraLabs/adalqarau/issues/598)) ([10edbb0](https://github.com/QaraLabs/adalqarau/commit/10edbb079191aef3b16fb6d0a95a46428bf0aae0))


### Performance Improvements

* **backend:** read each export in one pass instead of paging it ([#599](https://github.com/QaraLabs/adalqarau/issues/599)) ([3f89195](https://github.com/QaraLabs/adalqarau/commit/3f891952ad43fc72684d5836d807c5e9647de06c))

## [3.0.2](https://github.com/QaraLabs/adalqarau/compare/backend-v3.0.1...backend-v3.0.2) (2026-11-05)


### Bug Fixes

* **backend:** stop ClickHouse memory spikes that failed page loads ([#588](https://github.com/QaraLabs/adalqarau/issues/588)) ([985d0aa](https://github.com/QaraLabs/adalqarau/commit/985d0aae54089a4289ad3412337f1cfb1a6f0e5e))

## [3.0.1](https://github.com/QaraLabs/adalqarau/compare/backend-v3.0.0...backend-v3.0.1) (2026-11-05)


### Bug Fixes

* **backend:** compare link concentration with share bands ([#585](https://github.com/QaraLabs/adalqarau/issues/585)) ([afaaf4e](https://github.com/QaraLabs/adalqarau/commit/afaaf4e69a88401008ceb355706457403a098f5f))

## [3.0.0](https://github.com/QaraLabs/adalqarau/compare/backend-v2.22.0...backend-v3.0.0) (2026-11-05)


### ⚠ BREAKING CHANGES

* remove the anomalous prepayment indicator ([#582](https://github.com/QaraLabs/adalqarau/issues/582))

### Features

* remove the anomalous prepayment indicator ([#582](https://github.com/QaraLabs/adalqarau/issues/582)) ([b1cdaf2](https://github.com/QaraLabs/adalqarau/commit/b1cdaf20e32e4a073f5d5bdce4fb4592a61442a6))


### Miscellaneous Chores

* turn the repository into the research monorepo ([#580](https://github.com/QaraLabs/adalqarau/issues/580)) ([1dd543e](https://github.com/QaraLabs/adalqarau/commit/1dd543e1cf4f0670cbef4d649e9d042fcaefacaa))

## [2.22.0](https://github.com/QaraLabs/adalqarau/compare/backend-v2.21.2...backend-v2.22.0) (2026-11-05)


### Features

* **backend:** run background jobs and exports on River instead of a custom engine ([#577](https://github.com/QaraLabs/adalqarau/issues/577)) ([e2ff618](https://github.com/QaraLabs/adalqarau/commit/e2ff6184e7f9cee64a90fdcd566249c0c9dd50a3))

## [2.21.2](https://github.com/QaraLabs/adalqarau/compare/backend-v2.21.1...backend-v2.21.2) (2026-11-03)


### Bug Fixes

* **backend:** key company search cards by BIN and participant ([#573](https://github.com/QaraLabs/adalqarau/issues/573)) ([3d751f9](https://github.com/QaraLabs/adalqarau/commit/3d751f9eb374a177d1f68e4070e28ff63c27dc23))

## [2.21.1](https://github.com/QaraLabs/adalqarau/compare/backend-v2.21.0...backend-v2.21.1) (2026-11-02)


### Bug Fixes

* **backend:** make exports work end to end at production scale ([#572](https://github.com/QaraLabs/adalqarau/issues/572)) ([1e3c03e](https://github.com/QaraLabs/adalqarau/commit/1e3c03e5bb72c9cfbc6513831fe2aeec6a425564))
* **backend:** retry slow active tender pages with smaller limits ([#568](https://github.com/QaraLabs/adalqarau/issues/568)) ([3bfdb1c](https://github.com/QaraLabs/adalqarau/commit/3bfdb1c829c7c5884e32d1cd25d3a39ae1df7d69))


### Documentation

* correct the agent guides and stale comments ([#571](https://github.com/QaraLabs/adalqarau/issues/571)) ([17af8e7](https://github.com/QaraLabs/adalqarau/commit/17af8e776100863928843a004378a9f9674df0a3))
* describe the backend as it runs now and prune unused configuration ([#570](https://github.com/QaraLabs/adalqarau/issues/570)) ([99703af](https://github.com/QaraLabs/adalqarau/commit/99703af035dcf1f3ede844bea0ed3bb0d2505875))


### Code Refactoring

* **backend:** build indicator filters through one typed function ([#559](https://github.com/QaraLabs/adalqarau/issues/559)) ([cbb4f10](https://github.com/QaraLabs/adalqarau/commit/cbb4f100510d392fabac2ede77c77846b2edb529))
* **backend:** delete internal/tools ([#565](https://github.com/QaraLabs/adalqarau/issues/565)) ([40732da](https://github.com/QaraLabs/adalqarau/commit/40732da11a0aba4c2548e7400c51c0bc0b1ab412))
* **backend:** drop const op and finish the smaller cleanups ([#567](https://github.com/QaraLabs/adalqarau/issues/567)) ([7940799](https://github.com/QaraLabs/adalqarau/commit/79407995adf69f89c5c30150a57bf02352cebc67))
* **backend:** group auth, admin, exports, Telegram and sync by feature ([#566](https://github.com/QaraLabs/adalqarau/issues/566)) ([b7de4e7](https://github.com/QaraLabs/adalqarau/commit/b7de4e7521764f52dddc2585e02f6644fb101b7b))
* **backend:** make apperror the only error type and localize errors in the frontend ([#562](https://github.com/QaraLabs/adalqarau/issues/562)) ([7eb73f8](https://github.com/QaraLabs/adalqarau/commit/7eb73f8367700c82aabe0ac61de6bf806c9ad02a))
* **backend:** pass loggers and contexts explicitly ([#564](https://github.com/QaraLabs/adalqarau/issues/564)) ([4191052](https://github.com/QaraLabs/adalqarau/commit/4191052fa055434ed783f73478820f2c5906221a))
* **backend:** rename the Argus service to analytics and its database to procurement ([#554](https://github.com/QaraLabs/adalqarau/issues/554)) ([5e7dee9](https://github.com/QaraLabs/adalqarau/commit/5e7dee9fc0d89f7dcf1443d061e95a4dedecfb8d))
* **backend:** serve table indicators through one generic path ([#560](https://github.com/QaraLabs/adalqarau/issues/560)) ([6b30693](https://github.com/QaraLabs/adalqarau/commit/6b306935738e8aa34610b676568dd96aeb2b019d))
* **backend:** wire each API feature in its own function ([#561](https://github.com/QaraLabs/adalqarau/issues/561)) ([12dd14e](https://github.com/QaraLabs/adalqarau/commit/12dd14ebc13e93801a629dc7092077a5d429610f))


### Tests

* **backend:** replace large mocks with fakes and fail on goroutine leaks ([#569](https://github.com/QaraLabs/adalqarau/issues/569)) ([6dfac09](https://github.com/QaraLabs/adalqarau/commit/6dfac0900681a76d4d70e1b6f073cb93e0b0d5b7))

## [2.21.0](https://github.com/QaraLabs/adalqarau/compare/backend-v2.20.0...backend-v2.21.0) (2026-11-02)


### Features

* **backend:** keep procurement facts in ClickHouse only ([#550](https://github.com/QaraLabs/adalqarau/issues/550)) ([340c36d](https://github.com/QaraLabs/adalqarau/commit/340c36d4ce20f2125c641298809ddd9e296ebb10))


### Bug Fixes

* **backend:** scope contract chains to the caller's regions ([#553](https://github.com/QaraLabs/adalqarau/issues/553)) ([009687c](https://github.com/QaraLabs/adalqarau/commit/009687c92426a7d2fc2b9336f7ae518775155187))

## [2.20.0](https://github.com/QaraLabs/adalqarau/compare/backend-v2.19.0...backend-v2.20.0) (2026-10-30)


### Features

* **backend:** drop the PostgreSQL indicator and analytics tables ([#549](https://github.com/QaraLabs/adalqarau/issues/549)) ([817d8fe](https://github.com/QaraLabs/adalqarau/commit/817d8fea9244e4fc43773a3b37b9fa1d219d2f76))


### Bug Fixes

* **backend:** let large exports finish and record their failures ([#551](https://github.com/QaraLabs/adalqarau/issues/551)) ([c30b03a](https://github.com/QaraLabs/adalqarau/commit/c30b03aba3175f7b8ea932b5194829076bed21c8))

## [2.19.0](https://github.com/QaraLabs/adalqarau/compare/backend-v2.18.0...backend-v2.19.0) (2026-10-30)


### Features

* **backend:** serve every indicator from Argus and stop computing them in PostgreSQL ([#547](https://github.com/QaraLabs/adalqarau/issues/547)) ([a9c539b](https://github.com/QaraLabs/adalqarau/commit/a9c539b5a22b56061b24ff1fd0f80ee91df47cbb))


### Bug Fixes

* **backend:** fail instead of falling back on missing config and roles ([#546](https://github.com/QaraLabs/adalqarau/issues/546)) ([2c7f9bc](https://github.com/QaraLabs/adalqarau/commit/2c7f9bc5f938520fcd2ede09b109c6f18fae2e68))

## [2.18.0](https://github.com/QaraLabs/adalqarau/compare/backend-v2.17.3...backend-v2.18.0) (2026-10-29)


### Features

* **backend:** stop the PostgreSQL jobs whose tables Argus now serves ([#535](https://github.com/QaraLabs/adalqarau/issues/535)) ([642c517](https://github.com/QaraLabs/adalqarau/commit/642c51766a0edba00bfcc9b4017be71090e58afd))


### Bug Fixes

* **argus:** divide unit prices in decimals for unit quantity anomalies ([#540](https://github.com/QaraLabs/adalqarau/issues/540)) ([8412020](https://github.com/QaraLabs/adalqarau/commit/8412020e6af6effd0997df07245586076e1ff8f7))
* **infra:** stop the deploy from skipping Argus on a SIGPIPE race ([#537](https://github.com/QaraLabs/adalqarau/issues/537)) ([8d1924d](https://github.com/QaraLabs/adalqarau/commit/8d1924d27cac312d21d54c8d2eb592a7dfafc1c3))

## [2.17.3](https://github.com/QaraLabs/adalqarau/compare/backend-v2.17.2...backend-v2.17.3) (2026-10-29)


### Bug Fixes

* **backend:** read routed modules only from Argus, exports and company report included ([#533](https://github.com/QaraLabs/adalqarau/issues/533)) ([8bb5e66](https://github.com/QaraLabs/adalqarau/commit/8bb5e66c70ff53d1724522f6b0a3a0090460de4d))

## [2.17.2](https://github.com/QaraLabs/adalqarau/compare/backend-v2.17.1...backend-v2.17.2) (2026-10-29)


### Bug Fixes

* **backend:** accept company_indicator_counts and company_risk in ARGUS_READ_MODULES ([#530](https://github.com/QaraLabs/adalqarau/issues/530)) ([05e6088](https://github.com/QaraLabs/adalqarau/commit/05e608823ff22af0bc2122009bc8554b1ac95273))

## [2.17.1](https://github.com/QaraLabs/adalqarau/compare/backend-v2.17.0...backend-v2.17.1) (2026-10-29)


### Bug Fixes

* **backend:** clear cached indicator reads when an Argus build publishes ([#528](https://github.com/QaraLabs/adalqarau/issues/528)) ([cf41e22](https://github.com/QaraLabs/adalqarau/commit/cf41e225108fb2aa2427028912598bb3037a5878))

## [2.17.0](https://github.com/QaraLabs/adalqarau/compare/backend-v2.16.5...backend-v2.17.0) (2026-10-29)


### Features

* **backend:** add Argus, a ClickHouse service to take analytics load off Postgres ([#527](https://github.com/QaraLabs/adalqarau/issues/527)) ([38136ac](https://github.com/QaraLabs/adalqarau/commit/38136ac0f421f9f736dd1fddff8da64744fe5dec))
* **backend:** run background jobs on River with a nightly analysis pipeline ([#519](https://github.com/QaraLabs/adalqarau/issues/519)) ([37409df](https://github.com/QaraLabs/adalqarau/commit/37409df4b854d06017a15644cd5ed4abbf6e1c16))

## [2.16.5](https://github.com/QaraLabs/adalqarau/compare/backend-v2.16.4...backend-v2.16.5) (2026-10-05)


### Bug Fixes

* apply suspicious-contract date and status filters ([5a6fdc9](https://github.com/QaraLabs/adalqarau/commit/5a6fdc9589f05d32bbb21b16eb1568102a474ef8))
* **backend:** make admin sync and export cleanup recoverable ([f974717](https://github.com/QaraLabs/adalqarau/commit/f974717fbe22da507ed0c81a1c0e887a9a04e071))
* **backend:** preserve unload filters and execution dates ([5768c9d](https://github.com/QaraLabs/adalqarau/commit/5768c9d30bd7c6cd4cffe61c6b5814435be9fd66))
* **backend:** round-trip inclusive unload date filters ([208f573](https://github.com/QaraLabs/adalqarau/commit/208f5737a627d11f4149876b2be08f4db3e7581e))
* **backend:** version procurement scores and correct source eligibility ([4be5638](https://github.com/QaraLabs/adalqarau/commit/4be5638e96c6c837670794a88969e4b37c189c79))


### Miscellaneous Chores

* **deps:** bump golang from `512690a` to `f44f6e8` in /src/backend in the backend-images group across 1 directory ([#481](https://github.com/QaraLabs/adalqarau/issues/481)) ([0ae77ba](https://github.com/QaraLabs/adalqarau/commit/0ae77bad73249c4d10f59931d66dc63b4066ff95))
* **deps:** bump the backend-images group across 1 directory with 2 updates ([40e54df](https://github.com/QaraLabs/adalqarau/commit/40e54df3438ac9b141d7610f30587fabf08a1ec4))


### Code Refactoring

* simplify codebase and dependencies ([#490](https://github.com/QaraLabs/adalqarau/issues/490)) ([1262d4e](https://github.com/QaraLabs/adalqarau/commit/1262d4e53b3b5c5178d7518871af824fb08ee919))
* simplify development and backend infrastructure ([d7f5d7a](https://github.com/QaraLabs/adalqarau/commit/d7f5d7af26f013864d3e27d908e7a501886cccb4))

## [2.16.4](https://github.com/QaraLabs/adalqarau/compare/backend-v2.16.3...backend-v2.16.4) (2026-09-10)


### Miscellaneous Chores

* **deps:** bump golang from 1.27.0 to 1.27.1 in /src/backend in the backend-images group ([#463](https://github.com/QaraLabs/adalqarau/issues/463)) ([2df3c6b](https://github.com/QaraLabs/adalqarau/commit/2df3c6b642441d3e171c5c8fdfb68dff478c423b))

## [2.16.3](https://github.com/QaraLabs/adalqarau/compare/backend-v2.16.2...backend-v2.16.3) (2026-09-08)


### Bug Fixes

* **backend:** invalidate joint bidder cache without evidence month ([3b01eca](https://github.com/QaraLabs/adalqarau/commit/3b01eca49755d92ba9917024fbbb67a43e01acc8))
* **backend:** load joint bidder years from published counts ([8270ead](https://github.com/QaraLabs/adalqarau/commit/8270ead0315ec87a4efbfc686581a3ddca7cf2fc))

## [2.16.2](https://github.com/QaraLabs/adalqarau/compare/backend-v2.16.1...backend-v2.16.2) (2026-09-08)


### Bug Fixes

* **backend:** correct indicator evidence and accelerate company detail queries ([b5b672f](https://github.com/QaraLabs/adalqarau/commit/b5b672f1b7318a3549f7a24033096ff519341a17))

## [2.16.1](https://github.com/QaraLabs/adalqarau/compare/backend-v2.16.0...backend-v2.16.1) (2026-09-08)


### Bug Fixes

* **backend:** speed up company indicator lookups by BIN ([c9711cf](https://github.com/QaraLabs/adalqarau/commit/c9711cfdc7f825f11d4e8640a7ffc50d08e2c119))

## [2.16.0](https://github.com/QaraLabs/adalqarau/compare/backend-v2.15.4...backend-v2.16.0) (2026-09-07)


### Features

* **backend:** support all-year company indicators ordered by year ([435e964](https://github.com/QaraLabs/adalqarau/commit/435e96412d5cc8cdd1541153fe6273e301835f37))

## [2.15.4](https://github.com/QaraLabs/adalqarau/compare/backend-v2.15.3...backend-v2.15.4) (2026-09-07)


### Bug Fixes

* **backend:** preserve active tender lots and bound historical price queries ([5250b56](https://github.com/QaraLabs/adalqarau/commit/5250b56f8920322eeb8055ab195b5376e4aa4e5c))
* **backend:** recover tender customers from consistent lot data ([16d1fbb](https://github.com/QaraLabs/adalqarau/commit/16d1fbb860d113ff34a4f284ace0cd676778e887))

## [2.15.3](https://github.com/QaraLabs/adalqarau/compare/backend-v2.15.2...backend-v2.15.3) (2026-09-07)


### Bug Fixes

* **backend:** handle descending OWS cursors and bound active tender scans ([fece49e](https://github.com/QaraLabs/adalqarau/commit/fece49e6189acbe66a7ceba9fff339514d622880))
* **backend:** restore indexed company search for national access ([e5a91db](https://github.com/QaraLabs/adalqarau/commit/e5a91dbb9fe167d79fe9f8541065d0c1674c6241))

## [2.15.2](https://github.com/QaraLabs/adalqarau/compare/backend-v2.15.1...backend-v2.15.2) (2026-09-06)


### Bug Fixes

* **backend:** consume OAuth handoff codes atomically ([#443](https://github.com/QaraLabs/adalqarau/issues/443)) ([dd23a43](https://github.com/QaraLabs/adalqarau/commit/dd23a4383a0856af4815a002845ee88d7c43507f))
* **backend:** enforce PostgreSQL integration checks in CI ([#444](https://github.com/QaraLabs/adalqarau/issues/444)) ([9b7114c](https://github.com/QaraLabs/adalqarau/commit/9b7114c1d7895174f24b1848b3ba08b3c6686924))
* **backend:** enforce regional company analytics and report inputs ([#447](https://github.com/QaraLabs/adalqarau/issues/447)) ([15b2501](https://github.com/QaraLabs/adalqarau/commit/15b2501e6ea8e6dd2b5910225205a562fe324f9a))
* **backend:** include shared reports in each requester history ([#455](https://github.com/QaraLabs/adalqarau/issues/455)) ([11490d8](https://github.com/QaraLabs/adalqarau/commit/11490d85cee9cb3ccd442f82d7f98647d3c0d544))
* **backend:** preserve cron cleanup statement ([8384a68](https://github.com/QaraLabs/adalqarau/commit/8384a68bfcaa485cc8d10cfb1aef843285bb5f4c))
* **backend:** prevent gaps in new archival task cursors ([#454](https://github.com/QaraLabs/adalqarau/issues/454)) ([7be854e](https://github.com/QaraLabs/adalqarau/commit/7be854eeff37009666943669a5cfb76819b0d40b))
* **backend:** reauthorize saved company report access ([#442](https://github.com/QaraLabs/adalqarau/issues/442)) ([c88474c](https://github.com/QaraLabs/adalqarau/commit/c88474cc291a10dc1c8e9931598d6970e6d8e413))
* **backend:** recover legacy tender dead letters on fresh observations ([#441](https://github.com/QaraLabs/adalqarau/issues/441)) ([728c14c](https://github.com/QaraLabs/adalqarau/commit/728c14c1d8d0a7cf0ef3846cc52da5c940fbd16a))
* **backend:** reject stale contract snapshots atomically ([#445](https://github.com/QaraLabs/adalqarau/issues/445)) ([06f5679](https://github.com/QaraLabs/adalqarau/commit/06f5679116ab93428c6029f04102574c15b52def))
* **backend:** show financial year in company reports ([#448](https://github.com/QaraLabs/adalqarau/issues/448)) ([db9d6fc](https://github.com/QaraLabs/adalqarau/commit/db9d6fc65f000b467948e48327745da3f0478965))


### Miscellaneous Chores

* **backend:** clear scheduled run history ([54aa7cf](https://github.com/QaraLabs/adalqarau/commit/54aa7cfc2071d7487861c08f752d41b4938562ad))


### Tests

* **backend:** investigate active tender scan ceiling ([#453](https://github.com/QaraLabs/adalqarau/issues/453)) ([74549d9](https://github.com/QaraLabs/adalqarau/commit/74549d95b29c222a64f696000e55bbf1ca109605))

## [2.15.1](https://github.com/QaraLabs/adalqarau/compare/backend-v2.15.0...backend-v2.15.1) (2026-09-04)


### Miscellaneous Chores

* **backend:** remove legacy cron checkpoints ([bd33035](https://github.com/QaraLabs/adalqarau/commit/bd33035e00e374c4a4fd3727fba1f4e0f6d05cfa))

## [2.15.0](https://github.com/QaraLabs/adalqarau/compare/backend-v2.14.6...backend-v2.15.0) (2026-09-04)


### Features

* **backend:** harden production architecture ([234aec2](https://github.com/QaraLabs/adalqarau/commit/234aec2a7ffc0b73e0fdf0c3cc34e2bf82db3eac))
* **backend:** strengthen procurement ingestion and operations ([415506a](https://github.com/QaraLabs/adalqarau/commit/415506ad54851bc0db01471095f16969893b250f))


### Bug Fixes

* **backend:** preserve migration statement boundaries ([f950044](https://github.com/QaraLabs/adalqarau/commit/f950044c0ce7f31c08bde9855afdd1a3b1a22b41))
* **backend:** protect only released migration history ([f658c20](https://github.com/QaraLabs/adalqarau/commit/f658c200432763b81899672a293585e1ec73db72))

## [2.14.6](https://github.com/QaraLabs/adalqarau/compare/backend-v2.14.5...backend-v2.14.6) (2026-09-01)


### Miscellaneous Chores

* **deps:** bump the backend-images group in /src/backend with 2 updates ([#433](https://github.com/QaraLabs/adalqarau/issues/433)) ([79c53dc](https://github.com/QaraLabs/adalqarau/commit/79c53dc368b8bf352add4f8d0e85df002f237902))
* prepare repository for public release ([#431](https://github.com/QaraLabs/adalqarau/issues/431)) ([28511a5](https://github.com/QaraLabs/adalqarau/commit/28511a5e62f49d02c3e19187a56dc5f20e0db764))

## [2.14.5](https://github.com/QaraLabs/adalqarau/compare/backend-v2.14.4...backend-v2.14.5) (2026-09-01)


### Bug Fixes

* **backend:** use legacy goszakup links in exports ([0f7fcd7](https://github.com/QaraLabs/adalqarau/commit/0f7fcd70c2f2aadc5e42e93b13ebe23ff82d853e))

## [2.14.4](https://github.com/QaraLabs/adalqarau/compare/backend-v2.14.3...backend-v2.14.4) (2026-08-27)


### Bug Fixes

* **backend:** optimize shared contact refresh ([e56c01c](https://github.com/QaraLabs/adalqarau/commit/e56c01c4ac2a6c03c88fea193d77996d76bc8a5b))

## [2.14.3](https://github.com/QaraLabs/adalqarau/compare/backend-v2.14.2...backend-v2.14.3) (2026-08-26)


### Bug Fixes

* **backend:** restore shared contact contracts ([2ece1c2](https://github.com/QaraLabs/adalqarau/commit/2ece1c2986c23b0e7b0fb6c4db88a58e933e2d13))

## [2.14.2](https://github.com/QaraLabs/adalqarau/compare/backend-v2.14.1...backend-v2.14.2) (2026-08-25)


### Bug Fixes

* **backend:** remove stale cron definitions ([d1b03c0](https://github.com/QaraLabs/adalqarau/commit/d1b03c091316ce9fddd17005b8fffd32fbf600de))

## [2.14.1](https://github.com/QaraLabs/adalqarau/compare/backend-v2.14.0...backend-v2.14.1) (2026-08-25)


### Bug Fixes

* **backend:** handle cron jobs without runs ([74c7345](https://github.com/QaraLabs/adalqarau/commit/74c7345c99564da532f6df5c415968cd94d7a552))

## [2.14.0](https://github.com/QaraLabs/adalqarau/compare/backend-v2.13.0...backend-v2.14.0) (2026-08-25)


### Features

* **backend:** use Telegram webhooks and isolate indicator crons ([4e52f58](https://github.com/QaraLabs/adalqarau/commit/4e52f587df9c1ee3cbf539832684f480745d8fc1))

## [2.13.0](https://github.com/QaraLabs/adalqarau/compare/backend-v2.12.3...backend-v2.13.0) (2026-08-24)


### Features

* consolidate PostgreSQL indicator runtime ([#416](https://github.com/QaraLabs/adalqarau/issues/416)) ([1a21421](https://github.com/QaraLabs/adalqarau/commit/1a214210cbf245794535d9d2a83ac997ff0c4b80))

## [2.12.3](https://github.com/QaraLabs/adalqarau/compare/backend-v2.12.2...backend-v2.12.3) (2026-08-23)


### Bug Fixes

* **backend:** simplify runtime dependencies ([13dd584](https://github.com/QaraLabs/adalqarau/commit/13dd584849febb3c24273d716342e321cd95dad2))

## [2.12.2](https://github.com/QaraLabs/adalqarau/compare/backend-v2.12.1...backend-v2.12.2) (2026-08-23)


### Documentation

* refresh public repository guides ([dc2bc17](https://github.com/QaraLabs/adalqarau/commit/dc2bc17168bb5c28134da336c1d3a293fe6c303a))

## [2.12.1](https://github.com/QaraLabs/adalqarau/compare/backend-v2.12.0...backend-v2.12.1) (2026-08-23)


### Bug Fixes

* **backend:** align release image and simplify infrastructure ([533f5c9](https://github.com/QaraLabs/adalqarau/commit/533f5c96926237afef7b2df81b10ecacd6d9b575))

## [2.12.0](https://github.com/QaraLabs/adalqarau/compare/backend-v2.11.1...backend-v2.12.0) (2026-08-23)


### Features

* migrate object storage to RustFS ([c186afa](https://github.com/QaraLabs/adalqarau/commit/c186afabd807fd23c9b81f8f94739f761988fccc))

## [2.11.1](https://github.com/QaraLabs/adalqarau/compare/backend-v2.11.0...backend-v2.11.1) (2026-08-21)


### Bug Fixes

* **backend:** harden runtime and sync correctness ([6471607](https://github.com/QaraLabs/adalqarau/commit/647160766cf920b1021e6206a38108e5da720ace))

## [2.11.0](https://github.com/QaraLabs/adalqarau/compare/backend-v2.10.0...backend-v2.11.0) (2026-08-21)


### Features

* **backend:** establish production architecture ([201b183](https://github.com/QaraLabs/adalqarau/commit/201b1838b9ddca5c1e8edfe19585043f47956b4a))

## [2.10.0](https://github.com/QaraLabs/adalqarau/compare/backend-v2.9.2...backend-v2.10.0) (2026-08-21)


### Features

* prepare source-available distribution ([ca5348d](https://github.com/QaraLabs/adalqarau/commit/ca5348d9694905bf8cad8a57d6911c113d9b87d2))

## [2.9.2](https://github.com/QaraLabs/adalqarau/compare/backend-v2.9.1...backend-v2.9.2) (2026-08-20)


### Bug Fixes

* **indicators:** align export access and taxonomy ([0e1ae14](https://github.com/QaraLabs/adalqarau/commit/0e1ae14e52dc4ed8af6454a416ef41d63a12115f))

## [2.9.1](https://github.com/QaraLabs/adalqarau/compare/backend-v2.9.0...backend-v2.9.1) (2026-08-20)


### Bug Fixes

* **backend:** remove legacy precision score field ([32ec0ec](https://github.com/QaraLabs/adalqarau/commit/32ec0ec76dd8c1696d9c016bb065979f8c174a8e))

## [2.9.0](https://github.com/QaraLabs/adalqarau/compare/backend-v2.8.6...backend-v2.9.0) (2026-08-14)


### Features

* **frontend:** unify indicator dimensions ([#395](https://github.com/QaraLabs/adalqarau/issues/395)) ([d9be27c](https://github.com/QaraLabs/adalqarau/commit/d9be27c8ba6e2d988e0edb08702d501054ddf082))
* **protobuf:** expose indicator dimensions ([#390](https://github.com/QaraLabs/adalqarau/issues/390)) ([3040808](https://github.com/QaraLabs/adalqarau/commit/3040808d51e689817dd69799c45569680fda8934))


### Bug Fixes

* **indicators:** normalize roadmap signal tables ([#391](https://github.com/QaraLabs/adalqarau/issues/391)) ([df7ce39](https://github.com/QaraLabs/adalqarau/commit/df7ce39a4b54a6450a05ce6d65c076339451a0df))

## [2.8.6](https://github.com/QaraLabs/adalqarau/compare/backend-v2.8.5...backend-v2.8.6) (2026-08-13)


### Bug Fixes

* **ci:** resume active joint bidder deployments ([486cfb8](https://github.com/QaraLabs/adalqarau/commit/486cfb8f1637651d152acab168f92cab1e988830))

## [2.8.5](https://github.com/QaraLabs/adalqarau/compare/backend-v2.8.4...backend-v2.8.5) (2026-08-13)


### Bug Fixes

* **backend:** include empty roadmap filters ([3d6c328](https://github.com/QaraLabs/adalqarau/commit/3d6c32834e0601241444e0220b9616fa14e27deb))

## [2.8.4](https://github.com/QaraLabs/adalqarau/compare/backend-v2.8.3...backend-v2.8.4) (2026-08-13)


### Bug Fixes

* **backend:** refresh market stats independently ([9199891](https://github.com/QaraLabs/adalqarau/commit/91998915cb8e356851a719ea5829e573ecfd0602))

## [2.8.3](https://github.com/QaraLabs/adalqarau/compare/backend-v2.8.2...backend-v2.8.3) (2026-08-13)


### Bug Fixes

* **backend:** unblock roadmap indicator refresh ([a6f1e8b](https://github.com/QaraLabs/adalqarau/commit/a6f1e8bfb528d01015638217284c7c0e15b57f20))

## [2.8.2](https://github.com/QaraLabs/adalqarau/compare/backend-v2.8.1...backend-v2.8.2) (2026-08-12)


### Bug Fixes

* **backend:** bound multi-supplier materialization ([eb3203a](https://github.com/QaraLabs/adalqarau/commit/eb3203a7549000b660633a178c63ffd09b69221c))

## [2.8.1](https://github.com/QaraLabs/adalqarau/compare/backend-v2.8.0...backend-v2.8.1) (2026-08-11)


### Bug Fixes

* **backend:** expose roadmap indicator access ([5e7b62a](https://github.com/QaraLabs/adalqarau/commit/5e7b62afa400c1c2fe5414296d80df666634740e))

## [2.8.0](https://github.com/QaraLabs/adalqarau/compare/backend-v2.7.2...backend-v2.8.0) (2026-08-11)


### Features

* **backend:** publish roadmap risk indicators ([3a7f4ba](https://github.com/QaraLabs/adalqarau/commit/3a7f4ba642e1a070cd1a4ca183349c47c5467816))

## [2.7.2](https://github.com/QaraLabs/adalqarau/compare/backend-v2.7.1...backend-v2.7.2) (2026-08-10)


### Bug Fixes

* **backend:** report joint bidder packet progress ([c6c06b3](https://github.com/QaraLabs/adalqarau/commit/c6c06b32c525b96a76b2e55f6b5fabd387897459))

## [2.7.1](https://github.com/QaraLabs/adalqarau/compare/backend-v2.7.0...backend-v2.7.1) (2026-08-10)


### Bug Fixes

* **backend:** allow roadmap recalculation to finish ([f6026c5](https://github.com/QaraLabs/adalqarau/commit/f6026c55e1dc6332c127815a00ee67a841a06b7a))
* **company-search:** include published indicator counts ([c41ecad](https://github.com/QaraLabs/adalqarau/commit/c41ecad9aaf77ced856cceaa179f124e6014f97a))

## [2.7.0](https://github.com/QaraLabs/adalqarau/compare/backend-v2.6.1...backend-v2.7.0) (2026-08-09)


### Features

* **backend:** materialize roadmap corruption signals ([6838a08](https://github.com/QaraLabs/adalqarau/commit/6838a0896f7575859f5955d735aaabd5aa5750f7))

## [2.6.1](https://github.com/QaraLabs/adalqarau/compare/backend-v2.6.0...backend-v2.6.1) (2026-08-09)


### Bug Fixes

* **backend:** preserve indicator weight during migration ([3af7f5a](https://github.com/QaraLabs/adalqarau/commit/3af7f5a413b0644e7b25c723e6065b8f3d07cf02))

## [2.6.0](https://github.com/QaraLabs/adalqarau/compare/backend-v2.5.8...backend-v2.6.0) (2026-08-09)


### Features

* **backend:** detect dumping followed by early contract growth ([6e48511](https://github.com/QaraLabs/adalqarau/commit/6e485114bdcbc6367a5ca8ae316cdf660490b1f2))


### Bug Fixes

* **frontend:** restore published indicator exports ([e609184](https://github.com/QaraLabs/adalqarau/commit/e609184acf829b76f7a7a51fe3da3c49c781206e))

## [2.5.8](https://github.com/QaraLabs/adalqarau/compare/backend-v2.5.7...backend-v2.5.8) (2026-08-03)


### Bug Fixes

* restore indicator pages after filter regressions ([edc28a0](https://github.com/QaraLabs/adalqarau/commit/edc28a0bd499dcef04c0022fc2731a3b5f02e7f3))

## [2.5.7](https://github.com/QaraLabs/adalqarau/compare/backend-v2.5.6...backend-v2.5.7) (2026-08-03)


### Bug Fixes

* **backend:** preserve timezone in operational timestamps ([7d6f63a](https://github.com/QaraLabs/adalqarau/commit/7d6f63a150dd21b01f289d44d6e032427f0ff5dc))

## [2.5.6](https://github.com/QaraLabs/adalqarau/compare/backend-v2.5.5...backend-v2.5.6) (2026-08-03)


### Bug Fixes

* **backend:** restore contract fragmentation results ([ea62df7](https://github.com/QaraLabs/adalqarau/commit/ea62df7e6351e4de323254b58f86f3f86dc9de15))

## [2.5.5](https://github.com/QaraLabs/adalqarau/compare/backend-v2.5.4...backend-v2.5.5) (2026-08-03)


### Bug Fixes

* **backend:** honor e2e auth environment ([5969751](https://github.com/QaraLabs/adalqarau/commit/596975153d9cafc4fd8b3176c1ef95f7e3585341))

## [2.5.4](https://github.com/QaraLabs/adalqarau/compare/backend-v2.5.3...backend-v2.5.4) (2026-08-03)


### Bug Fixes

* **backend:** speed up fragmentation filter options ([d055fdf](https://github.com/QaraLabs/adalqarau/commit/d055fdf11b7ba0e8d32979cf6f5363ee232fbe8d))

## [2.5.3](https://github.com/QaraLabs/adalqarau/compare/backend-v2.5.2...backend-v2.5.3) (2026-08-02)


### Bug Fixes

* **backend:** fix errors with indicators ([5ed4e80](https://github.com/QaraLabs/adalqarau/commit/5ed4e80c7cbc27358c317088ce3eb3501b7db1f5))

## [2.5.2](https://github.com/QaraLabs/adalqarau/compare/backend-v2.5.1...backend-v2.5.2) (2026-08-02)


### Bug Fixes

* **backend:** accept numeric contract payment sums ([062fb9f](https://github.com/QaraLabs/adalqarau/commit/062fb9f7ec7b680d99eb1d664427d12f9fd07a5c))
* **backend:** allow deploy after workflow removal ([4026ce9](https://github.com/QaraLabs/adalqarau/commit/4026ce987c46b5b627cf3296b8232504b53afed4))

## [2.5.1](https://github.com/QaraLabs/adalqarau/compare/backend-v2.5.0...backend-v2.5.1) (2026-08-02)


### Bug Fixes

* **backend:** preserve generation operator variable binding ([a934201](https://github.com/QaraLabs/adalqarau/commit/a93420166379a31e1b747c3927800dcbd7d23534))

## [2.5.0](https://github.com/QaraLabs/adalqarau/compare/backend-v2.4.0...backend-v2.5.0) (2026-08-02)


### Features

* **backend:** ship read-only analytics data plane ([d7e2093](https://github.com/QaraLabs/adalqarau/commit/d7e2093c831cd4007d76f2b045763f4a8ca6d407))

## [2.4.0](https://github.com/QaraLabs/adalqarau/compare/backend-v2.3.1...backend-v2.4.0) (2026-08-01)


### Features

* **backend:** make analytics read-only and durable ([04e13a1](https://github.com/QaraLabs/adalqarau/commit/04e13a17121bddd90f35c2c1baf08489bc823026))


### Tests

* **backend:** cover forward migration prefixes ([ae479e1](https://github.com/QaraLabs/adalqarau/commit/ae479e1d4c5c3df939bd974bc9a19a0a703c6e92))

## [2.3.1](https://github.com/QaraLabs/adalqarau/compare/backend-v2.3.0...backend-v2.3.1) (2026-08-01)


### Bug Fixes

* update migrations setup ([accd3b0](https://github.com/QaraLabs/adalqarau/commit/accd3b0c0579ecaa458df4fa4f113d6519e25cb8))

## [2.3.0](https://github.com/QaraLabs/adalqarau/compare/backend-v2.2.0...backend-v2.3.0) (2026-08-01)


### Features

* update auth ([ea226ed](https://github.com/QaraLabs/adalqarau/commit/ea226ed3740958e52c9aefabbb1be0622b43da4e))

## [2.2.0](https://github.com/QaraLabs/adalqarau/compare/backend-v2.1.0...backend-v2.2.0) (2026-07-31)


### Features

* update auth setup ([24ac23e](https://github.com/QaraLabs/adalqarau/commit/24ac23e00d68e10b9147dc9ab5951ec3b03b9af2))

## [2.1.0](https://github.com/QaraLabs/adalqarau/compare/backend-v2.0.2...backend-v2.1.0) (2026-07-31)


### Features

* publish three risk indicators ([967b1d0](https://github.com/QaraLabs/adalqarau/commit/967b1d027b96c999d433cc7824e43835654d5057))

## [2.0.2](https://github.com/QaraLabs/adalqarau/compare/backend-v2.0.1...backend-v2.0.2) (2026-07-26)


### Bug Fixes

* **backend:** remove rollout transition artifacts ([c252e36](https://github.com/QaraLabs/adalqarau/commit/c252e362266b468543f7e4a45484488c418ff15f))

## [2.0.1](https://github.com/QaraLabs/adalqarau/compare/backend-v2.0.0...backend-v2.0.1) (2026-07-26)


### Bug Fixes

* **backend:** preserve custom PostgreSQL image ([4f067f4](https://github.com/QaraLabs/adalqarau/commit/4f067f4f550ab70804fa0a3011ce9ed6558fa7e0))

## [2.0.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.51.3...backend-v2.0.0) (2026-07-25)


### ⚠ BREAKING CHANGES

* **protobuf:** RiskIndicatorsService no longer exposes the retired pre-payment multiplier RPCs or their dedicated request and response messages.

### Features

* **protobuf:** remove retired pre-payment RPCs ([ff61c31](https://github.com/QaraLabs/adalqarau/commit/ff61c3176e1cd3f0b948cec174d92c68de456c92))


### Code Refactoring

* **backend:** isolate persistence behind repositories ([6e0b84d](https://github.com/QaraLabs/adalqarau/commit/6e0b84df19a72ff110295a30ebd5365292e0e1c2))

## [1.51.3](https://github.com/QaraLabs/adalqarau/compare/backend-v1.51.2...backend-v1.51.3) (2026-07-23)


### Bug Fixes

* **backend:** document PostgreSQL activation recovery ([#335](https://github.com/QaraLabs/adalqarau/issues/335)) ([d75476d](https://github.com/QaraLabs/adalqarau/commit/d75476d4c5289488fe6a0e1b59c11e9db12772fd))

## [1.51.2](https://github.com/QaraLabs/adalqarau/compare/backend-v1.51.1...backend-v1.51.2) (2026-07-23)


### Performance Improvements

* **backend:** bound PostgreSQL workloads and deployment risk ([#333](https://github.com/QaraLabs/adalqarau/issues/333)) ([b7366e4](https://github.com/QaraLabs/adalqarau/commit/b7366e452fb004c9ed79264f5de8a7f7208268d7))
* bound interactive analysis latency ([#330](https://github.com/QaraLabs/adalqarau/issues/330)) ([e254858](https://github.com/QaraLabs/adalqarau/commit/e25485846791f482a6e263e357b922a6d2196efe))

## [1.51.1](https://github.com/QaraLabs/adalqarau/compare/backend-v1.51.0...backend-v1.51.1) (2026-07-16)


### Bug Fixes

* **backend:** default disabled E2E auth safely ([#328](https://github.com/QaraLabs/adalqarau/issues/328)) ([d4f27b2](https://github.com/QaraLabs/adalqarau/commit/d4f27b2acc4d4b9df5537a6b08207aa562bc0690))
* **visualization:** restore protected yearly series ([#325](https://github.com/QaraLabs/adalqarau/issues/325)) ([80f5b36](https://github.com/QaraLabs/adalqarau/commit/80f5b36f04271c9ec2a7d3e9f39a5138524c2d91))


### Performance Improvements

* **api:** enforce latency SLO guardrails ([#329](https://github.com/QaraLabs/adalqarau/issues/329)) ([1b17f91](https://github.com/QaraLabs/adalqarau/commit/1b17f9122d5a7a3ab56fe42917a179419bdd6bfc))

## [1.51.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.50.0...backend-v1.51.0) (2026-07-16)


### Features

* **e2e:** add isolated password-auth test harness ([#322](https://github.com/QaraLabs/adalqarau/issues/322)) ([e0a8368](https://github.com/QaraLabs/adalqarau/commit/e0a836897dcf1ec59fe83a1ba918f54ae64d9475))

## [1.50.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.49.2...backend-v1.50.0) (2026-07-16)


### Features

* **visualization:** secure admin-only indicators across analytics ([#319](https://github.com/QaraLabs/adalqarau/issues/319)) ([f8941a8](https://github.com/QaraLabs/adalqarau/commit/f8941a89270ec507a3ebed6ecac263db091b1a4e))

## [1.49.2](https://github.com/QaraLabs/adalqarau/compare/backend-v1.49.1...backend-v1.49.2) (2026-07-15)


### Bug Fixes

* **backend:** pass E2E marker configuration ([e3f9669](https://github.com/QaraLabs/adalqarau/commit/e3f96697524671bca4e2b09042aa3afefafca55f))
* **backend:** retain E2E marker configuration ([3d108fb](https://github.com/QaraLabs/adalqarau/commit/3d108fb54aad0df81f5768ae40e5660e2305f690))


### Miscellaneous Chores

* **frontend:** restore 5.37.0 release metadata ([3ba0fc0](https://github.com/QaraLabs/adalqarau/commit/3ba0fc0efb4bb19410fe65eeb3d4ae6404295567))

## [1.49.1](https://github.com/QaraLabs/adalqarau/compare/backend-v1.49.0...backend-v1.49.1) (2026-07-15)


### Bug Fixes

* **backend:** apply mixed-role access in middleware ([9a97ac9](https://github.com/QaraLabs/adalqarau/commit/9a97ac963c3cc1af4ed5e518de46c58413739856))

## [1.49.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.48.3...backend-v1.49.0) (2026-07-15)


### Features

* **backend:** mark test-account notifications ([dde78f1](https://github.com/QaraLabs/adalqarau/commit/dde78f1680d3eed9e881db707cfa49778303d617))


### Bug Fixes

* **backend:** preserve write access for mixed roles ([ff0da91](https://github.com/QaraLabs/adalqarau/commit/ff0da91c654720555de87baf6e73bc02d545feb0))


### Documentation

* align architecture and test conventions ([1b300f4](https://github.com/QaraLabs/adalqarau/commit/1b300f439e71f8bd1c86a0b544d9e81a44d68b2f))


### Styles

* **backend:** normalize cron bootstrap imports ([85771d5](https://github.com/QaraLabs/adalqarau/commit/85771d5d4611825aa9c786c7cab190ed2beb8d72))


### Miscellaneous Chores

* **build:** stop tracking generated and Nix files ([cfbfdda](https://github.com/QaraLabs/adalqarau/commit/cfbfdda70105e6bfef986a0e121ae812900c9151))


### Code Refactoring

* **backend:** extract oversized function responsibilities ([fde5690](https://github.com/QaraLabs/adalqarau/commit/fde5690a8867d396ccee852b16c761f702009fc7))
* **backend:** isolate command bootstrap adapters ([c5af1bf](https://github.com/QaraLabs/adalqarau/commit/c5af1bf04b9089b8639800bda4000e20a8a68c24))
* **backend:** keep cron composition in bootstrap ([a26bc2d](https://github.com/QaraLabs/adalqarau/commit/a26bc2d1a2deb4770418a2c8be50c4fe4a4b95f9))
* **backend:** move unload wiring to bootstrap ([f530155](https://github.com/QaraLabs/adalqarau/commit/f5301550cad6219d0f9e663869b627ef50333126))
* **backend:** simplify suspicious contract scoring ([1fcc381](https://github.com/QaraLabs/adalqarau/commit/1fcc38183a8b35e6fa940483889e503dbde04423))
* **backend:** split company and unload workflows ([db891ae](https://github.com/QaraLabs/adalqarau/commit/db891aedf293ee942df6fbc88af89b38b432436e))


### Tests

* tighten service and API probe contracts ([8c38c23](https://github.com/QaraLabs/adalqarau/commit/8c38c236b47b451c6fa17e5d94a55c6d98920b1c))

## [1.48.3](https://github.com/QaraLabs/adalqarau/compare/backend-v1.48.2...backend-v1.48.3) (2026-07-15)


### Bug Fixes

* **backend:** harden startup and deployment ([a08da0d](https://github.com/QaraLabs/adalqarau/commit/a08da0d1b9c4415429250d339ec0746e89d04a61))
* **backend:** harden unload job processing ([fc6f2fa](https://github.com/QaraLabs/adalqarau/commit/fc6f2fa11a19112b442e5db7ce39c5d6da4de4be))


### Continuous Integration

* enforce generation and full test gates ([2f3ae27](https://github.com/QaraLabs/adalqarau/commit/2f3ae27243a009c8bbd81e66f42924097c964a37))

## [1.48.2](https://github.com/QaraLabs/adalqarau/compare/backend-v1.48.1...backend-v1.48.2) (2026-07-14)


### Code Refactoring

* **backend:** enforce sqlc-only database access ([#311](https://github.com/QaraLabs/adalqarau/issues/311)) ([d423382](https://github.com/QaraLabs/adalqarau/commit/d4233822f2feb6401a565ea8093b02aacddeda4e))

## [1.48.1](https://github.com/QaraLabs/adalqarau/compare/backend-v1.48.0...backend-v1.48.1) (2026-07-14)


### Performance Improvements

* **risk-indicators:** bound comparison query work ([b707edd](https://github.com/QaraLabs/adalqarau/commit/b707edd1bb62705f1d1a3ac36653382be0d8ce6f))

## [1.48.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.47.2...backend-v1.48.0) (2026-07-14)


### Features

* **risk-indicators:** make admin signals explainable ([ba052a3](https://github.com/QaraLabs/adalqarau/commit/ba052a3756f1290fcc67069e057199d97bc12c75))

## [1.47.2](https://github.com/QaraLabs/adalqarau/compare/backend-v1.47.1...backend-v1.47.2) (2026-07-14)


### Bug Fixes

* restore admin indicator sorting and local e2e ([#304](https://github.com/QaraLabs/adalqarau/issues/304)) ([5708815](https://github.com/QaraLabs/adalqarau/commit/57088151f09c475398aac450718a3aa6689ff9ee))

## [1.47.1](https://github.com/QaraLabs/adalqarau/compare/backend-v1.47.0...backend-v1.47.1) (2026-07-13)


### Bug Fixes

* harden admin-only risk indicators ([#301](https://github.com/QaraLabs/adalqarau/issues/301)) ([d31ff47](https://github.com/QaraLabs/adalqarau/commit/d31ff47c5b6833df32c552a6aa6d663da7a7a893))

## [1.47.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.46.1...backend-v1.47.0) (2026-07-09)


### Features

* add admin-gated risk indicators ([1ee3945](https://github.com/QaraLabs/adalqarau/commit/1ee39451bf1b9fbda022feea19bce4c6e4e81605))


### Bug Fixes

* **backend:** restore contract sync pipeline ([0245fb7](https://github.com/QaraLabs/adalqarau/commit/0245fb7d3fbf73ef208c13f8e3522651e0a79218))

## [1.46.1](https://github.com/QaraLabs/adalqarau/compare/backend-v1.46.0...backend-v1.46.1) (2026-07-04)


### Bug Fixes

* **backend:** prevent cron scheduler pool starvation ([2c12614](https://github.com/QaraLabs/adalqarau/commit/2c126147d42b00b0d90bd46edcb88fad509860f9))

## [1.46.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.45.7...backend-v1.46.0) (2026-07-02)


### Features

* update frontend ([54c4704](https://github.com/QaraLabs/adalqarau/commit/54c4704bd0f20ac8a28feb5826842443e4bb0de2))

## [1.45.7](https://github.com/QaraLabs/adalqarau/compare/backend-v1.45.6...backend-v1.45.7) (2026-07-01)


### Bug Fixes

* **backend:** keep cron advisory locks session scoped ([d7d90d3](https://github.com/QaraLabs/adalqarau/commit/d7d90d3a1b8eb9f5fb149b18b05b55f4b29bc19a))

## [1.45.6](https://github.com/QaraLabs/adalqarau/compare/backend-v1.45.5...backend-v1.45.6) (2026-07-01)


### Bug Fixes

* **backend:** stabilize cron scheduling and locks ([88950ed](https://github.com/QaraLabs/adalqarau/commit/88950ed870ef34220983cdd79a48676938c7bed7))

## [1.45.5](https://github.com/QaraLabs/adalqarau/compare/backend-v1.45.4...backend-v1.45.5) (2026-06-30)


### Bug Fixes

* **backend:** scope regional indicator analytics by year ([0593419](https://github.com/QaraLabs/adalqarau/commit/05934198fd05e61825a298258d85a8e408c28b5e))

## [1.45.4](https://github.com/QaraLabs/adalqarau/compare/backend-v1.45.3...backend-v1.45.4) (2026-06-30)


### Bug Fixes

* **frontend:** hide misleading analytics charts ([a9e959e](https://github.com/QaraLabs/adalqarau/commit/a9e959e9ba364f98e9dd2ff740458f7906e4a0e8))

## [1.45.3](https://github.com/QaraLabs/adalqarau/compare/backend-v1.45.2...backend-v1.45.3) (2026-06-30)


### Bug Fixes

* **backend:** preserve flusher in public cache middleware ([833eb3a](https://github.com/QaraLabs/adalqarau/commit/833eb3a121ef48832522977938f4c681a4868c14))

## [1.45.2](https://github.com/QaraLabs/adalqarau/compare/backend-v1.45.1...backend-v1.45.2) (2026-06-30)


### Bug Fixes

* **backend:** return participant distribution for explicit year ([f7ac139](https://github.com/QaraLabs/adalqarau/commit/f7ac139a8616d5db373ecd39323eb124ddcf4a35))

## [1.45.1](https://github.com/QaraLabs/adalqarau/compare/backend-v1.45.0...backend-v1.45.1) (2026-06-30)


### Bug Fixes

* **backend:** call anomalous price processor without column alias ([05a6488](https://github.com/QaraLabs/adalqarau/commit/05a64883fd05bb51992f6f11721e98e18454960e))

## [1.45.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.44.0...backend-v1.45.0) (2026-06-30)


### Features

* **backend:** support anomalous price thresholds ([f20b14d](https://github.com/QaraLabs/adalqarau/commit/f20b14dd336fac581c94e96e2fe03c18737de9a6))


### Bug Fixes

* **backend:** run cron jobs from runtime ([8267fe7](https://github.com/QaraLabs/adalqarau/commit/8267fe759fae9548e9d918a651de0757b25694f3))

## [1.44.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.43.0...backend-v1.44.0) (2026-06-29)


### Features

* **frontend:** explain extreme anomalous prices ([71da704](https://github.com/QaraLabs/adalqarau/commit/71da70446a0c45de4df056a32a735021755da4fc))

## [1.43.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.42.20...backend-v1.43.0) (2026-06-29)


### Features

* **backend:** remove realtime indicator recompute ([ced9409](https://github.com/QaraLabs/adalqarau/commit/ced9409ab4732bb383c3982c76958bd52747a2f2))

## [1.42.20](https://github.com/QaraLabs/adalqarau/compare/backend-v1.42.19...backend-v1.42.20) (2026-06-27)


### Bug Fixes

* **backend:** defer realtime refresh during backfill ([ebe5ddf](https://github.com/QaraLabs/adalqarau/commit/ebe5ddf7f20e065ac1d79fd34ed24e388dfc3d35))

## [1.42.19](https://github.com/QaraLabs/adalqarau/compare/backend-v1.42.18...backend-v1.42.19) (2026-06-27)


### Miscellaneous Chores

* **ci:** fix lint and test checks ([f7f108c](https://github.com/QaraLabs/adalqarau/commit/f7f108cc0fadc1c17d27df963da96dfb7c97051d))

## [1.42.18](https://github.com/QaraLabs/adalqarau/compare/backend-v1.42.17...backend-v1.42.18) (2026-06-27)


### Bug Fixes

* **backend:** gate sync worker realtime indicators ([ecf9259](https://github.com/QaraLabs/adalqarau/commit/ecf92599c14dff7f553e825b403174fa2ed7cea0))

## [1.42.17](https://github.com/QaraLabs/adalqarau/compare/backend-v1.42.16...backend-v1.42.17) (2026-06-27)


### Bug Fixes

* **backend:** add anomalous price comparison ([9aebaa3](https://github.com/QaraLabs/adalqarau/commit/9aebaa338989e7cf7ce1d92d2cf76c75fe7dfb3e))

## [1.42.16](https://github.com/QaraLabs/adalqarau/compare/backend-v1.42.15...backend-v1.42.16) (2026-06-27)


### Bug Fixes

* **backend:** return joint bidder contracts ([08e50c7](https://github.com/QaraLabs/adalqarau/commit/08e50c7c5e7bf6c5669bb78515a6de460f52a908))

## [1.42.15](https://github.com/QaraLabs/adalqarau/compare/backend-v1.42.14...backend-v1.42.15) (2026-06-27)


### Bug Fixes

* **backend:** optimize indicator API performance ([4f03671](https://github.com/QaraLabs/adalqarau/commit/4f036719abc6a0bd47b12416a50cb4ce8481fcb9))

## [1.42.14](https://github.com/QaraLabs/adalqarau/compare/backend-v1.42.13...backend-v1.42.14) (2026-06-26)


### Bug Fixes

* **backend:** repair realtime indicator processing ([d4018bc](https://github.com/QaraLabs/adalqarau/commit/d4018bca4e82028f4ab3c29d4bbb6860c7fa8eba))

## [1.42.13](https://github.com/QaraLabs/adalqarau/compare/backend-v1.42.12...backend-v1.42.13) (2026-06-26)


### Bug Fixes

* **backend:** run joint bidders before heavy indicators ([b0a534b](https://github.com/QaraLabs/adalqarau/commit/b0a534ba9606fff32c2e008ab2078f2e72b8d1c7))

## [1.42.12](https://github.com/QaraLabs/adalqarau/compare/backend-v1.42.11...backend-v1.42.12) (2026-06-26)


### Bug Fixes

* **backend:** run suspicious recalculation before heavy indicators ([6c32de4](https://github.com/QaraLabs/adalqarau/commit/6c32de41d3422be02dd3f4286a9b40c29e9b8791))

## [1.42.11](https://github.com/QaraLabs/adalqarau/compare/backend-v1.42.10...backend-v1.42.11) (2026-06-26)


### Bug Fixes

* **backend:** run suspicious recalculation before partnership analytics ([9349bf4](https://github.com/QaraLabs/adalqarau/commit/9349bf495838fbe9e1b68758f63734cb546f6db8))

## [1.42.10](https://github.com/QaraLabs/adalqarau/compare/backend-v1.42.9...backend-v1.42.10) (2026-06-26)


### Bug Fixes

* **backend:** recalculate suspicious contracts in sync worker ([fd868c4](https://github.com/QaraLabs/adalqarau/commit/fd868c4bcb5a96d7b19bcce37a7139fb94d88274))

## [1.42.9](https://github.com/QaraLabs/adalqarau/compare/backend-v1.42.8...backend-v1.42.9) (2026-06-26)


### Bug Fixes

* **backend:** disable cache for realtime analytics ([9c89e4b](https://github.com/QaraLabs/adalqarau/commit/9c89e4b0ba3febc5b592ea6b522325c97de9e298))

## [1.42.8](https://github.com/QaraLabs/adalqarau/compare/backend-v1.42.7...backend-v1.42.8) (2026-06-26)


### Bug Fixes

* **backend:** generate ids for anomalous indicators ([6d4d768](https://github.com/QaraLabs/adalqarau/commit/6d4d768f631ace82948a53734231ed3389aa0ffc))

## [1.42.7](https://github.com/QaraLabs/adalqarau/compare/backend-v1.42.6...backend-v1.42.7) (2026-06-26)


### Bug Fixes

* **backend:** avoid locking analytics reads during refresh ([0b8cc60](https://github.com/QaraLabs/adalqarau/commit/0b8cc604861c317c7721826cd9009ff4bb6b3988))

## [1.42.6](https://github.com/QaraLabs/adalqarau/compare/backend-v1.42.5...backend-v1.42.6) (2026-06-26)


### Bug Fixes

* **backend:** refresh analytics aggregates atomically ([c171a9b](https://github.com/QaraLabs/adalqarau/commit/c171a9bb84ba512c8187505f261f130adb807d15))

## [1.42.5](https://github.com/QaraLabs/adalqarau/compare/backend-v1.42.4...backend-v1.42.5) (2026-06-26)


### Bug Fixes

* **backend:** run contract sync sources independently ([a7b9baa](https://github.com/QaraLabs/adalqarau/commit/a7b9baac2d238453dc797a7e5c0ff5544eeb8fbb))

## [1.42.4](https://github.com/QaraLabs/adalqarau/compare/backend-v1.42.3...backend-v1.42.4) (2026-06-25)


### Bug Fixes

* **backend:** process unloads outside sync loop ([289a2f8](https://github.com/QaraLabs/adalqarau/commit/289a2f8ba53328d89d939bf75f0121d2aaae85f5))

## [1.42.3](https://github.com/QaraLabs/adalqarau/compare/backend-v1.42.2...backend-v1.42.3) (2026-06-25)


### Bug Fixes

* **backend:** allow empty indicator facets ([ce86bae](https://github.com/QaraLabs/adalqarau/commit/ce86baed3b4247f99d2b0f60a56db8f131304135))

## [1.42.2](https://github.com/QaraLabs/adalqarau/compare/backend-v1.42.1...backend-v1.42.2) (2026-06-25)


### Bug Fixes

* **backend:** store unload request JSON as text ([3fae0b4](https://github.com/QaraLabs/adalqarau/commit/3fae0b4b3186b1e22e20f1477c0366de1e4b2e80))

## [1.42.1](https://github.com/QaraLabs/adalqarau/compare/backend-v1.42.0...backend-v1.42.1) (2026-06-25)


### Bug Fixes

* **backend:** correct analytics indicator region labels ([200089d](https://github.com/QaraLabs/adalqarau/commit/200089d3883b8d7616fcba56c4b150b5284ec3b2))

## [1.42.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.41.2...backend-v1.42.0) (2026-06-25)


### Features

* **backend:** process analytics and exports in sync worker ([76612de](https://github.com/QaraLabs/adalqarau/commit/76612def7162e3a1b73d707b5012d73ccc95c4b2))

## [1.41.2](https://github.com/QaraLabs/adalqarau/compare/backend-v1.41.1...backend-v1.41.2) (2026-06-25)


### Bug Fixes

* **backend:** populate company risk views without concurrent refresh ([d93101d](https://github.com/QaraLabs/adalqarau/commit/d93101d46f7d05ac22c68fb1af433bc8e8618354))

## [1.41.1](https://github.com/QaraLabs/adalqarau/compare/backend-v1.41.0...backend-v1.41.1) (2026-06-25)


### Bug Fixes

* **backend:** guard task and risk view queries against schema/runtime issues ([2b9524a](https://github.com/QaraLabs/adalqarau/commit/2b9524a8c8b3d5a564e7d5c4a30b54b526b60936))

## [1.41.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.40.0...backend-v1.41.0) (2026-06-25)


### Features

* **backend:** process archival contracts in single sync worker loop ([279075b](https://github.com/QaraLabs/adalqarau/commit/279075b3f6b4f429a5c45e426c78e461e36d9b29))

## [1.40.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.39.1...backend-v1.40.0) (2026-06-25)


### Features

* **backend:** rebuild contract sync runtime ([e684fd8](https://github.com/QaraLabs/adalqarau/commit/e684fd8127850c03e4cd77858dab9ee90725c6a1))

## [1.39.1](https://github.com/QaraLabs/adalqarau/compare/backend-v1.39.0...backend-v1.39.1) (2026-06-24)


### Bug Fixes

* **backend:** release guarded hatchet deploy ([6a91202](https://github.com/QaraLabs/adalqarau/commit/6a91202d0c9fa1a8bcc2dbe93686ac32b6ec3ba4))

## [1.39.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.38.1...backend-v1.39.0) (2026-06-24)


### Features

* **backend:** consolidate production runtime ([2de104c](https://github.com/QaraLabs/adalqarau/commit/2de104c3fb61005495c302dfdd48d5943b7c0ee5))

## [1.38.1](https://github.com/QaraLabs/adalqarau/compare/backend-v1.38.0...backend-v1.38.1) (2026-06-24)


### Bug Fixes

* **auth:** issue Authula session cookie after OAuth ([b9cbd66](https://github.com/QaraLabs/adalqarau/commit/b9cbd66f25f86509b467897d27097c823c892e4b))

## [1.38.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.37.7...backend-v1.38.0) (2026-06-24)


### Features

* **auth:** make Authula sessions authoritative ([b19678e](https://github.com/QaraLabs/adalqarau/commit/b19678ecdbe047bdd5b963d670fc15c3f714c3cb))

## [1.37.7](https://github.com/QaraLabs/adalqarau/compare/backend-v1.37.6...backend-v1.37.7) (2026-06-24)


### Bug Fixes

* **frontend:** simplify auth session handling ([ac0b7df](https://github.com/QaraLabs/adalqarau/commit/ac0b7df50552359476de07ab31e75646b9c985db))

## [1.37.6](https://github.com/QaraLabs/adalqarau/compare/backend-v1.37.5...backend-v1.37.6) (2026-06-24)


### Miscellaneous Chores

* **backend:** sync generated protobuf artifacts ([15c5424](https://github.com/QaraLabs/adalqarau/commit/15c542448809e9576bc79f931bc7d9ee7b104be8))

## [1.37.5](https://github.com/QaraLabs/adalqarau/compare/backend-v1.37.4...backend-v1.37.5) (2026-06-24)


### Bug Fixes

* **auth:** preserve google user roles on login ([0ee7978](https://github.com/QaraLabs/adalqarau/commit/0ee7978edf16b795f1d56908647ea19562bb9caa))
* **auth:** restore google viewer onboarding ([bc55f16](https://github.com/QaraLabs/adalqarau/commit/bc55f161ea4e2c3c5bbada6b369f7d4f1c7aaa97))

## [1.37.4](https://github.com/QaraLabs/adalqarau/compare/backend-v1.37.3...backend-v1.37.4) (2026-06-24)


### Miscellaneous Chores

* remove duplicate ([fe20800](https://github.com/QaraLabs/adalqarau/commit/fe208002a6ad54f9783abb2f82a33a5f27640142))

## [1.37.3](https://github.com/QaraLabs/adalqarau/compare/backend-v1.37.2...backend-v1.37.3) (2026-06-24)


### Bug Fixes

* **frontend:** use worker-safe connect transport ([de28bd0](https://github.com/QaraLabs/adalqarau/commit/de28bd03d0fca31f46a104ed30cbcf1d206c6599))

## [1.37.2](https://github.com/QaraLabs/adalqarau/compare/backend-v1.37.1...backend-v1.37.2) (2026-06-24)


### Bug Fixes

* allow all regions by default ([e354188](https://github.com/QaraLabs/adalqarau/commit/e354188c913e486284101795cbcaaae32ba81258))

## [1.37.1](https://github.com/QaraLabs/adalqarau/compare/backend-v1.37.0...backend-v1.37.1) (2026-06-24)


### Bug Fixes

* **auth:** support google-only viewer accounts ([eedeae0](https://github.com/QaraLabs/adalqarau/commit/eedeae0a6617baa8de8325d018ce49a0a5b4dea4))

## [1.37.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.36.0...backend-v1.37.0) (2026-06-23)


### Features

* **auth:** add Authula Google OAuth and server-side API session bridge ([1b7f60b](https://github.com/QaraLabs/adalqarau/commit/1b7f60bf427ef291037fa3ee2b9bdf75446eb371))

## [1.36.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.35.4...backend-v1.36.0) (2026-06-23)


### Features

* **frontend:** expand public analytics period ([b473e8a](https://github.com/QaraLabs/adalqarau/commit/b473e8a560f3c47e5a8309cc28726e496c916a83))

## [1.35.4](https://github.com/QaraLabs/adalqarau/compare/backend-v1.35.3...backend-v1.35.4) (2026-06-22)


### Bug Fixes

* **backend:** speed up archival contract sync ([550ddb3](https://github.com/QaraLabs/adalqarau/commit/550ddb38aa4160ffde076c405d70fb5a93e4518a))

## [1.35.3](https://github.com/QaraLabs/adalqarau/compare/backend-v1.35.2...backend-v1.35.3) (2026-06-22)


### Bug Fixes

* **backend:** serialize archival contract sync ([a90fa72](https://github.com/QaraLabs/adalqarau/commit/a90fa720ff11fce409c0e52924c824e677760269))

## [1.35.2](https://github.com/QaraLabs/adalqarau/compare/backend-v1.35.1...backend-v1.35.2) (2026-06-22)


### Bug Fixes

* **backend:** sync archival contracts ([ece92ce](https://github.com/QaraLabs/adalqarau/commit/ece92ce94846e9f757594561e0cd37081b2a6ba0))

## [1.35.1](https://github.com/QaraLabs/adalqarau/compare/backend-v1.35.0...backend-v1.35.1) (2026-06-22)


### Bug Fixes

* **backend:** resync contracts by financial year ([5449551](https://github.com/QaraLabs/adalqarau/commit/54495517de4724fe7b6bd4787bb874364d4c6d4f))

## [1.35.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.34.9...backend-v1.35.0) (2026-06-20)


### Features

* **backend:** add durable contract sync pipeline ([d88356f](https://github.com/QaraLabs/adalqarau/commit/d88356f73860ec28bf376b79a333b70e807ed81d))


### Bug Fixes

* **backend:** cast enstru price payload to jsonb ([bb80b6a](https://github.com/QaraLabs/adalqarau/commit/bb80b6ac4d2116cc4a0240342bcc98840c2aae87))
* **backend:** decode enstru price json bytes ([8b6da55](https://github.com/QaraLabs/adalqarau/commit/8b6da55743121deb35b408915d380c66696860f3))
* **backend:** increase contract backfill throughput ([34fd79b](https://github.com/QaraLabs/adalqarau/commit/34fd79bf298a4103fff7f1f69960affbc2f07b09))
* **backend:** move maintenance crons to hatchet ([f205ed7](https://github.com/QaraLabs/adalqarau/commit/f205ed7d97062a2f11074bacf48b387e91462c58))
* **backend:** repair pre-rebuild migrations ([1c7cdca](https://github.com/QaraLabs/adalqarau/commit/1c7cdcabde14604e61d0727118c3cbf1d14558ce))
* **backend:** retry goszakup contract batch fetch ([ff113ad](https://github.com/QaraLabs/adalqarau/commit/ff113adabac502ea41b8ff1338b2a572323052dc))
* **backend:** retry transient goszakup price errors ([3456c82](https://github.com/QaraLabs/adalqarau/commit/3456c82552cf23648842c8a8af9881400037c97e))
* **backend:** stabilize contract backfill scheduling ([4dcca22](https://github.com/QaraLabs/adalqarau/commit/4dcca225fe883969698da042c6b90be1daa5c6be))


### Miscellaneous Chores

* **release:** restore backend production image [skip ci] ([0a06f96](https://github.com/QaraLabs/adalqarau/commit/0a06f96b28d57797995c018fe938e66e78c4d99f))
* **trunk:** release backend 1.32.10 ([#206](https://github.com/QaraLabs/adalqarau/issues/206)) ([8ecfba3](https://github.com/QaraLabs/adalqarau/commit/8ecfba3f2b0d5252025fff370c76abff614e50e0))
* **trunk:** release backend 1.32.9 ([#203](https://github.com/QaraLabs/adalqarau/issues/203)) ([37f3c12](https://github.com/QaraLabs/adalqarau/commit/37f3c128ec3a06f7b30762b397fff306419826f9))
* **trunk:** release backend 1.33.0 ([#207](https://github.com/QaraLabs/adalqarau/issues/207)) ([ec3f7a7](https://github.com/QaraLabs/adalqarau/commit/ec3f7a7dccdd72768727e44dc735cc53bde2e900))
* **trunk:** release backend 1.34.0 ([#208](https://github.com/QaraLabs/adalqarau/issues/208)) ([888a02f](https://github.com/QaraLabs/adalqarau/commit/888a02fb97265745a4448065dbf0be7ced7fa932))
* **trunk:** release backend 1.34.0 ([#209](https://github.com/QaraLabs/adalqarau/issues/209)) ([784da8b](https://github.com/QaraLabs/adalqarau/commit/784da8bbc3769016a619cfc068f294ab38a36ab1))


### Code Refactoring

* **backend:** use sqlc in services ([1a0b5d1](https://github.com/QaraLabs/adalqarau/commit/1a0b5d12132473853839da8007c9c1b70b47bc48))

## [1.34.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.33.0...backend-v1.34.0) (2026-06-20)


### Features

* **backend:** add durable contract sync pipeline ([d88356f](https://github.com/QaraLabs/adalqarau/commit/d88356f73860ec28bf376b79a333b70e807ed81d))
* **backend:** collect kazakh procurement text ([77d1f29](https://github.com/QaraLabs/adalqarau/commit/77d1f2985e60f85eadc8064238e263851033589d))
* **backend:** expose kazakh trade method analytics ([af4c1bc](https://github.com/QaraLabs/adalqarau/commit/af4c1bc45730ac7052c4db725bd84d635e45a0dc))


### Bug Fixes

* **backend:** align Go style guide linting ([74d5827](https://github.com/QaraLabs/adalqarau/commit/74d5827bac13fcc5e46a1a3f1e98f8c40fb07ec6))
* **backend:** cast enstru price payload to jsonb ([bb80b6a](https://github.com/QaraLabs/adalqarau/commit/bb80b6ac4d2116cc4a0240342bcc98840c2aae87))
* **backend:** decode enstru price json bytes ([8b6da55](https://github.com/QaraLabs/adalqarau/commit/8b6da55743121deb35b408915d380c66696860f3))
* **backend:** increase contract backfill throughput ([34fd79b](https://github.com/QaraLabs/adalqarau/commit/34fd79bf298a4103fff7f1f69960affbc2f07b09))
* **backend:** move maintenance crons to hatchet ([f205ed7](https://github.com/QaraLabs/adalqarau/commit/f205ed7d97062a2f11074bacf48b387e91462c58))
* **backend:** prevent trade method identity exhaustion ([0c29960](https://github.com/QaraLabs/adalqarau/commit/0c2996009534aacbae3bfe7bee7b69acea962ad2))
* **backend:** repair pre-rebuild migrations ([1c7cdca](https://github.com/QaraLabs/adalqarau/commit/1c7cdcabde14604e61d0727118c3cbf1d14558ce))
* **backend:** retry goszakup contract batch fetch ([ff113ad](https://github.com/QaraLabs/adalqarau/commit/ff113adabac502ea41b8ff1338b2a572323052dc))
* **backend:** retry transient goszakup price errors ([3456c82](https://github.com/QaraLabs/adalqarau/commit/3456c82552cf23648842c8a8af9881400037c97e))
* **backend:** return nil after contract detail inserts ([a83464f](https://github.com/QaraLabs/adalqarau/commit/a83464f167babbcb85484ec0a46013153c97f630))
* **backend:** return nil after partnership count scan ([18412dd](https://github.com/QaraLabs/adalqarau/commit/18412ddd704023eaaa3d9aa42a2f8838904ed735))
* **backend:** split frequent cobidders jobs ([023da3f](https://github.com/QaraLabs/adalqarau/commit/023da3fe77f30ba3581cd0df565892cd57dfb266))
* **backend:** stabilize contract backfill scheduling ([4dcca22](https://github.com/QaraLabs/adalqarau/commit/4dcca225fe883969698da042c6b90be1daa5c6be))
* **backend:** stabilize hatchet heavy jobs ([8c8a0cf](https://github.com/QaraLabs/adalqarau/commit/8c8a0cf29d959363b307764817868509a0fdbf6b))
* **backend:** stabilize kazakh text migration ([49d727e](https://github.com/QaraLabs/adalqarau/commit/49d727eca27cbf4ee8e0a239add2d81513400427))
* **backend:** stop treating successful hatchet jobs as failed ([51c02e8](https://github.com/QaraLabs/adalqarau/commit/51c02e8e2311168ecf34dbcfdd2539b7d3c697a3))


### Documentation

* improve agent instructions ([064f8ea](https://github.com/QaraLabs/adalqarau/commit/064f8eaa2f7804566bfe26ad8e7b229cb5962fdb))


### Miscellaneous Chores

* **release:** restore backend production image [skip ci] ([0a06f96](https://github.com/QaraLabs/adalqarau/commit/0a06f96b28d57797995c018fe938e66e78c4d99f))
* **trunk:** release backend 1.30.3 ([#149](https://github.com/QaraLabs/adalqarau/issues/149)) ([ac71ca2](https://github.com/QaraLabs/adalqarau/commit/ac71ca20f3172777e64a85c0155ca11611eba428))
* **trunk:** release backend 1.31.0 ([#150](https://github.com/QaraLabs/adalqarau/issues/150)) ([5a42709](https://github.com/QaraLabs/adalqarau/commit/5a427090ecad7b8cf08929e6cdf8c7a8eb0e318f))
* **trunk:** release backend 1.31.1 ([#152](https://github.com/QaraLabs/adalqarau/issues/152)) ([0e02f21](https://github.com/QaraLabs/adalqarau/commit/0e02f21082d33d38372031a8e96b22cf2bcf6e68))
* **trunk:** release backend 1.32.0 ([#153](https://github.com/QaraLabs/adalqarau/issues/153)) ([53700e0](https://github.com/QaraLabs/adalqarau/commit/53700e0fdd67aa8ef842e0b2471dea8f8f9f4f1a))
* **trunk:** release backend 1.32.1 ([#156](https://github.com/QaraLabs/adalqarau/issues/156)) ([d1529d0](https://github.com/QaraLabs/adalqarau/commit/d1529d02a57d639efa3a8b512559e50844acddad))
* **trunk:** release backend 1.32.10 ([#206](https://github.com/QaraLabs/adalqarau/issues/206)) ([8ecfba3](https://github.com/QaraLabs/adalqarau/commit/8ecfba3f2b0d5252025fff370c76abff614e50e0))
* **trunk:** release backend 1.32.2 ([#157](https://github.com/QaraLabs/adalqarau/issues/157)) ([0ca1fb6](https://github.com/QaraLabs/adalqarau/commit/0ca1fb687673dc96d2ccce612ddeefe29afaa486))
* **trunk:** release backend 1.32.3 ([#163](https://github.com/QaraLabs/adalqarau/issues/163)) ([fa2cc45](https://github.com/QaraLabs/adalqarau/commit/fa2cc45059972492a5dce9a97c151a3c3a03496e))
* **trunk:** release backend 1.32.4 ([#165](https://github.com/QaraLabs/adalqarau/issues/165)) ([7b1be81](https://github.com/QaraLabs/adalqarau/commit/7b1be8182bf17a576b5ac335c7110188469f6868))
* **trunk:** release backend 1.32.5 ([#166](https://github.com/QaraLabs/adalqarau/issues/166)) ([f20831a](https://github.com/QaraLabs/adalqarau/commit/f20831a6853e182f5253dcdc869b524cfefe9597))
* **trunk:** release backend 1.32.6 ([#172](https://github.com/QaraLabs/adalqarau/issues/172)) ([4f6e377](https://github.com/QaraLabs/adalqarau/commit/4f6e377c81d3ddab990be2faa2283b1b021811ac))
* **trunk:** release backend 1.32.7 ([#173](https://github.com/QaraLabs/adalqarau/issues/173)) ([0420afc](https://github.com/QaraLabs/adalqarau/commit/0420afc19143a67c6464ee0a9d7798eed748a7d9))
* **trunk:** release backend 1.32.8 ([#174](https://github.com/QaraLabs/adalqarau/issues/174)) ([ca5e03c](https://github.com/QaraLabs/adalqarau/commit/ca5e03cefb6c0242cb0c448a1203b4e6c7cc4149))
* **trunk:** release backend 1.32.9 ([#203](https://github.com/QaraLabs/adalqarau/issues/203)) ([37f3c12](https://github.com/QaraLabs/adalqarau/commit/37f3c128ec3a06f7b30762b397fff306419826f9))
* **trunk:** release backend 1.33.0 ([#207](https://github.com/QaraLabs/adalqarau/issues/207)) ([ec3f7a7](https://github.com/QaraLabs/adalqarau/commit/ec3f7a7dccdd72768727e44dc735cc53bde2e900))
* **trunk:** release backend 1.34.0 ([#208](https://github.com/QaraLabs/adalqarau/issues/208)) ([888a02f](https://github.com/QaraLabs/adalqarau/commit/888a02fb97265745a4448065dbf0be7ced7fa932))


### Code Refactoring

* **backend:** add package docs and lint-related fixes ([b163659](https://github.com/QaraLabs/adalqarau/commit/b163659bef3e596ceef1365d1a61c58fd37e50b3))
* **backend:** use sqlc in services ([1a0b5d1](https://github.com/QaraLabs/adalqarau/commit/1a0b5d12132473853839da8007c9c1b70b47bc48))


### Build System

* **backend:** generate artifacts during deploy ([13df898](https://github.com/QaraLabs/adalqarau/commit/13df898f5b487109e07ef1995c3272b5143a9137))

## [1.33.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.32.10...backend-v1.33.0) (2026-06-19)


### Features

* **backend:** add durable contract sync pipeline ([d88356f](https://github.com/QaraLabs/adalqarau/commit/d88356f73860ec28bf376b79a333b70e807ed81d))


### Code Refactoring

* **backend:** use sqlc in services ([1a0b5d1](https://github.com/QaraLabs/adalqarau/commit/1a0b5d12132473853839da8007c9c1b70b47bc48))

## [1.32.10](https://github.com/QaraLabs/adalqarau/compare/backend-v1.32.9...backend-v1.32.10) (2026-06-19)


### Bug Fixes

* **backend:** retry goszakup contract batch fetch ([ff113ad](https://github.com/QaraLabs/adalqarau/commit/ff113adabac502ea41b8ff1338b2a572323052dc))

## [1.32.9](https://github.com/QaraLabs/adalqarau/compare/backend-v1.32.8...backend-v1.32.9) (2026-06-18)


### Bug Fixes

* **backend:** cast enstru price payload to jsonb ([bb80b6a](https://github.com/QaraLabs/adalqarau/commit/bb80b6ac4d2116cc4a0240342bcc98840c2aae87))
* **backend:** decode enstru price json bytes ([8b6da55](https://github.com/QaraLabs/adalqarau/commit/8b6da55743121deb35b408915d380c66696860f3))
* **backend:** increase contract backfill throughput ([34fd79b](https://github.com/QaraLabs/adalqarau/commit/34fd79bf298a4103fff7f1f69960affbc2f07b09))
* **backend:** repair pre-rebuild migrations ([1c7cdca](https://github.com/QaraLabs/adalqarau/commit/1c7cdcabde14604e61d0727118c3cbf1d14558ce))
* **backend:** retry transient goszakup price errors ([3456c82](https://github.com/QaraLabs/adalqarau/commit/3456c82552cf23648842c8a8af9881400037c97e))
* **backend:** stabilize contract backfill scheduling ([4dcca22](https://github.com/QaraLabs/adalqarau/commit/4dcca225fe883969698da042c6b90be1daa5c6be))

## [1.32.8](https://github.com/QaraLabs/adalqarau/compare/backend-v1.32.7...backend-v1.32.8) (2026-06-10)


### Bug Fixes

* **backend:** return nil after contract detail inserts ([a83464f](https://github.com/QaraLabs/adalqarau/commit/a83464f167babbcb85484ec0a46013153c97f630))

## [1.32.7](https://github.com/QaraLabs/adalqarau/compare/backend-v1.32.6...backend-v1.32.7) (2026-06-10)


### Bug Fixes

* **backend:** stop treating successful hatchet jobs as failed ([51c02e8](https://github.com/QaraLabs/adalqarau/commit/51c02e8e2311168ecf34dbcfdd2539b7d3c697a3))

## [1.32.6](https://github.com/QaraLabs/adalqarau/compare/backend-v1.32.5...backend-v1.32.6) (2026-06-10)


### Code Refactoring

* **backend:** add package docs and lint-related fixes ([b163659](https://github.com/QaraLabs/adalqarau/commit/b163659bef3e596ceef1365d1a61c58fd37e50b3))

## [1.32.5](https://github.com/QaraLabs/adalqarau/compare/backend-v1.32.4...backend-v1.32.5) (2026-06-08)


### Bug Fixes

* **backend:** return nil after partnership count scan ([18412dd](https://github.com/QaraLabs/adalqarau/commit/18412ddd704023eaaa3d9aa42a2f8838904ed735))

## [1.32.4](https://github.com/QaraLabs/adalqarau/compare/backend-v1.32.3...backend-v1.32.4) (2026-06-06)


### Bug Fixes

* **backend:** align Go style guide linting ([74d5827](https://github.com/QaraLabs/adalqarau/commit/74d5827bac13fcc5e46a1a3f1e98f8c40fb07ec6))
* **backend:** split frequent cobidders jobs ([023da3f](https://github.com/QaraLabs/adalqarau/commit/023da3fe77f30ba3581cd0df565892cd57dfb266))


### Documentation

* improve agent instructions ([064f8ea](https://github.com/QaraLabs/adalqarau/commit/064f8eaa2f7804566bfe26ad8e7b229cb5962fdb))

## [1.32.3](https://github.com/QaraLabs/adalqarau/compare/backend-v1.32.2...backend-v1.32.3) (2026-06-06)


### Build System

* **backend:** generate artifacts during deploy ([13df898](https://github.com/QaraLabs/adalqarau/commit/13df898f5b487109e07ef1995c3272b5143a9137))

## [1.32.2](https://github.com/QaraLabs/adalqarau/compare/backend-v1.32.1...backend-v1.32.2) (2026-06-01)


### Bug Fixes

* **backend:** stabilize hatchet heavy jobs ([8c8a0cf](https://github.com/QaraLabs/adalqarau/commit/8c8a0cf29d959363b307764817868509a0fdbf6b))

## [1.32.1](https://github.com/QaraLabs/adalqarau/compare/backend-v1.32.0...backend-v1.32.1) (2026-06-01)


### Bug Fixes

* **backend:** prevent trade method identity exhaustion ([0c29960](https://github.com/QaraLabs/adalqarau/commit/0c2996009534aacbae3bfe7bee7b69acea962ad2))

## [1.32.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.31.1...backend-v1.32.0) (2026-05-29)


### Features

* **backend:** expose kazakh trade method analytics ([af4c1bc](https://github.com/QaraLabs/adalqarau/commit/af4c1bc45730ac7052c4db725bd84d635e45a0dc))

## [1.31.1](https://github.com/QaraLabs/adalqarau/compare/backend-v1.31.0...backend-v1.31.1) (2026-05-29)


### Bug Fixes

* **backend:** stabilize kazakh text migration ([49d727e](https://github.com/QaraLabs/adalqarau/commit/49d727eca27cbf4ee8e0a239add2d81513400427))

## [1.31.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.30.3...backend-v1.31.0) (2026-05-29)


### Features

* **backend:** collect kazakh procurement text ([77d1f29](https://github.com/QaraLabs/adalqarau/commit/77d1f2985e60f85eadc8064238e263851033589d))

## [1.30.3](https://github.com/QaraLabs/adalqarau/compare/backend-v1.30.2...backend-v1.30.3) (2026-05-27)


### Bug Fixes

* **backend:** expose partnership intensity year ([5d420f6](https://github.com/QaraLabs/adalqarau/commit/5d420f63bd2f9f97d1d6b0856cf1565e15fd4a69))

## [1.30.2](https://github.com/QaraLabs/adalqarau/compare/backend-v1.30.1...backend-v1.30.2) (2026-05-25)


### Bug Fixes

* **backend:** default anomalous price status explicitly ([6750e4a](https://github.com/QaraLabs/adalqarau/commit/6750e4a90c595f1c7ace7de6b676ebf1711cc373))

## [1.30.1](https://github.com/QaraLabs/adalqarau/compare/backend-v1.30.0...backend-v1.30.1) (2026-05-25)


### Bug Fixes

* **backend:** skip cache for anomalous price lists ([7215415](https://github.com/QaraLabs/adalqarau/commit/7215415b13c5fbd5de1dd283a4f92b61bf610818))

## [1.30.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.29.2...backend-v1.30.0) (2026-05-25)


### Features

* **backend:** migrate scheduled jobs to hatchet ([#95](https://github.com/QaraLabs/adalqarau/issues/95)) ([89952d1](https://github.com/QaraLabs/adalqarau/commit/89952d1a6b4ed9536474cae1d091433937542266))
* **frontend:** add e2e status workflow coverage ([7e67ea2](https://github.com/QaraLabs/adalqarau/commit/7e67ea27619377b65199aa019a1e8a4fba2c7ffd))
* **frontend:** expose linked contracts in risk indicators ([ded914d](https://github.com/QaraLabs/adalqarau/commit/ded914dd297a94c9e2ca8ab04300cd6bb3cd7359))


### Bug Fixes

* align anomalous price deviation source ([11f682d](https://github.com/QaraLabs/adalqarau/commit/11f682d0608223a33a6523a1e712684f422a5628))
* **backend:** allow long running hatchet indicator jobs ([463c610](https://github.com/QaraLabs/adalqarau/commit/463c61038c49b579959404f7a534daefcaf74069))
* **backend:** avoid pg cron function in telemetry drop migration ([8f66a0e](https://github.com/QaraLabs/adalqarau/commit/8f66a0e099c95f4891eb678b00dc5a56f974bf07))
* **backend:** backfill contract region ids ([c975554](https://github.com/QaraLabs/adalqarau/commit/c97555418ad6850eb53dee13254de7cfc69c7f58))
* **backend:** cap status notification latency ([f1dd719](https://github.com/QaraLabs/adalqarau/commit/f1dd7193fd69d3fc5f2ce26573520e909b6b53eb))
* **backend:** chunk hatchet contract sync ([bc43f99](https://github.com/QaraLabs/adalqarau/commit/bc43f999760a66d7664d1e472858f078513fc8b2))
* **backend:** correct hatchet singleton expression ([5b8238d](https://github.com/QaraLabs/adalqarau/commit/5b8238d2db209bd441b23d6f25c9ebef68c1c7ec))
* **backend:** drop telemetry table without cron cleanup ([2b26404](https://github.com/QaraLabs/adalqarau/commit/2b264042614b22fcf6e7342eb5057e48ed9e9699))
* **backend:** enforce hatchet singleton concurrency ([a4e4a76](https://github.com/QaraLabs/adalqarau/commit/a4e4a76bb670af921c99c13ed84447aab4512ff5))
* **backend:** extend hatchet worker statement timeout ([8ffd6e5](https://github.com/QaraLabs/adalqarau/commit/8ffd6e54284ef465c020960217fe3aa3818c8a4f))
* **backend:** ignore telegram notification failures ([9dc1617](https://github.com/QaraLabs/adalqarau/commit/9dc1617ec3ddfe61d4365285fc526b6122047ea3))
* **backend:** insert unload requests as json text ([33986e4](https://github.com/QaraLabs/adalqarau/commit/33986e422d0ebb45cddf1ab97b09503912cd59f9))
* **backend:** keep search requests under one second ([b6e436d](https://github.com/QaraLabs/adalqarau/commit/b6e436d60719cb32feb75f7359f18eafae118eb1))
* **backend:** let hatchet manage cron runs ([901929a](https://github.com/QaraLabs/adalqarau/commit/901929a134b0109068e7bda8e714299a801f0727))
* **backend:** make trade method migration goose-safe ([5646105](https://github.com/QaraLabs/adalqarau/commit/564610538a41c91c1c6bb720cdd5abd5a377fcba))
* **backend:** optimize status workflow endpoints ([3fd5b84](https://github.com/QaraLabs/adalqarau/commit/3fd5b8471d8bbfc06676b300ca2d465f254cbff9))
* **backend:** process unloads in background ([ba01a82](https://github.com/QaraLabs/adalqarau/commit/ba01a82a9e6cb340eae86542e3eb871345d57a4f))
* **backend:** recover failed hatchet indicator jobs ([6562d04](https://github.com/QaraLabs/adalqarau/commit/6562d04069a541f44681e3a32951de8a37242a43))
* **backend:** reduce e2e workflow latency ([492311a](https://github.com/QaraLabs/adalqarau/commit/492311addf5f9efcd0c2f9e1cf0a3ec72b60524e))
* **backend:** relax hatchet worker lock timeout ([d3376e9](https://github.com/QaraLabs/adalqarau/commit/d3376e9a68bda9ebca4b9f9a282a43dbc217d2f6))
* **backend:** remove job telemetry usage ([61e9f0b](https://github.com/QaraLabs/adalqarau/commit/61e9f0b5a28f2767d0d443ecef2fdc06e4356f6f))
* **backend:** repair contract fragmentation and region flows ([fdc071b](https://github.com/QaraLabs/adalqarau/commit/fdc071bb2839a43d54147bd2631d77a5057ed6db))
* **backend:** return trade method for related contracts ([5b9fcc9](https://github.com/QaraLabs/adalqarau/commit/5b9fcc9daf4ea67b09a1a0197792af3dcfd1fe12))
* **backend:** speed up background unload polling ([0c8d1aa](https://github.com/QaraLabs/adalqarau/commit/0c8d1aa0cd55e958a9f23b1675080823564a8944))
* **backend:** stabilize hatchet jobs and unload dispatch ([7d9aa7b](https://github.com/QaraLabs/adalqarau/commit/7d9aa7b011c26eecf97a808a6aaf24ac5f7a9fc7))
* **backend:** stabilize joint bidder contracts release ([a009638](https://github.com/QaraLabs/adalqarau/commit/a0096386b4ec4e64273258aff3196b1d4ebf8875))
* **backend:** stop writing hatchet job telemetry ([ab07531](https://github.com/QaraLabs/adalqarau/commit/ab07531087e9fedeed99ef6a1c057cac7b019077))
* **backend:** sync only contracts updated in the last day ([2234108](https://github.com/QaraLabs/adalqarau/commit/22341082742b0251a24ba399aed57731b579b6a8))
* **backend:** use string concurrency keys in hatchet sync ([1d0c798](https://github.com/QaraLabs/adalqarau/commit/1d0c798f638eafd5d52eb5e7e8042520c150e839))


### Performance Improvements

* **backend:** cache company risk summaries ([d3fa168](https://github.com/QaraLabs/adalqarau/commit/d3fa1681df65502d6a9e6be0107ea57451a1a97e))
* **backend:** parallelize anomalous prices in hatchet ([3080e59](https://github.com/QaraLabs/adalqarau/commit/3080e5916ad892415ab45062fb6da9c8fb18b19f))
* **backend:** speed up company indicator summaries ([fb703ae](https://github.com/QaraLabs/adalqarau/commit/fb703aeabd75b76e2425245eb0c330f049d94997))
* **backend:** speed up top company search ([6d69a8d](https://github.com/QaraLabs/adalqarau/commit/6d69a8df07b7d9bbc9a53500edbdace7bd55fd5f))


### Styles

* **backend:** format remaining backend files ([8df7ce0](https://github.com/QaraLabs/adalqarau/commit/8df7ce0e7a2e0a32a900a046a873931460d89058))


### Miscellaneous Chores

* **trunk:** release backend 1.26.2 ([#93](https://github.com/QaraLabs/adalqarau/issues/93)) ([3b73d88](https://github.com/QaraLabs/adalqarau/commit/3b73d889f68234c838e865fa01846bf9597b78b1))
* **trunk:** release backend 1.27.0 ([#97](https://github.com/QaraLabs/adalqarau/issues/97)) ([853e419](https://github.com/QaraLabs/adalqarau/commit/853e419cb117b5b65b9560460d77af326131f2d2))
* **trunk:** release backend 1.27.1 ([#98](https://github.com/QaraLabs/adalqarau/issues/98)) ([0a7238d](https://github.com/QaraLabs/adalqarau/commit/0a7238d8d2f617dffd0bebf7c1552927e2e89d41))
* **trunk:** release backend 1.27.10 ([#109](https://github.com/QaraLabs/adalqarau/issues/109)) ([7b69ce2](https://github.com/QaraLabs/adalqarau/commit/7b69ce29aa6e9dba3368eaad360beded9fd2a998))
* **trunk:** release backend 1.27.2 ([#99](https://github.com/QaraLabs/adalqarau/issues/99)) ([d26bee3](https://github.com/QaraLabs/adalqarau/commit/d26bee3526b1a1ed5c91b2ccde5ce9ba14a4aeac))
* **trunk:** release backend 1.27.3 ([#100](https://github.com/QaraLabs/adalqarau/issues/100)) ([a5dba77](https://github.com/QaraLabs/adalqarau/commit/a5dba77ca5aa4c36e2dd3e9c194ce8e1357c679d))
* **trunk:** release backend 1.27.4 ([#101](https://github.com/QaraLabs/adalqarau/issues/101)) ([e64dea3](https://github.com/QaraLabs/adalqarau/commit/e64dea34b10974bab7ef18a9509a072a06c72399))
* **trunk:** release backend 1.27.5 ([#102](https://github.com/QaraLabs/adalqarau/issues/102)) ([b378f58](https://github.com/QaraLabs/adalqarau/commit/b378f58004c16e2eb7dffa33b469d56a11e1e2bc))
* **trunk:** release backend 1.27.6 ([#104](https://github.com/QaraLabs/adalqarau/issues/104)) ([476f135](https://github.com/QaraLabs/adalqarau/commit/476f135deca83df66cdbc064399f650d3014d5dd))
* **trunk:** release backend 1.27.7 ([#105](https://github.com/QaraLabs/adalqarau/issues/105)) ([38cd7e7](https://github.com/QaraLabs/adalqarau/commit/38cd7e7ce44694565b579632779a023c3a3728cc))
* **trunk:** release backend 1.27.8 ([#107](https://github.com/QaraLabs/adalqarau/issues/107)) ([5314fba](https://github.com/QaraLabs/adalqarau/commit/5314fba82ed1bc22960982062acda81449fa4fff))
* **trunk:** release backend 1.27.9 ([#108](https://github.com/QaraLabs/adalqarau/issues/108)) ([5415301](https://github.com/QaraLabs/adalqarau/commit/5415301bee7194bd8b65ccafa393e6a0c82ddb73))
* **trunk:** release backend 1.28.0 ([#111](https://github.com/QaraLabs/adalqarau/issues/111)) ([19b573e](https://github.com/QaraLabs/adalqarau/commit/19b573e919ae934f3b02047946c0778e4e4717b2))
* **trunk:** release backend 1.28.1 ([#112](https://github.com/QaraLabs/adalqarau/issues/112)) ([a10d528](https://github.com/QaraLabs/adalqarau/commit/a10d52886a97200e26fd2236ee8c8ef8cb788d51))
* **trunk:** release backend 1.28.10 ([#126](https://github.com/QaraLabs/adalqarau/issues/126)) ([77bbfc5](https://github.com/QaraLabs/adalqarau/commit/77bbfc58c9fd0b0616f47525b8238bf21ea8b591))
* **trunk:** release backend 1.28.11 ([#129](https://github.com/QaraLabs/adalqarau/issues/129)) ([fe53cb1](https://github.com/QaraLabs/adalqarau/commit/fe53cb170ebfc62833d3059f2b0b2c095005453f))
* **trunk:** release backend 1.28.12 ([#132](https://github.com/QaraLabs/adalqarau/issues/132)) ([de4fd96](https://github.com/QaraLabs/adalqarau/commit/de4fd96648e807b0c3be8a1a845974eca268bc2e))
* **trunk:** release backend 1.28.12 ([#133](https://github.com/QaraLabs/adalqarau/issues/133)) ([d43a4a6](https://github.com/QaraLabs/adalqarau/commit/d43a4a691d7c98cac17b538164138ee6678997af))
* **trunk:** release backend 1.28.13 ([#135](https://github.com/QaraLabs/adalqarau/issues/135)) ([08487c7](https://github.com/QaraLabs/adalqarau/commit/08487c7893ca1b197ffffbef9de7a340cb462720))
* **trunk:** release backend 1.28.2 ([#114](https://github.com/QaraLabs/adalqarau/issues/114)) ([32bf60b](https://github.com/QaraLabs/adalqarau/commit/32bf60b4775fc879ed3b87bfb492aa0be4b63bc7))
* **trunk:** release backend 1.28.3 ([#115](https://github.com/QaraLabs/adalqarau/issues/115)) ([4313016](https://github.com/QaraLabs/adalqarau/commit/4313016690c74cbd94edd89c96b6269d7e97fc05))
* **trunk:** release backend 1.28.4 ([#116](https://github.com/QaraLabs/adalqarau/issues/116)) ([4150e38](https://github.com/QaraLabs/adalqarau/commit/4150e3815a8019943c4d5f01116f1edc721e415d))
* **trunk:** release backend 1.28.5 ([#118](https://github.com/QaraLabs/adalqarau/issues/118)) ([a4ba335](https://github.com/QaraLabs/adalqarau/commit/a4ba3359aff3a17b70db2020de2a8b333e635d93))
* **trunk:** release backend 1.28.6 ([#119](https://github.com/QaraLabs/adalqarau/issues/119)) ([d477412](https://github.com/QaraLabs/adalqarau/commit/d477412d22bb15dd62b353360d53f56a8c17f367))
* **trunk:** release backend 1.28.7 ([#121](https://github.com/QaraLabs/adalqarau/issues/121)) ([c676c42](https://github.com/QaraLabs/adalqarau/commit/c676c4265030ac3e92508066e61186e7560d1a05))
* **trunk:** release backend 1.28.8 ([#122](https://github.com/QaraLabs/adalqarau/issues/122)) ([be71de6](https://github.com/QaraLabs/adalqarau/commit/be71de6612f33d7ca4ca00db555639b95963f132))
* **trunk:** release backend 1.28.9 ([#124](https://github.com/QaraLabs/adalqarau/issues/124)) ([2303b02](https://github.com/QaraLabs/adalqarau/commit/2303b029b194a94063eb683856f971f32aa68e48))
* **trunk:** release backend 1.29.0 ([b122d4f](https://github.com/QaraLabs/adalqarau/commit/b122d4f11cb36667695381ecf60ad3f94c60f8a7))
* **trunk:** release backend 1.29.1 ([44f75f4](https://github.com/QaraLabs/adalqarau/commit/44f75f4143dcc3180c6c75bc6fae306704ec89c3))
* **trunk:** release backend 1.29.2 ([3725b98](https://github.com/QaraLabs/adalqarau/commit/3725b98ba2b75e08b1c04c6d251f17c6beb7b82b))


### Build System

* **backend:** update go to 1.26.1 ([de284ad](https://github.com/QaraLabs/adalqarau/commit/de284adb400eb34868933ef0f0d463a18bf87e35))
* rename GitHub org and repo to QaraLabs/adalqarau ([2a1c38d](https://github.com/QaraLabs/adalqarau/commit/2a1c38d2da78255e53390c7b0562d3f11a3bc212))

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

* **backend:** add procurement method filter to suspicious contracts ([17e05f0](https://github.com/QaraLabs/adalqarau/commit/17e05f0c920407f82fc0609cc8b378f83677d16e))
* **backend:** add suspicious contract feedback learning ([#77](https://github.com/QaraLabs/adalqarau/issues/77)) ([75c3a3a](https://github.com/QaraLabs/adalqarau/commit/75c3a3a89bddc21eee1b94f3e3bbb15431bce7bd))
* **backend:** extend access token to 1h, make refresh token indefinite, remove remember me ([1289450](https://github.com/QaraLabs/adalqarau/commit/1289450e4e8d397e6c7b3a54af26ec697d6707f0))
* **backend:** harden suspicious contracts access and enrich case data ([e08fd41](https://github.com/QaraLabs/adalqarau/commit/e08fd41d08933be75d7a2652b9baa834bd39fbba))
* **frontend:** add company risk score ([#74](https://github.com/QaraLabs/adalqarau/issues/74)) ([ed86c5e](https://github.com/QaraLabs/adalqarau/commit/ed86c5e3ba6ec4bb6474c9804522c43e32f12505))
* **frontend:** add public 2016-2019 analytics workspace ([#81](https://github.com/QaraLabs/adalqarau/issues/81)) ([0a6f4df](https://github.com/QaraLabs/adalqarau/commit/0a6f4dfd72eff72544680cea0f3e5458de2c0a71))
* suspicious contracts — region access, 12h cron, standard export, improved UI ([#58](https://github.com/QaraLabs/adalqarau/issues/58)) ([a566f17](https://github.com/QaraLabs/adalqarau/commit/a566f174c8b6956272cc5b9cec09cea101430adb))


### Bug Fixes

* **backend:** cache public analytics responses in memory ([b5e8d10](https://github.com/QaraLabs/adalqarau/commit/b5e8d1070b2bce2288af7bce74177c5210ca09e7))
* **backend:** correct suspicious history cleanup interval query ([6774229](https://github.com/QaraLabs/adalqarau/commit/67742295435349195a459dcf1ec8f881d5e5c38f))
* **backend:** disable statement timeout for anomalous price refresh ([98b10a3](https://github.com/QaraLabs/adalqarau/commit/98b10a32d1784719d2a96ade1a8496df4c40f68b))
* **backend:** filter unreliable anomalous price medians and restore id search ([eef8a64](https://github.com/QaraLabs/adalqarau/commit/eef8a64c0e4394c311b903fffc3efac1c0bf3874))
* **backend:** fix nil pointer panic in RequestIDConnectInterceptor on error responses ([031c4ab](https://github.com/QaraLabs/adalqarau/commit/031c4ab39095d81a9a7a571fa53b1c49451c4377))
* **backend:** fix swagger path in Dockerfile ([f0be5f7](https://github.com/QaraLabs/adalqarau/commit/f0be5f7d2a29cce94fc87f06bcb594236f798ead))
* **backend:** register process_suspicious_contracts in cron job registry switches ([adc8b39](https://github.com/QaraLabs/adalqarau/commit/adc8b39e87c552c400adb7c20be8ce5d4c1502bf))
* **backend:** restrict suspicious contracts to preventive statuses ([a215028](https://github.com/QaraLabs/adalqarau/commit/a2150280d301e0f68eeac2774f6eeeaf0bb4614e))
* **backend:** return auth token errors as unauthenticated ([479cd10](https://github.com/QaraLabs/adalqarau/commit/479cd10ea8099cda792eabbcecde056a3c17a1e1))
* update backend indicator queries ([5c34f25](https://github.com/QaraLabs/adalqarau/commit/5c34f25443ecbe55ea4187ec7cce93e749b9c85b))


### Performance Improvements

* **backend:** cap suspicious recalculation batch size ([eeb34c1](https://github.com/QaraLabs/adalqarau/commit/eeb34c1f703f323cffcc917b480b95d38dd51907))
* **backend:** optimize postgres queries and caching ([2ce632e](https://github.com/QaraLabs/adalqarau/commit/2ce632e4a70c5cb2cb4c34a9985fd6ad445d8834))
* **backend:** optimize suspicious recalculation with candidate CTE ([5510054](https://github.com/QaraLabs/adalqarau/commit/5510054a6d7f1626eb3218f6681bc8ad1754c4ec))


### Documentation

* add readme for backend ([013904e](https://github.com/QaraLabs/adalqarau/commit/013904e26ae7dccde71df7e9ae0e1e3581a8c02c))
* trigger release ([a091976](https://github.com/QaraLabs/adalqarau/commit/a0919760e8b6043e6ec6af24693fc9bf3bc937c6))


### Styles

* **backend:** format connect_interceptors_test.go ([2a11ee0](https://github.com/QaraLabs/adalqarau/commit/2a11ee0218bdda9665a03ea52275c114cdc0b8f4))


### Miscellaneous Chores

* **backend:** remove leftover swagger config ([8333bf6](https://github.com/QaraLabs/adalqarau/commit/8333bf66c026e47c710f34133715e1f6ed23ebb4))
* move protobuf definitions outside backend ([#68](https://github.com/QaraLabs/adalqarau/issues/68)) ([44ba4cf](https://github.com/QaraLabs/adalqarau/commit/44ba4cf7af97dcf439fd1a32c3ad223e5af86ce6))
* remove leftovers ([65d9fbe](https://github.com/QaraLabs/adalqarau/commit/65d9fbe9c334d37a741b82859d8b912e07afbc4e))
* **trunk:** release backend 1.18.1 ([#56](https://github.com/QaraLabs/adalqarau/issues/56)) ([08f1183](https://github.com/QaraLabs/adalqarau/commit/08f11834b2cb88f8f985e3f8f5597aa894249a82))
* **trunk:** release backend 1.19.0 ([#59](https://github.com/QaraLabs/adalqarau/issues/59)) ([4384842](https://github.com/QaraLabs/adalqarau/commit/43848424599330a3e5f28d3ae498889211c222da))
* **trunk:** release backend 1.20.0 ([#60](https://github.com/QaraLabs/adalqarau/issues/60)) ([8cf6893](https://github.com/QaraLabs/adalqarau/commit/8cf68933431ad92bb173c69921dae17959e358a9))
* **trunk:** release backend 1.21.0 ([#63](https://github.com/QaraLabs/adalqarau/issues/63)) ([cfa0c4e](https://github.com/QaraLabs/adalqarau/commit/cfa0c4e911895346531912c9cef04ec08db2a039))
* **trunk:** release backend 1.21.1 ([#64](https://github.com/QaraLabs/adalqarau/issues/64)) ([30b6bd1](https://github.com/QaraLabs/adalqarau/commit/30b6bd1dadaa15ec8e118ceeba1023399f606d21))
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

* **backend:** restrict suspicious contracts to preventive statuses ([a215028](https://github.com/QaraLabs/adalqarau/commit/a2150280d301e0f68eeac2774f6eeeaf0bb4614e))

## [1.21.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.20.0...backend-v1.21.0) (2026-03-10)


### Features

* **backend:** add procurement method filter to suspicious contracts ([17e05f0](https://github.com/QaraLabs/adalqarau/commit/17e05f0c920407f82fc0609cc8b378f83677d16e))

## [1.20.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.19.0...backend-v1.20.0) (2026-03-10)


### Features

* **backend:** harden suspicious contracts access and enrich case data ([e08fd41](https://github.com/QaraLabs/adalqarau/commit/e08fd41d08933be75d7a2652b9baa834bd39fbba))


### Bug Fixes

* **backend:** register process_suspicious_contracts in cron job registry switches ([adc8b39](https://github.com/QaraLabs/adalqarau/commit/adc8b39e87c552c400adb7c20be8ce5d4c1502bf))

## [1.19.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.18.1...backend-v1.19.0) (2026-03-10)


### Features

* suspicious contracts — region access, 12h cron, standard export, improved UI ([#58](https://github.com/QaraLabs/adalqarau/issues/58)) ([a566f17](https://github.com/QaraLabs/adalqarau/commit/a566f174c8b6956272cc5b9cec09cea101430adb))


### Styles

* **backend:** format connect_interceptors_test.go ([2a11ee0](https://github.com/QaraLabs/adalqarau/commit/2a11ee0218bdda9665a03ea52275c114cdc0b8f4))

## [1.18.1](https://github.com/QaraLabs/adalqarau/compare/backend-v1.18.0...backend-v1.18.1) (2026-03-01)


### Bug Fixes

* **backend:** correct suspicious history cleanup interval query ([6774229](https://github.com/QaraLabs/adalqarau/commit/67742295435349195a459dcf1ec8f881d5e5c38f))
* **backend:** handle missing customer supplier pairs in scoring ([2c47ca8](https://github.com/QaraLabs/adalqarau/commit/2c47ca8fe8454625281c7961a88d390c7695df1d))
* **backend:** make suspicious refresh fail fast and fallback on empty ([f7df1af](https://github.com/QaraLabs/adalqarau/commit/f7df1af61ecdc9494e84eda0c2013c5c1e1a165e))
* **backend:** return auth token errors as unauthenticated ([479cd10](https://github.com/QaraLabs/adalqarau/commit/479cd10ea8099cda792eabbcecde056a3c17a1e1))


### Performance Improvements

* **backend:** cap suspicious recalculation batch size ([eeb34c1](https://github.com/QaraLabs/adalqarau/commit/eeb34c1f703f323cffcc917b480b95d38dd51907))
* **backend:** limit suspicious recalculation to recent contracts ([db41852](https://github.com/QaraLabs/adalqarau/commit/db4185241661609e5164d21bcc03cd5138e09c6c))
* **backend:** optimize suspicious recalculation with candidate CTE ([5510054](https://github.com/QaraLabs/adalqarau/commit/5510054a6d7f1626eb3218f6681bc8ad1754c4ec))

## [1.18.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.17.0...backend-v1.18.0) (2026-02-24)


### Features

* **admin:** add suspicious contracts manual refresh target ([f157661](https://github.com/QaraLabs/adalqarau/commit/f15766136102a8e6be77fbdb94f6b985c0f0f720))

## [1.17.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.16.3...backend-v1.17.0) (2026-02-24)


### Features

* **backend:** implement suspicious contracts backend pipeline ([#50](https://github.com/QaraLabs/adalqarau/issues/50)) ([e38fca3](https://github.com/QaraLabs/adalqarau/commit/e38fca37726b2680bc045af1da72b2b1471958ab))

## [1.16.3](https://github.com/QaraLabs/adalqarau/compare/backend-v1.16.2...backend-v1.16.3) (2026-02-19)


### Build System

* **backend,frontend:** update Go to 1.25.5, bump all dependencies ([4e03928](https://github.com/QaraLabs/adalqarau/commit/4e0392896aefea18cbfa8a7a29175dc7d43217a1))

## [1.16.2](https://github.com/QaraLabs/adalqarau/compare/backend-v1.16.1...backend-v1.16.2) (2026-02-19)


### Bug Fixes

* **backend,frontend:** ignore stale running jobs and show last update date ([22157b7](https://github.com/QaraLabs/adalqarau/commit/22157b7d04989dc268fd560eb7953dfd63da480f))

## [1.16.1](https://github.com/QaraLabs/adalqarau/compare/backend-v1.16.0...backend-v1.16.1) (2026-02-19)


### Bug Fixes

* **backend:** replace unbounded isFetchAll export with paginated limit ([2a45fe1](https://github.com/QaraLabs/adalqarau/commit/2a45fe1e983ae7171581782763fee4ad19320794))

## [1.16.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.15.1...backend-v1.16.0) (2026-02-16)


### Features

* **backend:** add admin-triggered refresh status flow for indicators ([6fc016b](https://github.com/QaraLabs/adalqarau/commit/6fc016b86fa3fae2acbba8c3b00ad28503456fa0))
* **backend:** add sync-contracts service and reset yearly sync ([1892322](https://github.com/QaraLabs/adalqarau/commit/1892322cd44b1224b28e9ab34a3cb86afc7521ce))
* **backend:** migrate auth token lifecycle to postgres ([b4ec3e1](https://github.com/QaraLabs/adalqarau/commit/b4ec3e10c4c3e6e9e138c50e776f97c8bcd0ce2f))


### Code Refactoring

* **backend:** replace valkey with postgres key-value storage ([48b7b5f](https://github.com/QaraLabs/adalqarau/commit/48b7b5f76f0fc67d6e7917d7863301b6b46b7724))

## [1.15.1](https://github.com/QaraLabs/adalqarau/compare/backend-v1.15.0...backend-v1.15.1) (2026-02-15)


### Performance Improvements

* **backend:** optimize analytics refresh and postgres tuning ([6915f92](https://github.com/QaraLabs/adalqarau/commit/6915f92d7a307d59f719f58b7113a17cf3945616))

## [1.15.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.14.0...backend-v1.15.0) (2026-02-14)


### Features

* **backend:** add admin export cleanup endpoints ([f3bcaf9](https://github.com/QaraLabs/adalqarau/commit/f3bcaf90c946d30541fd9fe539570887c7a1f173))


### Bug Fixes

* **backend:** enforce viewer role restrictions on exports and reports ([e4be8c3](https://github.com/QaraLabs/adalqarau/commit/e4be8c360f008cc0cc3ab386ef38ed20ed2b3c9a))
* **backend:** make contract sync cyclical and exhaust pagination ([096f5aa](https://github.com/QaraLabs/adalqarau/commit/096f5aa86cfd683777be352202952b5d2c40a07c))

## [1.14.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.13.0...backend-v1.14.0) (2026-02-13)


### Features

* **backend:** include company names and indicator counts in unload reports ([a32e85b](https://github.com/QaraLabs/adalqarau/commit/a32e85b38e8c0ab354ea2ec2107d67debde3e321))
* **backend:** include company reports in unload list response ([10025ef](https://github.com/QaraLabs/adalqarau/commit/10025ef4609c39c842df82404ffd89ce957e405d))
* **backend:** send company report completion notifications to users ([1f11c9c](https://github.com/QaraLabs/adalqarau/commit/1f11c9cf8953b1bd94b651a27b4f28019f306a9e))
* **frontend:** unify unloads and reports in a single polling view ([1d8a762](https://github.com/QaraLabs/adalqarau/commit/1d8a76289ceee47c2e5f8d6336350a45bafa187d))


### Bug Fixes

* **backend:** version company report links and validate cached files ([785bf6f](https://github.com/QaraLabs/adalqarau/commit/785bf6f4f3bf639369a7e4bcfe32c8d69969942a))
* **frontend:** restore download actions and single-page unload option ([60243a9](https://github.com/QaraLabs/adalqarau/commit/60243a9e1f210c20bd56415e4619013339cc3c87))
* **frontend:** show full indicator count breakdown in report modal ([c7bc6da](https://github.com/QaraLabs/adalqarau/commit/c7bc6dae898b96f17df4b0b3856e0c692d7bf9dd))

## [1.13.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.12.3...backend-v1.13.0) (2026-02-13)


### Features

* **backend:** add ListMyCompanyReports RPC for server-backed reports ([66f1b14](https://github.com/QaraLabs/adalqarau/commit/66f1b1456e92e7e0742a09d99ac812de705b8913))
* **backend:** remove report row limit and add report generation UX ([599d749](https://github.com/QaraLabs/adalqarau/commit/599d7491981fe9159ddef6cb30b51b3bbddfd3cc))


### Miscellaneous Chores

* **backend:** regenerate protobuf, openapi and frontend types ([b9929fe](https://github.com/QaraLabs/adalqarau/commit/b9929fe4351f82329f8a5b6e29892725fd4bca76))

## [1.12.3](https://github.com/QaraLabs/adalqarau/compare/backend-v1.12.2...backend-v1.12.3) (2026-02-13)


### Bug Fixes

* **frontend:** show BIN instead of company name on graph nodes ([5b6cd8f](https://github.com/QaraLabs/adalqarau/commit/5b6cd8fa7f7af4f4a6bc3ad7fbf1cb73ceae66cc))

## [1.12.2](https://github.com/QaraLabs/adalqarau/compare/backend-v1.12.1...backend-v1.12.2) (2026-02-11)


### Bug Fixes

* **backend:** convert partnership percentages from fractions to 0-100 ([1edbaaa](https://github.com/QaraLabs/adalqarau/commit/1edbaaa6069b0f884170aadbfe0a5a8931379233))

## [1.12.1](https://github.com/QaraLabs/adalqarau/compare/backend-v1.12.0...backend-v1.12.1) (2026-02-11)


### Bug Fixes

* **backend:** let frontend control minPercentage default ([75d189d](https://github.com/QaraLabs/adalqarau/commit/75d189df2b6600ba83b99da87f1f3b9c99405f75))

## [1.12.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.11.0...backend-v1.12.0) (2026-02-11)


### Features

* **backend:** add percentage filtering for partnership graph ([ce7a4b8](https://github.com/QaraLabs/adalqarau/commit/ce7a4b8a7c6f104a4376dc7f3712cbb4cf6ca0f0))


### Bug Fixes

* **frontend:** prevent browser freeze on large company graphs ([1af0660](https://github.com/QaraLabs/adalqarau/commit/1af0660d027b10f9f887b3923982861c9d3e7bd7))

## [1.11.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.10.0...backend-v1.11.0) (2026-02-11)


### Features

* **backend:** add company relationship graph visualization API ([d77fbcc](https://github.com/QaraLabs/adalqarau/commit/d77fbcce6bf4c5fd7973f0ed0baaeb1c671772bb))

## [1.10.0](https://github.com/QaraLabs/adalqarau/compare/backend-v1.9.6...backend-v1.10.0) (2026-02-11)


### Features

* **backend:** generate company reports as DOCX using godocx ([83ba091](https://github.com/QaraLabs/adalqarau/commit/83ba091efb4e22d8415b9316fe7a73a727bf49b2))

## [1.9.6](https://github.com/QaraLabs/adalqarau/compare/backend-v1.9.5...backend-v1.9.6) (2026-02-11)


### Bug Fixes

* **backend:** include build type in release-please changelog config ([68cafd3](https://github.com/QaraLabs/adalqarau/commit/68cafd3403b162aae79addd0cb7a76e21396f2cc))

## [1.9.5](https://github.com/QaraLabs/adalqarau/compare/backend-v1.9.4...backend-v1.9.5) (2026-02-07)


### Miscellaneous Chores

* cleanup backend and add codeowners ([c30fad0](https://github.com/QaraLabs/adalqarau/commit/c30fad0a57e8028b8f2c9a67c3155f106e8ad8a1))
* consolidate monorepo and update backend stack ([27bd325](https://github.com/QaraLabs/adalqarau/commit/27bd325e3f96c209f8defdacd8217ae24c21afb1))

## [1.9.4](https://github.com/QaraLabs/adalqarau/compare/backend-v1.9.3...backend-v1.9.4) (2026-02-07)


### Miscellaneous Chores

* update docs ([63a57fc](https://github.com/QaraLabs/adalqarau/commit/63a57fc088c17fafaab05d5ddac99d6896c9ccf7))

## [1.9.3](https://github.com/QaraLabs/adalqarau/compare/backend-v1.9.2...backend-v1.9.3) (2026-02-07)


### Miscellaneous Chores

* update docker compose ([051c533](https://github.com/QaraLabs/adalqarau/commit/051c533dcaf3e6cb433b1c38c3e0015106800877))

## [1.9.2](https://github.com/QaraLabs/adalqarau/compare/backend-v1.9.1...backend-v1.9.2) (2026-02-07)


### Documentation

* update README to clarify project focus ([#6](https://github.com/QaraLabs/adalqarau/issues/6)) ([236d87c](https://github.com/QaraLabs/adalqarau/commit/236d87c7306e2c356488709868d1d27973d15e06))

## [1.9.1](https://github.com/QaraLabs/adalqarau/compare/backend-v1.9.0...backend-v1.9.1) (2026-02-07)


### Documentation

* change project title from 'DACA API' to 'DACA' ([627ae38](https://github.com/QaraLabs/adalqarau/commit/627ae387f4cf52c3e466c065dca4cc6f2b42ad32))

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
