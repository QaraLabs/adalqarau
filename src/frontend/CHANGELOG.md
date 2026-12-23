# Changelog

## [8.0.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v7.0.2...frontend-v8.0.0) (2026-12-23)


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

## [7.0.2](https://github.com/QaraLabs/adalqarau/compare/frontend-v7.0.1...frontend-v7.0.2) (2026-12-13)


### Performance Improvements

* cut redundant queries, parallelise fan-out reads and split heavy frontend chunks ([#3](https://github.com/QaraLabs/adalqarau/issues/3)) ([83b7a48](https://github.com/QaraLabs/adalqarau/commit/83b7a48b6a8323303f4025b5f9d05ff1ffa4a87a))


### Miscellaneous Chores

* prepare repository for publication ([ae153fc](https://github.com/QaraLabs/adalqarau/commit/ae153fc42e240db03f05c7108ac45702a11dd2bd))

## [7.0.1](https://github.com/QaraLabs/adalqarau/compare/frontend-v7.0.0...frontend-v7.0.1) (2026-11-21)


### Bug Fixes

* **backend:** show indicators 10 and 11 on the overview ([#594](https://github.com/QaraLabs/adalqarau/issues/594)) ([89b77e4](https://github.com/QaraLabs/adalqarau/commit/89b77e4e25c3dda89ea21917c16be7bb1805b2e2))
* **frontend:** accept a minimum signal count above 20 in the organizations list ([#592](https://github.com/QaraLabs/adalqarau/issues/592)) ([32ed1b2](https://github.com/QaraLabs/adalqarau/commit/32ed1b296eaf8008aa0ee8e69bce44b1387a4632))
* **frontend:** keep "insufficient data" out of narrow risk cells ([#593](https://github.com/QaraLabs/adalqarau/issues/593)) ([47be45d](https://github.com/QaraLabs/adalqarau/commit/47be45dea5e0c9953ae7721bc1859a4f385936c5))
* **frontend:** say "no match" for joint bidders without a collusion pattern ([#595](https://github.com/QaraLabs/adalqarau/issues/595)) ([508c7df](https://github.com/QaraLabs/adalqarau/commit/508c7df4e3ac1978791854850770fc5feda1bec1))
* say when a paid-without-act contract has several ENSTRU codes ([#597](https://github.com/QaraLabs/adalqarau/issues/597)) ([60c1feb](https://github.com/QaraLabs/adalqarau/commit/60c1feb48087218c84e9c928424c6485d27ba211))
* show evidence for every indicator in a company's signals ([#598](https://github.com/QaraLabs/adalqarau/issues/598)) ([b754373](https://github.com/QaraLabs/adalqarau/commit/b754373f1ae657952cd2ced4e72324c6e1a75f6d))

## [7.0.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.22.4...frontend-v7.0.0) (2026-11-05)


### ⚠ BREAKING CHANGES

* remove the anomalous prepayment indicator ([#582](https://github.com/QaraLabs/adalqarau/issues/582))

### Features

* **backend:** run background jobs and exports on River instead of a custom engine ([#577](https://github.com/QaraLabs/adalqarau/issues/577)) ([7a0463e](https://github.com/QaraLabs/adalqarau/commit/7a0463e0259bf012b76dd0ef9e834803e8b38633))
* remove the anomalous prepayment indicator ([#582](https://github.com/QaraLabs/adalqarau/issues/582)) ([97ee594](https://github.com/QaraLabs/adalqarau/commit/97ee594e73c2f75dd7ac9414545475ec0e128784))


### Miscellaneous Chores

* turn the repository into the research monorepo ([#580](https://github.com/QaraLabs/adalqarau/issues/580)) ([c781884](https://github.com/QaraLabs/adalqarau/commit/c781884d5190d560c8171b3ca5e2c7ff1ee3ea7f))

## [6.22.4](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.22.3...frontend-v6.22.4) (2026-11-03)


### Bug Fixes

* **frontend:** write numeric IDs in links without quotes and tidy the exports table ([#574](https://github.com/QaraLabs/adalqarau/issues/574)) ([f0be004](https://github.com/QaraLabs/adalqarau/commit/f0be004221f4c07c866410cb288a7d52b0e54700))

## [6.22.3](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.22.2...frontend-v6.22.3) (2026-11-02)


### Bug Fixes

* **backend:** make exports work end to end at production scale ([#572](https://github.com/QaraLabs/adalqarau/issues/572)) ([936b3d6](https://github.com/QaraLabs/adalqarau/commit/936b3d6c2b50b49de27ef1754f1ecac242e367c5))


### Code Refactoring

* **backend:** make apperror the only error type and localize errors in the frontend ([#562](https://github.com/QaraLabs/adalqarau/issues/562)) ([4632fcc](https://github.com/QaraLabs/adalqarau/commit/4632fcc60f59c7ec62f15753496e4d377832ce54))

## [6.22.2](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.22.1...frontend-v6.22.2) (2026-10-30)


### Bug Fixes

* **frontend:** calmer indicator pages and a steady overview ([fff8683](https://github.com/QaraLabs/adalqarau/commit/fff868336a3e79ea3459b504c4d7c07f18f64c00))

## [6.22.1](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.22.0...frontend-v6.22.1) (2026-10-30)


### Bug Fixes

* **frontend:** show the indicator record count under the table, not in the header ([8cd4291](https://github.com/QaraLabs/adalqarau/commit/8cd429183f125d12380ab87535d5b4ea2bc18f66))

## [6.22.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.21.2...frontend-v6.22.0) (2026-10-30)


### Features

* **backend:** add Argus, a ClickHouse service to take analytics load off Postgres ([#527](https://github.com/QaraLabs/adalqarau/issues/527)) ([949e27c](https://github.com/QaraLabs/adalqarau/commit/949e27c3cc52267cbc0c9fbb6d962cdf7a814927))
* **backend:** run background jobs on River with a nightly analysis pipeline ([#519](https://github.com/QaraLabs/adalqarau/issues/519)) ([f462b36](https://github.com/QaraLabs/adalqarau/commit/f462b36b6f97166a00f1b4ad690025122eb26ac4))
* **frontend:** tell indicators apart by number, with counts on the right ([#538](https://github.com/QaraLabs/adalqarau/issues/538)) ([4955078](https://github.com/QaraLabs/adalqarau/commit/4955078f849c8c0b7fc768c89b6d609ef2508b43))


### Miscellaneous Chores

* **deps:** patch high-severity vite, zod, and undici advisories ([#532](https://github.com/QaraLabs/adalqarau/issues/532)) ([2e1848d](https://github.com/QaraLabs/adalqarau/commit/2e1848d482db3d2febc3c1bfaa815eb0b62cedd5))

## [6.21.2](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.21.1...frontend-v6.21.2) (2026-10-12)


### Bug Fixes

* **frontend:** replace explanatory text with interface elements and trim descriptions ([#520](https://github.com/QaraLabs/adalqarau/issues/520)) ([c695891](https://github.com/QaraLabs/adalqarau/commit/c695891eda06009e3e05b67cbdec740f8d4c3691))
* **frontend:** use the page shell for every app page title and section heading ([#517](https://github.com/QaraLabs/adalqarau/issues/517)) ([2523ff7](https://github.com/QaraLabs/adalqarau/commit/2523ff7ccf9209ce2e0a4668cb203fc2c945d82b))

## [6.21.1](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.21.0...frontend-v6.21.1) (2026-10-12)


### Bug Fixes

* **frontend:** tidy organization dialog, use tab navigation, remove app footer ([#515](https://github.com/QaraLabs/adalqarau/issues/515)) ([827bbae](https://github.com/QaraLabs/adalqarau/commit/827bbae3a551b7499aa1f4badb1d0907a18249f2))

## [6.21.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.20.0...frontend-v6.21.0) (2026-10-12)


### Features

* **frontend:** add indicator trends with a year handle, rework landing FAQ, remove active tenders ([#513](https://github.com/QaraLabs/adalqarau/issues/513)) ([9fa8177](https://github.com/QaraLabs/adalqarau/commit/9fa8177d9df579a64ffd122955e9b444a9b76895))

## [6.20.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.19.0...frontend-v6.20.0) (2026-10-12)


### Features

* **frontend:** add reading container and open contracts and organizations in dialogs ([#511](https://github.com/QaraLabs/adalqarau/issues/511)) ([6a25af1](https://github.com/QaraLabs/adalqarau/commit/6a25af1434c5e4fc1dbc344d214cc275d50c94be))

## [6.19.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.18.0...frontend-v6.19.0) (2026-10-11)


### Features

* **frontend:** add design system and adopt shadcn styling ([#506](https://github.com/QaraLabs/adalqarau/issues/506)) ([21f1f04](https://github.com/QaraLabs/adalqarau/commit/21f1f0414d0cf71b91389912e2f627a207c053af))

## [6.18.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.17.4...frontend-v6.18.0) (2026-10-05)


### Features

* **frontend:** add organization pages and top navigation ([#500](https://github.com/QaraLabs/adalqarau/issues/500)) ([f0bc39d](https://github.com/QaraLabs/adalqarau/commit/f0bc39da4d135869b2112bdcf27c8793bfe90d6f))
* **frontend:** add overview home and declutter the review queue ([#499](https://github.com/QaraLabs/adalqarau/issues/499)) ([4b4350a](https://github.com/QaraLabs/adalqarau/commit/4b4350ab1afd946dbd8c6c2c07da822b585fba53))
* **frontend:** adopt viewfinder mark as the AdalQarau logo ([#496](https://github.com/QaraLabs/adalqarau/issues/496)) ([fe53594](https://github.com/QaraLabs/adalqarau/commit/fe53594a07e9f09e06a96c302e31676cbaf885fb))
* **frontend:** explain scores and compare regions with funnel limits ([#501](https://github.com/QaraLabs/adalqarau/issues/501)) ([10748a6](https://github.com/QaraLabs/adalqarau/commit/10748a6690b2c794640cc9d190f0ccfee249be76))
* **frontend:** make risk signals interpretable ([#498](https://github.com/QaraLabs/adalqarau/issues/498)) ([2921766](https://github.com/QaraLabs/adalqarau/commit/2921766861773350a6d360544cead4a6690ba7ef))
* **frontend:** redesign landing and sign-in in monochrome ([#497](https://github.com/QaraLabs/adalqarau/issues/497)) ([3a6995b](https://github.com/QaraLabs/adalqarau/commit/3a6995b40a4de071ceeea30a7161a44e7c1cf13f))


### Bug Fixes

* apply suspicious-contract date and status filters ([600f6f8](https://github.com/QaraLabs/adalqarau/commit/600f6f82c25959743d6baac9e55b734b3cc19fcf))
* **frontend:** describe contract update ordering ([bd03a9e](https://github.com/QaraLabs/adalqarau/commit/bd03a9e93444ab4a2b11a713bf354af59f23d14a))
* **frontend:** distinguish unavailable and versioned risk scores ([3cbb3eb](https://github.com/QaraLabs/adalqarau/commit/3cbb3ebd767bea17cf749009e6df21ce33d086ad))
* **frontend:** keep graph legend readable in light theme ([e88fb6b](https://github.com/QaraLabs/adalqarau/commit/e88fb6b4d7e2d9b09c3b99336b45f178ee5e1952))
* **frontend:** make admin operations actionable and accurate ([60cf09f](https://github.com/QaraLabs/adalqarau/commit/60cf09fb5c33533757dfec06e717f1c5bffd8c0f))
* **frontend:** omit protobuf defaults when repeating unload ([9e6f271](https://github.com/QaraLabs/adalqarau/commit/9e6f2719fc18f85fc403d43c0af7f02f362282e8))
* **frontend:** preserve unload filters when repeating ([1e34adb](https://github.com/QaraLabs/adalqarau/commit/1e34adb6d7cdded6dd9859bd5c9fadb1215f7d6e))
* **frontend:** serialize contract status query keys ([9f52bf9](https://github.com/QaraLabs/adalqarau/commit/9f52bf9c796bff58d02358571836ca66262c3a0d))


### Miscellaneous Chores

* **deps:** bump the frontend group across 1 directory with 23 updates ([746d3e9](https://github.com/QaraLabs/adalqarau/commit/746d3e980b350a303d31270a2b3baf4d1f06d919))
* **deps:** bump the frontend group in /src/frontend with 22 updates ([#489](https://github.com/QaraLabs/adalqarau/issues/489)) ([b9416dc](https://github.com/QaraLabs/adalqarau/commit/b9416dc04d2d85a134e2f1a30cf1d77afb4f40f3))
* **deps:** bump the frontend group in /src/frontend with 25 updates ([#482](https://github.com/QaraLabs/adalqarau/issues/482)) ([aed7da6](https://github.com/QaraLabs/adalqarau/commit/aed7da60a7c36635462075a76a2a168eb70409db))
* **deps:** bump the frontend group in /src/frontend with 5 updates ([#486](https://github.com/QaraLabs/adalqarau/issues/486)) ([5e252e7](https://github.com/QaraLabs/adalqarau/commit/5e252e7ed437a0e27175ddbc160945ea3a6a3b84))


### Code Refactoring

* simplify codebase and dependencies ([#490](https://github.com/QaraLabs/adalqarau/issues/490)) ([77c24b6](https://github.com/QaraLabs/adalqarau/commit/77c24b6456e42efb3dc0bd749688765424f65613))
* simplify development and backend infrastructure ([834c645](https://github.com/QaraLabs/adalqarau/commit/834c645aacd764819bb463a16b026a590ab57ff6))

## [6.17.4](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.17.3...frontend-v6.17.4) (2026-09-10)


### Miscellaneous Chores

* **deps:** bump the frontend group in /src/frontend with 13 updates ([#462](https://github.com/QaraLabs/adalqarau/issues/462)) ([661e688](https://github.com/QaraLabs/adalqarau/commit/661e688ad134a3b35fa7171b1aa65c79d741bd98))

## [6.17.3](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.17.2...frontend-v6.17.3) (2026-09-08)


### Bug Fixes

* **frontend:** serialize exact indicator IDs in query cache keys ([2a225d7](https://github.com/QaraLabs/adalqarau/commit/2a225d7eb3e00000cef2e7a2ca8c1c93b91200b5))

## [6.17.2](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.17.1...frontend-v6.17.2) (2026-09-08)


### Bug Fixes

* **frontend:** repair company indicator navigation and evidence dialogs ([a1a90ff](https://github.com/QaraLabs/adalqarau/commit/a1a90ffb92428288b41339964a3145ecfd0f8d1a))

## [6.17.1](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.17.0...frontend-v6.17.1) (2026-09-08)


### Bug Fixes

* **frontend:** bound company contract requests to visible results ([fa7e2a3](https://github.com/QaraLabs/adalqarau/commit/fa7e2a31d9925173b7ab652f47e6bf5dbf03aed3))

## [6.17.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.16.6...frontend-v6.17.0) (2026-09-07)


### Features

* **frontend:** default company search to all years and hide empty tender columns ([2c5a078](https://github.com/QaraLabs/adalqarau/commit/2c5a078631a2118c5e44ec3125d2e4a4d354cbe3))

## [6.16.6](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.16.5...frontend-v6.16.6) (2026-09-07)


### Bug Fixes

* **frontend:** validate year bounds using the request clock ([1eb9388](https://github.com/QaraLabs/adalqarau/commit/1eb9388375f4736f110b08cbedec10a16d1ca9ef))

## [6.16.5](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.16.4...frontend-v6.16.5) (2026-09-07)


### Bug Fixes

* **frontend:** display official procurement unit names instead of codes ([7c992a8](https://github.com/QaraLabs/adalqarau/commit/7c992a8452e1e3ca3a1132e7d95459f2419e23e4))

## [6.16.4](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.16.3...frontend-v6.16.4) (2026-09-07)


### Bug Fixes

* **frontend:** polish admin tender view and unify TRU labels ([a9a655e](https://github.com/QaraLabs/adalqarau/commit/a9a655e806eabdf8b17c95940aaaff289942b7fd))
* **frontend:** show missing tender customer values explicitly ([07ad618](https://github.com/QaraLabs/adalqarau/commit/07ad6187765e5160e2166333c7add1ee0bd19a0c))

## [6.16.3](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.16.2...frontend-v6.16.3) (2026-09-07)


### Bug Fixes

* **frontend:** show empty tenders only after successful requests ([225305d](https://github.com/QaraLabs/adalqarau/commit/225305d92bae63cc9b909f63eade5ab2d317ac50))

## [6.16.2](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.16.1...frontend-v6.16.2) (2026-09-06)


### Bug Fixes

* **frontend:** accept participant role assignments ([#440](https://github.com/QaraLabs/adalqarau/issues/440)) ([55b5497](https://github.com/QaraLabs/adalqarau/commit/55b54978add833068576ea4e5bfcf76e7d19210c))
* **frontend:** distinguish company query errors from empty results ([#450](https://github.com/QaraLabs/adalqarau/issues/450)) ([67a8673](https://github.com/QaraLabs/adalqarau/commit/67a8673ca30054208b0ca2434a8a8a0d0232b684))
* **frontend:** paginate admin export lists ([#452](https://github.com/QaraLabs/adalqarau/issues/452)) ([668db1f](https://github.com/QaraLabs/adalqarau/commit/668db1f4e062101c7d51c5c7abb98ff8f4f92a68))
* **frontend:** preserve company search filters on navigation ([#449](https://github.com/QaraLabs/adalqarau/issues/449)) ([51ed78a](https://github.com/QaraLabs/adalqarau/commit/51ed78a5a37900e21fc857d02276d02ba72ac86f))
* **frontend:** purge private caches on authorization changes ([#446](https://github.com/QaraLabs/adalqarau/issues/446)) ([24dd826](https://github.com/QaraLabs/adalqarau/commit/24dd826af2a9304db73eb2000f9abef31362fa25))

## [6.16.1](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.16.0...frontend-v6.16.1) (2026-09-04)


### Bug Fixes

* **frontend:** restore indicator list requests ([2060a10](https://github.com/QaraLabs/adalqarau/commit/2060a10284d6a0a6f35ef58ec63ca60a73791b67))

## [6.16.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.15.3...frontend-v6.16.0) (2026-09-04)


### Features

* **frontend:** expose tender and execution operations ([f23bcb4](https://github.com/QaraLabs/adalqarau/commit/f23bcb400da964bbe75331cf7f0f8ae785f08131))
* **frontend:** harden public application ([3f7869b](https://github.com/QaraLabs/adalqarau/commit/3f7869baa99cbcc0ae6f33db317bb6de127f5854))

## [6.15.3](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.15.2...frontend-v6.15.3) (2026-09-01)


### Miscellaneous Chores

* prepare repository for public release ([#431](https://github.com/QaraLabs/adalqarau/issues/431)) ([e4be003](https://github.com/QaraLabs/adalqarau/commit/e4be003a6df545b6ad576a4ed6a4ba54820d4c83))

## [6.15.2](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.15.1...frontend-v6.15.2) (2026-09-01)


### Bug Fixes

* **frontend:** use legacy goszakup links ([14823bf](https://github.com/QaraLabs/adalqarau/commit/14823bfae58578ef95f6e713acbcc1e2c61d6971))

## [6.15.1](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.15.0...frontend-v6.15.1) (2026-08-29)


### Bug Fixes

* **frontend:** fully apply locale changes ([2ee6beb](https://github.com/QaraLabs/adalqarau/commit/2ee6beba18e54dd772d33abd3c5050252dd917dc))

## [6.15.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.14.0...frontend-v6.15.0) (2026-08-26)


### Features

* update frontend ([7f2fa19](https://github.com/QaraLabs/adalqarau/commit/7f2fa19179d23409632075164d6c8c005360281a))


### Bug Fixes

* **frontend:** polish indicator tables and defaults ([34932e1](https://github.com/QaraLabs/adalqarau/commit/34932e101e8c51d4106359f0f95ae48fed364d8a))

## [6.14.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.13.1...frontend-v6.14.0) (2026-08-25)


### Features

* **frontend:** refresh product branding ([016e7c3](https://github.com/QaraLabs/adalqarau/commit/016e7c3670d0678e5d357ef7305be2be4b376b08))

## [6.13.1](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.13.0...frontend-v6.13.1) (2026-08-25)


### Bug Fixes

* **frontend:** remove duplicate indicator selector ([7a59535](https://github.com/QaraLabs/adalqarau/commit/7a5953534c8137324c89aae3d4b9def148f25b96))

## [6.13.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.12.0...frontend-v6.13.0) (2026-08-24)


### Features

* consolidate PostgreSQL indicator runtime ([#416](https://github.com/QaraLabs/adalqarau/issues/416)) ([3cbb0b8](https://github.com/QaraLabs/adalqarau/commit/3cbb0b89516445779f7a574fb265a9f936ee723f))

## [6.12.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.11.0...frontend-v6.12.0) (2026-08-23)


### Features

* migrate object storage to RustFS ([8bc4a69](https://github.com/QaraLabs/adalqarau/commit/8bc4a691aaee03cfbfba49387587c93adc8e2365))

## [6.11.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.10.0...frontend-v6.11.0) (2026-08-22)


### Features

* **frontend:** update landing page ([#405](https://github.com/QaraLabs/adalqarau/issues/405)) ([0ad7e4f](https://github.com/QaraLabs/adalqarau/commit/0ad7e4ffe099415656b8a9c5aa7158bcb6aa0105))


### Bug Fixes

* **frontend:** improve indicator access, tables, visualization, and help ([#406](https://github.com/QaraLabs/adalqarau/issues/406)) ([892c448](https://github.com/QaraLabs/adalqarau/commit/892c44884dba5fe3a932805c5014bb5419b3bad6))

## [6.10.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.9.2...frontend-v6.10.0) (2026-08-21)


### Features

* prepare source-available distribution ([c13b0bb](https://github.com/QaraLabs/adalqarau/commit/c13b0bb60253111ef46c341835f39090493cea97))

## [6.9.2](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.9.1...frontend-v6.9.2) (2026-08-20)


### Bug Fixes

* **indicators:** align export access and taxonomy ([2e94f37](https://github.com/QaraLabs/adalqarau/commit/2e94f37077433c0aed53f4c1356a1a1def113c98))

## [6.9.1](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.9.0...frontend-v6.9.1) (2026-08-20)


### Bug Fixes

* **frontend:** remove obsolete precision copy ([0d61cfa](https://github.com/QaraLabs/adalqarau/commit/0d61cfa4065fa787169590bf204ae7d3e7322b94))

## [6.9.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.8.3...frontend-v6.9.0) (2026-08-14)


### Features

* **frontend:** unify indicator dimensions ([#395](https://github.com/QaraLabs/adalqarau/issues/395)) ([2e0b378](https://github.com/QaraLabs/adalqarau/commit/2e0b37826d61225ae0405d1ccb6b6301aa230227))
* **frontend:** unify risk indicator navigation ([#389](https://github.com/QaraLabs/adalqarau/issues/389)) ([d092dfb](https://github.com/QaraLabs/adalqarau/commit/d092dfb239aee82171dd2d7e6dbb40c85f5a8b15))
* **protobuf:** expose indicator dimensions ([#390](https://github.com/QaraLabs/adalqarau/issues/390)) ([fc1697e](https://github.com/QaraLabs/adalqarau/commit/fc1697e4c1220d42a92806d8c7b037164eafea4b))


### Bug Fixes

* **indicators:** normalize roadmap signal tables ([#391](https://github.com/QaraLabs/adalqarau/issues/391)) ([b691ad4](https://github.com/QaraLabs/adalqarau/commit/b691ad4b54060dffb1fdfd60aeeca000a7f4f3dc))


### Documentation

* **frontend:** document indicator evidence ([#392](https://github.com/QaraLabs/adalqarau/issues/392)) ([d363277](https://github.com/QaraLabs/adalqarau/commit/d363277a69621e72b0fefc7fccfb00fdb650bcae))


### Tests

* **frontend:** cover indicator latency matrix ([#388](https://github.com/QaraLabs/adalqarau/issues/388)) ([a21f990](https://github.com/QaraLabs/adalqarau/commit/a21f99083bfadb05d34e04c56a980588327e6775))

## [6.8.3](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.8.2...frontend-v6.8.3) (2026-08-13)


### Tests

* **frontend:** verify roadmap indicator rows ([900d946](https://github.com/QaraLabs/adalqarau/commit/900d94628921e403cf6bc8cd5e078e9be5d36053))

## [6.8.2](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.8.1...frontend-v6.8.2) (2026-08-11)


### Bug Fixes

* **frontend:** preserve empty indicator selection ([ba8d086](https://github.com/QaraLabs/adalqarau/commit/ba8d0868e88d140af031bf158c71c97a63ecfbfc))

## [6.8.1](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.8.0...frontend-v6.8.1) (2026-08-11)


### Bug Fixes

* **frontend:** document roadmap indicators ([8dcdf69](https://github.com/QaraLabs/adalqarau/commit/8dcdf6986dccc955bdd683136ec9f4e8808f225e))

## [6.8.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.7.1...frontend-v6.8.0) (2026-08-11)


### Features

* **frontend:** expose roadmap indicators to admins ([06a85f2](https://github.com/QaraLabs/adalqarau/commit/06a85f215bdc654749674965908e08ac7180edc8))

## [6.7.1](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.7.0...frontend-v6.7.1) (2026-08-10)


### Bug Fixes

* **company-search:** include published indicator counts ([236b0cf](https://github.com/QaraLabs/adalqarau/commit/236b0cfee94e432ac5d8ab0489ce3134e9b67bf6))

## [6.7.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.6.0...frontend-v6.7.0) (2026-08-09)


### Features

* **frontend:** show roadmap corruption evidence ([ca1ae0a](https://github.com/QaraLabs/adalqarau/commit/ca1ae0a944483e9fa17f625af3524aa69765a048))
* **protobuf:** expose collusion evidence ([1797875](https://github.com/QaraLabs/adalqarau/commit/179787558ffe1e6a2e1c1aa13d69dd41356bc120))

## [6.6.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.5.9...frontend-v6.6.0) (2026-08-09)


### Features

* **frontend:** explain dumping growth risk factor ([bea8745](https://github.com/QaraLabs/adalqarau/commit/bea8745bdaa32d5f7b17c5e3b6e90bf4ed9ee1ca))


### Bug Fixes

* **frontend:** restore published indicator exports ([b5f81d1](https://github.com/QaraLabs/adalqarau/commit/b5f81d1366d039051cd82767b7afd80bb8191764))

## [6.5.9](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.5.8...frontend-v6.5.9) (2026-08-07)


### Bug Fixes

* **e2e:** make e2e-aq target hardcode remote host only ([219e4a5](https://github.com/QaraLabs/adalqarau/commit/219e4a575a8562e73c7524e38baf83eb2d536eec))
* **frontend:** show joint bidder contract counts ([bfe7933](https://github.com/QaraLabs/adalqarau/commit/bfe79335a9a770594d8552dfe21f17e0412c2a01))


### Documentation

* **e2e:** clarify suite vs latency command requirements ([8b8745b](https://github.com/QaraLabs/adalqarau/commit/8b8745ba5260f0274597bf3681a45485e5c79921))


### Miscellaneous Chores

* add reproducible e2e launcher variants ([1768b85](https://github.com/QaraLabs/adalqarau/commit/1768b85b88b7ba31608db274b58a87b897936557))
* fail fast when e2e minio cleanup alias missing ([d20f111](https://github.com/QaraLabs/adalqarau/commit/d20f1111858efff5349af6cfb93658deec4b02f7))

## [6.5.8](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.5.7...frontend-v6.5.8) (2026-08-03)


### Bug Fixes

* **frontend:** default remote mutations for local e2e harness ([569b76f](https://github.com/QaraLabs/adalqarau/commit/569b76fa3dab728e1c1e6f9195676a9fdcbaf04d))

## [6.5.7](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.5.6...frontend-v6.5.7) (2026-08-03)


### Bug Fixes

* restore indicator pages after filter regressions ([132584b](https://github.com/QaraLabs/adalqarau/commit/132584b69cbacb1c8d86a9c8ba9b85a2e86b57e2))

## [6.5.6](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.5.5...frontend-v6.5.6) (2026-08-03)


### Tests

* **frontend:** verify encoded filter parameters ([e6ea389](https://github.com/QaraLabs/adalqarau/commit/e6ea389e8c08b81a497174ec4bd89c43be133b70))

## [6.5.5](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.5.4...frontend-v6.5.5) (2026-08-03)


### Tests

* **frontend:** align production e2e assertions ([d7ebaa5](https://github.com/QaraLabs/adalqarau/commit/d7ebaa533848756b5dec6934aa753ca8d210d89c))

## [6.5.4](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.5.3...frontend-v6.5.4) (2026-08-03)


### Bug Fixes

* **frontend:** repair production e2e harness ([0b2effa](https://github.com/QaraLabs/adalqarau/commit/0b2effa3971dd6c86ae58893c42bcc710ca3da0f))

## [6.5.3](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.5.2...frontend-v6.5.3) (2026-08-03)


### Bug Fixes

* **frontend:** restore indicator states and risk details ([10a5308](https://github.com/QaraLabs/adalqarau/commit/10a5308d10ea39ea7c1cd676d88326dd7a78f231))

## [6.5.2](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.5.1...frontend-v6.5.2) (2026-08-02)


### Bug Fixes

* **backend:** fix errors with indicators ([567bc0c](https://github.com/QaraLabs/adalqarau/commit/567bc0c4cef97902102a17bb9cd116a3828e1d04))

## [6.5.1](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.5.0...frontend-v6.5.1) (2026-08-02)


### Bug Fixes

* **frontend:** align read-only analytics contracts ([5937fee](https://github.com/QaraLabs/adalqarau/commit/5937fee0aaf1ef12a6fb8533d8e9a7d0eca9f762))

## [6.5.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.4.0...frontend-v6.5.0) (2026-08-01)


### Features

* **frontend:** add unified read-only analytics filters ([a3fcdb5](https://github.com/QaraLabs/adalqarau/commit/a3fcdb581f77550dfa5af813230d43be301424d1))

## [6.4.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.3.0...frontend-v6.4.0) (2026-08-01)


### Features

* update login page ([c2c903c](https://github.com/QaraLabs/adalqarau/commit/c2c903c24d838d9b097889e8d86e12fcfdb10016))

## [6.3.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.2.0...frontend-v6.3.0) (2026-08-01)


### Features

* update auth ([22a0dbd](https://github.com/QaraLabs/adalqarau/commit/22a0dbd8f737012557d5dd8a17631947c5b74005))

## [6.2.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.1.0...frontend-v6.2.0) (2026-07-31)


### Features

* update auth setup ([afb12aa](https://github.com/QaraLabs/adalqarau/commit/afb12aa15a6d284591f30bce462a809b396d07ef))

## [6.1.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.0.0...frontend-v6.1.0) (2026-07-31)


### Features

* publish three risk indicators ([fea5e1e](https://github.com/QaraLabs/adalqarau/commit/fea5e1ee7797523faf19b2a3cae413dcf72c4b9a))

## [6.0.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.39.2...frontend-v6.0.0) (2026-07-26)


### ⚠ BREAKING CHANGES

* **protobuf:** RiskIndicatorsService no longer exposes the retired pre-payment multiplier RPCs or their dedicated request and response messages.

### Features

* **protobuf:** remove retired pre-payment RPCs ([82bf3df](https://github.com/QaraLabs/adalqarau/commit/82bf3df6768e5ab2df2fd6e5a4254604cedb4175))


### Miscellaneous Chores

* **frontend:** remove obsolete scaffold readme ([5da7e20](https://github.com/QaraLabs/adalqarau/commit/5da7e20f74283f4a523ea1e1f09b4c204be6972f))

## [5.39.2](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.39.1...frontend-v5.39.2) (2026-07-23)


### Performance Improvements

* **backend:** bound PostgreSQL workloads and deployment risk ([#333](https://github.com/QaraLabs/adalqarau/issues/333)) ([947bb1b](https://github.com/QaraLabs/adalqarau/commit/947bb1bcabfad620aa3e63cc250fc77893f9042c))
* bound interactive analysis latency ([#330](https://github.com/QaraLabs/adalqarau/issues/330)) ([5334a4b](https://github.com/QaraLabs/adalqarau/commit/5334a4b8afd420a40b4700ad89d917a87dbcd812))

## [5.39.1](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.39.0...frontend-v5.39.1) (2026-07-16)


### Bug Fixes

* **visualization:** restore protected yearly series ([#325](https://github.com/QaraLabs/adalqarau/issues/325)) ([b8a3fa3](https://github.com/QaraLabs/adalqarau/commit/b8a3fa32541959ec700be1b5275191ea15bf5945))


### Performance Improvements

* **api:** enforce latency SLO guardrails ([#329](https://github.com/QaraLabs/adalqarau/issues/329)) ([def16e6](https://github.com/QaraLabs/adalqarau/commit/def16e66627050078c57d2b876feec2534227226))

## [5.39.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.38.0...frontend-v5.39.0) (2026-07-16)


### Features

* **e2e:** add isolated password-auth test harness ([#322](https://github.com/QaraLabs/adalqarau/issues/322)) ([6ab3ed8](https://github.com/QaraLabs/adalqarau/commit/6ab3ed85fb47d6244d780af4fafaaa000c1da7d4))

## [5.38.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.37.1...frontend-v5.38.0) (2026-07-16)


### Features

* **visualization:** secure admin-only indicators across analytics ([#319](https://github.com/QaraLabs/adalqarau/issues/319)) ([cc06049](https://github.com/QaraLabs/adalqarau/commit/cc06049e7369c5b9d67ee9b29c56cde05081f434))

## [5.37.1](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.37.0...frontend-v5.37.1) (2026-07-15)


### Bug Fixes

* **backend:** pass E2E marker configuration ([9629ad6](https://github.com/QaraLabs/adalqarau/commit/9629ad6597520a1acb5b40c866120fec1fac576e))


### Miscellaneous Chores

* **frontend:** restore 5.37.0 release metadata ([6e56bc3](https://github.com/QaraLabs/adalqarau/commit/6e56bc38b5c7a4fa625caa4f646237a4b8c1bdf7))

## [5.37.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.36.1...frontend-v5.37.0) (2026-07-15)


### Features

* **frontend:** make live E2E rollback-safe ([d2f5dc3](https://github.com/QaraLabs/adalqarau/commit/d2f5dc30dc8a65914ebd6a6ab4e90be76777dfc4))


### Bug Fixes

* **frontend:** isolate SSR query clients ([18e8354](https://github.com/QaraLabs/adalqarau/commit/18e8354d9611bb041c3fec32edf1107914240069))


### Documentation

* align architecture and test conventions ([fee40c6](https://github.com/QaraLabs/adalqarau/commit/fee40c6d08b1ed0a5ba01aa7aaa10524af96cc6e))


### Miscellaneous Chores

* **build:** stop tracking generated and Nix files ([f4386fc](https://github.com/QaraLabs/adalqarau/commit/f4386fca8593a550a3b11e6e752aadf7cb4a8c04))


### Code Refactoring

* **backend:** keep cron composition in bootstrap ([e8814e1](https://github.com/QaraLabs/adalqarau/commit/e8814e1fa09e535ba4367d0222dc0b5f9852d41c))
* **frontend:** decompose company search route ([a8f93e2](https://github.com/QaraLabs/adalqarau/commit/a8f93e2cafa8c576b18507aa821c2b7d117f7a4d))
* **frontend:** decompose remaining indicator routes ([82b201e](https://github.com/QaraLabs/adalqarau/commit/82b201e84514292d62ee9ed7c2f11e1e83778441))
* **frontend:** decompose suspicious contracts route ([3136048](https://github.com/QaraLabs/adalqarau/commit/3136048c744fbb3e1a8a10b884202f1896cd7e4b))
* **frontend:** exclude route support modules ([b0a4ee5](https://github.com/QaraLabs/adalqarau/commit/b0a4ee5b412ca5ea4892b1ef3e042552eec4c46c))
* **frontend:** isolate admin tab orchestration ([6c5d998](https://github.com/QaraLabs/adalqarau/commit/6c5d998167503e020ac1ce7fd1f202f90e51e7fb))
* **frontend:** split landing visualization models ([78bb62b](https://github.com/QaraLabs/adalqarau/commit/78bb62b28d31a9e8d3173ea2038ad032dc6363d0))
* **frontend:** split large analyst route models ([3e4ef5a](https://github.com/QaraLabs/adalqarau/commit/3e4ef5a0e944fa205e855d78e2b0052b1691e119))
* **frontend:** split visualization dashboard tabs ([3d06ffe](https://github.com/QaraLabs/adalqarau/commit/3d06ffe0e0f052b2f3337db0281d251f75ab4af2))


### Tests

* tighten service and API probe contracts ([859adf9](https://github.com/QaraLabs/adalqarau/commit/859adf94ddaa3fe40f5d75e2b8d544b6de9334ff))


### Continuous Integration

* enforce generation and full test gates ([2605214](https://github.com/QaraLabs/adalqarau/commit/26052149d32cfad5da4aaf74bb6073904c14a3d9))

## [5.36.1](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.36.0...frontend-v5.36.1) (2026-07-14)


### Performance Improvements

* **risk-indicators:** bound comparison query work ([2188e20](https://github.com/QaraLabs/adalqarau/commit/2188e205337acf9b04db44bad3497faceedb7369))

## [5.36.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.35.2...frontend-v5.36.0) (2026-07-14)


### Features

* **risk-indicators:** make admin signals explainable ([a4b960e](https://github.com/QaraLabs/adalqarau/commit/a4b960eaf0766db81eadec90a1db640614a99de2))

## [5.35.2](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.35.1...frontend-v5.35.2) (2026-07-14)


### Bug Fixes

* restore admin indicator sorting and local e2e ([#304](https://github.com/QaraLabs/adalqarau/issues/304)) ([a842477](https://github.com/QaraLabs/adalqarau/commit/a8424770a0465ffcca48bb418614a47e1af31756))

## [5.35.1](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.35.0...frontend-v5.35.1) (2026-07-13)


### Bug Fixes

* harden admin-only risk indicators ([#301](https://github.com/QaraLabs/adalqarau/issues/301)) ([be585fe](https://github.com/QaraLabs/adalqarau/commit/be585fef74bbdaa2e02e37d83969c618c2f4a4a8))

## [5.35.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.34.0...frontend-v5.35.0) (2026-07-09)


### Features

* add admin-gated risk indicators ([6308700](https://github.com/QaraLabs/adalqarau/commit/6308700fcc79621d09bd11a380e59b381237b8dc))

## [5.34.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.33.0...frontend-v5.34.0) (2026-07-02)


### Features

* update frontend ([e99ab90](https://github.com/QaraLabs/adalqarau/commit/e99ab902a13d77abcda24ab5136efcebf77432bd))

## [5.33.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.32.0...frontend-v5.33.0) (2026-07-02)


### Features

* update frontend ([05098b2](https://github.com/QaraLabs/adalqarau/commit/05098b2b193991e26328f77507e1952d730bd1fc))

## [5.32.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.31.6...frontend-v5.32.0) (2026-07-02)


### Features

* update landing page ([612e11d](https://github.com/QaraLabs/adalqarau/commit/612e11dc0ee93ff13ab9fff5402f6b1b2be61b16))

## [5.31.6](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.31.5...frontend-v5.31.6) (2026-07-01)


### Bug Fixes

* **frontend:** gate extreme anomalous price filter ([1287921](https://github.com/QaraLabs/adalqarau/commit/1287921f157e60bceb5798d8ec5748d4609867e5))

## [5.31.5](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.31.4...frontend-v5.31.5) (2026-06-30)


### Bug Fixes

* **frontend:** hide joint bidders from public region chart ([356fce5](https://github.com/QaraLabs/adalqarau/commit/356fce52929e66e4e6cf258a878cf6704ec4b6ff))

## [5.31.4](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.31.3...frontend-v5.31.4) (2026-06-30)


### Bug Fixes

* **frontend:** clarify regional indicator chart ([2336c4c](https://github.com/QaraLabs/adalqarau/commit/2336c4cdc9d6d7998887d5bc57cbb15186e7dbee))

## [5.31.3](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.31.2...frontend-v5.31.3) (2026-06-30)


### Bug Fixes

* **frontend:** remove misleading public analytics panels ([092a849](https://github.com/QaraLabs/adalqarau/commit/092a8499164d8cd0bcca9f1b9fe8464b1077f94f))

## [5.31.2](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.31.1...frontend-v5.31.2) (2026-06-30)


### Bug Fixes

* **frontend:** hide misleading analytics charts ([1f67033](https://github.com/QaraLabs/adalqarau/commit/1f67033178d8a11cce4d4022c694ab8cfa2f12da))

## [5.31.1](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.31.0...frontend-v5.31.1) (2026-06-30)


### Bug Fixes

* **frontend:** avoid empty visualization defaults ([6414edb](https://github.com/QaraLabs/adalqarau/commit/6414edb380387dbd02591511680207466ef2fe13))

## [5.31.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.30.0...frontend-v5.31.0) (2026-06-30)


### Features

* **frontend:** add anomalous price threshold control ([3ce5122](https://github.com/QaraLabs/adalqarau/commit/3ce5122404b34ff6014461faa5031252d358fddb))

## [5.30.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.29.0...frontend-v5.30.0) (2026-06-29)


### Features

* **frontend:** expand help methodology ([35d008c](https://github.com/QaraLabs/adalqarau/commit/35d008cf7780fa7dceda201daa2f237eda5d1c79))

## [5.29.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.28.0...frontend-v5.29.0) (2026-06-29)


### Features

* **frontend:** explain extreme anomalous prices ([06d8d8b](https://github.com/QaraLabs/adalqarau/commit/06d8d8b7668be5f89d29cd2bf95b7b6153822654))

## [5.28.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.27.5...frontend-v5.28.0) (2026-06-29)


### Features

* **backend:** remove realtime indicator recompute ([3acafba](https://github.com/QaraLabs/adalqarau/commit/3acafba3e0631a9f574e62bf4d73150a8e1ca2d8))

## [5.27.5](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.27.4...frontend-v5.27.5) (2026-06-27)


### Bug Fixes

* **frontend:** show anomalous price comparison modal ([2a0e272](https://github.com/QaraLabs/adalqarau/commit/2a0e272b364b04c59c59d9d6936a45b5227e4447))

## [5.27.4](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.27.3...frontend-v5.27.4) (2026-06-27)


### Bug Fixes

* **frontend:** show company indicators by selected year ([09ca2d7](https://github.com/QaraLabs/adalqarau/commit/09ca2d75c4c01661ed6c00aed6ab9535cd653773))

## [5.27.3](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.27.2...frontend-v5.27.3) (2026-06-26)


### Bug Fixes

* **frontend:** show realtime indicator data ([5451866](https://github.com/QaraLabs/adalqarau/commit/54518666c4484641111ed5d6d58b5be74a1db9af))

## [5.27.2](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.27.1...frontend-v5.27.2) (2026-06-26)


### Bug Fixes

* **frontend:** improve export report flow ([36e3a53](https://github.com/QaraLabs/adalqarau/commit/36e3a5305633b147d1c17f1f9b9356b708dada25))
* **frontend:** restrict viewer indicator queues ([32357b0](https://github.com/QaraLabs/adalqarau/commit/32357b0f3c0deea87121b14853be3241f47f8ae0))

## [5.27.1](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.27.0...frontend-v5.27.1) (2026-06-24)


### Bug Fixes

* **auth:** issue Authula session cookie after OAuth ([3dc407e](https://github.com/QaraLabs/adalqarau/commit/3dc407edd43aa532a1facefb9b0651bcf2f77a36))

## [5.27.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.26.10...frontend-v5.27.0) (2026-06-24)


### Features

* **auth:** make Authula sessions authoritative ([d486366](https://github.com/QaraLabs/adalqarau/commit/d486366a69e4a10b8ae804cc2ee8a1b5b1aee63a))

## [5.26.10](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.26.9...frontend-v5.26.10) (2026-06-24)


### Bug Fixes

* **frontend:** simplify auth session handling ([af9de19](https://github.com/QaraLabs/adalqarau/commit/af9de19c19713e5966d6db73a68562e89687deec))

## [5.26.9](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.26.8...frontend-v5.26.9) (2026-06-24)


### Bug Fixes

* **frontend:** update e2e coverage for oauth-only auth ([04d650c](https://github.com/QaraLabs/adalqarau/commit/04d650c40ee0d998b17c159814b96eba4b5bccd9))

## [5.26.8](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.26.7...frontend-v5.26.8) (2026-06-24)


### Bug Fixes

* **frontend:** allow clearing account regions ([e989c2b](https://github.com/QaraLabs/adalqarau/commit/e989c2b34ef0bf7e3b08f0a0fe0b41876e0b1f15))

## [5.26.7](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.26.6...frontend-v5.26.7) (2026-06-24)


### Bug Fixes

* **auth:** restore google viewer onboarding ([e59583b](https://github.com/QaraLabs/adalqarau/commit/e59583b49dbd202607adf455ec7cc0b2c8ea7374))

## [5.26.6](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.26.5...frontend-v5.26.6) (2026-06-24)


### Bug Fixes

* **frontend:** use worker-safe connect fetch ([892cbb0](https://github.com/QaraLabs/adalqarau/commit/892cbb0be16f763983c56c05c1d1c3fe9220e73a))

## [5.26.5](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.26.4...frontend-v5.26.5) (2026-06-24)


### Bug Fixes

* **frontend:** serialize public market stats for workers ([2bd3680](https://github.com/QaraLabs/adalqarau/commit/2bd3680481807d66d0ae98881e0fe7ce0125b824))

## [5.26.4](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.26.3...frontend-v5.26.4) (2026-06-24)


### Bug Fixes

* **frontend:** use worker-safe connect transport ([f75d31c](https://github.com/QaraLabs/adalqarau/commit/f75d31cf3dc9ba94c0385339e0486f8a15bb5172))

## [5.26.3](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.26.2...frontend-v5.26.3) (2026-06-24)


### Bug Fixes

* **frontend:** align auth session guard with query cache ([9380fa3](https://github.com/QaraLabs/adalqarau/commit/9380fa3b823722073dbb314e273c2ec7206c51e7))

## [5.26.2](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.26.1...frontend-v5.26.2) (2026-06-24)


### Bug Fixes

* **auth:** support google-only viewer accounts ([ff03e09](https://github.com/QaraLabs/adalqarau/commit/ff03e09722da67dc907c8e9afbed148ec0bdd6a8))

## [5.26.1](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.26.0...frontend-v5.26.1) (2026-06-23)


### Bug Fixes

* update frontend url ([ed1b9b6](https://github.com/QaraLabs/adalqarau/commit/ed1b9b67b43184891b702fdad524f6a06d906c93))

## [5.26.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.25.1...frontend-v5.26.0) (2026-06-23)


### Features

* **auth:** add Authula Google OAuth and server-side API session bridge ([0fee17b](https://github.com/QaraLabs/adalqarau/commit/0fee17b5c4b9df062fd5855b9f4b3ca8cabbb4ad))

## [5.25.1](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.25.0...frontend-v5.25.1) (2026-06-23)


### Bug Fixes

* **frontend:** use live public landing metrics ([e452e45](https://github.com/QaraLabs/adalqarau/commit/e452e455a09dde5b08231c90fdfbfbd7b3816911))

## [5.25.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.24.0...frontend-v5.25.0) (2026-06-23)


### Features

* add scrollspy on landing page ([5cac5dc](https://github.com/QaraLabs/adalqarau/commit/5cac5dc324cd8234cb22f241e485f0a53430c561))
* change locale without page reload ([04ad56b](https://github.com/QaraLabs/adalqarau/commit/04ad56b12b5cd617ed732b33ac253a6cdb9cee98))
* **frontend:** add help video lessons ([58f7e23](https://github.com/QaraLabs/adalqarau/commit/58f7e237d9f17a3d4c1bc4554407ec13db7c1426))
* **frontend:** expand public analytics period ([7a2b8a2](https://github.com/QaraLabs/adalqarau/commit/7a2b8a2ddc20937095c79ccf2fc8612b10722cd8))
* generate frontend grpc stubs ([ce34c14](https://github.com/QaraLabs/adalqarau/commit/ce34c14bbbf91c4d158110b3bf1e3440afd62a42))
* update dashboard ([2d316b7](https://github.com/QaraLabs/adalqarau/commit/2d316b728cdc272cae9f2cd712feb7ce6406d7e0))
* update frontend ([87fdd54](https://github.com/QaraLabs/adalqarau/commit/87fdd542ab3a403fe09dee298755261a7e79f929))
* update frontend ([9ee617c](https://github.com/QaraLabs/adalqarau/commit/9ee617cd7fd3d868288bc6720a80ed012e86c986))
* update i18n ([836ee4d](https://github.com/QaraLabs/adalqarau/commit/836ee4dffe1294eb8e6b6df21dc9e8aface9c51e))
* update landing ([3dd6589](https://github.com/QaraLabs/adalqarau/commit/3dd65897a3e570998f0b3cba04fa7e79be3b20c2))
* update landing and i18n ([38557c6](https://github.com/QaraLabs/adalqarau/commit/38557c6de4e9af1d114c4a264944f44fab8924fb))
* update landing page ([3aec772](https://github.com/QaraLabs/adalqarau/commit/3aec77269733b6e9d74b118d523f625f5444d2c2))
* update landing page ([41267a7](https://github.com/QaraLabs/adalqarau/commit/41267a7cbf4ac5572259ff44ef9a7c70156a04a4))
* update landings ([298b226](https://github.com/QaraLabs/adalqarau/commit/298b2266262cd73d116570604ac7dd1f0bf97271))
* update pages ([84768bd](https://github.com/QaraLabs/adalqarau/commit/84768bd2adff2d4fc15a29b6aa7793e28a72b474))
* update primitives ([777fac7](https://github.com/QaraLabs/adalqarau/commit/777fac7480ba0d39627e0c1f2fdb43582229293d))
* update susp contracts page ([94e8260](https://github.com/QaraLabs/adalqarau/commit/94e82608c80f4dae7166d0fa3d5aa735ad52bba7))
* update ui ([c9947fd](https://github.com/QaraLabs/adalqarau/commit/c9947fd6821dec256570c3cdbdc9a3d5693d0b08))
* use paraglide for i18n and configure ssr properly ([34790b5](https://github.com/QaraLabs/adalqarau/commit/34790b5e77f547ea5e20ab6b214ba632c93a7065))
* write unit tests for frontend ([40211ee](https://github.com/QaraLabs/adalqarau/commit/40211ee11bd09ccbf5d5e1ae6cf16a223b262d54))


### Bug Fixes

* **frontend:** localize public analytics api labels ([f22295e](https://github.com/QaraLabs/adalqarau/commit/f22295e6f3bec336f9c201bcfb2a845cf6c39173))
* remove useless comments ([58133ff](https://github.com/QaraLabs/adalqarau/commit/58133ff74dac4b31c2efbb712fb44f799e3f5d1d))
* update unloads page ([f1b5099](https://github.com/QaraLabs/adalqarau/commit/f1b5099f10d2af43c4f516e51ffc1bc569fe09f1))


### Documentation

* improve agent instructions ([c2cce7a](https://github.com/QaraLabs/adalqarau/commit/c2cce7a6b6467212465290f4cca6dc2c8f5ecb08))


### Miscellaneous Chores

* allow some build scripts ([6dbbc27](https://github.com/QaraLabs/adalqarau/commit/6dbbc279550aa8e51928dfc2dc714c94890a8e71))
* bump pnpm and node versions ([258999b](https://github.com/QaraLabs/adalqarau/commit/258999bfa81e36725fa929c8a440318746e1110e))
* install agent skills ([5680d66](https://github.com/QaraLabs/adalqarau/commit/5680d6628b7ce2e14082002dc93ea57006af2286))
* install agent skills ([a78d977](https://github.com/QaraLabs/adalqarau/commit/a78d977a2ae7756588b016b34da5d0977452dcfc))
* remove legacy agent artifacts ([d178eed](https://github.com/QaraLabs/adalqarau/commit/d178eedeb4702d83504f4a73e9e665f2e6d6dc60))
* **trunk:** release  frontend (deploy-as: release-5.12.0) ([#154](https://github.com/QaraLabs/adalqarau/issues/154)) ([1ca46ba](https://github.com/QaraLabs/adalqarau/commit/1ca46ba88498a44dd04e2f41ff89a527cb3f2bfd))
* **trunk:** release  frontend (deploy-as: release-5.12.1) ([#155](https://github.com/QaraLabs/adalqarau/issues/155)) ([d85c469](https://github.com/QaraLabs/adalqarau/commit/d85c4694db81ba3352567ac5cd7b28eaf1b53a1e))
* **trunk:** release  frontend (deploy-as: release-5.13.0) ([#158](https://github.com/QaraLabs/adalqarau/issues/158)) ([3dada65](https://github.com/QaraLabs/adalqarau/commit/3dada650a3668e9a7183e80464bb281293ee9d8d))
* **trunk:** release  frontend (deploy-as: release-5.14.0) ([#159](https://github.com/QaraLabs/adalqarau/issues/159)) ([93cda97](https://github.com/QaraLabs/adalqarau/commit/93cda97ee1aba5724773ddfdb4e1c0327ba5549c))
* **trunk:** release  frontend (deploy-as: release-5.15.0) ([#160](https://github.com/QaraLabs/adalqarau/issues/160)) ([b59526b](https://github.com/QaraLabs/adalqarau/commit/b59526be3d0da763f97331c1707c81e16c666015))
* **trunk:** release  frontend (deploy-as: release-5.16.0) ([#161](https://github.com/QaraLabs/adalqarau/issues/161)) ([6e64238](https://github.com/QaraLabs/adalqarau/commit/6e642382f5455750d1463c3e26767581919797d2))
* **trunk:** release  frontend (deploy-as: release-5.16.1) ([#162](https://github.com/QaraLabs/adalqarau/issues/162)) ([63dd05f](https://github.com/QaraLabs/adalqarau/commit/63dd05f2a97582655d2c0afe641256ea8a8e011a))
* **trunk:** release  frontend (deploy-as: release-5.17.0) ([#164](https://github.com/QaraLabs/adalqarau/issues/164)) ([af43e35](https://github.com/QaraLabs/adalqarau/commit/af43e3561f77d0e4068f5bce5bea787327eac730))
* **trunk:** release  frontend (deploy-as: release-5.18.0) ([#167](https://github.com/QaraLabs/adalqarau/issues/167)) ([547508f](https://github.com/QaraLabs/adalqarau/commit/547508f8a7d003a72f33bd58059467b76ce4e43b))
* **trunk:** release  frontend (deploy-as: release-5.19.0) ([#168](https://github.com/QaraLabs/adalqarau/issues/168)) ([e6a557a](https://github.com/QaraLabs/adalqarau/commit/e6a557a96497e530cdb75ed1821d580cb2bfb5e3))
* **trunk:** release  frontend (deploy-as: release-5.19.1) ([#169](https://github.com/QaraLabs/adalqarau/issues/169)) ([52d8b8b](https://github.com/QaraLabs/adalqarau/commit/52d8b8bdd4a28e3dec940cb438ca08ea14c57014))
* **trunk:** release  frontend (deploy-as: release-5.20.0) ([#170](https://github.com/QaraLabs/adalqarau/issues/170)) ([88cb468](https://github.com/QaraLabs/adalqarau/commit/88cb468774c5ba31310def0466c419264e8b6e11))
* **trunk:** release  frontend (deploy-as: release-5.21.0) ([#171](https://github.com/QaraLabs/adalqarau/issues/171)) ([6a139a5](https://github.com/QaraLabs/adalqarau/commit/6a139a533860daceb0faa1fd0025cbd851e96f48))
* **trunk:** release  frontend (deploy-as: release-5.22.0) ([#175](https://github.com/QaraLabs/adalqarau/issues/175)) ([810669f](https://github.com/QaraLabs/adalqarau/commit/810669f3cde987fd71f2559ded6098ba901f7994))
* **trunk:** release  frontend (deploy-as: release-5.23.0) ([#176](https://github.com/QaraLabs/adalqarau/issues/176)) ([e0ae687](https://github.com/QaraLabs/adalqarau/commit/e0ae687c6baf30aab8a5c11e50875a1e658838e7))
* **trunk:** release  frontend (deploy-as: release-5.24.0) ([#215](https://github.com/QaraLabs/adalqarau/issues/215)) ([bf44354](https://github.com/QaraLabs/adalqarau/commit/bf44354e53bf99dc299aa9b76c819fca219e7b8a))


### Code Refactoring

* clean up frontend smells ([96f9ed9](https://github.com/QaraLabs/adalqarau/commit/96f9ed9995aed011f39196cff00ca64703c7cd14))
* **frontend:** improve i18n and shadcn composition ([ae39797](https://github.com/QaraLabs/adalqarau/commit/ae39797901fb76e1a2218317d4d4a3327ac2ccd5))
* update components composition ([76518a9](https://github.com/QaraLabs/adalqarau/commit/76518a929d541a13ba1bdaa797f767b4266660f4))


### Build System

* **frontend:** generate artifacts during checks ([df9fa24](https://github.com/QaraLabs/adalqarau/commit/df9fa24406cf948df3c845d9aa4563f100a75ddd))
* **frontend:** generate paraglide before checks ([16d88bb](https://github.com/QaraLabs/adalqarau/commit/16d88bb08186b43046334ef9655937cd70a3b26f))

## [5.24.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.23.0...frontend-v5.24.0) (2026-06-23)


### Features

* **frontend:** expand public analytics period ([7a2b8a2](https://github.com/QaraLabs/adalqarau/commit/7a2b8a2ddc20937095c79ccf2fc8612b10722cd8))

## [5.23.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.22.0...frontend-v5.23.0) (2026-06-11)


### Features

* update landings ([298b226](https://github.com/QaraLabs/adalqarau/commit/298b2266262cd73d116570604ac7dd1f0bf97271))


### Code Refactoring

* **frontend:** improve i18n and shadcn composition ([ae39797](https://github.com/QaraLabs/adalqarau/commit/ae39797901fb76e1a2218317d4d4a3327ac2ccd5))

## [5.22.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.21.0...frontend-v5.22.0) (2026-06-10)


### Features

* add scrollspy on landing page ([5cac5dc](https://github.com/QaraLabs/adalqarau/commit/5cac5dc324cd8234cb22f241e485f0a53430c561))

## [5.21.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.20.0...frontend-v5.21.0) (2026-06-10)


### Features

* update landing ([3dd6589](https://github.com/QaraLabs/adalqarau/commit/3dd65897a3e570998f0b3cba04fa7e79be3b20c2))

## [5.20.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.19.1...frontend-v5.20.0) (2026-06-09)


### Features

* update landing page ([3aec772](https://github.com/QaraLabs/adalqarau/commit/3aec77269733b6e9d74b118d523f625f5444d2c2))

## [5.19.1](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.19.0...frontend-v5.19.1) (2026-06-08)


### Bug Fixes

* update unloads page ([f1b5099](https://github.com/QaraLabs/adalqarau/commit/f1b5099f10d2af43c4f516e51ffc1bc569fe09f1))

## [5.19.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.18.0...frontend-v5.19.0) (2026-06-08)


### Features

* update pages ([84768bd](https://github.com/QaraLabs/adalqarau/commit/84768bd2adff2d4fc15a29b6aa7793e28a72b474))
* update susp contracts page ([94e8260](https://github.com/QaraLabs/adalqarau/commit/94e82608c80f4dae7166d0fa3d5aa735ad52bba7))


### Bug Fixes

* remove useless comments ([58133ff](https://github.com/QaraLabs/adalqarau/commit/58133ff74dac4b31c2efbb712fb44f799e3f5d1d))

## [5.18.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.17.0...frontend-v5.18.0) (2026-06-08)


### Features

* generate frontend grpc stubs ([ce34c14](https://github.com/QaraLabs/adalqarau/commit/ce34c14bbbf91c4d158110b3bf1e3440afd62a42))

## [5.17.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.16.1...frontend-v5.17.0) (2026-06-08)


### Features

* update dashboard ([2d316b7](https://github.com/QaraLabs/adalqarau/commit/2d316b728cdc272cae9f2cd712feb7ce6406d7e0))
* update frontend ([87fdd54](https://github.com/QaraLabs/adalqarau/commit/87fdd542ab3a403fe09dee298755261a7e79f929))
* update ui ([c9947fd](https://github.com/QaraLabs/adalqarau/commit/c9947fd6821dec256570c3cdbdc9a3d5693d0b08))


### Documentation

* improve agent instructions ([c2cce7a](https://github.com/QaraLabs/adalqarau/commit/c2cce7a6b6467212465290f4cca6dc2c8f5ecb08))


### Code Refactoring

* update components composition ([76518a9](https://github.com/QaraLabs/adalqarau/commit/76518a929d541a13ba1bdaa797f767b4266660f4))

## [5.16.1](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.16.0...frontend-v5.16.1) (2026-06-06)


### Miscellaneous Chores

* remove legacy agent artifacts ([d178eed](https://github.com/QaraLabs/adalqarau/commit/d178eedeb4702d83504f4a73e9e665f2e6d6dc60))


### Build System

* **frontend:** generate artifacts during checks ([df9fa24](https://github.com/QaraLabs/adalqarau/commit/df9fa24406cf948df3c845d9aa4563f100a75ddd))
* **frontend:** generate paraglide before checks ([16d88bb](https://github.com/QaraLabs/adalqarau/commit/16d88bb08186b43046334ef9655937cd70a3b26f))

## [5.16.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.15.0...frontend-v5.16.0) (2026-06-05)


### Features

* update frontend ([9ee617c](https://github.com/QaraLabs/adalqarau/commit/9ee617cd7fd3d868288bc6720a80ed012e86c986))
* update primitives ([777fac7](https://github.com/QaraLabs/adalqarau/commit/777fac7480ba0d39627e0c1f2fdb43582229293d))

## [5.15.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.14.0...frontend-v5.15.0) (2026-06-04)


### Features

* change locale without page reload ([04ad56b](https://github.com/QaraLabs/adalqarau/commit/04ad56b12b5cd617ed732b33ac253a6cdb9cee98))
* write unit tests for frontend ([40211ee](https://github.com/QaraLabs/adalqarau/commit/40211ee11bd09ccbf5d5e1ae6cf16a223b262d54))


### Miscellaneous Chores

* bump pnpm and node versions ([258999b](https://github.com/QaraLabs/adalqarau/commit/258999bfa81e36725fa929c8a440318746e1110e))
* install agent skills ([5680d66](https://github.com/QaraLabs/adalqarau/commit/5680d6628b7ce2e14082002dc93ea57006af2286))


### Code Refactoring

* clean up frontend smells ([96f9ed9](https://github.com/QaraLabs/adalqarau/commit/96f9ed9995aed011f39196cff00ca64703c7cd14))

## [5.14.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.13.0...frontend-v5.14.0) (2026-06-03)


### Features

* update i18n ([836ee4d](https://github.com/QaraLabs/adalqarau/commit/836ee4dffe1294eb8e6b6df21dc9e8aface9c51e))
* update landing and i18n ([38557c6](https://github.com/QaraLabs/adalqarau/commit/38557c6de4e9af1d114c4a264944f44fab8924fb))
* update landing page ([41267a7](https://github.com/QaraLabs/adalqarau/commit/41267a7cbf4ac5572259ff44ef9a7c70156a04a4))
* use paraglide for i18n and configure ssr properly ([34790b5](https://github.com/QaraLabs/adalqarau/commit/34790b5e77f547ea5e20ab6b214ba632c93a7065))


### Miscellaneous Chores

* allow some build scripts ([6dbbc27](https://github.com/QaraLabs/adalqarau/commit/6dbbc279550aa8e51928dfc2dc714c94890a8e71))
* install agent skills ([a78d977](https://github.com/QaraLabs/adalqarau/commit/a78d977a2ae7756588b016b34da5d0977452dcfc))

## [5.13.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.12.1...frontend-v5.13.0) (2026-06-02)


### Features

* **frontend:** add help video lessons ([58f7e23](https://github.com/QaraLabs/adalqarau/commit/58f7e237d9f17a3d4c1bc4554407ec13db7c1426))

## [5.12.1](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.12.0...frontend-v5.12.1) (2026-05-29)


### Bug Fixes

* **frontend:** localize public analytics api labels ([f22295e](https://github.com/QaraLabs/adalqarau/commit/f22295e6f3bec336f9c201bcfb2a845cf6c39173))

## [5.12.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.11.0...frontend-v5.12.0) (2026-05-29)


### Features

* **frontend:** localize interface across languages ([dfe677a](https://github.com/QaraLabs/adalqarau/commit/dfe677a6eb87d7c13630ea97d32b478e01de7632))

## [5.11.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.10.0...frontend-v5.11.0) (2026-05-29)


### Features

* **frontend:** add multilingual interface ([166fcd1](https://github.com/QaraLabs/adalqarau/commit/166fcd148364d00865af5f5f51307ff90a96d517))

## [5.10.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.9.0...frontend-v5.10.0) (2026-05-27)


### Features

* **frontend:** improve analytics workflows ([f0216e7](https://github.com/QaraLabs/adalqarau/commit/f0216e701aca2a2ca4511fcf271e173a5f250a36))


### Bug Fixes

* **frontend:** format public analytics chart ([7e07e17](https://github.com/QaraLabs/adalqarau/commit/7e07e1796364e424b0406024416ee15faca22cd6))
* **frontend:** hide anomalous prices in yearly charts by default ([6e1715a](https://github.com/QaraLabs/adalqarau/commit/6e1715a06673cc65b893134161a91d6425bb7baf))
* **frontend:** use row year for partnership contracts ([026e61c](https://github.com/QaraLabs/adalqarau/commit/026e61c17ed92c17bc04f8578cccfebac220daf0))

## [5.9.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.8.0...frontend-v5.9.0) (2026-05-25)


### Features

* **backend:** migrate scheduled jobs to hatchet ([#95](https://github.com/QaraLabs/adalqarau/issues/95)) ([ad511de](https://github.com/QaraLabs/adalqarau/commit/ad511ded3a9e414bc067f1554925dfb7bb4731ed))
* **frontend:** add e2e status workflow coverage ([bcf706c](https://github.com/QaraLabs/adalqarau/commit/bcf706c948060a952b4ad5782c72ac36f1028f19))
* **frontend:** expose linked contracts in risk indicators ([c93ce28](https://github.com/QaraLabs/adalqarau/commit/c93ce285763cbb0c66065edcf6c0a1d2c0125bbf))
* update frontend layout ([d97b2ee](https://github.com/QaraLabs/adalqarau/commit/d97b2ee2a8f30b2ece2d53025fb0c9511fe4e2bd))
* update frontend UI ([b33f1f4](https://github.com/QaraLabs/adalqarau/commit/b33f1f4635db6f5c2bae2a469a6af52bd05e257e))


### Bug Fixes

* align anomalous price deviation source ([63632a1](https://github.com/QaraLabs/adalqarau/commit/63632a11b6099ef9065ed71dd3c14e217d8a0318))
* **backend:** cap status notification latency ([ae6a1d3](https://github.com/QaraLabs/adalqarau/commit/ae6a1d39315bf9cdd92ee9cb3a8c4af21af13102))
* **backend:** keep search requests under one second ([cbbca43](https://github.com/QaraLabs/adalqarau/commit/cbbca4393df1287bfd9fd3d899d1837611d6dfb9))
* **backend:** optimize status workflow endpoints ([c5cbd32](https://github.com/QaraLabs/adalqarau/commit/c5cbd3264851084a68ab1f14a67371d2b6171273))
* **backend:** process unloads in background ([f2df08f](https://github.com/QaraLabs/adalqarau/commit/f2df08f02d08a7de13a46a77f5cec0fbebfa1088))
* **backend:** repair contract fragmentation and region flows ([7634a31](https://github.com/QaraLabs/adalqarau/commit/7634a31549a17837fdfbbf517427883102480ffc))
* **frontend:** clarify company indicator yearly counts ([b1d5c94](https://github.com/QaraLabs/adalqarau/commit/b1d5c948a80f4e6c8836d824a516a109d0cbda93))
* **frontend:** handle numeric BIN deep links ([9a46073](https://github.com/QaraLabs/adalqarau/commit/9a46073ccbd038b5a4e158bd68e41b66317fc206))
* **frontend:** update footer branding ([d68ce74](https://github.com/QaraLabs/adalqarau/commit/d68ce74339aee57a9cc036208fa14cdd614aaa65))


### Miscellaneous Chores

* bump frontend dependecies ([7d5da9f](https://github.com/QaraLabs/adalqarau/commit/7d5da9fb1712f2405e5e44d2d85bd64a28008727))
* **trunk:** release  frontend (deploy-as: release-5.5.0) ([#96](https://github.com/QaraLabs/adalqarau/issues/96)) ([3bda7d9](https://github.com/QaraLabs/adalqarau/commit/3bda7d9653b9ce997277e13f4de35de64dc5485f))
* **trunk:** release  frontend (deploy-as: release-5.6.0) ([#103](https://github.com/QaraLabs/adalqarau/issues/103)) ([81fc226](https://github.com/QaraLabs/adalqarau/commit/81fc2268d57e18e75594a47084a32b0aa20bfad3))
* **trunk:** release  frontend (deploy-as: release-5.7.0) ([#106](https://github.com/QaraLabs/adalqarau/issues/106)) ([dbc7882](https://github.com/QaraLabs/adalqarau/commit/dbc7882940d640a20870df21e35e287357c4bc39))
* **trunk:** release  frontend (deploy-as: release-5.7.1) ([#113](https://github.com/QaraLabs/adalqarau/issues/113)) ([29ce1bc](https://github.com/QaraLabs/adalqarau/commit/29ce1bcd804ae027f3f3d59ddaa2fcd56e4d007a))
* **trunk:** release  frontend (deploy-as: release-5.7.10) ([#136](https://github.com/QaraLabs/adalqarau/issues/136)) ([2688109](https://github.com/QaraLabs/adalqarau/commit/2688109e1ec4e63a22507cd93c264a3a5ca2dab7))
* **trunk:** release  frontend (deploy-as: release-5.7.2) ([#117](https://github.com/QaraLabs/adalqarau/issues/117)) ([2997c72](https://github.com/QaraLabs/adalqarau/commit/2997c72aa89064f21f1925ab29939b8627e14f0f))
* **trunk:** release  frontend (deploy-as: release-5.7.3) ([#120](https://github.com/QaraLabs/adalqarau/issues/120)) ([86a2dcb](https://github.com/QaraLabs/adalqarau/commit/86a2dcbd8f4c48d1150e9284cb2c47904bfd4e27))
* **trunk:** release  frontend (deploy-as: release-5.7.4) ([#123](https://github.com/QaraLabs/adalqarau/issues/123)) ([18a6010](https://github.com/QaraLabs/adalqarau/commit/18a60105d14bfceb65bdddcb30f8530323fc04f2))
* **trunk:** release  frontend (deploy-as: release-5.7.5) ([#125](https://github.com/QaraLabs/adalqarau/issues/125)) ([bdc688c](https://github.com/QaraLabs/adalqarau/commit/bdc688ce79fc215c5a0c97a5e5ecc08632edbed5))
* **trunk:** release  frontend (deploy-as: release-5.7.6) ([#127](https://github.com/QaraLabs/adalqarau/issues/127)) ([a908e7f](https://github.com/QaraLabs/adalqarau/commit/a908e7f92d86d28b3c2fe0060609557434bc1a4b))
* **trunk:** release  frontend (deploy-as: release-5.7.7) ([#128](https://github.com/QaraLabs/adalqarau/issues/128)) ([b5e2b6a](https://github.com/QaraLabs/adalqarau/commit/b5e2b6a86f12f4e94344d451caa3deb20e98f1ff))
* **trunk:** release  frontend (deploy-as: release-5.7.8) ([#130](https://github.com/QaraLabs/adalqarau/issues/130)) ([66a096b](https://github.com/QaraLabs/adalqarau/commit/66a096bf2939500206f0132b7874d1b42f96fba1))
* **trunk:** release  frontend (deploy-as: release-5.7.9) ([#131](https://github.com/QaraLabs/adalqarau/issues/131)) ([79a97d2](https://github.com/QaraLabs/adalqarau/commit/79a97d2efc5e4abad281eddfcfb4d7ace8c7f704))
* **trunk:** release  frontend (deploy-as: release-5.7.9) ([#134](https://github.com/QaraLabs/adalqarau/issues/134)) ([f416bbf](https://github.com/QaraLabs/adalqarau/commit/f416bbf27278c0f13296c95217fa506b05bb8398))
* **trunk:** release frontend 5.8.0 ([ad5b01a](https://github.com/QaraLabs/adalqarau/commit/ad5b01a5a901d91452063c2df279ffa1ff273494))


### Code Refactoring

* update stuff ([c6058bc](https://github.com/QaraLabs/adalqarau/commit/c6058bcea70eda17b1173dcb685e0d2eb9db038d))


### Tests

* **frontend:** cover primary app routes with e2e ([f3e8220](https://github.com/QaraLabs/adalqarau/commit/f3e8220180fb5fc6513df827a54199aa01f5ac3f))
* **frontend:** retry production performance seed ([b8ec938](https://github.com/QaraLabs/adalqarau/commit/b8ec93832cc70ca267f2b202ed2435230b23e57e))
* **frontend:** stabilize company search year selector ([69adf30](https://github.com/QaraLabs/adalqarau/commit/69adf30bd29691d98c0efee801edc2e13b842b40))


### Build System

* rename GitHub org and repo to QaraLabs/adalqarau ([7abd8ef](https://github.com/QaraLabs/adalqarau/commit/7abd8efad4111c44fc51899c8f92da0b818edb4f))

## [5.8.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.7.10...frontend-v5.8.0) (2026-05-25)


### Features

* **frontend:** expose linked contracts in risk indicators ([bcee234](https://github.com/QaraLabs/adalqarau/commit/bcee2343739ee332a3114919fff5d22d92b6410b))

## [5.7.10](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.7.9...frontend-v5.7.10) (2026-05-19)


### Miscellaneous Chores

* **trunk:** release  frontend (deploy-as: release-5.7.9) ([#134](https://github.com/QaraLabs/adalqarau/issues/134)) ([0413b05](https://github.com/QaraLabs/adalqarau/commit/0413b05b544051c797ea75dd861adf393017e0f9))

## [5.7.9](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.7.8...frontend-v5.7.9) (2026-05-19)


### Bug Fixes

* **backend:** repair contract fragmentation and region flows ([ebfd311](https://github.com/QaraLabs/adalqarau/commit/ebfd3114e8b6252e3190bf4e4e822776848b859d))


### Miscellaneous Chores

* **trunk:** release  frontend (deploy-as: release-5.7.9) ([#131](https://github.com/QaraLabs/adalqarau/issues/131)) ([26fddaa](https://github.com/QaraLabs/adalqarau/commit/26fddaa86d0a8ba5cec2ed0828a86d1a70e55061))


### Code Refactoring

* update stuff ([87937f1](https://github.com/QaraLabs/adalqarau/commit/87937f1f92029aa16eb79209c0bc70f68e6da9c7))

## [5.7.9](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.7.8...frontend-v5.7.9) (2026-05-18)


### Code Refactoring

* update stuff ([87937f1](https://github.com/QaraLabs/adalqarau/commit/87937f1f92029aa16eb79209c0bc70f68e6da9c7))

## [5.7.8](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.7.7...frontend-v5.7.8) (2026-04-29)


### Bug Fixes

* **frontend:** update footer branding ([077619e](https://github.com/QaraLabs/adalqarau/commit/077619e4d45a7d9085f3adea5dc66296a6fba0d7))

## [5.7.7](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.7.6...frontend-v5.7.7) (2026-04-29)


### Tests

* **frontend:** retry production performance seed ([4b7d659](https://github.com/QaraLabs/adalqarau/commit/4b7d6590bb7c524d66aee54a5b82fcc69d4b68dd))

## [5.7.6](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.7.5...frontend-v5.7.6) (2026-04-29)


### Tests

* **frontend:** cover primary app routes with e2e ([d6a45bb](https://github.com/QaraLabs/adalqarau/commit/d6a45bb74dd4338ead3c1db762b6ec511f3b6550))

## [5.7.5](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.7.4...frontend-v5.7.5) (2026-04-29)


### Tests

* **frontend:** stabilize company search year selector ([7559cc4](https://github.com/QaraLabs/adalqarau/commit/7559cc49c16cdd9ded6fcb4a7792b1d07ec94b7b))

## [5.7.4](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.7.3...frontend-v5.7.4) (2026-04-29)


### Bug Fixes

* **frontend:** handle numeric BIN deep links ([f099c57](https://github.com/QaraLabs/adalqarau/commit/f099c57e2de7b3bd228683f7e4dc2f5f1ddaaeeb))

## [5.7.3](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.7.2...frontend-v5.7.3) (2026-04-29)


### Bug Fixes

* **backend:** keep search requests under one second ([6be5e8e](https://github.com/QaraLabs/adalqarau/commit/6be5e8e82968904d1983c01ca81776923f4ddfea))
* **frontend:** clarify company indicator yearly counts ([0810b4d](https://github.com/QaraLabs/adalqarau/commit/0810b4d32be5083885f17ba60a6ac0ca785d7bef))

## [5.7.2](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.7.1...frontend-v5.7.2) (2026-04-28)


### Bug Fixes

* **backend:** cap status notification latency ([633b0b9](https://github.com/QaraLabs/adalqarau/commit/633b0b99450caf36ca8aa6318099d5bfcb7003f3))

## [5.7.1](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.7.0...frontend-v5.7.1) (2026-04-28)


### Bug Fixes

* **backend:** optimize status workflow endpoints ([2510632](https://github.com/QaraLabs/adalqarau/commit/2510632eb2f4ff30958aeff3114573e4e6db285d))

## [5.7.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.6.0...frontend-v5.7.0) (2026-04-28)


### Features

* **frontend:** add e2e status workflow coverage ([83de0c6](https://github.com/QaraLabs/adalqarau/commit/83de0c676d0659a00e7c6aaf43386e68c2fc119c))


### Bug Fixes

* **backend:** process unloads in background ([1f0b4e9](https://github.com/QaraLabs/adalqarau/commit/1f0b4e965623dcb5ecf9ea8361800e9349c5f315))


### Build System

* rename GitHub org and repo to QaraLabs/adalqarau ([a54e510](https://github.com/QaraLabs/adalqarau/commit/a54e51046cd791f186831bf2ff7d0e2f81635bd0))

## [5.6.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.5.0...frontend-v5.6.0) (2026-04-20)


### Features

* update frontend layout ([64435ce](https://github.com/QaraLabs/adalqarau/commit/64435cea649a96d339bae74750f65f1bc30962cf))
* update frontend UI ([2894b2d](https://github.com/QaraLabs/adalqarau/commit/2894b2df47fb38e6058c698cc43fd7126d73de7e))


### Miscellaneous Chores

* bump frontend dependecies ([3c6229b](https://github.com/QaraLabs/adalqarau/commit/3c6229b233ee2d8a24b9b64083602e6d2466dd23))

## [5.5.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.4.0...frontend-v5.5.0) (2026-04-10)


### Features

* **backend:** migrate scheduled jobs to hatchet ([#95](https://github.com/QaraLabs/adalqarau/issues/95)) ([7daafc0](https://github.com/QaraLabs/adalqarau/commit/7daafc05a0675c00904e1f12234b9f2de20f2b1f))

## [5.4.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.3.0...frontend-v5.4.0) (2026-04-10)


### Features

* add frontend observability ([d14ca1c](https://github.com/QaraLabs/adalqarau/commit/d14ca1c2236380c15cd4462c73df41a1c8a575aa))


### Bug Fixes

* update wrangler config ([d56e68e](https://github.com/QaraLabs/adalqarau/commit/d56e68e014180ad3770be82da249548def128410))

## [5.3.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.2.0...frontend-v5.3.0) (2026-04-01)


### Features

* update frontend ui ([6cec480](https://github.com/QaraLabs/adalqarau/commit/6cec48048afb3646970d508852673bab6ec04aac))


### Bug Fixes

* update favicon ([22aed08](https://github.com/QaraLabs/adalqarau/commit/22aed088a4e889807ec7d0538086027405ba3fca))

## [5.2.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.1.1...frontend-v5.2.0) (2026-04-01)


### Features

* **frontend:** add public 2016-2019 analytics workspace ([#81](https://github.com/QaraLabs/adalqarau/issues/81)) ([0a6f4df](https://github.com/QaraLabs/adalqarau/commit/0a6f4dfd72eff72544680cea0f3e5458de2c0a71))


### Bug Fixes

* **frontend:** improve analytics legends and public navigation ([46e1f71](https://github.com/QaraLabs/adalqarau/commit/46e1f71aee951fba6f2715a211781d33a9e8c5d1))
* **frontend:** refine shell spacing and branding polish ([e75b2f3](https://github.com/QaraLabs/adalqarau/commit/e75b2f38e6b4c0552e3c7f094340193552340c1b))

## [5.1.1](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.1.0...frontend-v5.1.1) (2026-03-24)


### Bug Fixes

* **frontend:** avoid auth layout hydration mismatch ([c3f887b](https://github.com/QaraLabs/adalqarau/commit/c3f887b5d5a03f01647538c35c01fdb06d9ffaa2))


### Miscellaneous Chores

* **trunk:** release  frontend (deploy-as: release-5.1.0) ([#78](https://github.com/QaraLabs/adalqarau/issues/78)) ([5e8f3d4](https://github.com/QaraLabs/adalqarau/commit/5e8f3d453307bb9b646426de45d93e38187040af))

## [5.1.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.0.0...frontend-v5.1.0) (2026-03-24)


### Features

* **backend:** add suspicious contract feedback learning ([#77](https://github.com/QaraLabs/adalqarau/issues/77)) ([75c3a3a](https://github.com/QaraLabs/adalqarau/commit/75c3a3a89bddc21eee1b94f3e3bbb15431bce7bd))
* **frontend:** add company risk score ([#74](https://github.com/QaraLabs/adalqarau/issues/74)) ([ed86c5e](https://github.com/QaraLabs/adalqarau/commit/ed86c5e3ba6ec4bb6474c9804522c43e32f12505))


### Miscellaneous Chores

* **trunk:** release  frontend (deploy-as: release-5.1.0) ([#75](https://github.com/QaraLabs/adalqarau/issues/75)) ([67dafeb](https://github.com/QaraLabs/adalqarau/commit/67dafeba956eebe9a807083550934d31f14739b1))

## [5.1.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.0.0...frontend-v5.1.0) (2026-03-24)


### Features

* **backend:** add suspicious contract feedback learning ([#77](https://github.com/QaraLabs/adalqarau/issues/77)) ([75c3a3a](https://github.com/QaraLabs/adalqarau/commit/75c3a3a89bddc21eee1b94f3e3bbb15431bce7bd))
* **frontend:** add company risk score ([#74](https://github.com/QaraLabs/adalqarau/issues/74)) ([ed86c5e](https://github.com/QaraLabs/adalqarau/commit/ed86c5e3ba6ec4bb6474c9804522c43e32f12505))

## [5.0.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.0.0...frontend-v5.0.0) (2026-03-21)


### Features

* **admin:** add suspicious contracts manual refresh target ([db7fe69](https://github.com/QaraLabs/adalqarau/commit/db7fe69248798f089606d569fb0a2ec96f665c90))
* **backend:** add admin-triggered refresh status flow for indicators ([02c573f](https://github.com/QaraLabs/adalqarau/commit/02c573f3e6773900e86c54ad06fe68b340dd1e96))
* **backend:** extend access token to 1h, make refresh token indefinite, remove remember me ([1289450](https://github.com/QaraLabs/adalqarau/commit/1289450e4e8d397e6c7b3a54af26ec697d6707f0))
* **backend:** harden suspicious contracts access and enrich case data ([6ef65b1](https://github.com/QaraLabs/adalqarau/commit/6ef65b13d2ea9806247a6829a640f75051132b7e))
* **frontend:** add suspicious contracts status filter ([c6b8ad8](https://github.com/QaraLabs/adalqarau/commit/c6b8ad82229e77f9d3737982352ba33289de3943))
* **frontend:** implement suspicious contracts workspace ([#52](https://github.com/QaraLabs/adalqarau/issues/52)) ([25a7dce](https://github.com/QaraLabs/adalqarau/commit/25a7dceac32f64974bb1c82093f523896c25a638))
* **frontend:** link suspicious companies to company search ([a007457](https://github.com/QaraLabs/adalqarau/commit/a007457922ba9c6593112a01ab4794fd8c5cd7e6))
* **frontend:** refresh sessions automatically on access expiry ([cdb585c](https://github.com/QaraLabs/adalqarau/commit/cdb585cd3046ae3a85045f1a1547685ba6fffb30))
* suspicious contracts — region access, 12h cron, standard export, improved UI ([#58](https://github.com/QaraLabs/adalqarau/issues/58)) ([6b6b8c3](https://github.com/QaraLabs/adalqarau/commit/6b6b8c356140db88d0cf70ebd308a805407cbf48))


### Bug Fixes

* **backend,frontend:** ignore stale running jobs and show last update date ([dc1cb83](https://github.com/QaraLabs/adalqarau/commit/dc1cb83051091ed0b7ce97bf082ece698dfea6e8))
* **backend:** replace unbounded isFetchAll export with paginated limit ([3358034](https://github.com/QaraLabs/adalqarau/commit/33580345cabfcc14db71722930e2e47c4949d758))
* **frontend:** improve suspicious contracts table readability ([753d271](https://github.com/QaraLabs/adalqarau/commit/753d271b5ff88f6cf034740802cde88f59ae681c))
* **frontend:** translate remaining English UI text to Russian ([bd24136](https://github.com/QaraLabs/adalqarau/commit/bd24136395be84f8d404a0f8f7542a206e0ac8ba))


### Performance Improvements

* **backend:** optimize analytics refresh and postgres tuning ([f7722f0](https://github.com/QaraLabs/adalqarau/commit/f7722f01eaa8ee61598603a9a6ea2ed03b7bf8be))
* **frontend:** reduce initial bundle for heavy analytics pages ([06a46fe](https://github.com/QaraLabs/adalqarau/commit/06a46fe1a036175bc764ac142e3c8c74118422af))


### Miscellaneous Chores

* initialize frontend rewrite ([d768055](https://github.com/QaraLabs/adalqarau/commit/d768055689a2004484f1d1a32bf345d39e101339))
* move protobuf definitions outside backend ([#68](https://github.com/QaraLabs/adalqarau/issues/68)) ([44ba4cf](https://github.com/QaraLabs/adalqarau/commit/44ba4cf7af97dcf439fd1a32c3ad223e5af86ce6))
* **trunk:** release  frontend (deploy-as: release-4.27.0) ([#26](https://github.com/QaraLabs/adalqarau/issues/26)) ([a848aa3](https://github.com/QaraLabs/adalqarau/commit/a848aa350e99295d42f0b63a7f4281f4fce91ca7))
* **trunk:** release  frontend (deploy-as: release-4.27.1) ([#29](https://github.com/QaraLabs/adalqarau/issues/29)) ([a139888](https://github.com/QaraLabs/adalqarau/commit/a13988884e6c7dd8acac42854e407c074b8cf661))
* **trunk:** release  frontend (deploy-as: release-4.28.0) ([#31](https://github.com/QaraLabs/adalqarau/issues/31)) ([770f461](https://github.com/QaraLabs/adalqarau/commit/770f461b1f3af7c94433c312d8a1b88ea577bf19))
* **trunk:** release  frontend (deploy-as: release-4.28.1) ([#33](https://github.com/QaraLabs/adalqarau/issues/33)) ([1c7f70d](https://github.com/QaraLabs/adalqarau/commit/1c7f70df59dab15c17e23b5444da2d18c7c6ccca))
* **trunk:** release  frontend (deploy-as: release-4.28.2) ([#34](https://github.com/QaraLabs/adalqarau/issues/34)) ([315a11a](https://github.com/QaraLabs/adalqarau/commit/315a11a686fbd40683abe04cb62ba0c2313b4cc7))
* **trunk:** release  frontend (deploy-as: release-4.28.3) ([#36](https://github.com/QaraLabs/adalqarau/issues/36)) ([1ca76ba](https://github.com/QaraLabs/adalqarau/commit/1ca76ba9a540b0411c71254ffeefcba23e9216f2))
* **trunk:** release  frontend (deploy-as: release-4.28.4) ([#38](https://github.com/QaraLabs/adalqarau/issues/38)) ([3b53b32](https://github.com/QaraLabs/adalqarau/commit/3b53b32ff3bbf60e94e6c5e78bc7f4e761c456fe))
* **trunk:** release  frontend (deploy-as: release-4.28.5) ([#49](https://github.com/QaraLabs/adalqarau/issues/49)) ([c7845c2](https://github.com/QaraLabs/adalqarau/commit/c7845c20aaaa5c4fafd1241208b9e6f0143a2952))
* **trunk:** release  frontend (deploy-as: release-4.29.0) ([#53](https://github.com/QaraLabs/adalqarau/issues/53)) ([426075d](https://github.com/QaraLabs/adalqarau/commit/426075de78bd08e8892220fc515c9b00974ef732))
* **trunk:** release  frontend (deploy-as: release-4.30.0) ([#61](https://github.com/QaraLabs/adalqarau/issues/61)) ([13ac526](https://github.com/QaraLabs/adalqarau/commit/13ac526a09d18083f95e9ab1e50edd75cb50de1e))
* **trunk:** release  frontend (deploy-as: release-4.31.0) ([#62](https://github.com/QaraLabs/adalqarau/issues/62)) ([be9cd68](https://github.com/QaraLabs/adalqarau/commit/be9cd68e02183c93055b70935228e5c4cf1fdd53))
* **trunk:** release  frontend (deploy-as: release-4.32.0) ([#65](https://github.com/QaraLabs/adalqarau/issues/65)) ([b5a307e](https://github.com/QaraLabs/adalqarau/commit/b5a307ea789184f9a4db2c20ab8b875ce0a03d73))
* **trunk:** release  frontend (deploy-as: release-4.33.0) ([#70](https://github.com/QaraLabs/adalqarau/issues/70)) ([a1dfc67](https://github.com/QaraLabs/adalqarau/commit/a1dfc678b7d1d1b9dd1a41a8d6c6c94016d36976))
* update frontend version ([d7b9d78](https://github.com/QaraLabs/adalqarau/commit/d7b9d788b262ab39361104bac9498ec0ddd030ef))
* update grpc gen ([8a7fce6](https://github.com/QaraLabs/adalqarau/commit/8a7fce6fa28c76fd6a759c525cd1edcc258f67c8))


### Code Refactoring

* **frontend:** replace vue app with react frontend ([5034c6d](https://github.com/QaraLabs/adalqarau/commit/5034c6dba205fb57f708cd2682d66decb1ceff43))


### Build System

* **backend,frontend:** update Go to 1.25.5, bump all dependencies ([e854fdd](https://github.com/QaraLabs/adalqarau/commit/e854fdd3e15c9eeaab0f89097dd40d0098ab6a3d))

## [4.33.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v4.32.0...frontend-v4.33.0) (2026-03-21)


### Features

* **backend:** extend access token to 1h, make refresh token indefinite, remove remember me ([1289450](https://github.com/QaraLabs/adalqarau/commit/1289450e4e8d397e6c7b3a54af26ec697d6707f0))


### Miscellaneous Chores

* initialize frontend rewrite ([d768055](https://github.com/QaraLabs/adalqarau/commit/d768055689a2004484f1d1a32bf345d39e101339))
* move protobuf definitions outside backend ([#68](https://github.com/QaraLabs/adalqarau/issues/68)) ([44ba4cf](https://github.com/QaraLabs/adalqarau/commit/44ba4cf7af97dcf439fd1a32c3ad223e5af86ce6))
* update grpc gen ([8a7fce6](https://github.com/QaraLabs/adalqarau/commit/8a7fce6fa28c76fd6a759c525cd1edcc258f67c8))


### Code Refactoring

* **frontend:** replace vue app with react frontend ([5034c6d](https://github.com/QaraLabs/adalqarau/commit/5034c6dba205fb57f708cd2682d66decb1ceff43))
