# Changelog

## [4.32.0](https://github.com/DACA-Project/daca/compare/frontend-v4.31.0...frontend-v4.32.0) (2026-03-10)


### Features

* **frontend:** add suspicious contracts status filter ([a2f6ed1](https://github.com/DACA-Project/daca/commit/a2f6ed166254cd6ef427bf87752a45f499be8857))

## [4.31.0](https://github.com/DACA-Project/daca/compare/frontend-v4.30.0...frontend-v4.31.0) (2026-03-10)


### Features

* **frontend:** link suspicious companies to company search ([c5f7df9](https://github.com/DACA-Project/daca/commit/c5f7df910955800e13267caf6f4baa80dc1df045))

## [4.30.0](https://github.com/DACA-Project/daca/compare/frontend-v4.29.0...frontend-v4.30.0) (2026-03-10)


### Features

* **backend:** harden suspicious contracts access and enrich case data ([e08fd41](https://github.com/DACA-Project/daca/commit/e08fd41d08933be75d7a2652b9baa834bd39fbba))


### Bug Fixes

* **frontend:** improve suspicious contracts table readability ([a650607](https://github.com/DACA-Project/daca/commit/a650607ceba9f624d5e62927650b1e84cc4b3547))

## [4.29.0](https://github.com/DACA-Project/daca/compare/frontend-v4.28.5...frontend-v4.29.0) (2026-03-10)


### Features

* **admin:** add suspicious contracts manual refresh target ([f157661](https://github.com/DACA-Project/daca/commit/f15766136102a8e6be77fbdb94f6b985c0f0f720))
* **frontend:** implement suspicious contracts workspace ([#52](https://github.com/DACA-Project/daca/issues/52)) ([c6ef39d](https://github.com/DACA-Project/daca/commit/c6ef39d2f466e6565846a5d4ac93c3f6c7bf1b63))
* suspicious contracts — region access, 12h cron, standard export, improved UI ([#58](https://github.com/DACA-Project/daca/issues/58)) ([a566f17](https://github.com/DACA-Project/daca/commit/a566f174c8b6956272cc5b9cec09cea101430adb))

## [4.28.5](https://github.com/DACA-Project/daca/compare/frontend-v4.28.4...frontend-v4.28.5) (2026-02-24)


### Performance Improvements

* **frontend:** reduce initial bundle for heavy analytics pages ([a5d1e35](https://github.com/DACA-Project/daca/commit/a5d1e35e8c8114ef1b5dd12c99948deae3e5ea89))

## [4.28.4](https://github.com/DACA-Project/daca/compare/frontend-v4.28.3...frontend-v4.28.4) (2026-02-19)


### Build System

* **backend,frontend:** update Go to 1.25.5, bump all dependencies ([4e03928](https://github.com/DACA-Project/daca/commit/4e0392896aefea18cbfa8a7a29175dc7d43217a1))

## [4.28.3](https://github.com/DACA-Project/daca/compare/frontend-v4.28.2...frontend-v4.28.3) (2026-02-19)


### Bug Fixes

* **frontend:** translate remaining English UI text to Russian ([094956e](https://github.com/DACA-Project/daca/commit/094956efa884932c975c0cf4f33c52f8572230b4))

## [4.28.2](https://github.com/DACA-Project/daca/compare/frontend-v4.28.1...frontend-v4.28.2) (2026-02-19)


### Bug Fixes

* **backend,frontend:** ignore stale running jobs and show last update date ([22157b7](https://github.com/DACA-Project/daca/commit/22157b7d04989dc268fd560eb7953dfd63da480f))

## [4.28.1](https://github.com/DACA-Project/daca/compare/frontend-v4.28.0...frontend-v4.28.1) (2026-02-19)


### Bug Fixes

* **backend:** replace unbounded isFetchAll export with paginated limit ([2a45fe1](https://github.com/DACA-Project/daca/commit/2a45fe1e983ae7171581782763fee4ad19320794))

## [4.28.0](https://github.com/DACA-Project/daca/compare/frontend-v4.27.1...frontend-v4.28.0) (2026-02-16)


### Features

* **backend:** add admin-triggered refresh status flow for indicators ([6fc016b](https://github.com/DACA-Project/daca/commit/6fc016b86fa3fae2acbba8c3b00ad28503456fa0))
* **frontend:** refresh sessions automatically on access expiry ([df9cc6b](https://github.com/DACA-Project/daca/commit/df9cc6b0b05cdbd80c6fd6c22d53fb496be55a5b))

## [4.27.1](https://github.com/DACA-Project/daca/compare/frontend-v4.27.0...frontend-v4.27.1) (2026-02-14)


### Performance Improvements

* **backend:** optimize analytics refresh and postgres tuning ([6915f92](https://github.com/DACA-Project/daca/commit/6915f92d7a307d59f719f58b7113a17cf3945616))

## [4.27.0](https://github.com/DACA-Project/daca/compare/frontend-v4.26.0...frontend-v4.27.0) (2026-02-14)


### Features

* **frontend:** add admin exports management panel ([5f1477f](https://github.com/DACA-Project/daca/commit/5f1477fbd84e749f7ed6c03b29d78194ebe1d2dd))
* **frontend:** add command palette, breadcrumbs, lazy routes, and UX improvements ([a0ab1be](https://github.com/DACA-Project/daca/commit/a0ab1be4bd2a155aacf6473a591a3f1560e59b82))


### Bug Fixes

* **backend:** enforce viewer role restrictions on exports and reports ([e4be8c3](https://github.com/DACA-Project/daca/commit/e4be8c360f008cc0cc3ab386ef38ed20ed2b3c9a))

## [4.26.0](https://github.com/DACA-Project/daca/compare/frontend-v4.25.5...frontend-v4.26.0) (2026-02-13)


### Features

* **backend:** add company relationship graph visualization API ([d77fbcc](https://github.com/DACA-Project/daca/commit/d77fbcce6bf4c5fd7973f0ed0baaeb1c671772bb))
* **backend:** add ListMyCompanyReports RPC for server-backed reports ([66f1b14](https://github.com/DACA-Project/daca/commit/66f1b1456e92e7e0742a09d99ac812de705b8913))
* **backend:** include company names and indicator counts in unload reports ([a32e85b](https://github.com/DACA-Project/daca/commit/a32e85b38e8c0ab354ea2ec2107d67debde3e321))
* **backend:** include company reports in unload list response ([10025ef](https://github.com/DACA-Project/daca/commit/10025ef4609c39c842df82404ffd89ce957e405d))
* **backend:** remove report row limit and add report generation UX ([599d749](https://github.com/DACA-Project/daca/commit/599d7491981fe9159ddef6cb30b51b3bbddfd3cc))
* **frontend:** add company report download and improve indicator filter UX ([f35b149](https://github.com/DACA-Project/daca/commit/f35b149814756c7a982b6b2d17177a689020f931))
* **frontend:** switch graph to vis-network with search and edge details ([6e5c296](https://github.com/DACA-Project/daca/commit/6e5c296135e43cd2920c4f38aab1ea326314ea33))
* **frontend:** unify unloads and reports in a single polling view ([1d8a762](https://github.com/DACA-Project/daca/commit/1d8a76289ceee47c2e5f8d6336350a45bafa187d))


### Bug Fixes

* **backend:** convert partnership percentages from fractions to 0-100 ([1edbaaa](https://github.com/DACA-Project/daca/commit/1edbaaa6069b0f884170aadbfe0a5a8931379233))
* **frontend:** keep company reports loading until unload feed updates ([ae2c1af](https://github.com/DACA-Project/daca/commit/ae2c1affe1caff06659969a94e29119221c2b267))
* **frontend:** keep physics enabled for interactive graph dragging ([a930875](https://github.com/DACA-Project/daca/commit/a930875ca75911295a1092ca08b5fa0bd2056968))
* **frontend:** prevent browser freeze on large company graphs ([1af0660](https://github.com/DACA-Project/daca/commit/1af0660d027b10f9f887b3923982861c9d3e7bd7))
* **frontend:** remove unload limit option and use all-pages export ([8131fc2](https://github.com/DACA-Project/daca/commit/8131fc277249bf1792c09225ad939880022682ae))
* **frontend:** restore download actions and single-page unload option ([60243a9](https://github.com/DACA-Project/daca/commit/60243a9e1f210c20bd56415e4619013339cc3c87))
* **frontend:** show BIN instead of company name on graph nodes ([5b6cd8f](https://github.com/DACA-Project/daca/commit/5b6cd8fa7f7af4f4a6bc3ad7fbf1cb73ceae66cc))
* **frontend:** show full indicator count breakdown in report modal ([c7bc6da](https://github.com/DACA-Project/daca/commit/c7bc6dae898b96f17df4b0b3856e0c692d7bf9dd))
* **frontend:** stop unload table flicker and clean actions layout ([35c62b9](https://github.com/DACA-Project/daca/commit/35c62b9c08652e0553eb69eec09646f6da8907d4))


### Miscellaneous Chores

* **backend:** regenerate protobuf, openapi and frontend types ([b9929fe](https://github.com/DACA-Project/daca/commit/b9929fe4351f82329f8a5b6e29892725fd4bca76))

## [4.25.5](https://github.com/DACA-Project/daca/compare/frontend-v4.25.4...frontend-v4.25.5) (2026-02-10)


### Bug Fixes

* rename storage key prefix from 'aq' to 'adalq' ([548de24](https://github.com/DACA-Project/daca/commit/548de2455635aeaef31c476f8e756d160d8f26ab))

## [4.25.4](https://github.com/DACA-Project/daca/compare/frontend-v4.25.3...frontend-v4.25.4) (2026-02-10)


### Miscellaneous Chores

* delete src/frontend/.env ([f2de773](https://github.com/DACA-Project/daca/commit/f2de773c660a4335e5d9e68bbd35e7898bde5b11))

## [4.25.3](https://github.com/DACA-Project/daca/compare/frontend-v4.25.2...frontend-v4.25.3) (2026-02-07)


### Miscellaneous Chores

* consolidate monorepo and update backend stack ([27bd325](https://github.com/DACA-Project/daca/commit/27bd325e3f96c209f8defdacd8217ae24c21afb1))

## [4.25.2](https://github.com/DACA-Project/daca/compare/frontend-v4.25.1...frontend-v4.25.2) (2026-02-07)


### Miscellaneous Chores

* clean up frontend ([6e17214](https://github.com/DACA-Project/daca/commit/6e172140817b28f73ef8b74e853f88cd2c733a2f))

## [4.25.1](https://github.com/DACA-Project/daca/compare/frontend-v4.25.0...frontend-v4.25.1) (2026-02-07)


### Miscellaneous Chores

* setup monorepo ([f833c33](https://github.com/DACA-Project/daca/commit/f833c339936f8ec9f4ca6d3be77586bb08d8e519))

## [4.25.0](https://github.com/DACA-Project/daca-fe/compare/v4.24.1...v4.25.0) (2026-02-06)


### Features

* show data freshness in indicator and visualization views ([490c454](https://github.com/DACA-Project/daca-fe/commit/490c454ae8283d074ea1e9e01624f291b1f59f0b))


### Bug Fixes

* guard last-updated access in views ([f59934b](https://github.com/DACA-Project/daca-fe/commit/f59934b2dab5e30193d9e110c70812fc03e5bd90))

## [4.24.1](https://github.com/DACA-Project/daca-fe/compare/v4.24.0...v4.24.1) (2026-02-04)


### Bug Fixes

* improve navigation and pagination in indicator components ([ab77817](https://github.com/DACA-Project/daca-fe/commit/ab778170dec7517c9d68dace69c522c6b54de1dd))

## [4.24.0](https://github.com/DACA-Project/daca-fe/compare/v4.23.1...v4.24.0) (2026-02-02)


### Features

* **indicators:** persist search state across indicator navigation ([8787d2f](https://github.com/DACA-Project/daca-fe/commit/8787d2fab4662b3dda922a9a7d9b38098089b7fa))
* **ui:** add loading overlay for pagination ([5e4452b](https://github.com/DACA-Project/daca-fe/commit/5e4452b0028a62b6aa6e5c89665a590d3eb266df))


### Bug Fixes

* **auth:** redirect to login on expired token error ([3403df9](https://github.com/DACA-Project/daca-fe/commit/3403df9affed53a5d75c58336058659f87dbc1f7))
* **ui:** correct pagination props in company search tables ([d49d57c](https://github.com/DACA-Project/daca-fe/commit/d49d57c1629ca0ff75d3235a55f7da1bbbb6273c))

## [4.23.1](https://github.com/DACA-Project/daca-fe/compare/v4.23.0...v4.23.1) (2026-01-30)


### Bug Fixes

* format CompanyIndicatorsModal ([529ea5e](https://github.com/DACA-Project/daca-fe/commit/529ea5e1e6b0cee23e9c7d9528bed7274c32e51c))

## [4.23.0](https://github.com/DACA-Project/daca-fe/compare/v4.22.0...v4.23.0) (2026-01-29)


### Features

* add company indicators modal with pagination ([3782390](https://github.com/DACA-Project/daca-fe/commit/3782390575fe0646078a55a9f852321707d5f4ee))


### Bug Fixes

* correct loading skeleton logic in company search ([92262df](https://github.com/DACA-Project/daca-fe/commit/92262dfa0b7dedfce8a5de41ed2632fe26c42654))

## [4.22.0](https://github.com/DACA-Project/daca-fe/compare/v4.21.0...v4.22.0) (2026-01-29)


### Features

* show top companies by default and fix checkbox styling ([cffe133](https://github.com/DACA-Project/daca-fe/commit/cffe133bee95236ff54dd9b0863b56e55e525658))

## [4.21.0](https://github.com/DACA-Project/daca-fe/compare/v4.20.2...v4.21.0) (2026-01-29)


### Features

* add company search page with indicator filtering ([dbb61f1](https://github.com/DACA-Project/daca-fe/commit/dbb61f1d5a060c47ceecd34eecbbfabb710d5d96))

## [4.20.2](https://github.com/DACA-Project/daca-fe/compare/v4.20.1...v4.20.2) (2026-01-28)


### Bug Fixes

* handle null percentages and add 'All' year filter option ([e6bb5fe](https://github.com/DACA-Project/daca-fe/commit/e6bb5fe7c95dc683a29879aa64557720df461b96))

## [4.20.1](https://github.com/DACA-Project/daca-fe/compare/v4.20.0...v4.20.1) (2026-01-28)


### Bug Fixes

* **ui:** improve summary cards layout in CompanyIndicatorsTable ([11227ae](https://github.com/DACA-Project/daca-fe/commit/11227ae6a6a746639bb8cc6e6e819c5b226e93c9))

## [4.20.0](https://github.com/DACA-Project/daca-fe/compare/v4.19.1...v4.20.0) (2026-01-28)


### Features

* **indicator:** add anomalous prices and fragmentation cards ([a5e995c](https://github.com/DACA-Project/daca-fe/commit/a5e995cd5fe86756a04c5fc4cf207f6b261859fc))

## [4.19.1](https://github.com/DACA-Project/daca-fe/compare/v4.19.0...v4.19.1) (2026-01-27)


### Bug Fixes

* handle undefined faktSum in contract history display ([45693b1](https://github.com/DACA-Project/daca-fe/commit/45693b1252b9e7391bb98334af87fcaa2efb0831))

## [4.19.0](https://github.com/DACA-Project/daca-fe/compare/v4.18.0...v4.19.0) (2026-01-24)


### Features

* **indicator:** add export button to contract fragmentation page ([e633266](https://github.com/DACA-Project/daca-fe/commit/e6332660c1125b579d0b7045277c756aadee79bb))

## [4.18.0](https://github.com/DACA-Project/daca-fe/compare/v4.17.1...v4.18.0) (2026-01-23)


### Features

* **admin,faq:** add admin help section and fix table stats display ([8c8cb61](https://github.com/DACA-Project/daca-fe/commit/8c8cb618037198d5e693c9430f1033fc780e548f))

## [4.17.1](https://github.com/DACA-Project/daca-fe/compare/v4.17.0...v4.17.1) (2026-01-23)


### Bug Fixes

* limit joint bidders table to max 3 participants ([d89e4c6](https://github.com/DACA-Project/daca-fe/commit/d89e4c62999c136659f2fb10971626269b670c83))

## [4.17.0](https://github.com/DACA-Project/daca-fe/compare/v4.16.2...v4.17.0) (2026-01-22)


### Features

* enhance visualization page with chart color system and filters ([6b8f811](https://github.com/DACA-Project/daca-fe/commit/6b8f811c64958ea77a8ed328d1fd61fb036e6e60))

## [4.16.2](https://github.com/DACA-Project/daca-fe/compare/v4.16.1...v4.16.2) (2026-01-21)


### Bug Fixes

* correctly apply log scale to normalized values in charts ([93531f6](https://github.com/DACA-Project/daca-fe/commit/93531f68ccf80907b986acacdb15b0ad0ed5e00d))

## [4.16.1](https://github.com/DACA-Project/daca-fe/compare/v4.16.0...v4.16.1) (2026-01-21)


### Bug Fixes

* handle zero values in log scale charts ([03fc74d](https://github.com/DACA-Project/daca-fe/commit/03fc74d79ba3182df15c4f9872a1b83e7fa5fe2b))

## [4.16.0](https://github.com/DACA-Project/daca-fe/compare/v4.15.0...v4.16.0) (2026-01-21)


### Features

* add logarithmic scale toggle for indicator charts ([03d489c](https://github.com/DACA-Project/daca-fe/commit/03d489ca9b29ee52f872692f103cc0fc4ddfe3ac))


### Bug Fixes

* prevent division by zero in normalization ([0a08c2b](https://github.com/DACA-Project/daca-fe/commit/0a08c2b3641d833d58f8d033fd58c839a72b46d1))

## [4.15.0](https://github.com/DACA-Project/daca-fe/compare/v4.14.2...v4.15.0) (2026-01-21)


### Features

* implement fair normalization for indicator charts ([3b4de66](https://github.com/DACA-Project/daca-fe/commit/3b4de662ca019a189142a7ac9819b40793010b0f))

## [4.14.2](https://github.com/DACA-Project/daca-fe/compare/v4.14.1...v4.14.2) (2026-01-21)


### Bug Fixes

* use correct SortIndicator values from proto ([041d388](https://github.com/DACA-Project/daca-fe/commit/041d388ac0d5bc05e8082721a8691735bad80d65))

## [4.14.1](https://github.com/DACA-Project/daca-fe/compare/v4.14.0...v4.14.1) (2026-01-20)


### Miscellaneous Chores

* fix version numbering after accidental v2.1.0 release ([#fix](https://github.com/DACA-Project/daca-fe/issues/fix))

## [4.14.0](https://github.com/DACA-Project/daca-fe/compare/v4.13.0...v4.14.0) (2026-01-19)


### ⚠ BREAKING CHANGES

* adapt api changes ([#27](https://github.com/DACA-Project/daca-fe/issues/27))

### Features

* [#35](https://github.com/DACA-Project/daca-fe/issues/35) add trade method column ([#14](https://github.com/DACA-Project/daca-fe/issues/14)) ([11fd96f](https://github.com/DACA-Project/daca-fe/commit/11fd96fb1dee5dfa68925c465ab3f20a82c4ef3f))
* [v-0.0.1] introduce basic functional table ([8013396](https://github.com/DACA-Project/daca-fe/commit/80133963314c5d4a145d9bdab2a5a14a28cb9224))
* adapt api changes ([#27](https://github.com/DACA-Project/daca-fe/issues/27)) ([dca5242](https://github.com/DACA-Project/daca-fe/commit/dca5242005b89b441a98d5256afd5541ce858227))
* add admin panel with user registration ([2e74b65](https://github.com/DACA-Project/daca-fe/commit/2e74b65e000ab217e743e30c0bb87f440f2073a9))
* add all-time toggle for regional analytics charts ([b45df88](https://github.com/DACA-Project/daca-fe/commit/b45df881ed03271b738fa31b28d34d345212455b))
* add analytics page with temporal trends and regional distribution charts ([d83a6da](https://github.com/DACA-Project/daca-fe/commit/d83a6da77ebc446a878e803eca5ff3d1958340f3))
* add anomalous prices export and update UI components ([3e34aa2](https://github.com/DACA-Project/daca-fe/commit/3e34aa2198f0835f2616392dd379256d1a81cd76))
* add caching configuration for analytics chart queries ([cc2198e](https://github.com/DACA-Project/daca-fe/commit/cc2198ec86196f0caa0679faf05dd7a8c62e9c3e))
* add card compoment ([d15c39c](https://github.com/DACA-Project/daca-fe/commit/d15c39ceb3a5a58592115cf343fc92460f305acd))
* add CI/CD workflow for deployment and Docker setup ([aacfa72](https://github.com/DACA-Project/daca-fe/commit/aacfa728d9c6a9170371dccbcbca35197c1e5fe5))
* add CobiddersPercentageModal to indicator entity exports ([dd46cd2](https://github.com/DACA-Project/daca-fe/commit/dd46cd22cf31a57649eac314f8fa973cc049425c))
* add contract fragmentation indicator page ([d8fb3af](https://github.com/DACA-Project/daca-fe/commit/d8fb3afb7924dcee63aab1a81bf1b7e0869546b9))
* add direct procurement filtering and chart enhancements ([e1811ac](https://github.com/DACA-Project/daca-fe/commit/e1811aca611f09d9eb1873e632dbfdae18df9610))
* add dynamic columns for frequent cobidders based on selected BINs ([dd46cd2](https://github.com/DACA-Project/daca-fe/commit/dd46cd22cf31a57649eac314f8fa973cc049425c))
* add fakt method support ([#28](https://github.com/DACA-Project/daca-fe/issues/28)) ([61f688b](https://github.com/DACA-Project/daca-fe/commit/61f688b8e642299aaa88468453874f5e5b772dd4))
* add FAQ page with indicator documentation ([f79a83e](https://github.com/DACA-Project/daca-fe/commit/f79a83e5d91ace110ebc3f7c313882e276071069))
* add frequent cobidders indicator page ([8a56fec](https://github.com/DACA-Project/daca-fe/commit/8a56fecd21687840293fd1358ac6ea01de9ecfcc))
* add frequent cobidders indicator page ([#98](https://github.com/DACA-Project/daca-fe/issues/98)) ([94462d0](https://github.com/DACA-Project/daca-fe/commit/94462d02857a0120336b8698c436ca656ea2003f))
* add hover cards for BINs ([#19](https://github.com/DACA-Project/daca-fe/issues/19)) ([13a491a](https://github.com/DACA-Project/daca-fe/commit/13a491a8a06a03f96c47310327379b499b97c030))
* add minimal dumping contract table ([15131ad](https://github.com/DACA-Project/daca-fe/commit/15131ad13053c195e277026e0b8e297d65cf8c7d))
* add new indicator Company_Indicators ([220790d](https://github.com/DACA-Project/daca-fe/commit/220790d06bcb012e8bba587bd5980a29ef137edd))
* add normalized charts and improve analytics visualization ([8fa2ff8](https://github.com/DACA-Project/daca-fe/commit/8fa2ff80f9b0d2b036dd34070310eba3ebecbb1d))
* add posthog ([86324ac](https://github.com/DACA-Project/daca-fe/commit/86324ac4f33125d52db15e250f000a1827e0b412))
* add settings page with connected accounts section ([#63](https://github.com/DACA-Project/daca-fe/issues/63)) ([a0bf024](https://github.com/DACA-Project/daca-fe/commit/a0bf024572656fc79f2832c55e59508de31a755b))
* add sever health checks on mount ([#84](https://github.com/DACA-Project/daca-fe/issues/84)) ([8e153b0](https://github.com/DACA-Project/daca-fe/commit/8e153b0c3eb19376a4b0eedb5d2b9bb50d8a1066))
* add sorting options ([45d63de](https://github.com/DACA-Project/daca-fe/commit/45d63de8eb94009096fdee74906273a5e1f04ade))
* add tenge symbol and make company name link to goszakup ([36c5857](https://github.com/DACA-Project/daca-fe/commit/36c5857e972067637c6cc3af141ae2360d787326))
* add test daca-host ([db12d4b](https://github.com/DACA-Project/daca-fe/commit/db12d4bff527301c8be661c975ad321faa7b8b55))
* add toggle-group component ([17fad1f](https://github.com/DACA-Project/daca-fe/commit/17fad1fec214f1cdbcb0787b7c1f8c15cffabbce))
* add token refresh mechanism ([1a91aa3](https://github.com/DACA-Project/daca-fe/commit/1a91aa3d12101fbe6362e898e953eede0e843fbf))
* add visualization section with unified analytics charts ([206391e](https://github.com/DACA-Project/daca-fe/commit/206391ede2472937eae8595cc4c407c842581186))
* add vue-query-devtools ([8747fba](https://github.com/DACA-Project/daca-fe/commit/8747fba8f9c67759de697b863ec48978d871c8b6))
* add YearPicker to CustomerSupplierPair and FrequentCobidders tables ([93d6f0e](https://github.com/DACA-Project/daca-fe/commit/93d6f0ebc07be310ee39f2965b028c84ff6b72f3))
* **admin:** add assignee selection for status changes ([5e1790b](https://github.com/DACA-Project/daca-fe/commit/5e1790b178a2ea939d64416b6e25224e13ae937e))
* **admin:** add backend search and user name editing ([55fe4c8](https://github.com/DACA-Project/daca-fe/commit/55fe4c8929930102998c13dec255a6f7b996f02a))
* **admin:** add database stats table and improve UI ([8ad3eba](https://github.com/DACA-Project/daca-fe/commit/8ad3eba52fb6d973b64912e468fefbf3f6b88bdb))
* **admin:** add recent user actions section ([3f83444](https://github.com/DACA-Project/daca-fe/commit/3f83444f5ee8c6774a794ff1acc8df256206561f))
* **admin:** add REGION_UNSPECIFIED to regions list ([01882af](https://github.com/DACA-Project/daca-fe/commit/01882af368077ab155d72dcc416583fb90f5c738))
* **admin:** add status change modal and reorder sections ([3f860e8](https://github.com/DACA-Project/daca-fe/commit/3f860e869adc19c6d72afd6043df1674e610a834))
* **admin:** add users management ([a6e768f](https://github.com/DACA-Project/daca-fe/commit/a6e768f3ca8eef5a8bf4b2dcc59610eab059230a))
* **analytics:** add year range selectors and early year toggle ([3ac3438](https://github.com/DACA-Project/daca-fe/commit/3ac34380988def763095a22c7fa05a80f2ccc20d))
* **anomalous_prices:** display dual median prices with deviations ([4bfcd0c](https://github.com/DACA-Project/daca-fe/commit/4bfcd0cd2f87257a59fa3aff4b56e89f1b0e8b22))
* **anomalous_prices:** use HoverCard for ENS-TRU name tooltip ([bf531d5](https://github.com/DACA-Project/daca-fe/commit/bf531d501d9fd813f3c291cff0c0b1a0859701d5))
* **api:** update OpenAPI schema with anomalous prices endpoints from test environment ([7f023b6](https://github.com/DACA-Project/daca-fe/commit/7f023b62c3ceabdc99feb22bd9705ec98025dc95))
* **auth:** add remember me checkbox to login page ([674cb8c](https://github.com/DACA-Project/daca-fe/commit/674cb8cbce7e9215f1c0fab465069a02d873b932))
* authorization! ([26e9cad](https://github.com/DACA-Project/daca-fe/commit/26e9cad1294395353ede2af1df71f3a3bbea3672))
* **bin-filter:** add BinFilterModal component for filtering by BIN ([10bc11d](https://github.com/DACA-Project/daca-fe/commit/10bc11dcfdbb1a23c66b0305c88eb1310ad790e7))
* **cobidders:** introduce CobiddersPercentageModal component for displaying participant percentages ([10bc11d](https://github.com/DACA-Project/daca-fe/commit/10bc11dcfdbb1a23c66b0305c88eb1310ad790e7))
* **company_indicators:** show joint bidders as X/Y (A,B) with tooltips ([611d761](https://github.com/DACA-Project/daca-fe/commit/611d761e10985c9baa32c75c35a1410e58cce576))
* **company-indicators:** add summary cards and clickable ID navigation ([eb0b072](https://github.com/DACA-Project/daca-fe/commit/eb0b07203de734fc428424bf9f1916228f1a2b26))
* **company-indicators:** remove created date column ([3de6927](https://github.com/DACA-Project/daca-fe/commit/3de6927d81c3a627839c831c3dce3d3160012055))
* **contract_fragmentation:** use separate TRU desc fields in tooltip ([fd6ebf6](https://github.com/DACA-Project/daca-fe/commit/fd6ebf60c43e4e0fa13a6c916296459265b93f94))
* enhance admin panel with user management features ([3588e82](https://github.com/DACA-Project/daca-fe/commit/3588e822d64fbb29e0c40dc63ae6cbf546493d0d))
* enhance AnomalousPricesTable with TRU code filtering ([dd46cd2](https://github.com/DACA-Project/daca-fe/commit/dd46cd22cf31a57649eac314f8fa973cc049425c))
* enhance company indicators with detailed info and fix routing ([0b44943](https://github.com/DACA-Project/daca-fe/commit/0b449437883bae4ef8da9e9b6dea799e9cf8bf94))
* **frontend:** add anomalous prices indicator page ([526e6a5](https://github.com/DACA-Project/daca-fe/commit/526e6a5f0b985101b83bf780f3bead7bc8706451))
* **home:** add analyst workbench home page ([f3b8b4b](https://github.com/DACA-Project/daca-fe/commit/f3b8b4b296368acaa213e78f75161e6b9561d480))
* **home:** show region name in recent decisions block ([bc41187](https://github.com/DACA-Project/daca-fe/commit/bc411873919fe173d73690e498cb6b26d9015263))
* implement theme switching and loading skeleton for login page ([bfb6daa](https://github.com/DACA-Project/daca-fe/commit/bfb6daab32b7fabe2762a8fe6599c545d8a727e2))
* improve dashboard UI and add query caching ([79032e6](https://github.com/DACA-Project/daca-fe/commit/79032e6dcb962af0d367738216280d21c501f1d7))
* improve tables with mono font and goszakup integration ([4f16e83](https://github.com/DACA-Project/daca-fe/commit/4f16e83a0ddcefd2710757be80f668e4cf384cf3))
* improve visualization with year hiding and pair switcher ([41772e0](https://github.com/DACA-Project/daca-fe/commit/41772e0748b3a658e8da63bad6e30d8a3cdb5ef5))
* **IndicatorActionMenu:** add indicator actions support ([be4f0b3](https://github.com/DACA-Project/daca-fe/commit/be4f0b396401cc1c1f235ccf6b8dc1f037196f3b))
* **indicator:** add status filter to all indicator tables ([6202933](https://github.com/DACA-Project/daca-fe/commit/6202933afaa24f5adcd90ce3d901ec28e2f60cbb))
* **indicators:** add anomalous prices table with deviation type filter ([4a29545](https://github.com/DACA-Project/daca-fe/commit/4a295458cf6b8ba7f9761cc2cc39271c3085400f))
* **indicators:** add option to return indicator to IN_REVIEW status ([492be3d](https://github.com/DACA-Project/daca-fe/commit/492be3dfaf365ef4fdf54d6e0b390b9e05f1a327))
* **indicators:** add option to return indicator to IN_REVIEW status ([1ad5079](https://github.com/DACA-Project/daca-fe/commit/1ad5079ba9c667036b5d8fc5488cfcd44cc8988c))
* introduce contract diffs dialog ([16ea7f0](https://github.com/DACA-Project/daca-fe/commit/16ea7f04a4f5ab7d6086aa46b82e12cada8a7095))
* introduce dev-tools ([33f57e3](https://github.com/DACA-Project/daca-fe/commit/33f57e3725d2447ad975b0fd5c0a652c57dd10fa))
* introduce dumping contracts table ([#44](https://github.com/DACA-Project/daca-fe/issues/44)) ([88cb002](https://github.com/DACA-Project/daca-fe/commit/88cb002177689d365882845814d86bd8b9aabce9))
* introduce indicator unloads ([#18](https://github.com/DACA-Project/daca-fe/issues/18)) ([6853c1d](https://github.com/DACA-Project/daca-fe/commit/6853c1dc631c07a206cb7e3d6e90c529c68e8234))
* introduce split search ([#38](https://github.com/DACA-Project/daca-fe/issues/38)) ([2ab5aff](https://github.com/DACA-Project/daca-fe/commit/2ab5aff0e3d372215aba13cda15548559b364203))
* introduce type-safe fetching ([#34](https://github.com/DACA-Project/daca-fe/issues/34)) ([d0e2c28](https://github.com/DACA-Project/daca-fe/commit/d0e2c2835eab56e5bda92f8d728e760d9939d285))
* kalovaya implementation of search ([56f6206](https://github.com/DACA-Project/daca-fe/commit/56f6206a5d50552a85166669d58e3b7249f038b5))
* links to customer/supplier ([0208a28](https://github.com/DACA-Project/daca-fe/commit/0208a280309680760a75aa6ab69436edbf89a871))
* make visualization public and improve FAQ ([0645a29](https://github.com/DACA-Project/daca-fe/commit/0645a29b7500e91454faab06a25b90da2d5b6ae7))
* remove anomalous prices indicator and add status badge with hover card ([b683fd6](https://github.com/DACA-Project/daca-fe/commit/b683fd6b918ce7c152e9b8db53b2368e5e0084d0))
* show news support and tgbot urls in footer ([223f4fe](https://github.com/DACA-Project/daca-fe/commit/223f4fe9fc07e939c0c1001c64d121bcf034a9a8))
* show settings icon only for latest indicator action ([4531e44](https://github.com/DACA-Project/daca-fe/commit/4531e4489e8541a33dfdb4da7fd5cd172ad450e0))
* support searching and unloads in dumping contracts ([581c78c](https://github.com/DACA-Project/daca-fe/commit/581c78c08fe14e26cfc2471d9afbf8eb645f1e62))
* theme switcher ([e8d6df0](https://github.com/DACA-Project/daca-fe/commit/e8d6df08ca62a5aafda4bdec06a49a9205032cba))
* third indicator ([e434b86](https://github.com/DACA-Project/daca-fe/commit/e434b86509c8c009042396db3b9ee292b968e5df))
* toast if incorrect login or password entered ([c2633cb](https://github.com/DACA-Project/daca-fe/commit/c2633cbe5d58102f3feb94e935d0d10e32143a3f))
* **ui:** add AQ favicon SVG icon ([06d6710](https://github.com/DACA-Project/daca-fe/commit/06d67109427156f2a188c6a4b4b3df49bd96ca71))
* **ui:** improve admin panel and add environment switcher ([7e1b645](https://github.com/DACA-Project/daca-fe/commit/7e1b645e6356dbc8467a5bfba4dcd10c9623f909))
* **ui:** improve overall frontend design and polish ([2a9dfa0](https://github.com/DACA-Project/daca-fe/commit/2a9dfa0a7ae48c6affbf055fba301f1ca26a0e43))
* **unloads:** UX improvements - remove ID, add loading state ([#108](https://github.com/DACA-Project/daca-fe/issues/108)) ([6a0a4b7](https://github.com/DACA-Project/daca-fe/commit/6a0a4b70ddadacf131aa0ae0b3f1f308dd49427d))
* update FrequentCobiddersTable UI with +/- participant buttons ([f8a0499](https://github.com/DACA-Project/daca-fe/commit/f8a049934858c5ae6fe856f659e04c913532969c))
* update health check logic and maintenance routing ([dd46cd2](https://github.com/DACA-Project/daca-fe/commit/dd46cd22cf31a57649eac314f8fa973cc049425c))
* upgrade ui ([960c0cb](https://github.com/DACA-Project/daca-fe/commit/960c0cbbef524aade6a110f98cdcca03689d196a))
* **visualization:** add legend reset and improve UX ([9c2f093](https://github.com/DACA-Project/daca-fe/commit/9c2f093e047595bbc81768c1a22e76e14db207aa))
* **visualization:** add visualization dashboard with ECharts ([fd75d07](https://github.com/DACA-Project/daca-fe/commit/fd75d07c5cf8022d130bf294cb6edeba57841a7e))
* **visualization:** add year toggle and normalized views ([d753f3d](https://github.com/DACA-Project/daca-fe/commit/d753f3d479b71d093e82d72213e97fca5180ac4e))
* **visualization:** improve regional analysis sorting and add trends normalization ([22041ff](https://github.com/DACA-Project/daca-fe/commit/22041fff5bff1e3f74a62e35c7357eb3163ab729))


### Bug Fixes

* **account:** remove dark background from telegram icon ([f4aadfa](https://github.com/DACA-Project/daca-fe/commit/f4aadfacde64b05fef27ab48bf1fd0a8a2267b56))
* adapt auth schema changes ([f17c588](https://github.com/DACA-Project/daca-fe/commit/f17c588b38346e689b3f15c440583c605f16bbc7))
* adapt posthog changes ([6586628](https://github.com/DACA-Project/daca-fe/commit/65866289d84bf715c80f1e23d0b3300a11cedf81))
* adaptive ([8621604](https://github.com/DACA-Project/daca-fe/commit/8621604408800fadae793a08cad5ff1f23f3d67e))
* add backend indicator name mapping for activity display ([0dbc741](https://github.com/DACA-Project/daca-fe/commit/0dbc7418be70b19724e8cf8b649c19cd73448b8c))
* add gap in header ([77e3d67](https://github.com/DACA-Project/daca-fe/commit/77e3d67a59ab5967e1846c087d4fd88d3d8f88e7))
* add missing catch error handler ([e28fd14](https://github.com/DACA-Project/daca-fe/commit/e28fd1473a8bf67f19125732ceaeb2327b4c1f87))
* add missing import ([168e391](https://github.com/DACA-Project/daca-fe/commit/168e3912e584b568ba946a88113b06588c58fa6a))
* add posthog proxy ([30e90cd](https://github.com/DACA-Project/daca-fe/commit/30e90cdc2918e8014885852caf69107b76da32df))
* add unload indicator label ([aef00dd](https://github.com/DACA-Project/daca-fe/commit/aef00dd5c7d9db874a9c137600892bc7097e0805))
* admin panel card heights and DevTools position ([a412239](https://github.com/DACA-Project/daca-fe/commit/a41223957280205466db63e02e1c41ef1b160947))
* **admin:** rename REGION_UNSPECIFIED label to 'Не определённый регион' ([9d2cd2f](https://github.com/DACA-Project/daca-fe/commit/9d2cd2fee3c0e9eb7fc1e6196c688b65da6719d6))
* align table columns better ([5282bc6](https://github.com/DACA-Project/daca-fe/commit/5282bc69a69e7dad3650a206e88c224c3f3619b1))
* **analytics:** improve toYear selector reactivity ([4096b6d](https://github.com/DACA-Project/daca-fe/commit/4096b6dbaa275e1d4ff62f7b7539d43dbf29b0de))
* **anomalous-prices:** fix text overlay in BIN columns ([0d111e7](https://github.com/DACA-Project/daca-fe/commit/0d111e7255a29c557937e4e21ff1a98ec5532852))
* auth ([5b0404f](https://github.com/DACA-Project/daca-fe/commit/5b0404f872b1b0227565d36028480d680b4e28f2))
* auth refresh token + fix third indicator ([d489444](https://github.com/DACA-Project/daca-fe/commit/d4894442d01c59f45d9fb5743bd48f5994246169))
* **auth:** call `queryClient` in a `vue` context ([d09acca](https://github.com/DACA-Project/daca-fe/commit/d09acca6c616349e9cc0629ff0ff69c90df2a18a))
* authorization fixed ([1512498](https://github.com/DACA-Project/daca-fe/commit/15124984c8f92adc73f932a46c8f26b9d39642e4))
* buildable stuff ([17c35f6](https://github.com/DACA-Project/daca-fe/commit/17c35f673ae12a22a22a4730ab155fcc2186c5ad))
* bump version ([87c24e4](https://github.com/DACA-Project/daca-fe/commit/87c24e476cf70b4c7f3cb881fcb41dea2471be00))
* change api bindings ([060bb35](https://github.com/DACA-Project/daca-fe/commit/060bb351a6e1c234269df676786840ae2f4a4689))
* change client version ui ([3d4036f](https://github.com/DACA-Project/daca-fe/commit/3d4036ff7ccf1b99952f5c6aa3a837ef29f1d4bb))
* change development server URL ([0830de2](https://github.com/DACA-Project/daca-fe/commit/0830de276fa9db31f7201e8ac3d840996aec8e08))
* change filed titles ([3ca746f](https://github.com/DACA-Project/daca-fe/commit/3ca746f3dbaf8ba14b69c3f16e1bd2056a9bff84))
* change header and layout ([8ceee47](https://github.com/DACA-Project/daca-fe/commit/8ceee478e6fcc19532fb61f9350dc91528bc44b3))
* change indicator name ([b9bc990](https://github.com/DACA-Project/daca-fe/commit/b9bc990e3934354523d2f00950d7cc1ccd5a9d70))
* change indicator names ([#24](https://github.com/DACA-Project/daca-fe/issues/24)) ([b1c38df](https://github.com/DACA-Project/daca-fe/commit/b1c38dfd837937328e2703a8ec0d76f370f2066a))
* change pagination ([425b147](https://github.com/DACA-Project/daca-fe/commit/425b1470c5e71b813e46ee41b5dae4b74d0cf6e8))
* change production env ([6442b86](https://github.com/DACA-Project/daca-fe/commit/6442b86fc9d1fb9dc5f2b886d26d4a890530e0bf))
* change storage key ([121a6a1](https://github.com/DACA-Project/daca-fe/commit/121a6a12b90da843cdaec2a5a42ed4a9fa0236d4))
* change title ([445c837](https://github.com/DACA-Project/daca-fe/commit/445c837c51a6e0338d12d76c4181619a67b70ade))
* change user dropdown ([a64b9ef](https://github.com/DACA-Project/daca-fe/commit/a64b9efc76ea5de378c967277e0df2ec82b9276c))
* change wording ([3e0ef0a](https://github.com/DACA-Project/daca-fe/commit/3e0ef0a4c1a23135ee8cad327eca7f43a6803a80))
* **chart:** show exact numbers in partnership chart tooltip ([0ecc7e9](https://github.com/DACA-Project/daca-fe/commit/0ecc7e9ffeacdb9fbf2c59e8a2c44fb2b990053e))
* clean up stuff ([9b69686](https://github.com/DACA-Project/daca-fe/commit/9b69686db5f0258563f46a4c832edabc336a821f))
* clear method on unmount ([0479901](https://github.com/DACA-Project/daca-fe/commit/0479901240bec5de7ea336d19e35679b0edd803f))
* columns in contractdifftable ([#22](https://github.com/DACA-Project/daca-fe/issues/22)) ([bab5f59](https://github.com/DACA-Project/daca-fe/commit/bab5f59c65a6eefaa9639829a884b17abd3e4e93))
* **company_indicators:** rename 'Вы' to 'Компания' and add tender participant role ([f156beb](https://github.com/DACA-Project/daca-fe/commit/f156bebef09442545720193524abe913bb446c9b))
* **company_indicators:** rename 'Контрагент' to 'Партнер' in table header ([c0bea4c](https://github.com/DACA-Project/daca-fe/commit/c0bea4c5f557a135bae15c4af8660d7b5067b0ec))
* **company-indicators:** fix display format and add caching ([948e0de](https://github.com/DACA-Project/daca-fe/commit/948e0de536b76b4f8794662aef0364118699e8ba))
* **company-indicators:** fix table header overlap and indicator labels ([3e75818](https://github.com/DACA-Project/daca-fe/commit/3e758182c67d57f3845f00f647186dd3ffb3dc67))
* **CompanyIndicatorsTable:** fix indicator labels and add yearly counts ([8f50878](https://github.com/DACA-Project/daca-fe/commit/8f5087804513135670b30dbf435f310ef7f09041))
* constrain users card to match registration card height ([6015e9a](https://github.com/DACA-Project/daca-fe/commit/6015e9a5cfc5de1d02bdb35224f10579e1eeabc9))
* **contract_fragmentation:** enable sorting functionality ([d70c720](https://github.com/DACA-Project/daca-fe/commit/d70c720329dcae3d847464c750d28ae382fe95ee))
* correct eslint errors ([1681acf](https://github.com/DACA-Project/daca-fe/commit/1681acf875ffdd17ba1c25a0411e14d235ca24b8))
* dashboard year picker - default to all time, add 2016-current year range ([69660ed](https://github.com/DACA-Project/daca-fe/commit/69660ed08127dafce4d2cdac26f5ef5de6a8e362))
* dedupe deps ([e82b7cf](https://github.com/DACA-Project/daca-fe/commit/e82b7cf83a1e4f411143340ac4a23400c6b36eaf))
* **deps:** remove tailwindcss-animate ([30ed132](https://github.com/DACA-Project/daca-fe/commit/30ed132f0161d5b7dc3ec31b00e8c4f5404f2b71))
* disable refetchOnWindowFocus by default ([0f6bc93](https://github.com/DACA-Project/daca-fe/commit/0f6bc93706b1bfd60ecb7032417b5b8cf0379695))
* display searchText in unloads better ([1e2db1c](https://github.com/DACA-Project/daca-fe/commit/1e2db1c349d782713f5c9ff21c5138d8d97dbddf))
* **DownloadButton:** allow unlimited downloads ([627c2d4](https://github.com/DACA-Project/daca-fe/commit/627c2d430c7eb1906132e0fe8e18b87414899f2b))
* fallback to cf commit sha ([b5de1b4](https://github.com/DACA-Project/daca-fe/commit/b5de1b46e52bde06f19483308bc042213cf33516))
* fetch user on mount ([55400d0](https://github.com/DACA-Project/daca-fe/commit/55400d0cedf5dea22f5ac271a8316b638356283e))
* format classes ([69f67a9](https://github.com/DACA-Project/daca-fe/commit/69f67a9b9b0905a28d0464d71044ad4f774084c3))
* format currency poprely ([ef3df55](https://github.com/DACA-Project/daca-fe/commit/ef3df55fc4c60031a1407e41ddc3f8090bbe5d70))
* format percent ([7a0e27b](https://github.com/DACA-Project/daca-fe/commit/7a0e27bd03d9bbe71278fadadc2a9d919615418d))
* format percents properly ([1c7f8d5](https://github.com/DACA-Project/daca-fe/commit/1c7f8d569e382d40fa3bd146a43b25cda518fc8a))
* fuck dev on prod ([64726fe](https://github.com/DACA-Project/daca-fe/commit/64726feb152819480fe45c2f80ac93218c0f8c65))
* fucking docker ([eb45fe5](https://github.com/DACA-Project/daca-fe/commit/eb45fe540fadf65027a1fcf18795a8d3926e6d78))
* get SERVER_URL from envs ([d573cb1](https://github.com/DACA-Project/daca-fe/commit/d573cb1c57747f2e577cdb6b2fff89da4f7bda3b))
* handle private queries invalidation properly ([55f5fbd](https://github.com/DACA-Project/daca-fe/commit/55f5fbd18e409b760d3bfa39caaf5b1219972fc4))
* **home:** improve dashboard UX and fix redirect statuses ([446f5bd](https://github.com/DACA-Project/daca-fe/commit/446f5bd6bad9c62220a93fe664b10653e5ba6724))
* **home:** improve UI consistency for activity and decisions sections ([756181f](https://github.com/DACA-Project/daca-fe/commit/756181ff702054830d4629cdf995eb5bead36887))
* identify login as name ([04fb9c5](https://github.com/DACA-Project/daca-fe/commit/04fb9c54a6058074dbaba1e949fb271ac5d43dc9))
* improve company indicators UX and uniform table columns ([b6cb97a](https://github.com/DACA-Project/daca-fe/commit/b6cb97a357e4e6cfa736f05673f8c09fdf200188))
* improve table column sizes and update status badge labels ([7965734](https://github.com/DACA-Project/daca-fe/commit/7965734c136ba0657bd9190960a706d1572d009e))
* increase the number of items displayed in home page summary ([dd46cd2](https://github.com/DACA-Project/daca-fe/commit/dd46cd22cf31a57649eac314f8fa973cc049425c))
* **logo:** update favicon colors and increase login logo size ([b68123f](https://github.com/DACA-Project/daca-fe/commit/b68123f98cbfc3e1ada55729609669551c9bdb71))
* logout on 401 ([bcb3c94](https://github.com/DACA-Project/daca-fe/commit/bcb3c9473572a0b6e6ca0f97e261945cd4813b12))
* move FAQ as separate menu item and rename to Справка ([4bef677](https://github.com/DACA-Project/daca-fe/commit/4bef677ee78fdc6eaae6c0571d8ad429ccd5943f))
* na durachka ([01d76a5](https://github.com/DACA-Project/daca-fe/commit/01d76a577d6d9366deb9823e2f36176bf7a59962))
* ports for preview ([8a4b61b](https://github.com/DACA-Project/daca-fe/commit/8a4b61b4be918956fad7e0a092ca68c0657b5588))
* preserve URL query params on navigation ([9e73d43](https://github.com/DACA-Project/daca-fe/commit/9e73d43ea4a6aca77f668540b2617ad7f0a222c1))
* refresh token only for authorized users ([fb820cd](https://github.com/DACA-Project/daca-fe/commit/fb820cd4f78ed98591ed0e7eff68c9254c7ca47f))
* regenerate api schema ([fc6ed18](https://github.com/DACA-Project/daca-fe/commit/fc6ed188251e51e013237080a123710e7ba86e67))
* remove act types column from problematic contracts table ([7646319](https://github.com/DACA-Project/daca-fe/commit/7646319506c94cd5063e7b9b79db592b69a46930))
* remove container padding override ([d4c3465](https://github.com/DACA-Project/daca-fe/commit/d4c346584e2282a01a746eea5d4da9113f51d464))
* remove stuff ([b02258b](https://github.com/DACA-Project/daca-fe/commit/b02258baf71b6693c79d32da59c0c1524212295d))
* remove unused currentYear variable ([461f95d](https://github.com/DACA-Project/daca-fe/commit/461f95d693e09068f81402d986e95f75b88d3cb6))
* remove unused shit ([8933eb8](https://github.com/DACA-Project/daca-fe/commit/8933eb848932d14e1d9ff32658608ca8c008d862))
* rename DACA to AdalQarau ([3ae2d37](https://github.com/DACA-Project/daca-fe/commit/3ae2d373c27f526bee083813ce539f65318239b8))
* rename goszakup lib ([5957aa7](https://github.com/DACA-Project/daca-fe/commit/5957aa71e9d7240dc0621505a9ec0eb11fcfa0fa))
* rename logout button ([940865d](https://github.com/DACA-Project/daca-fe/commit/940865de9b550d61cd7b1b04b478d8eae8c2f4d8))
* required changes ([#15](https://github.com/DACA-Project/daca-fe/issues/15)) ([1b73b02](https://github.com/DACA-Project/daca-fe/commit/1b73b02b1022c41273ba3b4e6190d9c093bcb93c))
* reset page on search ([d8b2533](https://github.com/DACA-Project/daca-fe/commit/d8b2533f69cd6f50c63d174051e92141bdde4bf9))
* reset year on page switch ([7041ea7](https://github.com/DACA-Project/daca-fe/commit/7041ea7aef66873eaeb72be3d15569fc109233e1))
* resolve import issue ([8dcf266](https://github.com/DACA-Project/daca-fe/commit/8dcf266d5547769afccf9c4658bc0e5bce827985))
* restore admin user actions and fix table column overlap ([70f964e](https://github.com/DACA-Project/daca-fe/commit/70f964ea04f2fd4962c4088a91bc3c4f3bc98af4))
* return indicator action menu ([e0048da](https://github.com/DACA-Project/daca-fe/commit/e0048da1398e746bebf72e6ce5a0c7bd5e0feaab))
* revert .env.production ([e4cb96b](https://github.com/DACA-Project/daca-fe/commit/e4cb96b9249dbb675bdee54a252220c5bf642ea5))
* scale up button ([3114ce7](https://github.com/DACA-Project/daca-fe/commit/3114ce7d54fda8fd08f82623af43b3224cdf30c1))
* **security:** address multiple security and validation issues ([#106](https://github.com/DACA-Project/daca-fe/issues/106)) ([d61a442](https://github.com/DACA-Project/daca-fe/commit/d61a442cc4be3756280b61659f436b0fc1e40dc5))
* set api.daca.kz to .env.production ([59ff5a0](https://github.com/DACA-Project/daca-fe/commit/59ff5a005f341a7b57993e40336c9a05d8a375e9))
* set as-child ([0131377](https://github.com/DACA-Project/daca-fe/commit/0131377a33689950946737af08327da7376dc943))
* set proper device width ([b043e66](https://github.com/DACA-Project/daca-fe/commit/b043e66414aa31c85822eeb46fd19f7eb695775a))
* setup app auth ([7374684](https://github.com/DACA-Project/daca-fe/commit/7374684cad9c3bdbb6e52ba419ab113d4695c1ab))
* show anomalous prices on dashboard and fix column overlap ([c45072e](https://github.com/DACA-Project/daca-fe/commit/c45072e205642e31707466437ce27326d90fdb0e))
* show dev tools on stage ([7111443](https://github.com/DACA-Project/daca-fe/commit/7111443ca8ffd0b76c058769fd897e6dc0e8d18a))
* show footer on login page ([fba0643](https://github.com/DACA-Project/daca-fe/commit/fba06430c2b3bf7afbe1196ee22e27814dcd4c7f))
* show mode in footer ([d31f0ca](https://github.com/DACA-Project/daca-fe/commit/d31f0ca203f66ba5017fc0c6b525711ab27bb5b5))
* simplify identify ([26dad79](https://github.com/DACA-Project/daca-fe/commit/26dad79db3982c63769cf29e132e003d0e1e5b98))
* sync api schema ([bc39726](https://github.com/DACA-Project/daca-fe/commit/bc397265161b5c06d06814790a05dfeb0ece83f0))
* tables structure ([2306bca](https://github.com/DACA-Project/daca-fe/commit/2306bcabf76235445902f62cfe0247bea6c2af43))
* test ([6cce8e7](https://github.com/DACA-Project/daca-fe/commit/6cce8e76ad4cb9910d3dc8bac8c73c9964009ccb))
* trigger release ([e7ec3d9](https://github.com/DACA-Project/daca-fe/commit/e7ec3d9fa0f89dc038b4b0134982b61858685420))
* tsc ([cee63f3](https://github.com/DACA-Project/daca-fe/commit/cee63f38a818808fd548168895791dd77c384faf))
* UI improvements and frequent cobidders cleanup ([fc23be6](https://github.com/DACA-Project/daca-fe/commit/fc23be606403e8a91182aa1bcfbe0ac37e48e7a3))
* **ui:** fix gear overlap and admin panel scroll ([fc859e4](https://github.com/DACA-Project/daca-fe/commit/fc859e49e594c884dba2ebc925dbbe127246d494))
* **ui:** improve sidebar, admin panel, and layout ([5cabed7](https://github.com/DACA-Project/daca-fe/commit/5cabed7b917072bf9649b2537e83946b4abe449a))
* **ui:** improve TRU code tooltip layout ([2b53012](https://github.com/DACA-Project/daca-fe/commit/2b530124b65311dbf497bb4e5e2265c4cfb64698))
* **ui:** update favicon to neutral gray for better theme compatibility ([30cccf2](https://github.com/DACA-Project/daca-fe/commit/30cccf21d3ebc6ce01513924766cd7d5cccf3638))
* **ui:** various login page and dev tools fixes ([913a190](https://github.com/DACA-Project/daca-fe/commit/913a190931fed74c33276f99d2905e95f4572c25))
* **unloads:** redirect to unloads page after creating unload ([80553e1](https://github.com/DACA-Project/daca-fe/commit/80553e17efbedeea4ddf44aa69ba2e124d22c195))
* update css config ([59cdd71](https://github.com/DACA-Project/daca-fe/commit/59cdd71e3b21ea0c3ab61ceef99a4d6a798762a7))
* update dropdown styles ([05ff016](https://github.com/DACA-Project/daca-fe/commit/05ff0162cdc494725cf9eeefb5a3e383faa1ed48))
* update header ([85a1dc0](https://github.com/DACA-Project/daca-fe/commit/85a1dc02827167ba620d9033188758bac767ce22))
* update percent formatting logic ([fcfee07](https://github.com/DACA-Project/daca-fe/commit/fcfee0704c60181bfeadda00108abc9776a40bde))
* update pnpm-lock.yaml for echarts dependencies ([981823c](https://github.com/DACA-Project/daca-fe/commit/981823cfe9c028a5d9e32fa684b3249af630689d))
* update posthog api host ([d88f948](https://github.com/DACA-Project/daca-fe/commit/d88f94889003be624a2a0260c76a0966a638e940))
* update stage api ([83d0cc4](https://github.com/DACA-Project/daca-fe/commit/83d0cc4ab03d00e31ee76e2dcbd63c5382eca1f9))
* use actual sortOrder ([485d6c0](https://github.com/DACA-Project/daca-fe/commit/485d6c09806d73606b8bd95559c9763984f3509d))
* use correct frontend indicator names in FAQ page ([a973f0f](https://github.com/DACA-Project/daca-fe/commit/a973f0f346661fa1f611bf3d57952ec3023f3abc))
* use stage on previews ([7b45dd7](https://github.com/DACA-Project/daca-fe/commit/7b45dd7b1f5499d5952e762906b3a1d5df9c03fb))
* use swagger url for typegen ([67c7e10](https://github.com/DACA-Project/daca-fe/commit/67c7e1008d13c11db6325dde45e6b937a1acebdc))
* use versioned endpoints properly ([2593cab](https://github.com/DACA-Project/daca-fe/commit/2593cabde55f428272bec88a380a5ceb032917f8))
* users table fills available card space ([3a270b6](https://github.com/DACA-Project/daca-fe/commit/3a270b650ec7af227e5e30c9ad324b46b1dc0513))
* **visualization:** fix normalized toggle not updating chart ([5e09a0c](https://github.com/DACA-Project/daca-fe/commit/5e09a0cd6e1367c22aa8ca4dfa2cf8c2ccdd6454))


### Performance Improvements

* **visualization:** add query caching to prevent refetching ([3c8bdcf](https://github.com/DACA-Project/daca-fe/commit/3c8bdcf43e5a1997b99216dec2a73260753e77da))


### Reverts

* "fix: sync api schema" ([55bd229](https://github.com/DACA-Project/daca-fe/commit/55bd229363449e55f56d17d41e7e2dd851b5b2c6))
* restore original DevTools API switcher ([de68299](https://github.com/DACA-Project/daca-fe/commit/de68299ebaa304d957b15333f0252c423ecf731c))
* undo stuff to trigger release ([2b8b855](https://github.com/DACA-Project/daca-fe/commit/2b8b855c7f970a96bb12639dc191033d69655c7e))


### Miscellaneous Chores

* upgrade vite and vitest ([7c58b60](https://github.com/DACA-Project/daca-fe/commit/7c58b6052a4fca61f95418f9d5cc892f160a40c1))

## [4.13.0](https://github.com/DACA-Project/daca-fe/compare/v4.12.1...v4.13.0) (2026-01-19)


### Bug Fixes

* **ui:** improve TRU code tooltip layout ([2b53012](https://github.com/DACA-Project/daca-fe/commit/2b530124b65311dbf497bb4e5e2265c4cfb64698))

## 2.1.0 (2026-01-19)


### ⚠ BREAKING CHANGES

* adapt api changes ([#27](https://github.com/DACA-Project/daca-fe/issues/27))

### Features

* [#35](https://github.com/DACA-Project/daca-fe/issues/35) add trade method column ([#14](https://github.com/DACA-Project/daca-fe/issues/14)) ([11fd96f](https://github.com/DACA-Project/daca-fe/commit/11fd96fb1dee5dfa68925c465ab3f20a82c4ef3f))
* [v-0.0.1] introduce basic functional table ([8013396](https://github.com/DACA-Project/daca-fe/commit/80133963314c5d4a145d9bdab2a5a14a28cb9224))
* adapt api changes ([#27](https://github.com/DACA-Project/daca-fe/issues/27)) ([dca5242](https://github.com/DACA-Project/daca-fe/commit/dca5242005b89b441a98d5256afd5541ce858227))
* add admin panel with user registration ([2e74b65](https://github.com/DACA-Project/daca-fe/commit/2e74b65e000ab217e743e30c0bb87f440f2073a9))
* add all-time toggle for regional analytics charts ([b45df88](https://github.com/DACA-Project/daca-fe/commit/b45df881ed03271b738fa31b28d34d345212455b))
* add analytics page with temporal trends and regional distribution charts ([d83a6da](https://github.com/DACA-Project/daca-fe/commit/d83a6da77ebc446a878e803eca5ff3d1958340f3))
* add anomalous prices export and update UI components ([3e34aa2](https://github.com/DACA-Project/daca-fe/commit/3e34aa2198f0835f2616392dd379256d1a81cd76))
* add caching configuration for analytics chart queries ([cc2198e](https://github.com/DACA-Project/daca-fe/commit/cc2198ec86196f0caa0679faf05dd7a8c62e9c3e))
* add card compoment ([d15c39c](https://github.com/DACA-Project/daca-fe/commit/d15c39ceb3a5a58592115cf343fc92460f305acd))
* add CI/CD workflow for deployment and Docker setup ([aacfa72](https://github.com/DACA-Project/daca-fe/commit/aacfa728d9c6a9170371dccbcbca35197c1e5fe5))
* add CobiddersPercentageModal to indicator entity exports ([dd46cd2](https://github.com/DACA-Project/daca-fe/commit/dd46cd22cf31a57649eac314f8fa973cc049425c))
* add contract fragmentation indicator page ([d8fb3af](https://github.com/DACA-Project/daca-fe/commit/d8fb3afb7924dcee63aab1a81bf1b7e0869546b9))
* add direct procurement filtering and chart enhancements ([e1811ac](https://github.com/DACA-Project/daca-fe/commit/e1811aca611f09d9eb1873e632dbfdae18df9610))
* add dynamic columns for frequent cobidders based on selected BINs ([dd46cd2](https://github.com/DACA-Project/daca-fe/commit/dd46cd22cf31a57649eac314f8fa973cc049425c))
* add fakt method support ([#28](https://github.com/DACA-Project/daca-fe/issues/28)) ([61f688b](https://github.com/DACA-Project/daca-fe/commit/61f688b8e642299aaa88468453874f5e5b772dd4))
* add FAQ page with indicator documentation ([f79a83e](https://github.com/DACA-Project/daca-fe/commit/f79a83e5d91ace110ebc3f7c313882e276071069))
* add frequent cobidders indicator page ([8a56fec](https://github.com/DACA-Project/daca-fe/commit/8a56fecd21687840293fd1358ac6ea01de9ecfcc))
* add frequent cobidders indicator page ([#98](https://github.com/DACA-Project/daca-fe/issues/98)) ([94462d0](https://github.com/DACA-Project/daca-fe/commit/94462d02857a0120336b8698c436ca656ea2003f))
* add hover cards for BINs ([#19](https://github.com/DACA-Project/daca-fe/issues/19)) ([13a491a](https://github.com/DACA-Project/daca-fe/commit/13a491a8a06a03f96c47310327379b499b97c030))
* add minimal dumping contract table ([15131ad](https://github.com/DACA-Project/daca-fe/commit/15131ad13053c195e277026e0b8e297d65cf8c7d))
* add new indicator Company_Indicators ([220790d](https://github.com/DACA-Project/daca-fe/commit/220790d06bcb012e8bba587bd5980a29ef137edd))
* add normalized charts and improve analytics visualization ([8fa2ff8](https://github.com/DACA-Project/daca-fe/commit/8fa2ff80f9b0d2b036dd34070310eba3ebecbb1d))
* add posthog ([86324ac](https://github.com/DACA-Project/daca-fe/commit/86324ac4f33125d52db15e250f000a1827e0b412))
* add settings page with connected accounts section ([#63](https://github.com/DACA-Project/daca-fe/issues/63)) ([a0bf024](https://github.com/DACA-Project/daca-fe/commit/a0bf024572656fc79f2832c55e59508de31a755b))
* add sever health checks on mount ([#84](https://github.com/DACA-Project/daca-fe/issues/84)) ([8e153b0](https://github.com/DACA-Project/daca-fe/commit/8e153b0c3eb19376a4b0eedb5d2b9bb50d8a1066))
* add sorting options ([45d63de](https://github.com/DACA-Project/daca-fe/commit/45d63de8eb94009096fdee74906273a5e1f04ade))
* add tenge symbol and make company name link to goszakup ([36c5857](https://github.com/DACA-Project/daca-fe/commit/36c5857e972067637c6cc3af141ae2360d787326))
* add test daca-host ([db12d4b](https://github.com/DACA-Project/daca-fe/commit/db12d4bff527301c8be661c975ad321faa7b8b55))
* add toggle-group component ([17fad1f](https://github.com/DACA-Project/daca-fe/commit/17fad1fec214f1cdbcb0787b7c1f8c15cffabbce))
* add token refresh mechanism ([1a91aa3](https://github.com/DACA-Project/daca-fe/commit/1a91aa3d12101fbe6362e898e953eede0e843fbf))
* add visualization section with unified analytics charts ([206391e](https://github.com/DACA-Project/daca-fe/commit/206391ede2472937eae8595cc4c407c842581186))
* add vue-query-devtools ([8747fba](https://github.com/DACA-Project/daca-fe/commit/8747fba8f9c67759de697b863ec48978d871c8b6))
* add YearPicker to CustomerSupplierPair and FrequentCobidders tables ([93d6f0e](https://github.com/DACA-Project/daca-fe/commit/93d6f0ebc07be310ee39f2965b028c84ff6b72f3))
* **admin:** add assignee selection for status changes ([5e1790b](https://github.com/DACA-Project/daca-fe/commit/5e1790b178a2ea939d64416b6e25224e13ae937e))
* **admin:** add backend search and user name editing ([55fe4c8](https://github.com/DACA-Project/daca-fe/commit/55fe4c8929930102998c13dec255a6f7b996f02a))
* **admin:** add database stats table and improve UI ([8ad3eba](https://github.com/DACA-Project/daca-fe/commit/8ad3eba52fb6d973b64912e468fefbf3f6b88bdb))
* **admin:** add recent user actions section ([3f83444](https://github.com/DACA-Project/daca-fe/commit/3f83444f5ee8c6774a794ff1acc8df256206561f))
* **admin:** add REGION_UNSPECIFIED to regions list ([01882af](https://github.com/DACA-Project/daca-fe/commit/01882af368077ab155d72dcc416583fb90f5c738))
* **admin:** add status change modal and reorder sections ([3f860e8](https://github.com/DACA-Project/daca-fe/commit/3f860e869adc19c6d72afd6043df1674e610a834))
* **admin:** add users management ([a6e768f](https://github.com/DACA-Project/daca-fe/commit/a6e768f3ca8eef5a8bf4b2dcc59610eab059230a))
* **analytics:** add year range selectors and early year toggle ([3ac3438](https://github.com/DACA-Project/daca-fe/commit/3ac34380988def763095a22c7fa05a80f2ccc20d))
* **anomalous_prices:** display dual median prices with deviations ([4bfcd0c](https://github.com/DACA-Project/daca-fe/commit/4bfcd0cd2f87257a59fa3aff4b56e89f1b0e8b22))
* **anomalous_prices:** use HoverCard for ENS-TRU name tooltip ([bf531d5](https://github.com/DACA-Project/daca-fe/commit/bf531d501d9fd813f3c291cff0c0b1a0859701d5))
* **api:** update OpenAPI schema with anomalous prices endpoints from test environment ([7f023b6](https://github.com/DACA-Project/daca-fe/commit/7f023b62c3ceabdc99feb22bd9705ec98025dc95))
* **auth:** add remember me checkbox to login page ([674cb8c](https://github.com/DACA-Project/daca-fe/commit/674cb8cbce7e9215f1c0fab465069a02d873b932))
* authorization! ([26e9cad](https://github.com/DACA-Project/daca-fe/commit/26e9cad1294395353ede2af1df71f3a3bbea3672))
* **bin-filter:** add BinFilterModal component for filtering by BIN ([10bc11d](https://github.com/DACA-Project/daca-fe/commit/10bc11dcfdbb1a23c66b0305c88eb1310ad790e7))
* **cobidders:** introduce CobiddersPercentageModal component for displaying participant percentages ([10bc11d](https://github.com/DACA-Project/daca-fe/commit/10bc11dcfdbb1a23c66b0305c88eb1310ad790e7))
* **company_indicators:** show joint bidders as X/Y (A,B) with tooltips ([611d761](https://github.com/DACA-Project/daca-fe/commit/611d761e10985c9baa32c75c35a1410e58cce576))
* **company-indicators:** add summary cards and clickable ID navigation ([eb0b072](https://github.com/DACA-Project/daca-fe/commit/eb0b07203de734fc428424bf9f1916228f1a2b26))
* **company-indicators:** remove created date column ([3de6927](https://github.com/DACA-Project/daca-fe/commit/3de6927d81c3a627839c831c3dce3d3160012055))
* enhance admin panel with user management features ([3588e82](https://github.com/DACA-Project/daca-fe/commit/3588e822d64fbb29e0c40dc63ae6cbf546493d0d))
* enhance AnomalousPricesTable with TRU code filtering ([dd46cd2](https://github.com/DACA-Project/daca-fe/commit/dd46cd22cf31a57649eac314f8fa973cc049425c))
* enhance company indicators with detailed info and fix routing ([0b44943](https://github.com/DACA-Project/daca-fe/commit/0b449437883bae4ef8da9e9b6dea799e9cf8bf94))
* **frontend:** add anomalous prices indicator page ([526e6a5](https://github.com/DACA-Project/daca-fe/commit/526e6a5f0b985101b83bf780f3bead7bc8706451))
* **home:** add analyst workbench home page ([f3b8b4b](https://github.com/DACA-Project/daca-fe/commit/f3b8b4b296368acaa213e78f75161e6b9561d480))
* **home:** show region name in recent decisions block ([bc41187](https://github.com/DACA-Project/daca-fe/commit/bc411873919fe173d73690e498cb6b26d9015263))
* implement theme switching and loading skeleton for login page ([bfb6daa](https://github.com/DACA-Project/daca-fe/commit/bfb6daab32b7fabe2762a8fe6599c545d8a727e2))
* improve dashboard UI and add query caching ([79032e6](https://github.com/DACA-Project/daca-fe/commit/79032e6dcb962af0d367738216280d21c501f1d7))
* improve tables with mono font and goszakup integration ([4f16e83](https://github.com/DACA-Project/daca-fe/commit/4f16e83a0ddcefd2710757be80f668e4cf384cf3))
* improve visualization with year hiding and pair switcher ([41772e0](https://github.com/DACA-Project/daca-fe/commit/41772e0748b3a658e8da63bad6e30d8a3cdb5ef5))
* **IndicatorActionMenu:** add indicator actions support ([be4f0b3](https://github.com/DACA-Project/daca-fe/commit/be4f0b396401cc1c1f235ccf6b8dc1f037196f3b))
* **indicator:** add status filter to all indicator tables ([6202933](https://github.com/DACA-Project/daca-fe/commit/6202933afaa24f5adcd90ce3d901ec28e2f60cbb))
* **indicators:** add anomalous prices table with deviation type filter ([4a29545](https://github.com/DACA-Project/daca-fe/commit/4a295458cf6b8ba7f9761cc2cc39271c3085400f))
* **indicators:** add option to return indicator to IN_REVIEW status ([492be3d](https://github.com/DACA-Project/daca-fe/commit/492be3dfaf365ef4fdf54d6e0b390b9e05f1a327))
* **indicators:** add option to return indicator to IN_REVIEW status ([1ad5079](https://github.com/DACA-Project/daca-fe/commit/1ad5079ba9c667036b5d8fc5488cfcd44cc8988c))
* introduce contract diffs dialog ([16ea7f0](https://github.com/DACA-Project/daca-fe/commit/16ea7f04a4f5ab7d6086aa46b82e12cada8a7095))
* introduce dev-tools ([33f57e3](https://github.com/DACA-Project/daca-fe/commit/33f57e3725d2447ad975b0fd5c0a652c57dd10fa))
* introduce dumping contracts table ([#44](https://github.com/DACA-Project/daca-fe/issues/44)) ([88cb002](https://github.com/DACA-Project/daca-fe/commit/88cb002177689d365882845814d86bd8b9aabce9))
* introduce indicator unloads ([#18](https://github.com/DACA-Project/daca-fe/issues/18)) ([6853c1d](https://github.com/DACA-Project/daca-fe/commit/6853c1dc631c07a206cb7e3d6e90c529c68e8234))
* introduce split search ([#38](https://github.com/DACA-Project/daca-fe/issues/38)) ([2ab5aff](https://github.com/DACA-Project/daca-fe/commit/2ab5aff0e3d372215aba13cda15548559b364203))
* introduce type-safe fetching ([#34](https://github.com/DACA-Project/daca-fe/issues/34)) ([d0e2c28](https://github.com/DACA-Project/daca-fe/commit/d0e2c2835eab56e5bda92f8d728e760d9939d285))
* kalovaya implementation of search ([56f6206](https://github.com/DACA-Project/daca-fe/commit/56f6206a5d50552a85166669d58e3b7249f038b5))
* links to customer/supplier ([0208a28](https://github.com/DACA-Project/daca-fe/commit/0208a280309680760a75aa6ab69436edbf89a871))
* make visualization public and improve FAQ ([0645a29](https://github.com/DACA-Project/daca-fe/commit/0645a29b7500e91454faab06a25b90da2d5b6ae7))
* remove anomalous prices indicator and add status badge with hover card ([b683fd6](https://github.com/DACA-Project/daca-fe/commit/b683fd6b918ce7c152e9b8db53b2368e5e0084d0))
* show news support and tgbot urls in footer ([223f4fe](https://github.com/DACA-Project/daca-fe/commit/223f4fe9fc07e939c0c1001c64d121bcf034a9a8))
* show settings icon only for latest indicator action ([4531e44](https://github.com/DACA-Project/daca-fe/commit/4531e4489e8541a33dfdb4da7fd5cd172ad450e0))
* support searching and unloads in dumping contracts ([581c78c](https://github.com/DACA-Project/daca-fe/commit/581c78c08fe14e26cfc2471d9afbf8eb645f1e62))
* theme switcher ([e8d6df0](https://github.com/DACA-Project/daca-fe/commit/e8d6df08ca62a5aafda4bdec06a49a9205032cba))
* third indicator ([e434b86](https://github.com/DACA-Project/daca-fe/commit/e434b86509c8c009042396db3b9ee292b968e5df))
* toast if incorrect login or password entered ([c2633cb](https://github.com/DACA-Project/daca-fe/commit/c2633cbe5d58102f3feb94e935d0d10e32143a3f))
* **ui:** add AQ favicon SVG icon ([06d6710](https://github.com/DACA-Project/daca-fe/commit/06d67109427156f2a188c6a4b4b3df49bd96ca71))
* **ui:** improve admin panel and add environment switcher ([7e1b645](https://github.com/DACA-Project/daca-fe/commit/7e1b645e6356dbc8467a5bfba4dcd10c9623f909))
* **ui:** improve overall frontend design and polish ([2a9dfa0](https://github.com/DACA-Project/daca-fe/commit/2a9dfa0a7ae48c6affbf055fba301f1ca26a0e43))
* **unloads:** UX improvements - remove ID, add loading state ([#108](https://github.com/DACA-Project/daca-fe/issues/108)) ([6a0a4b7](https://github.com/DACA-Project/daca-fe/commit/6a0a4b70ddadacf131aa0ae0b3f1f308dd49427d))
* update FrequentCobiddersTable UI with +/- participant buttons ([f8a0499](https://github.com/DACA-Project/daca-fe/commit/f8a049934858c5ae6fe856f659e04c913532969c))
* update health check logic and maintenance routing ([dd46cd2](https://github.com/DACA-Project/daca-fe/commit/dd46cd22cf31a57649eac314f8fa973cc049425c))
* upgrade ui ([960c0cb](https://github.com/DACA-Project/daca-fe/commit/960c0cbbef524aade6a110f98cdcca03689d196a))
* **visualization:** add legend reset and improve UX ([9c2f093](https://github.com/DACA-Project/daca-fe/commit/9c2f093e047595bbc81768c1a22e76e14db207aa))
* **visualization:** add visualization dashboard with ECharts ([fd75d07](https://github.com/DACA-Project/daca-fe/commit/fd75d07c5cf8022d130bf294cb6edeba57841a7e))
* **visualization:** add year toggle and normalized views ([d753f3d](https://github.com/DACA-Project/daca-fe/commit/d753f3d479b71d093e82d72213e97fca5180ac4e))
* **visualization:** improve regional analysis sorting and add trends normalization ([22041ff](https://github.com/DACA-Project/daca-fe/commit/22041fff5bff1e3f74a62e35c7357eb3163ab729))


### Bug Fixes

* **account:** remove dark background from telegram icon ([f4aadfa](https://github.com/DACA-Project/daca-fe/commit/f4aadfacde64b05fef27ab48bf1fd0a8a2267b56))
* adapt auth schema changes ([f17c588](https://github.com/DACA-Project/daca-fe/commit/f17c588b38346e689b3f15c440583c605f16bbc7))
* adapt posthog changes ([6586628](https://github.com/DACA-Project/daca-fe/commit/65866289d84bf715c80f1e23d0b3300a11cedf81))
* adaptive ([8621604](https://github.com/DACA-Project/daca-fe/commit/8621604408800fadae793a08cad5ff1f23f3d67e))
* add backend indicator name mapping for activity display ([0dbc741](https://github.com/DACA-Project/daca-fe/commit/0dbc7418be70b19724e8cf8b649c19cd73448b8c))
* add gap in header ([77e3d67](https://github.com/DACA-Project/daca-fe/commit/77e3d67a59ab5967e1846c087d4fd88d3d8f88e7))
* add missing catch error handler ([e28fd14](https://github.com/DACA-Project/daca-fe/commit/e28fd1473a8bf67f19125732ceaeb2327b4c1f87))
* add missing import ([168e391](https://github.com/DACA-Project/daca-fe/commit/168e3912e584b568ba946a88113b06588c58fa6a))
* add posthog proxy ([30e90cd](https://github.com/DACA-Project/daca-fe/commit/30e90cdc2918e8014885852caf69107b76da32df))
* add unload indicator label ([aef00dd](https://github.com/DACA-Project/daca-fe/commit/aef00dd5c7d9db874a9c137600892bc7097e0805))
* admin panel card heights and DevTools position ([a412239](https://github.com/DACA-Project/daca-fe/commit/a41223957280205466db63e02e1c41ef1b160947))
* **admin:** rename REGION_UNSPECIFIED label to 'Не определённый регион' ([9d2cd2f](https://github.com/DACA-Project/daca-fe/commit/9d2cd2fee3c0e9eb7fc1e6196c688b65da6719d6))
* align table columns better ([5282bc6](https://github.com/DACA-Project/daca-fe/commit/5282bc69a69e7dad3650a206e88c224c3f3619b1))
* **analytics:** improve toYear selector reactivity ([4096b6d](https://github.com/DACA-Project/daca-fe/commit/4096b6dbaa275e1d4ff62f7b7539d43dbf29b0de))
* **anomalous-prices:** fix text overlay in BIN columns ([0d111e7](https://github.com/DACA-Project/daca-fe/commit/0d111e7255a29c557937e4e21ff1a98ec5532852))
* auth ([5b0404f](https://github.com/DACA-Project/daca-fe/commit/5b0404f872b1b0227565d36028480d680b4e28f2))
* auth refresh token + fix third indicator ([d489444](https://github.com/DACA-Project/daca-fe/commit/d4894442d01c59f45d9fb5743bd48f5994246169))
* **auth:** call `queryClient` in a `vue` context ([d09acca](https://github.com/DACA-Project/daca-fe/commit/d09acca6c616349e9cc0629ff0ff69c90df2a18a))
* authorization fixed ([1512498](https://github.com/DACA-Project/daca-fe/commit/15124984c8f92adc73f932a46c8f26b9d39642e4))
* buildable stuff ([17c35f6](https://github.com/DACA-Project/daca-fe/commit/17c35f673ae12a22a22a4730ab155fcc2186c5ad))
* bump version ([87c24e4](https://github.com/DACA-Project/daca-fe/commit/87c24e476cf70b4c7f3cb881fcb41dea2471be00))
* change api bindings ([060bb35](https://github.com/DACA-Project/daca-fe/commit/060bb351a6e1c234269df676786840ae2f4a4689))
* change client version ui ([3d4036f](https://github.com/DACA-Project/daca-fe/commit/3d4036ff7ccf1b99952f5c6aa3a837ef29f1d4bb))
* change development server URL ([0830de2](https://github.com/DACA-Project/daca-fe/commit/0830de276fa9db31f7201e8ac3d840996aec8e08))
* change filed titles ([3ca746f](https://github.com/DACA-Project/daca-fe/commit/3ca746f3dbaf8ba14b69c3f16e1bd2056a9bff84))
* change header and layout ([8ceee47](https://github.com/DACA-Project/daca-fe/commit/8ceee478e6fcc19532fb61f9350dc91528bc44b3))
* change indicator name ([b9bc990](https://github.com/DACA-Project/daca-fe/commit/b9bc990e3934354523d2f00950d7cc1ccd5a9d70))
* change indicator names ([#24](https://github.com/DACA-Project/daca-fe/issues/24)) ([b1c38df](https://github.com/DACA-Project/daca-fe/commit/b1c38dfd837937328e2703a8ec0d76f370f2066a))
* change pagination ([425b147](https://github.com/DACA-Project/daca-fe/commit/425b1470c5e71b813e46ee41b5dae4b74d0cf6e8))
* change production env ([6442b86](https://github.com/DACA-Project/daca-fe/commit/6442b86fc9d1fb9dc5f2b886d26d4a890530e0bf))
* change storage key ([121a6a1](https://github.com/DACA-Project/daca-fe/commit/121a6a12b90da843cdaec2a5a42ed4a9fa0236d4))
* change title ([445c837](https://github.com/DACA-Project/daca-fe/commit/445c837c51a6e0338d12d76c4181619a67b70ade))
* change user dropdown ([a64b9ef](https://github.com/DACA-Project/daca-fe/commit/a64b9efc76ea5de378c967277e0df2ec82b9276c))
* change wording ([3e0ef0a](https://github.com/DACA-Project/daca-fe/commit/3e0ef0a4c1a23135ee8cad327eca7f43a6803a80))
* **chart:** show exact numbers in partnership chart tooltip ([0ecc7e9](https://github.com/DACA-Project/daca-fe/commit/0ecc7e9ffeacdb9fbf2c59e8a2c44fb2b990053e))
* clean up stuff ([9b69686](https://github.com/DACA-Project/daca-fe/commit/9b69686db5f0258563f46a4c832edabc336a821f))
* clear method on unmount ([0479901](https://github.com/DACA-Project/daca-fe/commit/0479901240bec5de7ea336d19e35679b0edd803f))
* columns in contractdifftable ([#22](https://github.com/DACA-Project/daca-fe/issues/22)) ([bab5f59](https://github.com/DACA-Project/daca-fe/commit/bab5f59c65a6eefaa9639829a884b17abd3e4e93))
* **company_indicators:** rename 'Вы' to 'Компания' and add tender participant role ([f156beb](https://github.com/DACA-Project/daca-fe/commit/f156bebef09442545720193524abe913bb446c9b))
* **company_indicators:** rename 'Контрагент' to 'Партнер' in table header ([c0bea4c](https://github.com/DACA-Project/daca-fe/commit/c0bea4c5f557a135bae15c4af8660d7b5067b0ec))
* **company-indicators:** fix display format and add caching ([948e0de](https://github.com/DACA-Project/daca-fe/commit/948e0de536b76b4f8794662aef0364118699e8ba))
* **company-indicators:** fix table header overlap and indicator labels ([3e75818](https://github.com/DACA-Project/daca-fe/commit/3e758182c67d57f3845f00f647186dd3ffb3dc67))
* **CompanyIndicatorsTable:** fix indicator labels and add yearly counts ([8f50878](https://github.com/DACA-Project/daca-fe/commit/8f5087804513135670b30dbf435f310ef7f09041))
* constrain users card to match registration card height ([6015e9a](https://github.com/DACA-Project/daca-fe/commit/6015e9a5cfc5de1d02bdb35224f10579e1eeabc9))
* **contract_fragmentation:** enable sorting functionality ([d70c720](https://github.com/DACA-Project/daca-fe/commit/d70c720329dcae3d847464c750d28ae382fe95ee))
* correct eslint errors ([1681acf](https://github.com/DACA-Project/daca-fe/commit/1681acf875ffdd17ba1c25a0411e14d235ca24b8))
* dashboard year picker - default to all time, add 2016-current year range ([69660ed](https://github.com/DACA-Project/daca-fe/commit/69660ed08127dafce4d2cdac26f5ef5de6a8e362))
* dedupe deps ([e82b7cf](https://github.com/DACA-Project/daca-fe/commit/e82b7cf83a1e4f411143340ac4a23400c6b36eaf))
* **deps:** remove tailwindcss-animate ([30ed132](https://github.com/DACA-Project/daca-fe/commit/30ed132f0161d5b7dc3ec31b00e8c4f5404f2b71))
* disable refetchOnWindowFocus by default ([0f6bc93](https://github.com/DACA-Project/daca-fe/commit/0f6bc93706b1bfd60ecb7032417b5b8cf0379695))
* display searchText in unloads better ([1e2db1c](https://github.com/DACA-Project/daca-fe/commit/1e2db1c349d782713f5c9ff21c5138d8d97dbddf))
* **DownloadButton:** allow unlimited downloads ([627c2d4](https://github.com/DACA-Project/daca-fe/commit/627c2d430c7eb1906132e0fe8e18b87414899f2b))
* fallback to cf commit sha ([b5de1b4](https://github.com/DACA-Project/daca-fe/commit/b5de1b46e52bde06f19483308bc042213cf33516))
* fetch user on mount ([55400d0](https://github.com/DACA-Project/daca-fe/commit/55400d0cedf5dea22f5ac271a8316b638356283e))
* format classes ([69f67a9](https://github.com/DACA-Project/daca-fe/commit/69f67a9b9b0905a28d0464d71044ad4f774084c3))
* format currency poprely ([ef3df55](https://github.com/DACA-Project/daca-fe/commit/ef3df55fc4c60031a1407e41ddc3f8090bbe5d70))
* format percent ([7a0e27b](https://github.com/DACA-Project/daca-fe/commit/7a0e27bd03d9bbe71278fadadc2a9d919615418d))
* format percents properly ([1c7f8d5](https://github.com/DACA-Project/daca-fe/commit/1c7f8d569e382d40fa3bd146a43b25cda518fc8a))
* fuck dev on prod ([64726fe](https://github.com/DACA-Project/daca-fe/commit/64726feb152819480fe45c2f80ac93218c0f8c65))
* fucking docker ([eb45fe5](https://github.com/DACA-Project/daca-fe/commit/eb45fe540fadf65027a1fcf18795a8d3926e6d78))
* get SERVER_URL from envs ([d573cb1](https://github.com/DACA-Project/daca-fe/commit/d573cb1c57747f2e577cdb6b2fff89da4f7bda3b))
* handle private queries invalidation properly ([55f5fbd](https://github.com/DACA-Project/daca-fe/commit/55f5fbd18e409b760d3bfa39caaf5b1219972fc4))
* **home:** improve dashboard UX and fix redirect statuses ([446f5bd](https://github.com/DACA-Project/daca-fe/commit/446f5bd6bad9c62220a93fe664b10653e5ba6724))
* **home:** improve UI consistency for activity and decisions sections ([756181f](https://github.com/DACA-Project/daca-fe/commit/756181ff702054830d4629cdf995eb5bead36887))
* identify login as name ([04fb9c5](https://github.com/DACA-Project/daca-fe/commit/04fb9c54a6058074dbaba1e949fb271ac5d43dc9))
* improve company indicators UX and uniform table columns ([b6cb97a](https://github.com/DACA-Project/daca-fe/commit/b6cb97a357e4e6cfa736f05673f8c09fdf200188))
* improve table column sizes and update status badge labels ([7965734](https://github.com/DACA-Project/daca-fe/commit/7965734c136ba0657bd9190960a706d1572d009e))
* increase the number of items displayed in home page summary ([dd46cd2](https://github.com/DACA-Project/daca-fe/commit/dd46cd22cf31a57649eac314f8fa973cc049425c))
* **logo:** update favicon colors and increase login logo size ([b68123f](https://github.com/DACA-Project/daca-fe/commit/b68123f98cbfc3e1ada55729609669551c9bdb71))
* logout on 401 ([bcb3c94](https://github.com/DACA-Project/daca-fe/commit/bcb3c9473572a0b6e6ca0f97e261945cd4813b12))
* move FAQ as separate menu item and rename to Справка ([4bef677](https://github.com/DACA-Project/daca-fe/commit/4bef677ee78fdc6eaae6c0571d8ad429ccd5943f))
* na durachka ([01d76a5](https://github.com/DACA-Project/daca-fe/commit/01d76a577d6d9366deb9823e2f36176bf7a59962))
* ports for preview ([8a4b61b](https://github.com/DACA-Project/daca-fe/commit/8a4b61b4be918956fad7e0a092ca68c0657b5588))
* preserve URL query params on navigation ([9e73d43](https://github.com/DACA-Project/daca-fe/commit/9e73d43ea4a6aca77f668540b2617ad7f0a222c1))
* refresh token only for authorized users ([fb820cd](https://github.com/DACA-Project/daca-fe/commit/fb820cd4f78ed98591ed0e7eff68c9254c7ca47f))
* regenerate api schema ([fc6ed18](https://github.com/DACA-Project/daca-fe/commit/fc6ed188251e51e013237080a123710e7ba86e67))
* remove act types column from problematic contracts table ([7646319](https://github.com/DACA-Project/daca-fe/commit/7646319506c94cd5063e7b9b79db592b69a46930))
* remove container padding override ([d4c3465](https://github.com/DACA-Project/daca-fe/commit/d4c346584e2282a01a746eea5d4da9113f51d464))
* remove stuff ([b02258b](https://github.com/DACA-Project/daca-fe/commit/b02258baf71b6693c79d32da59c0c1524212295d))
* remove unused currentYear variable ([461f95d](https://github.com/DACA-Project/daca-fe/commit/461f95d693e09068f81402d986e95f75b88d3cb6))
* remove unused shit ([8933eb8](https://github.com/DACA-Project/daca-fe/commit/8933eb848932d14e1d9ff32658608ca8c008d862))
* rename DACA to AdalQarau ([3ae2d37](https://github.com/DACA-Project/daca-fe/commit/3ae2d373c27f526bee083813ce539f65318239b8))
* rename goszakup lib ([5957aa7](https://github.com/DACA-Project/daca-fe/commit/5957aa71e9d7240dc0621505a9ec0eb11fcfa0fa))
* rename logout button ([940865d](https://github.com/DACA-Project/daca-fe/commit/940865de9b550d61cd7b1b04b478d8eae8c2f4d8))
* required changes ([#15](https://github.com/DACA-Project/daca-fe/issues/15)) ([1b73b02](https://github.com/DACA-Project/daca-fe/commit/1b73b02b1022c41273ba3b4e6190d9c093bcb93c))
* reset page on search ([d8b2533](https://github.com/DACA-Project/daca-fe/commit/d8b2533f69cd6f50c63d174051e92141bdde4bf9))
* reset year on page switch ([7041ea7](https://github.com/DACA-Project/daca-fe/commit/7041ea7aef66873eaeb72be3d15569fc109233e1))
* resolve import issue ([8dcf266](https://github.com/DACA-Project/daca-fe/commit/8dcf266d5547769afccf9c4658bc0e5bce827985))
* restore admin user actions and fix table column overlap ([70f964e](https://github.com/DACA-Project/daca-fe/commit/70f964ea04f2fd4962c4088a91bc3c4f3bc98af4))
* return indicator action menu ([e0048da](https://github.com/DACA-Project/daca-fe/commit/e0048da1398e746bebf72e6ce5a0c7bd5e0feaab))
* revert .env.production ([e4cb96b](https://github.com/DACA-Project/daca-fe/commit/e4cb96b9249dbb675bdee54a252220c5bf642ea5))
* scale up button ([3114ce7](https://github.com/DACA-Project/daca-fe/commit/3114ce7d54fda8fd08f82623af43b3224cdf30c1))
* **security:** address multiple security and validation issues ([#106](https://github.com/DACA-Project/daca-fe/issues/106)) ([d61a442](https://github.com/DACA-Project/daca-fe/commit/d61a442cc4be3756280b61659f436b0fc1e40dc5))
* set api.daca.kz to .env.production ([59ff5a0](https://github.com/DACA-Project/daca-fe/commit/59ff5a005f341a7b57993e40336c9a05d8a375e9))
* set as-child ([0131377](https://github.com/DACA-Project/daca-fe/commit/0131377a33689950946737af08327da7376dc943))
* set proper device width ([b043e66](https://github.com/DACA-Project/daca-fe/commit/b043e66414aa31c85822eeb46fd19f7eb695775a))
* setup app auth ([7374684](https://github.com/DACA-Project/daca-fe/commit/7374684cad9c3bdbb6e52ba419ab113d4695c1ab))
* show anomalous prices on dashboard and fix column overlap ([c45072e](https://github.com/DACA-Project/daca-fe/commit/c45072e205642e31707466437ce27326d90fdb0e))
* show dev tools on stage ([7111443](https://github.com/DACA-Project/daca-fe/commit/7111443ca8ffd0b76c058769fd897e6dc0e8d18a))
* show footer on login page ([fba0643](https://github.com/DACA-Project/daca-fe/commit/fba06430c2b3bf7afbe1196ee22e27814dcd4c7f))
* show mode in footer ([d31f0ca](https://github.com/DACA-Project/daca-fe/commit/d31f0ca203f66ba5017fc0c6b525711ab27bb5b5))
* simplify identify ([26dad79](https://github.com/DACA-Project/daca-fe/commit/26dad79db3982c63769cf29e132e003d0e1e5b98))
* sync api schema ([bc39726](https://github.com/DACA-Project/daca-fe/commit/bc397265161b5c06d06814790a05dfeb0ece83f0))
* tables structure ([2306bca](https://github.com/DACA-Project/daca-fe/commit/2306bcabf76235445902f62cfe0247bea6c2af43))
* test ([6cce8e7](https://github.com/DACA-Project/daca-fe/commit/6cce8e76ad4cb9910d3dc8bac8c73c9964009ccb))
* trigger release ([e7ec3d9](https://github.com/DACA-Project/daca-fe/commit/e7ec3d9fa0f89dc038b4b0134982b61858685420))
* tsc ([cee63f3](https://github.com/DACA-Project/daca-fe/commit/cee63f38a818808fd548168895791dd77c384faf))
* UI improvements and frequent cobidders cleanup ([fc23be6](https://github.com/DACA-Project/daca-fe/commit/fc23be606403e8a91182aa1bcfbe0ac37e48e7a3))
* **ui:** fix gear overlap and admin panel scroll ([fc859e4](https://github.com/DACA-Project/daca-fe/commit/fc859e49e594c884dba2ebc925dbbe127246d494))
* **ui:** improve sidebar, admin panel, and layout ([5cabed7](https://github.com/DACA-Project/daca-fe/commit/5cabed7b917072bf9649b2537e83946b4abe449a))
* **ui:** update favicon to neutral gray for better theme compatibility ([30cccf2](https://github.com/DACA-Project/daca-fe/commit/30cccf21d3ebc6ce01513924766cd7d5cccf3638))
* **ui:** various login page and dev tools fixes ([913a190](https://github.com/DACA-Project/daca-fe/commit/913a190931fed74c33276f99d2905e95f4572c25))
* **unloads:** redirect to unloads page after creating unload ([80553e1](https://github.com/DACA-Project/daca-fe/commit/80553e17efbedeea4ddf44aa69ba2e124d22c195))
* update css config ([59cdd71](https://github.com/DACA-Project/daca-fe/commit/59cdd71e3b21ea0c3ab61ceef99a4d6a798762a7))
* update dropdown styles ([05ff016](https://github.com/DACA-Project/daca-fe/commit/05ff0162cdc494725cf9eeefb5a3e383faa1ed48))
* update header ([85a1dc0](https://github.com/DACA-Project/daca-fe/commit/85a1dc02827167ba620d9033188758bac767ce22))
* update percent formatting logic ([fcfee07](https://github.com/DACA-Project/daca-fe/commit/fcfee0704c60181bfeadda00108abc9776a40bde))
* update pnpm-lock.yaml for echarts dependencies ([981823c](https://github.com/DACA-Project/daca-fe/commit/981823cfe9c028a5d9e32fa684b3249af630689d))
* update posthog api host ([d88f948](https://github.com/DACA-Project/daca-fe/commit/d88f94889003be624a2a0260c76a0966a638e940))
* update stage api ([83d0cc4](https://github.com/DACA-Project/daca-fe/commit/83d0cc4ab03d00e31ee76e2dcbd63c5382eca1f9))
* use actual sortOrder ([485d6c0](https://github.com/DACA-Project/daca-fe/commit/485d6c09806d73606b8bd95559c9763984f3509d))
* use correct frontend indicator names in FAQ page ([a973f0f](https://github.com/DACA-Project/daca-fe/commit/a973f0f346661fa1f611bf3d57952ec3023f3abc))
* use stage on previews ([7b45dd7](https://github.com/DACA-Project/daca-fe/commit/7b45dd7b1f5499d5952e762906b3a1d5df9c03fb))
* use swagger url for typegen ([67c7e10](https://github.com/DACA-Project/daca-fe/commit/67c7e1008d13c11db6325dde45e6b937a1acebdc))
* use versioned endpoints properly ([2593cab](https://github.com/DACA-Project/daca-fe/commit/2593cabde55f428272bec88a380a5ceb032917f8))
* users table fills available card space ([3a270b6](https://github.com/DACA-Project/daca-fe/commit/3a270b650ec7af227e5e30c9ad324b46b1dc0513))
* **visualization:** fix normalized toggle not updating chart ([5e09a0c](https://github.com/DACA-Project/daca-fe/commit/5e09a0cd6e1367c22aa8ca4dfa2cf8c2ccdd6454))


### Performance Improvements

* **visualization:** add query caching to prevent refetching ([3c8bdcf](https://github.com/DACA-Project/daca-fe/commit/3c8bdcf43e5a1997b99216dec2a73260753e77da))


### Reverts

* "fix: sync api schema" ([55bd229](https://github.com/DACA-Project/daca-fe/commit/55bd229363449e55f56d17d41e7e2dd851b5b2c6))
* restore original DevTools API switcher ([de68299](https://github.com/DACA-Project/daca-fe/commit/de68299ebaa304d957b15333f0252c423ecf731c))
* undo stuff to trigger release ([2b8b855](https://github.com/DACA-Project/daca-fe/commit/2b8b855c7f970a96bb12639dc191033d69655c7e))


### Miscellaneous Chores

* upgrade vite and vitest ([7c58b60](https://github.com/DACA-Project/daca-fe/commit/7c58b6052a4fca61f95418f9d5cc892f160a40c1))

## [4.12.1](https://github.com/DACA-Project/daca-fe/compare/v4.12.0...v4.12.1) (2026-01-19)


### Bug Fixes

* **contract_fragmentation:** enable sorting functionality ([068466a](https://github.com/DACA-Project/daca-fe/commit/068466a9db965709ad670a5781613c423d65a5b2))

## [4.12.0](https://github.com/DACA-Project/daca-fe/compare/v4.11.1...v4.12.0) (2026-01-18)


### Features

* add contract fragmentation indicator page ([84f4520](https://github.com/DACA-Project/daca-fe/commit/84f4520779fbf20861e4ed543a7d2da3bbb08bff))

## [4.11.1](https://github.com/DACA-Project/daca-fe/compare/v4.11.0...v4.11.1) (2026-01-17)


### Bug Fixes

* add backend indicator name mapping for activity display ([6f07930](https://github.com/DACA-Project/daca-fe/commit/6f079302c40fd2ff82256ac77951d825f313c46a))

## [4.11.0](https://github.com/DACA-Project/daca-fe/compare/v4.10.0...v4.11.0) (2026-01-17)


### Features

* make visualization public and improve FAQ ([b49c39e](https://github.com/DACA-Project/daca-fe/commit/b49c39e1dafa901708313b23592d4e63c35a67d9))

## [4.10.0](https://github.com/DACA-Project/daca-fe/compare/v4.9.0...v4.10.0) (2026-01-17)


### Features

* **visualization:** improve regional analysis sorting and add trends normalization ([3c159e9](https://github.com/DACA-Project/daca-fe/commit/3c159e9e34ad595f3d21bd7f06cfc24b9407348e))


### Bug Fixes

* **company-indicators:** fix display format and add caching ([1b1df06](https://github.com/DACA-Project/daca-fe/commit/1b1df06f7bbbe92ca96655e45a58222901b9cd61))


### Performance Improvements

* **visualization:** add query caching to prevent refetching ([a19bf1b](https://github.com/DACA-Project/daca-fe/commit/a19bf1bbf042977a3b21c86ee6f62b10ccb10d13))

## [4.9.0](https://github.com/DACA-Project/daca-fe/compare/v4.8.1...v4.9.0) (2026-01-17)


### Features

* **visualization:** add legend reset and improve UX ([f4eee6d](https://github.com/DACA-Project/daca-fe/commit/f4eee6d0d4427452c35805b3fc9c8a79ea7c863b))

## [4.8.1](https://github.com/DACA-Project/daca-fe/compare/v4.8.0...v4.8.1) (2026-01-17)


### Bug Fixes

* **visualization:** fix normalized toggle not updating chart ([187ac1d](https://github.com/DACA-Project/daca-fe/commit/187ac1d942e9d5bde3db76024982195dafe1a523))

## [4.8.0](https://github.com/DACA-Project/daca-fe/compare/v4.7.0...v4.8.0) (2026-01-17)


### Features

* **visualization:** add year toggle and normalized views ([33aac72](https://github.com/DACA-Project/daca-fe/commit/33aac72229503afa69a78dca3db435016f8abdf8))

## [4.7.0](https://github.com/DACA-Project/daca-fe/compare/v4.6.0...v4.7.0) (2026-01-16)


### Features

* **visualization:** add visualization dashboard with ECharts ([0870dcc](https://github.com/DACA-Project/daca-fe/commit/0870dccbda46777d3043b7cc07993a9ffdb80a43))

## [4.6.0](https://github.com/DACA-Project/daca-fe/compare/v4.5.1...v4.6.0) (2026-01-16)


### Features

* **company_indicators:** show joint bidders as X/Y (A,B) with tooltips ([0a1d109](https://github.com/DACA-Project/daca-fe/commit/0a1d10966a9825a2eb2f482fcffb71824501325e))

## [4.5.1](https://github.com/DACA-Project/daca-fe/compare/v4.5.0...v4.5.1) (2026-01-16)


### Bug Fixes

* **CompanyIndicatorsTable:** fix indicator labels and add yearly counts ([0f36b2b](https://github.com/DACA-Project/daca-fe/commit/0f36b2b74f14457f0e6ff45decff218e9f579758))

## [4.5.0](https://github.com/DACA-Project/daca-fe/compare/v4.4.0...v4.5.0) (2026-01-16)


### Features

* improve visualization with year hiding and pair switcher ([9388e26](https://github.com/DACA-Project/daca-fe/commit/9388e26613e552fa5c235f00b67a1f2a8b012781))


### Bug Fixes

* move FAQ as separate menu item and rename to Справка ([cb33805](https://github.com/DACA-Project/daca-fe/commit/cb338059ad1e2555c641e3f2560a9908371e82fa))
* use correct frontend indicator names in FAQ page ([cef74e2](https://github.com/DACA-Project/daca-fe/commit/cef74e20f6759f71cf0d5c5fc3994141accf5e08))

## [4.4.0](https://github.com/DACA-Project/daca-fe/compare/v4.3.0...v4.4.0) (2026-01-15)


### Features

* add normalized charts and improve analytics visualization ([49babe5](https://github.com/DACA-Project/daca-fe/commit/49babe5881778cdfe3cf75e0f3d29cbc55e1a329))


### Bug Fixes

* **analytics:** improve toYear selector reactivity ([e151ae1](https://github.com/DACA-Project/daca-fe/commit/e151ae16f056aad1d720626441ce11eeade31caf))
* **chart:** show exact numbers in partnership chart tooltip ([b3c8a85](https://github.com/DACA-Project/daca-fe/commit/b3c8a850db6a78e9e99aacc0715f0c89403da39c))

## [4.3.0](https://github.com/DACA-Project/daca-fe/compare/v4.2.0...v4.3.0) (2026-01-15)


### Features

* add direct procurement filtering and chart enhancements ([f23d292](https://github.com/DACA-Project/daca-fe/commit/f23d292beeda1e7cc83acab440377b209e292ad2))
* **analytics:** add year range selectors and early year toggle ([adfa231](https://github.com/DACA-Project/daca-fe/commit/adfa23173422b832840fb97f05401527c6c0cf21))

## [4.2.0](https://github.com/DACA-Project/daca-fe/compare/v4.1.0...v4.2.0) (2026-01-14)


### Features

* add caching configuration for analytics chart queries ([4edee6b](https://github.com/DACA-Project/daca-fe/commit/4edee6b973051a21161d39d3ea9138a48e1d3890))
* add visualization section with unified analytics charts ([0cc52db](https://github.com/DACA-Project/daca-fe/commit/0cc52db2aa9cb0254752ace1f520b5021900cd2e))
* update FrequentCobiddersTable UI with +/- participant buttons ([e19d6d6](https://github.com/DACA-Project/daca-fe/commit/e19d6d6a6bb11032f7b4eb0b7dbde9f51717ad39))


### Bug Fixes

* update pnpm-lock.yaml for echarts dependencies ([ea11f66](https://github.com/DACA-Project/daca-fe/commit/ea11f66d487eaf8c269faa1e483c8971f7702d85))

## [4.1.0](https://github.com/DACA-Project/daca-fe/compare/v4.0.0...v4.1.0) (2026-01-09)


### Features

* add analytics page with temporal trends and regional distribution charts ([4ad149d](https://github.com/DACA-Project/daca-fe/commit/4ad149dda2493f11c37cfc11e07869abfc846b57))

## [3.18.1](https://github.com/DACA-Project/daca-fe/compare/v3.18.0...v3.18.1) (2026-01-09)


### Bug Fixes

* dashboard year picker - default to all time, add 2016-current year range ([f367e6a](https://github.com/DACA-Project/daca-fe/commit/f367e6a6546edb9835325a2db2e41abdf89f0d15))

## [2.1.0](https://github.com/DACA-Project/daca-fe/compare/v3.10.0...v2.1.0) (2026-01-09)


### ⚠ BREAKING CHANGES

* adapt api changes ([#27](https://github.com/DACA-Project/daca-fe/issues/27))

### Features

* [#35](https://github.com/DACA-Project/daca-fe/issues/35) add trade method column ([#14](https://github.com/DACA-Project/daca-fe/issues/14)) ([11ffda4](https://github.com/DACA-Project/daca-fe/commit/11ffda41d68a85af12a80ee093616c822d1a917d))
* [v-0.0.1] introduce basic functional table ([8013396](https://github.com/DACA-Project/daca-fe/commit/80133963314c5d4a145d9bdab2a5a14a28cb9224))
* adapt api changes ([#27](https://github.com/DACA-Project/daca-fe/issues/27)) ([6faf9e6](https://github.com/DACA-Project/daca-fe/commit/6faf9e6d741448013ae468c944e76d9b03df819e))
* add admin panel with user registration ([dec585f](https://github.com/DACA-Project/daca-fe/commit/dec585f3f72b3c8e6fa53887102d62bd9a8e34a8))
* add anomalous prices export and update UI components ([e062cb1](https://github.com/DACA-Project/daca-fe/commit/e062cb1b6df641b7735e47ff56cbf6637a22fb59))
* add card compoment ([9f19135](https://github.com/DACA-Project/daca-fe/commit/9f19135df2557aab5559746c60741fe5e6f022b1))
* add CI/CD workflow for deployment and Docker setup ([aacfa72](https://github.com/DACA-Project/daca-fe/commit/aacfa728d9c6a9170371dccbcbca35197c1e5fe5))
* add CobiddersPercentageModal to indicator entity exports ([4aa473c](https://github.com/DACA-Project/daca-fe/commit/4aa473c317ecacfb674d6f30b8bf9a6fd4585fa8))
* add dynamic columns for frequent cobidders based on selected BINs ([4aa473c](https://github.com/DACA-Project/daca-fe/commit/4aa473c317ecacfb674d6f30b8bf9a6fd4585fa8))
* add fakt method support ([#28](https://github.com/DACA-Project/daca-fe/issues/28)) ([f8c5b83](https://github.com/DACA-Project/daca-fe/commit/f8c5b83d607e643f799b1d25eec954b7df3c9338))
* add frequent cobidders indicator page ([a167973](https://github.com/DACA-Project/daca-fe/commit/a16797332a54319721fec0dbed99b829fa108468))
* add frequent cobidders indicator page ([#98](https://github.com/DACA-Project/daca-fe/issues/98)) ([cfd55fe](https://github.com/DACA-Project/daca-fe/commit/cfd55fedb849c6b2ffd6d6d4479fd7cd80b33564))
* add hover cards for BINs ([#19](https://github.com/DACA-Project/daca-fe/issues/19)) ([f865c81](https://github.com/DACA-Project/daca-fe/commit/f865c811f811cca90d60ad7af606b1bed999e364))
* add minimal dumping contract table ([40f12c6](https://github.com/DACA-Project/daca-fe/commit/40f12c688f0d0e2e9cd094f305a4d521d03d2e07))
* add new indicator Company_Indicators ([47bbf55](https://github.com/DACA-Project/daca-fe/commit/47bbf55c27cffd774b927d457915f6b0eea45f34))
* add posthog ([602f568](https://github.com/DACA-Project/daca-fe/commit/602f56843287e6972dad8d4ac9a6bf4b19122110))
* add settings page with connected accounts section ([#63](https://github.com/DACA-Project/daca-fe/issues/63)) ([fefdf8d](https://github.com/DACA-Project/daca-fe/commit/fefdf8de5316d9ad4723ab18a620240e61c72e0f))
* add sever health checks on mount ([#84](https://github.com/DACA-Project/daca-fe/issues/84)) ([43dc5b5](https://github.com/DACA-Project/daca-fe/commit/43dc5b58a082a4b4f04f1fffdfb943ed5bf53d8b))
* add sorting options ([45d63de](https://github.com/DACA-Project/daca-fe/commit/45d63de8eb94009096fdee74906273a5e1f04ade))
* add tenge symbol and make company name link to goszakup ([8180392](https://github.com/DACA-Project/daca-fe/commit/8180392b5a443fa01198e0c8bf98ec3c4a0391f5))
* add test daca-host ([9d766ba](https://github.com/DACA-Project/daca-fe/commit/9d766ba475bd197fcb08597b27350fba4d83872d))
* add toggle-group component ([d690cf2](https://github.com/DACA-Project/daca-fe/commit/d690cf2130d4cc797344e97e5188e27b60e8af35))
* add token refresh mechanism ([e942be0](https://github.com/DACA-Project/daca-fe/commit/e942be06dcda26990d7eb67a71b101694a5210e1))
* add vue-query-devtools ([1f2d42e](https://github.com/DACA-Project/daca-fe/commit/1f2d42ee53f0a46ad98519ce20de468a97bda3c7))
* add YearPicker to CustomerSupplierPair and FrequentCobidders tables ([87f9799](https://github.com/DACA-Project/daca-fe/commit/87f9799438c12362a8152af511b7f784ad348bb5))
* **admin:** add assignee selection for status changes ([6179016](https://github.com/DACA-Project/daca-fe/commit/6179016d4ae1cb3df1da7efdd6ed992eb1ac8fdc))
* **admin:** add backend search and user name editing ([71a91ad](https://github.com/DACA-Project/daca-fe/commit/71a91ad553851b9c8c39547b80a8b4eab6f12b23))
* **admin:** add database stats table and improve UI ([09d3fea](https://github.com/DACA-Project/daca-fe/commit/09d3fea3c4756e3fe1e14680e2f39775cf4173e4))
* **admin:** add recent user actions section ([04ac30b](https://github.com/DACA-Project/daca-fe/commit/04ac30b3456d5c5fbb5fef5ab9ab48f695a2b76a))
* **admin:** add REGION_UNSPECIFIED to regions list ([6e3ee1b](https://github.com/DACA-Project/daca-fe/commit/6e3ee1bc227c6fe53e33ff8e986b420655e8d099))
* **admin:** add status change modal and reorder sections ([d3fc56b](https://github.com/DACA-Project/daca-fe/commit/d3fc56bc8a795057c9f204e91918c869005e5dc4))
* **admin:** add users management ([3d93a6a](https://github.com/DACA-Project/daca-fe/commit/3d93a6a9665946cf3ab5aad3a4e7b958869ec3b3))
* **anomalous_prices:** display dual median prices with deviations ([ee556f8](https://github.com/DACA-Project/daca-fe/commit/ee556f8070cb6c63169dca60145cea4f0abd7a72))
* **anomalous_prices:** use HoverCard for ENS-TRU name tooltip ([d95cfec](https://github.com/DACA-Project/daca-fe/commit/d95cfec78df0bd6315b3b63ea9bb1bb005c73009))
* **api:** update OpenAPI schema with anomalous prices endpoints from test environment ([7ef0768](https://github.com/DACA-Project/daca-fe/commit/7ef0768e4197006dccaf22dc55539f2b1d9f9ebc))
* **auth:** add remember me checkbox to login page ([a858d82](https://github.com/DACA-Project/daca-fe/commit/a858d82cb8c9326d735b17379fb5e3e38094f1e7))
* authorization! ([26e9cad](https://github.com/DACA-Project/daca-fe/commit/26e9cad1294395353ede2af1df71f3a3bbea3672))
* **bin-filter:** add BinFilterModal component for filtering by BIN ([4a776fd](https://github.com/DACA-Project/daca-fe/commit/4a776fdd3a41231db378af925791ae4625c71ed9))
* **cobidders:** introduce CobiddersPercentageModal component for displaying participant percentages ([4a776fd](https://github.com/DACA-Project/daca-fe/commit/4a776fdd3a41231db378af925791ae4625c71ed9))
* **company-indicators:** add summary cards and clickable ID navigation ([cdaff44](https://github.com/DACA-Project/daca-fe/commit/cdaff44bb8c1722b83778bd4d6e3b57f85b0ffee))
* **company-indicators:** remove created date column ([c08ece1](https://github.com/DACA-Project/daca-fe/commit/c08ece1d78303636b20c7b3f4a354e77453763b5))
* enhance admin panel with user management features ([4a6c809](https://github.com/DACA-Project/daca-fe/commit/4a6c8090a64c0afcdf1922fa4ae14d87e2a10c67))
* enhance AnomalousPricesTable with TRU code filtering ([4aa473c](https://github.com/DACA-Project/daca-fe/commit/4aa473c317ecacfb674d6f30b8bf9a6fd4585fa8))
* enhance company indicators with detailed info and fix routing ([e7546fa](https://github.com/DACA-Project/daca-fe/commit/e7546fa30e3c22f12e2cd4905e18308580a08b80))
* **frontend:** add anomalous prices indicator page ([3e013f2](https://github.com/DACA-Project/daca-fe/commit/3e013f265f120c9be03efc9b28e22e3264999180))
* **home:** add analyst workbench home page ([6af62f0](https://github.com/DACA-Project/daca-fe/commit/6af62f057616f6a4b1b42a539ec9fd31168ea9da))
* **home:** show region name in recent decisions block ([a07357f](https://github.com/DACA-Project/daca-fe/commit/a07357f7fbf3fb5d23d157dd8c86c48e0151130d))
* implement theme switching and loading skeleton for login page ([fa58e5c](https://github.com/DACA-Project/daca-fe/commit/fa58e5c2f91fa641defbcec200c05d051e58c69d))
* improve dashboard UI and add query caching ([83e4a8a](https://github.com/DACA-Project/daca-fe/commit/83e4a8aaa5312bb61dacceff256a679857a98bad))
* improve tables with mono font and goszakup integration ([27dcdba](https://github.com/DACA-Project/daca-fe/commit/27dcdbab4a67da37d924b9d6b1995c8c581eb20d))
* **IndicatorActionMenu:** add indicator actions support ([f17c250](https://github.com/DACA-Project/daca-fe/commit/f17c250dedeb576c6c90286926ee57b678d754c2))
* **indicator:** add status filter to all indicator tables ([4563754](https://github.com/DACA-Project/daca-fe/commit/456375441975f453648bf1005f6810545292cb59))
* **indicators:** add anomalous prices table with deviation type filter ([68d2d0c](https://github.com/DACA-Project/daca-fe/commit/68d2d0c40bfd8574a0e697e2124eda36dea05635))
* **indicators:** add option to return indicator to IN_REVIEW status ([b06fb16](https://github.com/DACA-Project/daca-fe/commit/b06fb16d02f99e0f34f0f0e2eaa6a4548c62c0e1))
* **indicators:** add option to return indicator to IN_REVIEW status ([88d5dd7](https://github.com/DACA-Project/daca-fe/commit/88d5dd7069caaa79a4d119fcb377a70365bf870a))
* introduce contract diffs dialog ([05057a7](https://github.com/DACA-Project/daca-fe/commit/05057a737ea2d9e453648cb0e045c56430daf6a2))
* introduce dev-tools ([6df63f4](https://github.com/DACA-Project/daca-fe/commit/6df63f49251c9dcae79371591a5dccc8c710e11c))
* introduce dumping contracts table ([#44](https://github.com/DACA-Project/daca-fe/issues/44)) ([1802768](https://github.com/DACA-Project/daca-fe/commit/18027689dfb05aa1dae9bf722623bf0409376c0e))
* introduce indicator unloads ([#18](https://github.com/DACA-Project/daca-fe/issues/18)) ([16f5b69](https://github.com/DACA-Project/daca-fe/commit/16f5b69b3082a44534c5387527ceeb84e6f15735))
* introduce split search ([#38](https://github.com/DACA-Project/daca-fe/issues/38)) ([a0c196a](https://github.com/DACA-Project/daca-fe/commit/a0c196a7a003bef68a2f768fa18834e3252ca480))
* introduce type-safe fetching ([#34](https://github.com/DACA-Project/daca-fe/issues/34)) ([802a40c](https://github.com/DACA-Project/daca-fe/commit/802a40c95a08e1c372aade01070df66d0fcb1397))
* kalovaya implementation of search ([56f6206](https://github.com/DACA-Project/daca-fe/commit/56f6206a5d50552a85166669d58e3b7249f038b5))
* links to customer/supplier ([0208a28](https://github.com/DACA-Project/daca-fe/commit/0208a280309680760a75aa6ab69436edbf89a871))
* remove anomalous prices indicator and add status badge with hover card ([ca7b20e](https://github.com/DACA-Project/daca-fe/commit/ca7b20effd9d4ab077b66074a4e5214bcad09253))
* show news support and tgbot urls in footer ([22e7eab](https://github.com/DACA-Project/daca-fe/commit/22e7eab454111578d5ec926a3fc9e8aad67f54fa))
* show settings icon only for latest indicator action ([3c2cb29](https://github.com/DACA-Project/daca-fe/commit/3c2cb29bbdcd2533054c62463b656dc2dab110ce))
* support searching and unloads in dumping contracts ([4fd2fdb](https://github.com/DACA-Project/daca-fe/commit/4fd2fdbb1e69df785883468306470c6588be4ee0))
* theme switcher ([e8d6df0](https://github.com/DACA-Project/daca-fe/commit/e8d6df08ca62a5aafda4bdec06a49a9205032cba))
* third indicator ([e434b86](https://github.com/DACA-Project/daca-fe/commit/e434b86509c8c009042396db3b9ee292b968e5df))
* toast if incorrect login or password entered ([c2633cb](https://github.com/DACA-Project/daca-fe/commit/c2633cbe5d58102f3feb94e935d0d10e32143a3f))
* **ui:** add AQ favicon SVG icon ([f3492d6](https://github.com/DACA-Project/daca-fe/commit/f3492d68b82281b5474a3416ab891cec313d6af4))
* **ui:** improve admin panel and add environment switcher ([72fbead](https://github.com/DACA-Project/daca-fe/commit/72fbead5093a9c56b4b2f879a9a8ffb8d0592394))
* **ui:** improve overall frontend design and polish ([16940bc](https://github.com/DACA-Project/daca-fe/commit/16940bcd2dcf265338a17cdd8d5f6c778ff65db9))
* **unloads:** UX improvements - remove ID, add loading state ([#108](https://github.com/DACA-Project/daca-fe/issues/108)) ([b5591cc](https://github.com/DACA-Project/daca-fe/commit/b5591ccc5e12d8f29295e1bd4e1bb7e24435d00f))
* update health check logic and maintenance routing ([4aa473c](https://github.com/DACA-Project/daca-fe/commit/4aa473c317ecacfb674d6f30b8bf9a6fd4585fa8))
* upgrade ui ([bae7f6a](https://github.com/DACA-Project/daca-fe/commit/bae7f6a52d812e61be66b76d861acc3461fa45d7))


### Bug Fixes

* **account:** remove dark background from telegram icon ([ae9828d](https://github.com/DACA-Project/daca-fe/commit/ae9828d5a853fcca10d3200d934d53489857b4fc))
* adapt auth schema changes ([9f8e4c2](https://github.com/DACA-Project/daca-fe/commit/9f8e4c2511d11311968ee5cddf8f4bb242874707))
* adapt posthog changes ([1d00ad4](https://github.com/DACA-Project/daca-fe/commit/1d00ad4f771db8294453b84d044c8a70f10a59ec))
* adaptive ([8621604](https://github.com/DACA-Project/daca-fe/commit/8621604408800fadae793a08cad5ff1f23f3d67e))
* add gap in header ([77e3d67](https://github.com/DACA-Project/daca-fe/commit/77e3d67a59ab5967e1846c087d4fd88d3d8f88e7))
* add missing catch error handler ([7f35394](https://github.com/DACA-Project/daca-fe/commit/7f353946b641c45ed55886611f789e4cfdd83e4c))
* add missing import ([eacf17b](https://github.com/DACA-Project/daca-fe/commit/eacf17bcac88bb268f77723264bf80ed8fa5a094))
* add posthog proxy ([6158553](https://github.com/DACA-Project/daca-fe/commit/6158553b2af7ae528bc11c027bfa027706d4c8cc))
* add unload indicator label ([b69cd54](https://github.com/DACA-Project/daca-fe/commit/b69cd54206d95d4623334261f4c369b1e1680301))
* admin panel card heights and DevTools position ([2675298](https://github.com/DACA-Project/daca-fe/commit/26752985011ab03ff561d6ed83d7c03c10ce8fcf))
* **admin:** rename REGION_UNSPECIFIED label to 'Не определённый регион' ([4571972](https://github.com/DACA-Project/daca-fe/commit/4571972a21d1b1ba1ba269ae62936645d0239bec))
* align table columns better ([e932cfc](https://github.com/DACA-Project/daca-fe/commit/e932cfc2498e6f0e76d74a93356f42b5643c3b0b))
* **anomalous-prices:** fix text overlay in BIN columns ([483fcf1](https://github.com/DACA-Project/daca-fe/commit/483fcf172c879b720672de657b2ca25d50de4dcf))
* auth ([5b0404f](https://github.com/DACA-Project/daca-fe/commit/5b0404f872b1b0227565d36028480d680b4e28f2))
* auth refresh token + fix third indicator ([d489444](https://github.com/DACA-Project/daca-fe/commit/d4894442d01c59f45d9fb5743bd48f5994246169))
* **auth:** call `queryClient` in a `vue` context ([303bd13](https://github.com/DACA-Project/daca-fe/commit/303bd134eeb42f6c52bcd348a331bf9dc1c8c546))
* authorization fixed ([1512498](https://github.com/DACA-Project/daca-fe/commit/15124984c8f92adc73f932a46c8f26b9d39642e4))
* buildable stuff ([17c35f6](https://github.com/DACA-Project/daca-fe/commit/17c35f673ae12a22a22a4730ab155fcc2186c5ad))
* bump version ([c05cb89](https://github.com/DACA-Project/daca-fe/commit/c05cb89e7eddf5bbb4bebb297bbaf130fa930a4c))
* change api bindings ([c4c2288](https://github.com/DACA-Project/daca-fe/commit/c4c22882bc2efc24fe1bf33b7a8533d5e0626618))
* change client version ui ([a5faef7](https://github.com/DACA-Project/daca-fe/commit/a5faef7780d953b0b7cf293ad39506fe3c55d408))
* change development server URL ([2d4cd72](https://github.com/DACA-Project/daca-fe/commit/2d4cd72bd50daa9971586da43fd4e2e2b4c7502d))
* change filed titles ([3ad2904](https://github.com/DACA-Project/daca-fe/commit/3ad29045403ab5bac598e7bc09cae1c2cac1c72b))
* change header and layout ([2476071](https://github.com/DACA-Project/daca-fe/commit/24760710dc1045ccbfef162ca2f4147d7899ab22))
* change indicator name ([176b64a](https://github.com/DACA-Project/daca-fe/commit/176b64a588e01e9cb92611b50c63cc148ab153ec))
* change indicator names ([#24](https://github.com/DACA-Project/daca-fe/issues/24)) ([2469d60](https://github.com/DACA-Project/daca-fe/commit/2469d60489737baeb66e8192bf77749a7479f5e7))
* change pagination ([8e2dfe7](https://github.com/DACA-Project/daca-fe/commit/8e2dfe7afa1ae5fff44dc6300a17ab70acdc1b4e))
* change production env ([06dbba0](https://github.com/DACA-Project/daca-fe/commit/06dbba00f6fdbfa071330fef1d0903786e6a3a01))
* change storage key ([121a6a1](https://github.com/DACA-Project/daca-fe/commit/121a6a12b90da843cdaec2a5a42ed4a9fa0236d4))
* change title ([b8ce567](https://github.com/DACA-Project/daca-fe/commit/b8ce567cc07023f11b942ee91736cd8bdf1355d1))
* change user dropdown ([7c615b5](https://github.com/DACA-Project/daca-fe/commit/7c615b586470c6921d0e81f29bccafbebb5dd059))
* change wording ([b6749b3](https://github.com/DACA-Project/daca-fe/commit/b6749b3bccbfe9cdad45ffc16309f9f021c23712))
* clean up stuff ([963dd67](https://github.com/DACA-Project/daca-fe/commit/963dd677dfd8a913e3241932fa90c171bc2a0a72))
* clear method on unmount ([fba837d](https://github.com/DACA-Project/daca-fe/commit/fba837dea7418f91cedeea30d262f62bea35fc59))
* columns in contractdifftable ([#22](https://github.com/DACA-Project/daca-fe/issues/22)) ([b80ce70](https://github.com/DACA-Project/daca-fe/commit/b80ce703ba2c45945a3b9cce02d65d533bf75bb3))
* **company_indicators:** rename 'Вы' to 'Компания' and add tender participant role ([333b552](https://github.com/DACA-Project/daca-fe/commit/333b552c58dfc1eab4d5206d5fc6b58efc0cc5ac))
* **company_indicators:** rename 'Контрагент' to 'Партнер' in table header ([f39cf84](https://github.com/DACA-Project/daca-fe/commit/f39cf84cec67fa2ebde6851af3d4f3da756318d6))
* **company-indicators:** fix table header overlap and indicator labels ([c246044](https://github.com/DACA-Project/daca-fe/commit/c246044571c02998f607e8d837142e1c83918715))
* constrain users card to match registration card height ([2835022](https://github.com/DACA-Project/daca-fe/commit/2835022fb8dc057caae02212631c1f286fb89e6b))
* correct eslint errors ([cb487d4](https://github.com/DACA-Project/daca-fe/commit/cb487d4903b0076043cce8fcfef056884e7a4389))
* dedupe deps ([f55e344](https://github.com/DACA-Project/daca-fe/commit/f55e3448d392aed7c4fff2e4f8547d841bf259ba))
* **deps:** remove tailwindcss-animate ([83e668f](https://github.com/DACA-Project/daca-fe/commit/83e668f515c5e478f7603f2b0970f3e97b64c125))
* disable refetchOnWindowFocus by default ([7991161](https://github.com/DACA-Project/daca-fe/commit/7991161a2fd8fcbe0a912cae3d06a03c4b02ab02))
* display searchText in unloads better ([3616d62](https://github.com/DACA-Project/daca-fe/commit/3616d62b673bc2d6ce651756517b0e717331f973))
* **DownloadButton:** allow unlimited downloads ([f9ae083](https://github.com/DACA-Project/daca-fe/commit/f9ae083161e9fdf36c98e7a715bc914df7573763))
* fallback to cf commit sha ([4dfab98](https://github.com/DACA-Project/daca-fe/commit/4dfab9839bddc75916e0527a111d5d4f0454b719))
* fetch user on mount ([ec8fd13](https://github.com/DACA-Project/daca-fe/commit/ec8fd13e2914d9bd052e4eb9ab4a95fc9d661a32))
* format classes ([69e4e3a](https://github.com/DACA-Project/daca-fe/commit/69e4e3ae5329078ff5b0b694808eda0616fc5cb7))
* format currency poprely ([b8d65cb](https://github.com/DACA-Project/daca-fe/commit/b8d65cb7908102f52a30b365cd5e60dd783a4e47))
* format percent ([6db2bc6](https://github.com/DACA-Project/daca-fe/commit/6db2bc644ccdef990bf19295e5ceb449e3c9ce68))
* format percents properly ([3a3e280](https://github.com/DACA-Project/daca-fe/commit/3a3e28035324c4fd31194fb9f62a82bb451d0aea))
* fuck dev on prod ([64726fe](https://github.com/DACA-Project/daca-fe/commit/64726feb152819480fe45c2f80ac93218c0f8c65))
* fucking docker ([eb45fe5](https://github.com/DACA-Project/daca-fe/commit/eb45fe540fadf65027a1fcf18795a8d3926e6d78))
* get SERVER_URL from envs ([bea97a2](https://github.com/DACA-Project/daca-fe/commit/bea97a244f7ea43cd56aa4bfab99d0418c98d48e))
* handle private queries invalidation properly ([2af31cf](https://github.com/DACA-Project/daca-fe/commit/2af31cf22b00c7cbc3fc02ba07593d6e85658c3e))
* **home:** improve dashboard UX and fix redirect statuses ([e157c2b](https://github.com/DACA-Project/daca-fe/commit/e157c2b800cfa0416ec1812fa2fa355ee1f53171))
* **home:** improve UI consistency for activity and decisions sections ([10b7d46](https://github.com/DACA-Project/daca-fe/commit/10b7d46a0269ea5d34a996b0bf6bb89d4808ce4c))
* identify login as name ([322d3b2](https://github.com/DACA-Project/daca-fe/commit/322d3b2bf0ab79e054b3f0e84bf0f19d3cc9ca9b))
* improve company indicators UX and uniform table columns ([1284465](https://github.com/DACA-Project/daca-fe/commit/128446510561293f90f7d4f010eccdde11a1badc))
* improve table column sizes and update status badge labels ([44381ed](https://github.com/DACA-Project/daca-fe/commit/44381edf7fe53076bb85687adca85b2d4019d9d8))
* increase the number of items displayed in home page summary ([4aa473c](https://github.com/DACA-Project/daca-fe/commit/4aa473c317ecacfb674d6f30b8bf9a6fd4585fa8))
* **logo:** update favicon colors and increase login logo size ([0c1f406](https://github.com/DACA-Project/daca-fe/commit/0c1f40630cf9f57140d79a7bd3060077ab3bd0ed))
* logout on 401 ([a5609a1](https://github.com/DACA-Project/daca-fe/commit/a5609a1334639c3cdb97e72136770c89d3d90f89))
* na durachka ([01d76a5](https://github.com/DACA-Project/daca-fe/commit/01d76a577d6d9366deb9823e2f36176bf7a59962))
* ports for preview ([8a4b61b](https://github.com/DACA-Project/daca-fe/commit/8a4b61b4be918956fad7e0a092ca68c0657b5588))
* preserve URL query params on navigation ([d754931](https://github.com/DACA-Project/daca-fe/commit/d754931d6edaefe3d85c2071f3527d31e985ae73))
* refresh token only for authorized users ([d6a01ba](https://github.com/DACA-Project/daca-fe/commit/d6a01ba4dbe37ebf37549792c509e6f6d72daa3c))
* regenerate api schema ([2df47f7](https://github.com/DACA-Project/daca-fe/commit/2df47f7a0b83d0792faf8f8db833fa87edc7e073))
* remove act types column from problematic contracts table ([26999ab](https://github.com/DACA-Project/daca-fe/commit/26999ab512200bbceb7f4a258bca4a8de75d00c4))
* remove container padding override ([005bc3a](https://github.com/DACA-Project/daca-fe/commit/005bc3a0cbfa1c5c150b8e66b92e8a306c0b78e5))
* remove stuff ([74c296a](https://github.com/DACA-Project/daca-fe/commit/74c296a486b297f3808756816349657103403efe))
* remove unused shit ([9c94712](https://github.com/DACA-Project/daca-fe/commit/9c947129210756770f1afea84b8232ec9243c772))
* rename DACA to AdalQarau ([3a2ead1](https://github.com/DACA-Project/daca-fe/commit/3a2ead163cc247e0fcd93620f26a428ae1f21e32))
* rename goszakup lib ([8de1a86](https://github.com/DACA-Project/daca-fe/commit/8de1a86c5860ef7fe93b29077aaa9d1791f9d88c))
* rename logout button ([5b2ef02](https://github.com/DACA-Project/daca-fe/commit/5b2ef0287b0b50d4a7af4774c4f76f14f3ea71c2))
* required changes ([#15](https://github.com/DACA-Project/daca-fe/issues/15)) ([ee746d7](https://github.com/DACA-Project/daca-fe/commit/ee746d75e2ec3d11afcb4a60d94125ac3411c6a4))
* reset page on search ([d8b2533](https://github.com/DACA-Project/daca-fe/commit/d8b2533f69cd6f50c63d174051e92141bdde4bf9))
* reset year on page switch ([7041ea7](https://github.com/DACA-Project/daca-fe/commit/7041ea7aef66873eaeb72be3d15569fc109233e1))
* resolve import issue ([8dcf266](https://github.com/DACA-Project/daca-fe/commit/8dcf266d5547769afccf9c4658bc0e5bce827985))
* restore admin user actions and fix table column overlap ([3bff6ff](https://github.com/DACA-Project/daca-fe/commit/3bff6ffb82bc0d0889b4bd79e63fdaa0b077ba53))
* return indicator action menu ([a94abc6](https://github.com/DACA-Project/daca-fe/commit/a94abc62b3f861d386903d72b303d92b8664a13d))
* revert .env.production ([40819a3](https://github.com/DACA-Project/daca-fe/commit/40819a3521b185ec870f91c87c62e0bd209a7af4))
* scale up button ([61a0064](https://github.com/DACA-Project/daca-fe/commit/61a006421152afa3ac5d186294f041aafd38c8b2))
* **security:** address multiple security and validation issues ([#106](https://github.com/DACA-Project/daca-fe/issues/106)) ([2c30f81](https://github.com/DACA-Project/daca-fe/commit/2c30f81cb1412fe429be44459a5c76c5a9e1710d))
* set api.daca.kz to .env.production ([f5ab9b2](https://github.com/DACA-Project/daca-fe/commit/f5ab9b29caedb9c08306a5ca66aff0bc8de11522))
* set as-child ([611624d](https://github.com/DACA-Project/daca-fe/commit/611624d10de6246b7d309e1397fae3e77b3db067))
* set proper device width ([b043e66](https://github.com/DACA-Project/daca-fe/commit/b043e66414aa31c85822eeb46fd19f7eb695775a))
* setup app auth ([7374684](https://github.com/DACA-Project/daca-fe/commit/7374684cad9c3bdbb6e52ba419ab113d4695c1ab))
* show anomalous prices on dashboard and fix column overlap ([c0d8e93](https://github.com/DACA-Project/daca-fe/commit/c0d8e93549fd6324877378373321db7fce73da8f))
* show dev tools on stage ([0b2ede7](https://github.com/DACA-Project/daca-fe/commit/0b2ede73580f5f3948a34256c186c42b3ba98953))
* show footer on login page ([c9f2d22](https://github.com/DACA-Project/daca-fe/commit/c9f2d229df521d30c195f22a0233731860b32f22))
* show mode in footer ([f847ccb](https://github.com/DACA-Project/daca-fe/commit/f847ccb78693fc417f9c083e0a9eb7219029509e))
* simplify identify ([5ebef0b](https://github.com/DACA-Project/daca-fe/commit/5ebef0b47a2305eb66fd79aa93a039d64fd09374))
* sync api schema ([c4ef80e](https://github.com/DACA-Project/daca-fe/commit/c4ef80e9428bd8fbcac398c90ba19568dd23d9d0))
* tables structure ([2306bca](https://github.com/DACA-Project/daca-fe/commit/2306bcabf76235445902f62cfe0247bea6c2af43))
* test ([03d492f](https://github.com/DACA-Project/daca-fe/commit/03d492f787c81c2ab8c830a501941d5df518d7f9))
* trigger release ([91ec359](https://github.com/DACA-Project/daca-fe/commit/91ec3596816672e7024ea2f5550b1a9200b9cb53))
* tsc ([34a90dd](https://github.com/DACA-Project/daca-fe/commit/34a90ddb486be468c0c039dc28e21fd7305633ca))
* UI improvements and frequent cobidders cleanup ([64e994f](https://github.com/DACA-Project/daca-fe/commit/64e994f827b5d82bc05d35bbdaaa733c98774101))
* **ui:** fix gear overlap and admin panel scroll ([b8eaa29](https://github.com/DACA-Project/daca-fe/commit/b8eaa29b712f300f331f25576164402c2c72e37c))
* **ui:** improve sidebar, admin panel, and layout ([8c9570b](https://github.com/DACA-Project/daca-fe/commit/8c9570beeef8ab3e4f0a0f5b23db48cba8e56347))
* **ui:** update favicon to neutral gray for better theme compatibility ([597e0d0](https://github.com/DACA-Project/daca-fe/commit/597e0d03ca088e61bd2bc9ef6c7050fa565e69dd))
* **ui:** various login page and dev tools fixes ([1a06796](https://github.com/DACA-Project/daca-fe/commit/1a0679697a61e0cf09543e9c5ebe0af7af3eb4dc))
* **unloads:** redirect to unloads page after creating unload ([92d16b7](https://github.com/DACA-Project/daca-fe/commit/92d16b77b3c70708012cbfd40705c272bb1253e2))
* update css config ([5387d22](https://github.com/DACA-Project/daca-fe/commit/5387d225b1bd6f9ddd95aeb2e1d98cc9dd737439))
* update dropdown styles ([69aac22](https://github.com/DACA-Project/daca-fe/commit/69aac22d586c5edfc86f84c88e42bcc82e75851c))
* update header ([d82c11f](https://github.com/DACA-Project/daca-fe/commit/d82c11f045819f2b435a33dc4ffaaa1307fb31d9))
* update percent formatting logic ([c9a1960](https://github.com/DACA-Project/daca-fe/commit/c9a196001530adbeb818fc52d5e6000506b84526))
* update posthog api host ([6cb284a](https://github.com/DACA-Project/daca-fe/commit/6cb284a88895b9d24be61658b1bc1464f50cb3ad))
* update stage api ([ff3b052](https://github.com/DACA-Project/daca-fe/commit/ff3b052a3ad3f156077bcc759a66eb7862634a34))
* use actual sortOrder ([5914c16](https://github.com/DACA-Project/daca-fe/commit/5914c16c8d7a36c28151a690a972229da0b69d82))
* use stage on previews ([9bf854f](https://github.com/DACA-Project/daca-fe/commit/9bf854f58c9c73c57717e6bc543f776ffcdd7876))
* use swagger url for typegen ([3ba3af0](https://github.com/DACA-Project/daca-fe/commit/3ba3af05c62d111df59aad32322b385ef6803d2e))
* use versioned endpoints properly ([2593cab](https://github.com/DACA-Project/daca-fe/commit/2593cabde55f428272bec88a380a5ceb032917f8))
* users table fills available card space ([2cb52ae](https://github.com/DACA-Project/daca-fe/commit/2cb52ae059c10a9c025a6738f295bc2b4fc0b250))


### Reverts

* "fix: sync api schema" ([5cd131c](https://github.com/DACA-Project/daca-fe/commit/5cd131cb02b0ca8496a8cd6d192e71ffa237b92d))
* restore original DevTools API switcher ([c01a725](https://github.com/DACA-Project/daca-fe/commit/c01a7250092eb2f16928b9aa54d4135ff26e1211))
* undo stuff to trigger release ([ff69fca](https://github.com/DACA-Project/daca-fe/commit/ff69fca7f4c85c79969f946f7f0e03e09a5b29cb))


### Miscellaneous Chores

* upgrade vite and vitest ([7c58b60](https://github.com/DACA-Project/daca-fe/commit/7c58b6052a4fca61f95418f9d5cc892f160a40c1))

## [3.10.0](https://github.com/DACA-Project/daca-fe/compare/v3.9.5...v3.10.0) (2026-01-09)


### Features

* add admin panel with user registration ([dec585f](https://github.com/DACA-Project/daca-fe/commit/dec585f3f72b3c8e6fa53887102d62bd9a8e34a8))
* add anomalous prices export and update UI components ([e062cb1](https://github.com/DACA-Project/daca-fe/commit/e062cb1b6df641b7735e47ff56cbf6637a22fb59))
* add CobiddersPercentageModal to indicator entity exports ([4aa473c](https://github.com/DACA-Project/daca-fe/commit/4aa473c317ecacfb674d6f30b8bf9a6fd4585fa8))
* add dynamic columns for frequent cobidders based on selected BINs ([4aa473c](https://github.com/DACA-Project/daca-fe/commit/4aa473c317ecacfb674d6f30b8bf9a6fd4585fa8))
* add frequent cobidders indicator page ([a167973](https://github.com/DACA-Project/daca-fe/commit/a16797332a54319721fec0dbed99b829fa108468))
* add frequent cobidders indicator page ([#98](https://github.com/DACA-Project/daca-fe/issues/98)) ([cfd55fe](https://github.com/DACA-Project/daca-fe/commit/cfd55fedb849c6b2ffd6d6d4479fd7cd80b33564))
* add new indicator Company_Indicators ([47bbf55](https://github.com/DACA-Project/daca-fe/commit/47bbf55c27cffd774b927d457915f6b0eea45f34))
* add sever health checks on mount ([#84](https://github.com/DACA-Project/daca-fe/issues/84)) ([43dc5b5](https://github.com/DACA-Project/daca-fe/commit/43dc5b58a082a4b4f04f1fffdfb943ed5bf53d8b))
* add tenge symbol and make company name link to goszakup ([8180392](https://github.com/DACA-Project/daca-fe/commit/8180392b5a443fa01198e0c8bf98ec3c4a0391f5))
* add test daca-host ([9d766ba](https://github.com/DACA-Project/daca-fe/commit/9d766ba475bd197fcb08597b27350fba4d83872d))
* add YearPicker to CustomerSupplierPair and FrequentCobidders tables ([87f9799](https://github.com/DACA-Project/daca-fe/commit/87f9799438c12362a8152af511b7f784ad348bb5))
* **admin:** add assignee selection for status changes ([6179016](https://github.com/DACA-Project/daca-fe/commit/6179016d4ae1cb3df1da7efdd6ed992eb1ac8fdc))
* **admin:** add backend search and user name editing ([71a91ad](https://github.com/DACA-Project/daca-fe/commit/71a91ad553851b9c8c39547b80a8b4eab6f12b23))
* **admin:** add database stats table and improve UI ([09d3fea](https://github.com/DACA-Project/daca-fe/commit/09d3fea3c4756e3fe1e14680e2f39775cf4173e4))
* **admin:** add recent user actions section ([04ac30b](https://github.com/DACA-Project/daca-fe/commit/04ac30b3456d5c5fbb5fef5ab9ab48f695a2b76a))
* **admin:** add REGION_UNSPECIFIED to regions list ([6e3ee1b](https://github.com/DACA-Project/daca-fe/commit/6e3ee1bc227c6fe53e33ff8e986b420655e8d099))
* **admin:** add status change modal and reorder sections ([d3fc56b](https://github.com/DACA-Project/daca-fe/commit/d3fc56bc8a795057c9f204e91918c869005e5dc4))
* **admin:** add users management ([3d93a6a](https://github.com/DACA-Project/daca-fe/commit/3d93a6a9665946cf3ab5aad3a4e7b958869ec3b3))
* **anomalous_prices:** display dual median prices with deviations ([ee556f8](https://github.com/DACA-Project/daca-fe/commit/ee556f8070cb6c63169dca60145cea4f0abd7a72))
* **anomalous_prices:** use HoverCard for ENS-TRU name tooltip ([d95cfec](https://github.com/DACA-Project/daca-fe/commit/d95cfec78df0bd6315b3b63ea9bb1bb005c73009))
* **api:** update OpenAPI schema with anomalous prices endpoints from test environment ([7ef0768](https://github.com/DACA-Project/daca-fe/commit/7ef0768e4197006dccaf22dc55539f2b1d9f9ebc))
* **auth:** add remember me checkbox to login page ([a858d82](https://github.com/DACA-Project/daca-fe/commit/a858d82cb8c9326d735b17379fb5e3e38094f1e7))
* **bin-filter:** add BinFilterModal component for filtering by BIN ([4a776fd](https://github.com/DACA-Project/daca-fe/commit/4a776fdd3a41231db378af925791ae4625c71ed9))
* **cobidders:** introduce CobiddersPercentageModal component for displaying participant percentages ([4a776fd](https://github.com/DACA-Project/daca-fe/commit/4a776fdd3a41231db378af925791ae4625c71ed9))
* **company-indicators:** add summary cards and clickable ID navigation ([cdaff44](https://github.com/DACA-Project/daca-fe/commit/cdaff44bb8c1722b83778bd4d6e3b57f85b0ffee))
* **company-indicators:** remove created date column ([c08ece1](https://github.com/DACA-Project/daca-fe/commit/c08ece1d78303636b20c7b3f4a354e77453763b5))
* enhance admin panel with user management features ([4a6c809](https://github.com/DACA-Project/daca-fe/commit/4a6c8090a64c0afcdf1922fa4ae14d87e2a10c67))
* enhance AnomalousPricesTable with TRU code filtering ([4aa473c](https://github.com/DACA-Project/daca-fe/commit/4aa473c317ecacfb674d6f30b8bf9a6fd4585fa8))
* enhance company indicators with detailed info and fix routing ([e7546fa](https://github.com/DACA-Project/daca-fe/commit/e7546fa30e3c22f12e2cd4905e18308580a08b80))
* **frontend:** add anomalous prices indicator page ([3e013f2](https://github.com/DACA-Project/daca-fe/commit/3e013f265f120c9be03efc9b28e22e3264999180))
* **home:** add analyst workbench home page ([6af62f0](https://github.com/DACA-Project/daca-fe/commit/6af62f057616f6a4b1b42a539ec9fd31168ea9da))
* **home:** show region name in recent decisions block ([a07357f](https://github.com/DACA-Project/daca-fe/commit/a07357f7fbf3fb5d23d157dd8c86c48e0151130d))
* implement theme switching and loading skeleton for login page ([fa58e5c](https://github.com/DACA-Project/daca-fe/commit/fa58e5c2f91fa641defbcec200c05d051e58c69d))
* improve dashboard UI and add query caching ([83e4a8a](https://github.com/DACA-Project/daca-fe/commit/83e4a8aaa5312bb61dacceff256a679857a98bad))
* improve tables with mono font and goszakup integration ([27dcdba](https://github.com/DACA-Project/daca-fe/commit/27dcdbab4a67da37d924b9d6b1995c8c581eb20d))
* **indicator:** add status filter to all indicator tables ([4563754](https://github.com/DACA-Project/daca-fe/commit/456375441975f453648bf1005f6810545292cb59))
* **indicators:** add anomalous prices table with deviation type filter ([68d2d0c](https://github.com/DACA-Project/daca-fe/commit/68d2d0c40bfd8574a0e697e2124eda36dea05635))
* **indicators:** add option to return indicator to IN_REVIEW status ([b06fb16](https://github.com/DACA-Project/daca-fe/commit/b06fb16d02f99e0f34f0f0e2eaa6a4548c62c0e1))
* **indicators:** add option to return indicator to IN_REVIEW status ([88d5dd7](https://github.com/DACA-Project/daca-fe/commit/88d5dd7069caaa79a4d119fcb377a70365bf870a))
* remove anomalous prices indicator and add status badge with hover card ([ca7b20e](https://github.com/DACA-Project/daca-fe/commit/ca7b20effd9d4ab077b66074a4e5214bcad09253))
* show settings icon only for latest indicator action ([3c2cb29](https://github.com/DACA-Project/daca-fe/commit/3c2cb29bbdcd2533054c62463b656dc2dab110ce))
* **ui:** add AQ favicon SVG icon ([f3492d6](https://github.com/DACA-Project/daca-fe/commit/f3492d68b82281b5474a3416ab891cec313d6af4))
* **ui:** improve admin panel and add environment switcher ([72fbead](https://github.com/DACA-Project/daca-fe/commit/72fbead5093a9c56b4b2f879a9a8ffb8d0592394))
* **ui:** improve overall frontend design and polish ([16940bc](https://github.com/DACA-Project/daca-fe/commit/16940bcd2dcf265338a17cdd8d5f6c778ff65db9))
* **unloads:** UX improvements - remove ID, add loading state ([#108](https://github.com/DACA-Project/daca-fe/issues/108)) ([b5591cc](https://github.com/DACA-Project/daca-fe/commit/b5591ccc5e12d8f29295e1bd4e1bb7e24435d00f))
* update health check logic and maintenance routing ([4aa473c](https://github.com/DACA-Project/daca-fe/commit/4aa473c317ecacfb674d6f30b8bf9a6fd4585fa8))


### Bug Fixes

* **account:** remove dark background from telegram icon ([ae9828d](https://github.com/DACA-Project/daca-fe/commit/ae9828d5a853fcca10d3200d934d53489857b4fc))
* admin panel card heights and DevTools position ([2675298](https://github.com/DACA-Project/daca-fe/commit/26752985011ab03ff561d6ed83d7c03c10ce8fcf))
* **admin:** rename REGION_UNSPECIFIED label to 'Не определённый регион' ([4571972](https://github.com/DACA-Project/daca-fe/commit/4571972a21d1b1ba1ba269ae62936645d0239bec))
* **anomalous-prices:** fix text overlay in BIN columns ([483fcf1](https://github.com/DACA-Project/daca-fe/commit/483fcf172c879b720672de657b2ca25d50de4dcf))
* change title ([b8ce567](https://github.com/DACA-Project/daca-fe/commit/b8ce567cc07023f11b942ee91736cd8bdf1355d1))
* **company_indicators:** rename 'Вы' to 'Компания' and add tender participant role ([333b552](https://github.com/DACA-Project/daca-fe/commit/333b552c58dfc1eab4d5206d5fc6b58efc0cc5ac))
* **company_indicators:** rename 'Контрагент' to 'Партнер' in table header ([f39cf84](https://github.com/DACA-Project/daca-fe/commit/f39cf84cec67fa2ebde6851af3d4f3da756318d6))
* **company-indicators:** fix table header overlap and indicator labels ([c246044](https://github.com/DACA-Project/daca-fe/commit/c246044571c02998f607e8d837142e1c83918715))
* constrain users card to match registration card height ([2835022](https://github.com/DACA-Project/daca-fe/commit/2835022fb8dc057caae02212631c1f286fb89e6b))
* **home:** improve dashboard UX and fix redirect statuses ([e157c2b](https://github.com/DACA-Project/daca-fe/commit/e157c2b800cfa0416ec1812fa2fa355ee1f53171))
* **home:** improve UI consistency for activity and decisions sections ([10b7d46](https://github.com/DACA-Project/daca-fe/commit/10b7d46a0269ea5d34a996b0bf6bb89d4808ce4c))
* improve company indicators UX and uniform table columns ([1284465](https://github.com/DACA-Project/daca-fe/commit/128446510561293f90f7d4f010eccdde11a1badc))
* improve table column sizes and update status badge labels ([44381ed](https://github.com/DACA-Project/daca-fe/commit/44381edf7fe53076bb85687adca85b2d4019d9d8))
* increase the number of items displayed in home page summary ([4aa473c](https://github.com/DACA-Project/daca-fe/commit/4aa473c317ecacfb674d6f30b8bf9a6fd4585fa8))
* **logo:** update favicon colors and increase login logo size ([0c1f406](https://github.com/DACA-Project/daca-fe/commit/0c1f40630cf9f57140d79a7bd3060077ab3bd0ed))
* preserve URL query params on navigation ([d754931](https://github.com/DACA-Project/daca-fe/commit/d754931d6edaefe3d85c2071f3527d31e985ae73))
* remove act types column from problematic contracts table ([26999ab](https://github.com/DACA-Project/daca-fe/commit/26999ab512200bbceb7f4a258bca4a8de75d00c4))
* restore admin user actions and fix table column overlap ([3bff6ff](https://github.com/DACA-Project/daca-fe/commit/3bff6ffb82bc0d0889b4bd79e63fdaa0b077ba53))
* **security:** address multiple security and validation issues ([#106](https://github.com/DACA-Project/daca-fe/issues/106)) ([2c30f81](https://github.com/DACA-Project/daca-fe/commit/2c30f81cb1412fe429be44459a5c76c5a9e1710d))
* show anomalous prices on dashboard and fix column overlap ([c0d8e93](https://github.com/DACA-Project/daca-fe/commit/c0d8e93549fd6324877378373321db7fce73da8f))
* UI improvements and frequent cobidders cleanup ([64e994f](https://github.com/DACA-Project/daca-fe/commit/64e994f827b5d82bc05d35bbdaaa733c98774101))
* **ui:** fix gear overlap and admin panel scroll ([b8eaa29](https://github.com/DACA-Project/daca-fe/commit/b8eaa29b712f300f331f25576164402c2c72e37c))
* **ui:** improve sidebar, admin panel, and layout ([8c9570b](https://github.com/DACA-Project/daca-fe/commit/8c9570beeef8ab3e4f0a0f5b23db48cba8e56347))
* **ui:** update favicon to neutral gray for better theme compatibility ([597e0d0](https://github.com/DACA-Project/daca-fe/commit/597e0d03ca088e61bd2bc9ef6c7050fa565e69dd))
* **ui:** various login page and dev tools fixes ([1a06796](https://github.com/DACA-Project/daca-fe/commit/1a0679697a61e0cf09543e9c5ebe0af7af3eb4dc))
* **unloads:** redirect to unloads page after creating unload ([92d16b7](https://github.com/DACA-Project/daca-fe/commit/92d16b77b3c70708012cbfd40705c272bb1253e2))
* users table fills available card space ([2cb52ae](https://github.com/DACA-Project/daca-fe/commit/2cb52ae059c10a9c025a6738f295bc2b4fc0b250))


### Reverts

* restore original DevTools API switcher ([c01a725](https://github.com/DACA-Project/daca-fe/commit/c01a7250092eb2f16928b9aa54d4135ff26e1211))

## [3.16.0](https://github.com/DACA-Project/daca-fe/compare/v3.15.0...v3.16.0) (2026-01-09)


### Features

* add CobiddersPercentageModal to indicator entity exports ([c4b89e8](https://github.com/DACA-Project/daca-fe/commit/c4b89e8b2574c49a5d2ade63c2f5750519f27ed2))
* add dynamic columns for frequent cobidders based on selected BINs ([c4b89e8](https://github.com/DACA-Project/daca-fe/commit/c4b89e8b2574c49a5d2ade63c2f5750519f27ed2))
* **bin-filter:** add BinFilterModal component for filtering by BIN ([2fe5d54](https://github.com/DACA-Project/daca-fe/commit/2fe5d549c87aef7f5a2b7c1c26705e03e3915c62))
* **cobidders:** introduce CobiddersPercentageModal component for displaying participant percentages ([2fe5d54](https://github.com/DACA-Project/daca-fe/commit/2fe5d549c87aef7f5a2b7c1c26705e03e3915c62))
* enhance AnomalousPricesTable with TRU code filtering ([c4b89e8](https://github.com/DACA-Project/daca-fe/commit/c4b89e8b2574c49a5d2ade63c2f5750519f27ed2))
* **unloads:** UX improvements - remove ID, add loading state ([#108](https://github.com/DACA-Project/daca-fe/issues/108)) ([64c5016](https://github.com/DACA-Project/daca-fe/commit/64c50165ba54671d35bbc29c23844bea02284725))
* update health check logic and maintenance routing ([c4b89e8](https://github.com/DACA-Project/daca-fe/commit/c4b89e8b2574c49a5d2ade63c2f5750519f27ed2))


### Bug Fixes

* increase the number of items displayed in home page summary ([c4b89e8](https://github.com/DACA-Project/daca-fe/commit/c4b89e8b2574c49a5d2ade63c2f5750519f27ed2))
* **security:** address multiple security and validation issues ([#106](https://github.com/DACA-Project/daca-fe/issues/106)) ([fa65f99](https://github.com/DACA-Project/daca-fe/commit/fa65f9930216e840c9ab3b63692d27204b77d323))
* **unloads:** redirect to unloads page after creating unload ([0a39932](https://github.com/DACA-Project/daca-fe/commit/0a39932d9eebca019244b22fa29dda4fdfd80786))

## [3.15.0](https://github.com/DACA-Project/daca-fe/compare/v3.14.0...v3.15.0) (2025-12-29)


### Features

* show settings icon only for latest indicator action ([0907985](https://github.com/DACA-Project/daca-fe/commit/0907985bad9cd4b560542afe8e714ce6d9a732d1))

## [3.14.0](https://github.com/DACA-Project/daca-fe/compare/v3.13.0...v3.14.0) (2025-12-29)


### Features

* **indicators:** add option to return indicator to IN_REVIEW status ([8dbf7e0](https://github.com/DACA-Project/daca-fe/commit/8dbf7e05cb62058f7cd4f62abc2e27dedcacaa70))

## [3.13.0](https://github.com/DACA-Project/daca-fe/compare/v3.12.0...v3.13.0) (2025-12-29)


### Features

* add tenge symbol and make company name link to goszakup ([22cf08e](https://github.com/DACA-Project/daca-fe/commit/22cf08eb0b1bca6cce5f42f82bd9ae1de9e1e1c1))
* improve dashboard UI and add query caching ([d84a60e](https://github.com/DACA-Project/daca-fe/commit/d84a60e74b5c7753be419fd517335fe1cacc5a75))
* improve tables with mono font and goszakup integration ([162fbb3](https://github.com/DACA-Project/daca-fe/commit/162fbb305fb47864feaffeebb583d89c63b9df29))
* **indicators:** add option to return indicator to IN_REVIEW status ([417a007](https://github.com/DACA-Project/daca-fe/commit/417a007435bf05e9f8d0b44487d1426ded36586e))


### Bug Fixes

* **home:** improve dashboard UX and fix redirect statuses ([1ee0987](https://github.com/DACA-Project/daca-fe/commit/1ee0987f560b3fa5b0b3019985409f5bf63c03a7))
* **home:** improve UI consistency for activity and decisions sections ([cef0cd3](https://github.com/DACA-Project/daca-fe/commit/cef0cd378df01a175037a37bd6d8fea5a2ed1305))
* restore admin user actions and fix table column overlap ([2316aad](https://github.com/DACA-Project/daca-fe/commit/2316aadce7dcaee8896d8a152f471adb2934b560))

## [3.12.0](https://github.com/DACA-Project/daca-fe/compare/v3.11.0...v3.12.0) (2025-12-29)


### Features

* add tenge symbol and make company name link to goszakup ([22cf08e](https://github.com/DACA-Project/daca-fe/commit/22cf08eb0b1bca6cce5f42f82bd9ae1de9e1e1c1))
* **admin:** add assignee selection for status changes ([0601c1e](https://github.com/DACA-Project/daca-fe/commit/0601c1e5ddaadf00cfa01b9dd989e4b355afd143))
* **admin:** add recent user actions section ([6b58aa0](https://github.com/DACA-Project/daca-fe/commit/6b58aa043f64d360de62696a3b781e53fb5813f7))
* **admin:** add status change modal and reorder sections ([b4ebe24](https://github.com/DACA-Project/daca-fe/commit/b4ebe24ead265dd1b98be9634cdb92b10fb120c3))
* improve tables with mono font and goszakup integration ([162fbb3](https://github.com/DACA-Project/daca-fe/commit/162fbb305fb47864feaffeebb583d89c63b9df29))
* **indicators:** add option to return indicator to IN_REVIEW status ([417a007](https://github.com/DACA-Project/daca-fe/commit/417a007435bf05e9f8d0b44487d1426ded36586e))


### Bug Fixes

* **home:** improve dashboard UX and fix redirect statuses ([1ee0987](https://github.com/DACA-Project/daca-fe/commit/1ee0987f560b3fa5b0b3019985409f5bf63c03a7))
* **home:** improve UI consistency for activity and decisions sections ([cef0cd3](https://github.com/DACA-Project/daca-fe/commit/cef0cd378df01a175037a37bd6d8fea5a2ed1305))

## [3.11.0](https://github.com/DACA-Project/daca-fe/compare/v3.10.0...v3.11.0) (2025-12-24)


### Features

* add frequent cobidders indicator page ([#98](https://github.com/DACA-Project/daca-fe/issues/98)) ([cfefc33](https://github.com/DACA-Project/daca-fe/commit/cfefc33b03026929d3c80039b9fa43f2cfc5a5d4))
* add new indicator Company_Indicators ([b341eb1](https://github.com/DACA-Project/daca-fe/commit/b341eb1e57211145f748df70fcef24bc8455f07a))
* add test daca-host ([50a4146](https://github.com/DACA-Project/daca-fe/commit/50a4146eba04ad82584f996edf361c125a2118e6))

## [3.10.0](https://github.com/DACA-Project/daca-fe/compare/v3.9.5...v3.10.0) (2025-12-10)

### Features

- add sever health checks on mount ([#84](https://github.com/DACA-Project/daca-fe/issues/84)) ([43dc5b5](https://github.com/DACA-Project/daca-fe/commit/43dc5b58a082a4b4f04f1fffdfb943ed5bf53d8b))

### Bug Fixes

- change title ([b8ce567](https://github.com/DACA-Project/daca-fe/commit/b8ce567cc07023f11b942ee91736cd8bdf1355d1))

## [3.9.5](https://github.com/DACA-Project/daca-fe/compare/v3.9.4...v3.9.5) (2025-09-05)

### Bug Fixes

- dedupe deps ([f55e344](https://github.com/DACA-Project/daca-fe/commit/f55e3448d392aed7c4fff2e4f8547d841bf259ba))

## [3.9.4](https://github.com/DACA-Project/daca-fe/compare/v3.9.3...v3.9.4) (2025-08-03)

### Bug Fixes

- update percent formatting logic ([c9a1960](https://github.com/DACA-Project/daca-fe/commit/c9a196001530adbeb818fc52d5e6000506b84526))

## [3.9.3](https://github.com/DACA-Project/daca-fe/compare/v3.9.2...v3.9.3) (2025-08-01)

### Bug Fixes

- format percents properly ([3a3e280](https://github.com/DACA-Project/daca-fe/commit/3a3e28035324c4fd31194fb9f62a82bb451d0aea))
- remove container padding override ([005bc3a](https://github.com/DACA-Project/daca-fe/commit/005bc3a0cbfa1c5c150b8e66b92e8a306c0b78e5))

## [3.9.2](https://github.com/DACA-Project/daca-fe/compare/v3.9.1...v3.9.2) (2025-07-30)

### Bug Fixes

- logout on 401 ([a5609a1](https://github.com/DACA-Project/daca-fe/commit/a5609a1334639c3cdb97e72136770c89d3d90f89))

## [3.9.1](https://github.com/DACA-Project/daca-fe/compare/v3.9.0...v3.9.1) (2025-07-29)

### Bug Fixes

- change indicator name ([176b64a](https://github.com/DACA-Project/daca-fe/commit/176b64a588e01e9cb92611b50c63cc148ab153ec))

## [3.9.0](https://github.com/DACA-Project/daca-fe/compare/v3.8.2...v3.9.0) (2025-07-27)

### Features

- add minimal dumping contract table ([40f12c6](https://github.com/DACA-Project/daca-fe/commit/40f12c688f0d0e2e9cd094f305a4d521d03d2e07))
- support searching and unloads in dumping contracts ([4fd2fdb](https://github.com/DACA-Project/daca-fe/commit/4fd2fdbb1e69df785883468306470c6588be4ee0))

### Bug Fixes

- add unload indicator label ([b69cd54](https://github.com/DACA-Project/daca-fe/commit/b69cd54206d95d4623334261f4c369b1e1680301))

## [3.8.2](https://github.com/DACA-Project/daca-fe/compare/v3.8.1...v3.8.2) (2025-07-10)

### Bug Fixes

- change wording ([b6749b3](https://github.com/DACA-Project/daca-fe/commit/b6749b3bccbfe9cdad45ffc16309f9f021c23712))
- remove unused shit ([9c94712](https://github.com/DACA-Project/daca-fe/commit/9c947129210756770f1afea84b8232ec9243c772))
- rename DACA to AdalQarau ([3a2ead1](https://github.com/DACA-Project/daca-fe/commit/3a2ead163cc247e0fcd93620f26a428ae1f21e32))

## [3.8.1](https://github.com/DACA-Project/daca-fe/compare/v3.8.0...v3.8.1) (2025-07-07)

### Bug Fixes

- add missing import ([eacf17b](https://github.com/DACA-Project/daca-fe/commit/eacf17bcac88bb268f77723264bf80ed8fa5a094))

## [3.8.0](https://github.com/DACA-Project/daca-fe/compare/v3.7.3...v3.8.0) (2025-07-06)

### Features

- add settings page with connected accounts section ([#63](https://github.com/DACA-Project/daca-fe/issues/63)) ([fefdf8d](https://github.com/DACA-Project/daca-fe/commit/fefdf8de5316d9ad4723ab18a620240e61c72e0f))
- show news support and tgbot urls in footer ([22e7eab](https://github.com/DACA-Project/daca-fe/commit/22e7eab454111578d5ec926a3fc9e8aad67f54fa))

## [3.7.3](https://github.com/DACA-Project/daca-fe/compare/v3.7.2...v3.7.3) (2025-07-06)

### Bug Fixes

- adapt auth schema changes ([9f8e4c2](https://github.com/DACA-Project/daca-fe/commit/9f8e4c2511d11311968ee5cddf8f4bb242874707))
- add missing catch error handler ([7f35394](https://github.com/DACA-Project/daca-fe/commit/7f353946b641c45ed55886611f789e4cfdd83e4c))
- change header and layout ([2476071](https://github.com/DACA-Project/daca-fe/commit/24760710dc1045ccbfef162ca2f4147d7899ab22))
- change user dropdown ([7c615b5](https://github.com/DACA-Project/daca-fe/commit/7c615b586470c6921d0e81f29bccafbebb5dd059))
- fetch user on mount ([ec8fd13](https://github.com/DACA-Project/daca-fe/commit/ec8fd13e2914d9bd052e4eb9ab4a95fc9d661a32))
- simplify identify ([5ebef0b](https://github.com/DACA-Project/daca-fe/commit/5ebef0b47a2305eb66fd79aa93a039d64fd09374))
- tsc ([34a90dd](https://github.com/DACA-Project/daca-fe/commit/34a90ddb486be468c0c039dc28e21fd7305633ca))
- update css config ([5387d22](https://github.com/DACA-Project/daca-fe/commit/5387d225b1bd6f9ddd95aeb2e1d98cc9dd737439))

## [3.7.2](https://github.com/DACA-Project/daca-fe/compare/v3.7.1...v3.7.2) (2025-06-20)

### Bug Fixes

- set as-child ([611624d](https://github.com/DACA-Project/daca-fe/commit/611624d10de6246b7d309e1397fae3e77b3db067))

## [3.7.1](https://github.com/DACA-Project/daca-fe/compare/v3.7.0...v3.7.1) (2025-06-11)

### Bug Fixes

- format classes ([69e4e3a](https://github.com/DACA-Project/daca-fe/commit/69e4e3ae5329078ff5b0b694808eda0616fc5cb7))

## [3.7.0](https://github.com/DACA-Project/daca-fe/compare/v3.6.8...v3.7.0) (2025-06-11)

### Features

- upgrade ui ([bae7f6a](https://github.com/DACA-Project/daca-fe/commit/bae7f6a52d812e61be66b76d861acc3461fa45d7))

### Bug Fixes

- change pagination ([8e2dfe7](https://github.com/DACA-Project/daca-fe/commit/8e2dfe7afa1ae5fff44dc6300a17ab70acdc1b4e))

## [3.6.8](https://github.com/DACA-Project/daca-fe/compare/v3.6.7...v3.6.8) (2025-06-07)

### Bug Fixes

- update posthog api host ([6cb284a](https://github.com/DACA-Project/daca-fe/commit/6cb284a88895b9d24be61658b1bc1464f50cb3ad))

## [3.6.7](https://github.com/DACA-Project/daca-fe/compare/v3.6.6...v3.6.7) (2025-06-05)

### Bug Fixes

- use actual sortOrder ([5914c16](https://github.com/DACA-Project/daca-fe/commit/5914c16c8d7a36c28151a690a972229da0b69d82))

## [3.6.6](https://github.com/DACA-Project/daca-fe/compare/v3.6.5...v3.6.6) (2025-06-05)

### Bug Fixes

- correct eslint errors ([cb487d4](https://github.com/DACA-Project/daca-fe/commit/cb487d4903b0076043cce8fcfef056884e7a4389))

## [3.6.5](https://github.com/DACA-Project/daca-fe/compare/v3.6.4...v3.6.5) (2025-06-05)

### Bug Fixes

- **deps:** remove tailwindcss-animate ([83e668f](https://github.com/DACA-Project/daca-fe/commit/83e668f515c5e478f7603f2b0970f3e97b64c125))

## [3.6.4](https://github.com/DACA-Project/daca-fe/compare/v3.6.3...v3.6.4) (2025-06-05)

### Bug Fixes

- change api bindings ([c4c2288](https://github.com/DACA-Project/daca-fe/commit/c4c22882bc2efc24fe1bf33b7a8533d5e0626618))
- regenerate api schema ([2df47f7](https://github.com/DACA-Project/daca-fe/commit/2df47f7a0b83d0792faf8f8db833fa87edc7e073))
- use swagger url for typegen ([3ba3af0](https://github.com/DACA-Project/daca-fe/commit/3ba3af05c62d111df59aad32322b385ef6803d2e))

## [3.6.3](https://github.com/DACA-Project/daca-fe/compare/v3.6.2...v3.6.3) (2025-06-04)

### Bug Fixes

- trigger release ([91ec359](https://github.com/DACA-Project/daca-fe/commit/91ec3596816672e7024ea2f5550b1a9200b9cb53))

### Reverts

- undo stuff to trigger release ([ff69fca](https://github.com/DACA-Project/daca-fe/commit/ff69fca7f4c85c79969f946f7f0e03e09a5b29cb))

## [3.6.2](https://github.com/DACA-Project/daca-fe/compare/v3.6.1...v3.6.2) (2025-05-10)

### Bug Fixes

- align table columns better ([e932cfc](https://github.com/DACA-Project/daca-fe/commit/e932cfc2498e6f0e76d74a93356f42b5643c3b0b))

## [3.6.1](https://github.com/DACA-Project/daca-fe/compare/v3.6.0...v3.6.1) (2025-05-10)

### Bug Fixes

- refresh token only for authorized users ([d6a01ba](https://github.com/DACA-Project/daca-fe/commit/d6a01ba4dbe37ebf37549792c509e6f6d72daa3c))

## [3.6.0](https://github.com/DACA-Project/daca-fe/compare/v3.5.3...v3.6.0) (2025-04-20)

### Features

- introduce dumping contracts table ([#44](https://github.com/DACA-Project/daca-fe/issues/44)) ([1802768](https://github.com/DACA-Project/daca-fe/commit/18027689dfb05aa1dae9bf722623bf0409376c0e))

### Bug Fixes

- change filed titles ([3ad2904](https://github.com/DACA-Project/daca-fe/commit/3ad29045403ab5bac598e7bc09cae1c2cac1c72b))
- format percent ([6db2bc6](https://github.com/DACA-Project/daca-fe/commit/6db2bc644ccdef990bf19295e5ceb449e3c9ce68))

## [3.5.3](https://github.com/DACA-Project/daca-fe/compare/v3.5.2...v3.5.3) (2025-04-11)

### Bug Fixes

- add posthog proxy ([6158553](https://github.com/DACA-Project/daca-fe/commit/6158553b2af7ae528bc11c027bfa027706d4c8cc))

## [3.5.2](https://github.com/DACA-Project/daca-fe/compare/v3.5.1...v3.5.2) (2025-04-02)

### Bug Fixes

- rename goszakup lib ([8de1a86](https://github.com/DACA-Project/daca-fe/commit/8de1a86c5860ef7fe93b29077aaa9d1791f9d88c))

## [3.5.1](https://github.com/DACA-Project/daca-fe/compare/v3.5.0...v3.5.1) (2025-04-01)

### Bug Fixes

- adapt posthog changes ([1d00ad4](https://github.com/DACA-Project/daca-fe/commit/1d00ad4f771db8294453b84d044c8a70f10a59ec))
- remove stuff ([74c296a](https://github.com/DACA-Project/daca-fe/commit/74c296a486b297f3808756816349657103403efe))

## [3.5.0](https://github.com/DACA-Project/daca-fe/compare/v3.4.0...v3.5.0) (2025-04-01)

### Features

- introduce contract diffs dialog ([05057a7](https://github.com/DACA-Project/daca-fe/commit/05057a737ea2d9e453648cb0e045c56430daf6a2))

### Bug Fixes

- display searchText in unloads better ([3616d62](https://github.com/DACA-Project/daca-fe/commit/3616d62b673bc2d6ce651756517b0e717331f973))

## [3.4.0](https://github.com/DACA-Project/daca-fe/compare/v3.3.1...v3.4.0) (2025-03-15)

### Features

- introduce split search ([#38](https://github.com/DACA-Project/daca-fe/issues/38)) ([a0c196a](https://github.com/DACA-Project/daca-fe/commit/a0c196a7a003bef68a2f768fa18834e3252ca480))

## [3.3.1](https://github.com/DACA-Project/daca-fe/compare/v3.3.0...v3.3.1) (2025-03-14)

### Bug Fixes

- show dev tools on stage ([0b2ede7](https://github.com/DACA-Project/daca-fe/commit/0b2ede73580f5f3948a34256c186c42b3ba98953))

## [3.3.0](https://github.com/DACA-Project/daca-fe/compare/v3.2.0...v3.3.0) (2025-03-14)

### Features

- add card compoment ([9f19135](https://github.com/DACA-Project/daca-fe/commit/9f19135df2557aab5559746c60741fe5e6f022b1))
- add toggle-group component ([d690cf2](https://github.com/DACA-Project/daca-fe/commit/d690cf2130d4cc797344e97e5188e27b60e8af35))
- introduce dev-tools ([6df63f4](https://github.com/DACA-Project/daca-fe/commit/6df63f49251c9dcae79371591a5dccc8c710e11c))

### Bug Fixes

- sync api schema ([c4ef80e](https://github.com/DACA-Project/daca-fe/commit/c4ef80e9428bd8fbcac398c90ba19568dd23d9d0))

### Reverts

- "fix: sync api schema" ([5cd131c](https://github.com/DACA-Project/daca-fe/commit/5cd131cb02b0ca8496a8cd6d192e71ffa237b92d))

## [3.2.0](https://github.com/DACA-Project/daca-fe/compare/v3.1.0...v3.2.0) (2025-03-08)

### Features

- add vue-query-devtools ([1f2d42e](https://github.com/DACA-Project/daca-fe/commit/1f2d42ee53f0a46ad98519ce20de468a97bda3c7))
- introduce type-safe fetching ([#34](https://github.com/DACA-Project/daca-fe/issues/34)) ([802a40c](https://github.com/DACA-Project/daca-fe/commit/802a40c95a08e1c372aade01070df66d0fcb1397))

### Bug Fixes

- clear method on unmount ([fba837d](https://github.com/DACA-Project/daca-fe/commit/fba837dea7418f91cedeea30d262f62bea35fc59))
- rename logout button ([5b2ef02](https://github.com/DACA-Project/daca-fe/commit/5b2ef0287b0b50d4a7af4774c4f76f14f3ea71c2))
- return indicator action menu ([a94abc6](https://github.com/DACA-Project/daca-fe/commit/a94abc62b3f861d386903d72b303d92b8664a13d))

## [3.1.0](https://github.com/DACA-Project/daca-fe/compare/v3.0.4...v3.1.0) (2025-03-05)

### Features

- **IndicatorActionMenu:** add indicator actions support ([f17c250](https://github.com/DACA-Project/daca-fe/commit/f17c250dedeb576c6c90286926ee57b678d754c2))

### Bug Fixes

- **auth:** call `queryClient` in a `vue` context ([303bd13](https://github.com/DACA-Project/daca-fe/commit/303bd134eeb42f6c52bcd348a331bf9dc1c8c546))
- change development server URL ([2d4cd72](https://github.com/DACA-Project/daca-fe/commit/2d4cd72bd50daa9971586da43fd4e2e2b4c7502d))
- clean up stuff ([963dd67](https://github.com/DACA-Project/daca-fe/commit/963dd677dfd8a913e3241932fa90c171bc2a0a72))
- scale up button ([61a0064](https://github.com/DACA-Project/daca-fe/commit/61a006421152afa3ac5d186294f041aafd38c8b2))
- update dropdown styles ([69aac22](https://github.com/DACA-Project/daca-fe/commit/69aac22d586c5edfc86f84c88e42bcc82e75851c))
- update header ([d82c11f](https://github.com/DACA-Project/daca-fe/commit/d82c11f045819f2b435a33dc4ffaaa1307fb31d9))
- update stage api ([ff3b052](https://github.com/DACA-Project/daca-fe/commit/ff3b052a3ad3f156077bcc759a66eb7862634a34))

## [3.0.4](https://github.com/DACA-Project/daca-fe/compare/v3.0.3...v3.0.4) (2025-03-03)

### Bug Fixes

- set api.daca.kz to .env.production ([f5ab9b2](https://github.com/DACA-Project/daca-fe/commit/f5ab9b29caedb9c08306a5ca66aff0bc8de11522))

## [3.0.3](https://github.com/DACA-Project/daca-fe/compare/v3.0.2...v3.0.3) (2025-02-26)

### Bug Fixes

- **DownloadButton:** allow unlimited downloads ([f9ae083](https://github.com/DACA-Project/daca-fe/commit/f9ae083161e9fdf36c98e7a715bc914df7573763))

## [3.0.2](https://github.com/DACA-Project/daca-fe/compare/v3.0.1...v3.0.2) (2025-02-22)

### Bug Fixes

- revert .env.production ([40819a3](https://github.com/DACA-Project/daca-fe/commit/40819a3521b185ec870f91c87c62e0bd209a7af4))

## [3.0.1](https://github.com/DACA-Project/daca-fe/compare/v3.0.0...v3.0.1) (2025-02-22)

### Bug Fixes

- change production env ([06dbba0](https://github.com/DACA-Project/daca-fe/commit/06dbba00f6fdbfa071330fef1d0903786e6a3a01))

## [3.0.0](https://github.com/DACA-Project/daca-fe/compare/v2.5.2...v3.0.0) (2025-02-15)

### ⚠ BREAKING CHANGES

- adapt api changes ([#27](https://github.com/DACA-Project/daca-fe/issues/27))

### Features

- adapt api changes ([#27](https://github.com/DACA-Project/daca-fe/issues/27)) ([6faf9e6](https://github.com/DACA-Project/daca-fe/commit/6faf9e6d741448013ae468c944e76d9b03df819e))
- add fakt method support ([#28](https://github.com/DACA-Project/daca-fe/issues/28)) ([f8c5b83](https://github.com/DACA-Project/daca-fe/commit/f8c5b83d607e643f799b1d25eec954b7df3c9338))

### Bug Fixes

- handle private queries invalidation properly ([2af31cf](https://github.com/DACA-Project/daca-fe/commit/2af31cf22b00c7cbc3fc02ba07593d6e85658c3e))
- use stage on previews ([9bf854f](https://github.com/DACA-Project/daca-fe/commit/9bf854f58c9c73c57717e6bc543f776ffcdd7876))

## [2.5.2](https://github.com/DACA-Project/daca-fe/compare/v2.5.1...v2.5.2) (2025-02-04)

### Bug Fixes

- change indicator names ([#24](https://github.com/DACA-Project/daca-fe/issues/24)) ([2469d60](https://github.com/DACA-Project/daca-fe/commit/2469d60489737baeb66e8192bf77749a7479f5e7))
- columns in contractdifftable ([#22](https://github.com/DACA-Project/daca-fe/issues/22)) ([b80ce70](https://github.com/DACA-Project/daca-fe/commit/b80ce703ba2c45945a3b9cce02d65d533bf75bb3))

## [2.5.1](https://github.com/DACA-Project/daca-fe/compare/v2.5.0...v2.5.1) (2025-01-31)

### Bug Fixes

- format currency poprely ([b8d65cb](https://github.com/DACA-Project/daca-fe/commit/b8d65cb7908102f52a30b365cd5e60dd783a4e47))

## [2.5.0](https://github.com/DACA-Project/daca-fe/compare/v2.4.0...v2.5.0) (2025-01-31)

### Features

- add hover cards for BINs ([#19](https://github.com/DACA-Project/daca-fe/issues/19)) ([f865c81](https://github.com/DACA-Project/daca-fe/commit/f865c811f811cca90d60ad7af606b1bed999e364))

## [2.4.0](https://github.com/DACA-Project/daca-fe/compare/v2.3.0...v2.4.0) (2025-01-30)

### Features

- add token refresh mechanism ([e942be0](https://github.com/DACA-Project/daca-fe/commit/e942be06dcda26990d7eb67a71b101694a5210e1))
- introduce indicator unloads ([#18](https://github.com/DACA-Project/daca-fe/issues/18)) ([16f5b69](https://github.com/DACA-Project/daca-fe/commit/16f5b69b3082a44534c5387527ceeb84e6f15735))

### Bug Fixes

- change client version ui ([a5faef7](https://github.com/DACA-Project/daca-fe/commit/a5faef7780d953b0b7cf293ad39506fe3c55d408))
- disable refetchOnWindowFocus by default ([7991161](https://github.com/DACA-Project/daca-fe/commit/7991161a2fd8fcbe0a912cae3d06a03c4b02ab02))
- get SERVER_URL from envs ([bea97a2](https://github.com/DACA-Project/daca-fe/commit/bea97a244f7ea43cd56aa4bfab99d0418c98d48e))

## [2.3.0](https://github.com/DACA-Project/daca-fe/compare/v2.2.1...v2.3.0) (2025-01-28)

### Features

- [#35](https://github.com/DACA-Project/daca-fe/issues/35) add trade method column ([#14](https://github.com/DACA-Project/daca-fe/issues/14)) ([11ffda4](https://github.com/DACA-Project/daca-fe/commit/11ffda41d68a85af12a80ee093616c822d1a917d))

### Bug Fixes

- required changes ([#15](https://github.com/DACA-Project/daca-fe/issues/15)) ([ee746d7](https://github.com/DACA-Project/daca-fe/commit/ee746d75e2ec3d11afcb4a60d94125ac3411c6a4))

## [2.2.1](https://github.com/DACA-Project/daca-fe/compare/v2.2.0...v2.2.1) (2025-01-23)

### Bug Fixes

- identify login as name ([322d3b2](https://github.com/DACA-Project/daca-fe/commit/322d3b2bf0ab79e054b3f0e84bf0f19d3cc9ca9b))

## [2.2.0](https://github.com/DACA-Project/daca-fe/compare/v2.1.2...v2.2.0) (2025-01-23)

### Features

- add posthog ([602f568](https://github.com/DACA-Project/daca-fe/commit/602f56843287e6972dad8d4ac9a6bf4b19122110))

## [2.1.2](https://github.com/DACA-Project/daca-fe/compare/v2.1.1...v2.1.2) (2025-01-23)

### Bug Fixes

- fallback to cf commit sha ([4dfab98](https://github.com/DACA-Project/daca-fe/commit/4dfab9839bddc75916e0527a111d5d4f0454b719))
- show footer on login page ([c9f2d22](https://github.com/DACA-Project/daca-fe/commit/c9f2d229df521d30c195f22a0233731860b32f22))
- show mode in footer ([f847ccb](https://github.com/DACA-Project/daca-fe/commit/f847ccb78693fc417f9c083e0a9eb7219029509e))

## [2.1.1](https://github.com/DACA-Project/daca-fe/compare/v2.1.0...v2.1.1) (2025-01-19)

### Bug Fixes

- test ([03d492f](https://github.com/DACA-Project/daca-fe/commit/03d492f787c81c2ab8c830a501941d5df518d7f9))

## [2.1.0](https://github.com/DACA-Project/daca-fe/compare/v2.1.0...v2.1.0) (2025-01-19)

### Features

- [v-0.0.1] introduce basic functional table ([8013396](https://github.com/DACA-Project/daca-fe/commit/80133963314c5d4a145d9bdab2a5a14a28cb9224))
- add CI/CD workflow for deployment and Docker setup ([aacfa72](https://github.com/DACA-Project/daca-fe/commit/aacfa728d9c6a9170371dccbcbca35197c1e5fe5))
- add sorting options ([45d63de](https://github.com/DACA-Project/daca-fe/commit/45d63de8eb94009096fdee74906273a5e1f04ade))
- authorization! ([26e9cad](https://github.com/DACA-Project/daca-fe/commit/26e9cad1294395353ede2af1df71f3a3bbea3672))
- kalovaya implementation of search ([56f6206](https://github.com/DACA-Project/daca-fe/commit/56f6206a5d50552a85166669d58e3b7249f038b5))
- links to customer/supplier ([0208a28](https://github.com/DACA-Project/daca-fe/commit/0208a280309680760a75aa6ab69436edbf89a871))
- theme switcher ([e8d6df0](https://github.com/DACA-Project/daca-fe/commit/e8d6df08ca62a5aafda4bdec06a49a9205032cba))
- third indicator ([e434b86](https://github.com/DACA-Project/daca-fe/commit/e434b86509c8c009042396db3b9ee292b968e5df))
- toast if incorrect login or password entered ([c2633cb](https://github.com/DACA-Project/daca-fe/commit/c2633cbe5d58102f3feb94e935d0d10e32143a3f))

### Bug Fixes

- adaptive ([8621604](https://github.com/DACA-Project/daca-fe/commit/8621604408800fadae793a08cad5ff1f23f3d67e))
- add gap in header ([77e3d67](https://github.com/DACA-Project/daca-fe/commit/77e3d67a59ab5967e1846c087d4fd88d3d8f88e7))
- auth ([5b0404f](https://github.com/DACA-Project/daca-fe/commit/5b0404f872b1b0227565d36028480d680b4e28f2))
- auth refresh token + fix third indicator ([d489444](https://github.com/DACA-Project/daca-fe/commit/d4894442d01c59f45d9fb5743bd48f5994246169))
- authorization fixed ([1512498](https://github.com/DACA-Project/daca-fe/commit/15124984c8f92adc73f932a46c8f26b9d39642e4))
- buildable stuff ([17c35f6](https://github.com/DACA-Project/daca-fe/commit/17c35f673ae12a22a22a4730ab155fcc2186c5ad))
- bump version ([c05cb89](https://github.com/DACA-Project/daca-fe/commit/c05cb89e7eddf5bbb4bebb297bbaf130fa930a4c))
- change storage key ([121a6a1](https://github.com/DACA-Project/daca-fe/commit/121a6a12b90da843cdaec2a5a42ed4a9fa0236d4))
- fuck dev on prod ([64726fe](https://github.com/DACA-Project/daca-fe/commit/64726feb152819480fe45c2f80ac93218c0f8c65))
- fucking docker ([eb45fe5](https://github.com/DACA-Project/daca-fe/commit/eb45fe540fadf65027a1fcf18795a8d3926e6d78))
- na durachka ([01d76a5](https://github.com/DACA-Project/daca-fe/commit/01d76a577d6d9366deb9823e2f36176bf7a59962))
- ports for preview ([8a4b61b](https://github.com/DACA-Project/daca-fe/commit/8a4b61b4be918956fad7e0a092ca68c0657b5588))
- reset page on search ([d8b2533](https://github.com/DACA-Project/daca-fe/commit/d8b2533f69cd6f50c63d174051e92141bdde4bf9))
- reset year on page switch ([7041ea7](https://github.com/DACA-Project/daca-fe/commit/7041ea7aef66873eaeb72be3d15569fc109233e1))
- resolve import issue ([8dcf266](https://github.com/DACA-Project/daca-fe/commit/8dcf266d5547769afccf9c4658bc0e5bce827985))
- set proper device width ([b043e66](https://github.com/DACA-Project/daca-fe/commit/b043e66414aa31c85822eeb46fd19f7eb695775a))
- setup app auth ([7374684](https://github.com/DACA-Project/daca-fe/commit/7374684cad9c3bdbb6e52ba419ab113d4695c1ab))
- tables structure ([2306bca](https://github.com/DACA-Project/daca-fe/commit/2306bcabf76235445902f62cfe0247bea6c2af43))
- use versioned endpoints properly ([2593cab](https://github.com/DACA-Project/daca-fe/commit/2593cabde55f428272bec88a380a5ceb032917f8))

### Miscellaneous Chores

- upgrade vite and vitest ([7c58b60](https://github.com/DACA-Project/daca-fe/commit/7c58b6052a4fca61f95418f9d5cc892f160a40c1))

## 2.1.0 (2025-01-19)

### Features

- [v-0.0.1] introduce basic functional table ([8013396](https://github.com/DACA-Project/daca-fe/commit/80133963314c5d4a145d9bdab2a5a14a28cb9224))
- add CI/CD workflow for deployment and Docker setup ([aacfa72](https://github.com/DACA-Project/daca-fe/commit/aacfa728d9c6a9170371dccbcbca35197c1e5fe5))
- add sorting options ([45d63de](https://github.com/DACA-Project/daca-fe/commit/45d63de8eb94009096fdee74906273a5e1f04ade))
- authorization! ([26e9cad](https://github.com/DACA-Project/daca-fe/commit/26e9cad1294395353ede2af1df71f3a3bbea3672))
- kalovaya implementation of search ([56f6206](https://github.com/DACA-Project/daca-fe/commit/56f6206a5d50552a85166669d58e3b7249f038b5))
- links to customer/supplier ([0208a28](https://github.com/DACA-Project/daca-fe/commit/0208a280309680760a75aa6ab69436edbf89a871))
- theme switcher ([e8d6df0](https://github.com/DACA-Project/daca-fe/commit/e8d6df08ca62a5aafda4bdec06a49a9205032cba))
- third indicator ([e434b86](https://github.com/DACA-Project/daca-fe/commit/e434b86509c8c009042396db3b9ee292b968e5df))
- toast if incorrect login or password entered ([c2633cb](https://github.com/DACA-Project/daca-fe/commit/c2633cbe5d58102f3feb94e935d0d10e32143a3f))

### Bug Fixes

- adaptive ([8621604](https://github.com/DACA-Project/daca-fe/commit/8621604408800fadae793a08cad5ff1f23f3d67e))
- add gap in header ([77e3d67](https://github.com/DACA-Project/daca-fe/commit/77e3d67a59ab5967e1846c087d4fd88d3d8f88e7))
- auth ([5b0404f](https://github.com/DACA-Project/daca-fe/commit/5b0404f872b1b0227565d36028480d680b4e28f2))
- auth refresh token + fix third indicator ([d489444](https://github.com/DACA-Project/daca-fe/commit/d4894442d01c59f45d9fb5743bd48f5994246169))
- authorization fixed ([1512498](https://github.com/DACA-Project/daca-fe/commit/15124984c8f92adc73f932a46c8f26b9d39642e4))
- buildable stuff ([17c35f6](https://github.com/DACA-Project/daca-fe/commit/17c35f673ae12a22a22a4730ab155fcc2186c5ad))
- change storage key ([121a6a1](https://github.com/DACA-Project/daca-fe/commit/121a6a12b90da843cdaec2a5a42ed4a9fa0236d4))
- fuck dev on prod ([64726fe](https://github.com/DACA-Project/daca-fe/commit/64726feb152819480fe45c2f80ac93218c0f8c65))
- fucking docker ([eb45fe5](https://github.com/DACA-Project/daca-fe/commit/eb45fe540fadf65027a1fcf18795a8d3926e6d78))
- na durachka ([01d76a5](https://github.com/DACA-Project/daca-fe/commit/01d76a577d6d9366deb9823e2f36176bf7a59962))
- ports for preview ([8a4b61b](https://github.com/DACA-Project/daca-fe/commit/8a4b61b4be918956fad7e0a092ca68c0657b5588))
- reset page on search ([d8b2533](https://github.com/DACA-Project/daca-fe/commit/d8b2533f69cd6f50c63d174051e92141bdde4bf9))
- reset year on page switch ([7041ea7](https://github.com/DACA-Project/daca-fe/commit/7041ea7aef66873eaeb72be3d15569fc109233e1))
- resolve import issue ([8dcf266](https://github.com/DACA-Project/daca-fe/commit/8dcf266d5547769afccf9c4658bc0e5bce827985))
- set proper device width ([b043e66](https://github.com/DACA-Project/daca-fe/commit/b043e66414aa31c85822eeb46fd19f7eb695775a))
- setup app auth ([7374684](https://github.com/DACA-Project/daca-fe/commit/7374684cad9c3bdbb6e52ba419ab113d4695c1ab))
- tables structure ([2306bca](https://github.com/DACA-Project/daca-fe/commit/2306bcabf76235445902f62cfe0247bea6c2af43))
- use versioned endpoints properly ([2593cab](https://github.com/DACA-Project/daca-fe/commit/2593cabde55f428272bec88a380a5ceb032917f8))

### Miscellaneous Chores

- upgrade vite and vitest ([7c58b60](https://github.com/DACA-Project/daca-fe/commit/7c58b6052a4fca61f95418f9d5cc892f160a40c1))
