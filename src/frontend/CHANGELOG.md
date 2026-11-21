# Changelog

## [7.0.1](https://github.com/QaraLabs/adalqarau/compare/frontend-v7.0.0...frontend-v7.0.1) (2026-11-21)


### Bug Fixes

* **backend:** show indicators 10 and 11 on the overview ([#594](https://github.com/QaraLabs/adalqarau/issues/594)) ([9d58bc1](https://github.com/QaraLabs/adalqarau/commit/9d58bc11bb1d7828f4551bfa1ae7f9ca131593b4))
* **frontend:** accept a minimum signal count above 20 in the organizations list ([#592](https://github.com/QaraLabs/adalqarau/issues/592)) ([b410022](https://github.com/QaraLabs/adalqarau/commit/b4100224e330f51e91b492cefb3e51d2f16f0403))
* **frontend:** keep "insufficient data" out of narrow risk cells ([#593](https://github.com/QaraLabs/adalqarau/issues/593)) ([9472d89](https://github.com/QaraLabs/adalqarau/commit/9472d89a6a95e5ad93218e0fd5a259f46329b903))
* **frontend:** say "no match" for joint bidders without a collusion pattern ([#595](https://github.com/QaraLabs/adalqarau/issues/595)) ([bd4c7b5](https://github.com/QaraLabs/adalqarau/commit/bd4c7b571b8143dca72c17447ac20e5bfe13a3ab))
* say when a paid-without-act contract has several ENSTRU codes ([#597](https://github.com/QaraLabs/adalqarau/issues/597)) ([eec79e0](https://github.com/QaraLabs/adalqarau/commit/eec79e08f51fddbd045d62bd5ef4a1450a7328a2))
* show evidence for every indicator in a company's signals ([#598](https://github.com/QaraLabs/adalqarau/issues/598)) ([10edbb0](https://github.com/QaraLabs/adalqarau/commit/10edbb079191aef3b16fb6d0a95a46428bf0aae0))

## [7.0.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.22.4...frontend-v7.0.0) (2026-11-05)


### ⚠ BREAKING CHANGES

* remove the anomalous prepayment indicator ([#582](https://github.com/QaraLabs/adalqarau/issues/582))

### Features

* **backend:** run background jobs and exports on River instead of a custom engine ([#577](https://github.com/QaraLabs/adalqarau/issues/577)) ([e2ff618](https://github.com/QaraLabs/adalqarau/commit/e2ff6184e7f9cee64a90fdcd566249c0c9dd50a3))
* remove the anomalous prepayment indicator ([#582](https://github.com/QaraLabs/adalqarau/issues/582)) ([b1cdaf2](https://github.com/QaraLabs/adalqarau/commit/b1cdaf20e32e4a073f5d5bdce4fb4592a61442a6))


### Miscellaneous Chores

* turn the repository into the research monorepo ([#580](https://github.com/QaraLabs/adalqarau/issues/580)) ([1dd543e](https://github.com/QaraLabs/adalqarau/commit/1dd543e1cf4f0670cbef4d649e9d042fcaefacaa))

## [6.22.4](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.22.3...frontend-v6.22.4) (2026-11-03)


### Bug Fixes

* **frontend:** write numeric IDs in links without quotes and tidy the exports table ([#574](https://github.com/QaraLabs/adalqarau/issues/574)) ([5f0d591](https://github.com/QaraLabs/adalqarau/commit/5f0d5917a767c747f95a29fed954d60bbeec9aa3))

## [6.22.3](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.22.2...frontend-v6.22.3) (2026-11-02)


### Bug Fixes

* **backend:** make exports work end to end at production scale ([#572](https://github.com/QaraLabs/adalqarau/issues/572)) ([1e3c03e](https://github.com/QaraLabs/adalqarau/commit/1e3c03e5bb72c9cfbc6513831fe2aeec6a425564))


### Code Refactoring

* **backend:** make apperror the only error type and localize errors in the frontend ([#562](https://github.com/QaraLabs/adalqarau/issues/562)) ([7eb73f8](https://github.com/QaraLabs/adalqarau/commit/7eb73f8367700c82aabe0ac61de6bf806c9ad02a))

## [6.22.2](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.22.1...frontend-v6.22.2) (2026-10-30)


### Bug Fixes

* **frontend:** calmer indicator pages and a steady overview ([8b0101f](https://github.com/QaraLabs/adalqarau/commit/8b0101fb3100426711cb731849a16c52add819a7))

## [6.22.1](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.22.0...frontend-v6.22.1) (2026-10-30)


### Bug Fixes

* **frontend:** show the indicator record count under the table, not in the header ([8a889d5](https://github.com/QaraLabs/adalqarau/commit/8a889d5f6e37688dbffd1a5526c157572790649d))

## [6.22.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.21.2...frontend-v6.22.0) (2026-10-30)


### Features

* **backend:** add Argus, a ClickHouse service to take analytics load off Postgres ([#527](https://github.com/QaraLabs/adalqarau/issues/527)) ([38136ac](https://github.com/QaraLabs/adalqarau/commit/38136ac0f421f9f736dd1fddff8da64744fe5dec))
* **backend:** run background jobs on River with a nightly analysis pipeline ([#519](https://github.com/QaraLabs/adalqarau/issues/519)) ([37409df](https://github.com/QaraLabs/adalqarau/commit/37409df4b854d06017a15644cd5ed4abbf6e1c16))
* **frontend:** tell indicators apart by number, with counts on the right ([#538](https://github.com/QaraLabs/adalqarau/issues/538)) ([7a1bf49](https://github.com/QaraLabs/adalqarau/commit/7a1bf49855a8c3e3b846d84e1f3b03cf0974e15b))


### Miscellaneous Chores

* **deps:** patch high-severity vite, zod, and undici advisories ([#532](https://github.com/QaraLabs/adalqarau/issues/532)) ([31b5289](https://github.com/QaraLabs/adalqarau/commit/31b5289a806b6558068e608c58b72499da6eb47a))

## [6.21.2](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.21.1...frontend-v6.21.2) (2026-10-12)


### Bug Fixes

* **frontend:** replace explanatory text with interface elements and trim descriptions ([#520](https://github.com/QaraLabs/adalqarau/issues/520)) ([1f9ad6c](https://github.com/QaraLabs/adalqarau/commit/1f9ad6c7ea67aab88560edfe4794ca45843c1be3))
* **frontend:** use the page shell for every app page title and section heading ([#517](https://github.com/QaraLabs/adalqarau/issues/517)) ([a49195a](https://github.com/QaraLabs/adalqarau/commit/a49195aac48464b54db9e7c8bc524f49c604b62d))

## [6.21.1](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.21.0...frontend-v6.21.1) (2026-10-12)


### Bug Fixes

* **frontend:** tidy organization dialog, use tab navigation, remove app footer ([#515](https://github.com/QaraLabs/adalqarau/issues/515)) ([72025d7](https://github.com/QaraLabs/adalqarau/commit/72025d7a27924a76d7c58de9df50a643d8b4eadc))

## [6.21.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.20.0...frontend-v6.21.0) (2026-10-12)


### Features

* **frontend:** add indicator trends with a year handle, rework landing FAQ, remove active tenders ([#513](https://github.com/QaraLabs/adalqarau/issues/513)) ([5371fc0](https://github.com/QaraLabs/adalqarau/commit/5371fc0f85dc80f351a54d5c63d616863ec42071))

## [6.20.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.19.0...frontend-v6.20.0) (2026-10-12)


### Features

* **frontend:** add reading container and open contracts and organizations in dialogs ([#511](https://github.com/QaraLabs/adalqarau/issues/511)) ([973ed10](https://github.com/QaraLabs/adalqarau/commit/973ed10f7a73204bbee26222a02fbe19cd9d0b1a))

## [6.19.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.18.0...frontend-v6.19.0) (2026-10-11)


### Features

* **frontend:** add design system and adopt shadcn styling ([#506](https://github.com/QaraLabs/adalqarau/issues/506)) ([0400728](https://github.com/QaraLabs/adalqarau/commit/0400728a621cd32a2b7202ba56e4c0595f5b7f55))

## [6.18.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.17.4...frontend-v6.18.0) (2026-10-05)


### Features

* **frontend:** add organization pages and top navigation ([#500](https://github.com/QaraLabs/adalqarau/issues/500)) ([d269648](https://github.com/QaraLabs/adalqarau/commit/d26964894096952d8b1742f5c880f9319417e858))
* **frontend:** add overview home and declutter the review queue ([#499](https://github.com/QaraLabs/adalqarau/issues/499)) ([d73f7fe](https://github.com/QaraLabs/adalqarau/commit/d73f7fec231a750f02fa67895206de60fccf5337))
* **frontend:** adopt viewfinder mark as the AdalQarau logo ([#496](https://github.com/QaraLabs/adalqarau/issues/496)) ([c2c07d2](https://github.com/QaraLabs/adalqarau/commit/c2c07d2c11d6a195032a39f809aafa7f5650d3ab))
* **frontend:** explain scores and compare regions with funnel limits ([#501](https://github.com/QaraLabs/adalqarau/issues/501)) ([e15bd6a](https://github.com/QaraLabs/adalqarau/commit/e15bd6ad3f9780384a5769305b29c47cda7315ea))
* **frontend:** make risk signals interpretable ([#498](https://github.com/QaraLabs/adalqarau/issues/498)) ([b2610b5](https://github.com/QaraLabs/adalqarau/commit/b2610b5828d15f859705a2fc09e4f5bc8e459c37))
* **frontend:** redesign landing and sign-in in monochrome ([#497](https://github.com/QaraLabs/adalqarau/issues/497)) ([552c032](https://github.com/QaraLabs/adalqarau/commit/552c0327f8526a1bb1a728f72550261cd1a583df))


### Bug Fixes

* apply suspicious-contract date and status filters ([5a6fdc9](https://github.com/QaraLabs/adalqarau/commit/5a6fdc9589f05d32bbb21b16eb1568102a474ef8))
* **frontend:** describe contract update ordering ([cfc2c13](https://github.com/QaraLabs/adalqarau/commit/cfc2c13940daceef0452563e8296e5fbd7dd3fa3))
* **frontend:** distinguish unavailable and versioned risk scores ([590e90c](https://github.com/QaraLabs/adalqarau/commit/590e90c62c143697add7a1e39bec204fb09b665f))
* **frontend:** keep graph legend readable in light theme ([177b899](https://github.com/QaraLabs/adalqarau/commit/177b8997952f979d15c9a45b88cdd1fc063441a0))
* **frontend:** make admin operations actionable and accurate ([f72173e](https://github.com/QaraLabs/adalqarau/commit/f72173e170151aea242b0c6cf40a7c0b250e28f3))
* **frontend:** omit protobuf defaults when repeating unload ([5e3fd40](https://github.com/QaraLabs/adalqarau/commit/5e3fd40d563579c93cf93a95962d0431e8cd0900))
* **frontend:** preserve unload filters when repeating ([21fc65f](https://github.com/QaraLabs/adalqarau/commit/21fc65f0ab2c7fe6257ae12f2fd33e68d4d8aecd))
* **frontend:** serialize contract status query keys ([532e796](https://github.com/QaraLabs/adalqarau/commit/532e796ac75d08e0b2941092448f2c64df43d3f0))


### Miscellaneous Chores

* **deps:** bump the frontend group across 1 directory with 23 updates ([9b59974](https://github.com/QaraLabs/adalqarau/commit/9b59974a1fe24cfb1f2b2a8f1f6ced98fb44d699))
* **deps:** bump the frontend group in /src/frontend with 22 updates ([#489](https://github.com/QaraLabs/adalqarau/issues/489)) ([5e8416f](https://github.com/QaraLabs/adalqarau/commit/5e8416f89fc61db70f7c7a43f19f655f83de32fa))
* **deps:** bump the frontend group in /src/frontend with 25 updates ([#482](https://github.com/QaraLabs/adalqarau/issues/482)) ([7f43158](https://github.com/QaraLabs/adalqarau/commit/7f43158659287ec96ad8784ac803dc7bad5e0d55))
* **deps:** bump the frontend group in /src/frontend with 5 updates ([#486](https://github.com/QaraLabs/adalqarau/issues/486)) ([f5bba6d](https://github.com/QaraLabs/adalqarau/commit/f5bba6d9b4820252849ccf06c2940e93aa8c1009))


### Code Refactoring

* simplify codebase and dependencies ([#490](https://github.com/QaraLabs/adalqarau/issues/490)) ([1262d4e](https://github.com/QaraLabs/adalqarau/commit/1262d4e53b3b5c5178d7518871af824fb08ee919))
* simplify development and backend infrastructure ([d7f5d7a](https://github.com/QaraLabs/adalqarau/commit/d7f5d7af26f013864d3e27d908e7a501886cccb4))

## [6.17.4](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.17.3...frontend-v6.17.4) (2026-09-10)


### Miscellaneous Chores

* **deps:** bump the frontend group in /src/frontend with 13 updates ([#462](https://github.com/QaraLabs/adalqarau/issues/462)) ([03b76c2](https://github.com/QaraLabs/adalqarau/commit/03b76c22ebbd6b0006490f7fe7c0e84f1b3db3d7))

## [6.17.3](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.17.2...frontend-v6.17.3) (2026-09-08)


### Bug Fixes

* **frontend:** serialize exact indicator IDs in query cache keys ([c868ca6](https://github.com/QaraLabs/adalqarau/commit/c868ca6ad5bc4809949dc2858a2967ab2e02750a))

## [6.17.2](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.17.1...frontend-v6.17.2) (2026-09-08)


### Bug Fixes

* **frontend:** repair company indicator navigation and evidence dialogs ([7597c81](https://github.com/QaraLabs/adalqarau/commit/7597c81ca2da17f39781d8258dae13ef5982fbd3))

## [6.17.1](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.17.0...frontend-v6.17.1) (2026-09-08)


### Bug Fixes

* **frontend:** bound company contract requests to visible results ([1663f1d](https://github.com/QaraLabs/adalqarau/commit/1663f1d5e2fafc8366297d31be37e6271a3ab00f))

## [6.17.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.16.6...frontend-v6.17.0) (2026-09-07)


### Features

* **frontend:** default company search to all years and hide empty tender columns ([ca8848c](https://github.com/QaraLabs/adalqarau/commit/ca8848c8a3220014067680f5ddfe12549cef429e))

## [6.16.6](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.16.5...frontend-v6.16.6) (2026-09-07)


### Bug Fixes

* **frontend:** validate year bounds using the request clock ([16733dd](https://github.com/QaraLabs/adalqarau/commit/16733dd1c7f9deb8734b05265253b482cf86bdda))

## [6.16.5](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.16.4...frontend-v6.16.5) (2026-09-07)


### Bug Fixes

* **frontend:** display official procurement unit names instead of codes ([602ea4b](https://github.com/QaraLabs/adalqarau/commit/602ea4b8e368de423d233fa6c788be3a784f6325))

## [6.16.4](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.16.3...frontend-v6.16.4) (2026-09-07)


### Bug Fixes

* **frontend:** polish admin tender view and unify TRU labels ([1ec515e](https://github.com/QaraLabs/adalqarau/commit/1ec515e66f790a7e87c9e6b3673fb885f878065c))
* **frontend:** show missing tender customer values explicitly ([a584337](https://github.com/QaraLabs/adalqarau/commit/a5843374cdac42f69c21ac17f6fd690c7ffd72e8))

## [6.16.3](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.16.2...frontend-v6.16.3) (2026-09-07)


### Bug Fixes

* **frontend:** show empty tenders only after successful requests ([6fece0e](https://github.com/QaraLabs/adalqarau/commit/6fece0e35febd676d073b1b11d07e6dcd8300b2a))

## [6.16.2](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.16.1...frontend-v6.16.2) (2026-09-06)


### Bug Fixes

* **frontend:** accept participant role assignments ([#440](https://github.com/QaraLabs/adalqarau/issues/440)) ([5ba9c83](https://github.com/QaraLabs/adalqarau/commit/5ba9c832d94c285704fd07a8f5195b3011fe0170))
* **frontend:** distinguish company query errors from empty results ([#450](https://github.com/QaraLabs/adalqarau/issues/450)) ([07feb19](https://github.com/QaraLabs/adalqarau/commit/07feb19fd428e56f5f1d95145f98cafb59df95b3))
* **frontend:** paginate admin export lists ([#452](https://github.com/QaraLabs/adalqarau/issues/452)) ([bf20855](https://github.com/QaraLabs/adalqarau/commit/bf208550b451ddac8552f2e968b113311cc679c3))
* **frontend:** preserve company search filters on navigation ([#449](https://github.com/QaraLabs/adalqarau/issues/449)) ([be98bb0](https://github.com/QaraLabs/adalqarau/commit/be98bb045e39e115286e56e496273be069c8ede3))
* **frontend:** purge private caches on authorization changes ([#446](https://github.com/QaraLabs/adalqarau/issues/446)) ([a4455a7](https://github.com/QaraLabs/adalqarau/commit/a4455a780c45fec2d26abfd5464be683c7fa1f45))

## [6.16.1](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.16.0...frontend-v6.16.1) (2026-09-04)


### Bug Fixes

* **frontend:** restore indicator list requests ([d3d157c](https://github.com/QaraLabs/adalqarau/commit/d3d157c40280ecd11fd3b3f6ae4a6f6cd6fe805e))

## [6.16.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.15.3...frontend-v6.16.0) (2026-09-04)


### Features

* **frontend:** expose tender and execution operations ([84d30ae](https://github.com/QaraLabs/adalqarau/commit/84d30aeaaf8ed02a03362923fea59f7016cef26c))
* **frontend:** harden public application ([f43baad](https://github.com/QaraLabs/adalqarau/commit/f43baad237add5edbce67fef4c231fdecb4f31f3))

## [6.15.3](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.15.2...frontend-v6.15.3) (2026-09-01)


### Miscellaneous Chores

* prepare repository for public release ([#431](https://github.com/QaraLabs/adalqarau/issues/431)) ([28511a5](https://github.com/QaraLabs/adalqarau/commit/28511a5e62f49d02c3e19187a56dc5f20e0db764))

## [6.15.2](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.15.1...frontend-v6.15.2) (2026-09-01)


### Bug Fixes

* **frontend:** use legacy goszakup links ([c27574b](https://github.com/QaraLabs/adalqarau/commit/c27574be0f949cecc66ff03224d550e02cecaddf))

## [6.15.1](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.15.0...frontend-v6.15.1) (2026-08-29)


### Bug Fixes

* **frontend:** fully apply locale changes ([3f16ef7](https://github.com/QaraLabs/adalqarau/commit/3f16ef7c45c01ccefc5b21bb5af943191e44f7e6))

## [6.15.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.14.0...frontend-v6.15.0) (2026-08-26)


### Features

* update frontend ([660b75e](https://github.com/QaraLabs/adalqarau/commit/660b75e9b34b9e59a2b14476a38ac9cdc120dff6))


### Bug Fixes

* **frontend:** polish indicator tables and defaults ([af01d52](https://github.com/QaraLabs/adalqarau/commit/af01d524a7ec2d2a73594d746e6a845330a6098a))

## [6.14.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.13.1...frontend-v6.14.0) (2026-08-25)


### Features

* **frontend:** refresh product branding ([de03044](https://github.com/QaraLabs/adalqarau/commit/de03044b9f377651c3250eabc198b458c3e0e1b6))

## [6.13.1](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.13.0...frontend-v6.13.1) (2026-08-25)


### Bug Fixes

* **frontend:** remove duplicate indicator selector ([78e09c6](https://github.com/QaraLabs/adalqarau/commit/78e09c6969913d1ddf1ff289738c913e8bb244e4))

## [6.13.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.12.0...frontend-v6.13.0) (2026-08-24)


### Features

* consolidate PostgreSQL indicator runtime ([#416](https://github.com/QaraLabs/adalqarau/issues/416)) ([1a21421](https://github.com/QaraLabs/adalqarau/commit/1a214210cbf245794535d9d2a83ac997ff0c4b80))

## [6.12.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.11.0...frontend-v6.12.0) (2026-08-23)


### Features

* migrate object storage to RustFS ([c186afa](https://github.com/QaraLabs/adalqarau/commit/c186afabd807fd23c9b81f8f94739f761988fccc))

## [6.11.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.10.0...frontend-v6.11.0) (2026-08-22)


### Features

* **frontend:** update landing page ([#405](https://github.com/QaraLabs/adalqarau/issues/405)) ([01ce957](https://github.com/QaraLabs/adalqarau/commit/01ce9572974e04510d2ba93d9ae531355aa09f4d))


### Bug Fixes

* **frontend:** improve indicator access, tables, visualization, and help ([#406](https://github.com/QaraLabs/adalqarau/issues/406)) ([a375bb6](https://github.com/QaraLabs/adalqarau/commit/a375bb628db87b0084553f6894fd193b3b569087))

## [6.10.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.9.2...frontend-v6.10.0) (2026-08-21)


### Features

* prepare source-available distribution ([ca5348d](https://github.com/QaraLabs/adalqarau/commit/ca5348d9694905bf8cad8a57d6911c113d9b87d2))

## [6.9.2](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.9.1...frontend-v6.9.2) (2026-08-20)


### Bug Fixes

* **indicators:** align export access and taxonomy ([0e1ae14](https://github.com/QaraLabs/adalqarau/commit/0e1ae14e52dc4ed8af6454a416ef41d63a12115f))

## [6.9.1](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.9.0...frontend-v6.9.1) (2026-08-20)


### Bug Fixes

* **frontend:** remove obsolete precision copy ([482b75d](https://github.com/QaraLabs/adalqarau/commit/482b75d23b04d097ae385b1ae28e67873fcb75d3))

## [6.9.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.8.3...frontend-v6.9.0) (2026-08-14)


### Features

* **frontend:** unify indicator dimensions ([#395](https://github.com/QaraLabs/adalqarau/issues/395)) ([d9be27c](https://github.com/QaraLabs/adalqarau/commit/d9be27c8ba6e2d988e0edb08702d501054ddf082))
* **frontend:** unify risk indicator navigation ([#389](https://github.com/QaraLabs/adalqarau/issues/389)) ([924c242](https://github.com/QaraLabs/adalqarau/commit/924c24278acd3ff8be86f956dc06fe73bc0cdbe7))
* **protobuf:** expose indicator dimensions ([#390](https://github.com/QaraLabs/adalqarau/issues/390)) ([3040808](https://github.com/QaraLabs/adalqarau/commit/3040808d51e689817dd69799c45569680fda8934))


### Bug Fixes

* **indicators:** normalize roadmap signal tables ([#391](https://github.com/QaraLabs/adalqarau/issues/391)) ([df7ce39](https://github.com/QaraLabs/adalqarau/commit/df7ce39a4b54a6450a05ce6d65c076339451a0df))


### Documentation

* **frontend:** document indicator evidence ([#392](https://github.com/QaraLabs/adalqarau/issues/392)) ([8abaf41](https://github.com/QaraLabs/adalqarau/commit/8abaf41afc93da5b188c3ffa7b35be37883c5ab1))


### Tests

* **frontend:** cover indicator latency matrix ([#388](https://github.com/QaraLabs/adalqarau/issues/388)) ([7a062b9](https://github.com/QaraLabs/adalqarau/commit/7a062b9a1bec003e219300ddad271065073c13c7))

## [6.8.3](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.8.2...frontend-v6.8.3) (2026-08-13)


### Tests

* **frontend:** verify roadmap indicator rows ([adae3b0](https://github.com/QaraLabs/adalqarau/commit/adae3b0986c0d995e44bee6352d9fd00a44fe33e))

## [6.8.2](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.8.1...frontend-v6.8.2) (2026-08-11)


### Bug Fixes

* **frontend:** preserve empty indicator selection ([f39d5b5](https://github.com/QaraLabs/adalqarau/commit/f39d5b552b55a8547c7032af2b42fe2b7e861c93))

## [6.8.1](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.8.0...frontend-v6.8.1) (2026-08-11)


### Bug Fixes

* **frontend:** document roadmap indicators ([af69769](https://github.com/QaraLabs/adalqarau/commit/af69769f174e60af8212244141f25726e58645d8))

## [6.8.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.7.1...frontend-v6.8.0) (2026-08-11)


### Features

* **frontend:** expose roadmap indicators to admins ([7e88f82](https://github.com/QaraLabs/adalqarau/commit/7e88f8267fe6fc61f4ebce00d6e840eff3ab4ff9))

## [6.7.1](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.7.0...frontend-v6.7.1) (2026-08-10)


### Bug Fixes

* **company-search:** include published indicator counts ([c41ecad](https://github.com/QaraLabs/adalqarau/commit/c41ecad9aaf77ced856cceaa179f124e6014f97a))

## [6.7.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.6.0...frontend-v6.7.0) (2026-08-09)


### Features

* **frontend:** show roadmap corruption evidence ([d1b3cc1](https://github.com/QaraLabs/adalqarau/commit/d1b3cc100201e587ed3dd57c4445ec16a5f42f57))
* **protobuf:** expose collusion evidence ([1c09624](https://github.com/QaraLabs/adalqarau/commit/1c096242807adaf4b82e6fdb526d2e6d621742f2))

## [6.6.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.5.9...frontend-v6.6.0) (2026-08-09)


### Features

* **frontend:** explain dumping growth risk factor ([f539614](https://github.com/QaraLabs/adalqarau/commit/f5396141a4592703d587b8667a59dd4e9972d8b8))


### Bug Fixes

* **frontend:** restore published indicator exports ([e609184](https://github.com/QaraLabs/adalqarau/commit/e609184acf829b76f7a7a51fe3da3c49c781206e))

## [6.5.9](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.5.8...frontend-v6.5.9) (2026-08-07)


### Bug Fixes

* **e2e:** make e2e-aq target hardcode remote host only ([3c9cf94](https://github.com/QaraLabs/adalqarau/commit/3c9cf94c19b46c61472076a3329c6828bc0364f0))
* **frontend:** show joint bidder contract counts ([85ae61c](https://github.com/QaraLabs/adalqarau/commit/85ae61c4190cefb36583063db275c8867e36e344))


### Documentation

* **e2e:** clarify suite vs latency command requirements ([9d107b9](https://github.com/QaraLabs/adalqarau/commit/9d107b9cc4188422fa137b9c878a9ab620083ceb))


### Miscellaneous Chores

* add reproducible e2e launcher variants ([3691056](https://github.com/QaraLabs/adalqarau/commit/3691056fc9f975724d2ef3f6507b0abfecc44c23))
* fail fast when e2e minio cleanup alias missing ([462d3b3](https://github.com/QaraLabs/adalqarau/commit/462d3b3ecbcc9fd6ee23c8daf716cb6098d9e2eb))

## [6.5.8](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.5.7...frontend-v6.5.8) (2026-08-03)


### Bug Fixes

* **frontend:** default remote mutations for local e2e harness ([9ffea65](https://github.com/QaraLabs/adalqarau/commit/9ffea65684fbf87d6dea0d91871dc38cc7e1b9f7))

## [6.5.7](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.5.6...frontend-v6.5.7) (2026-08-03)


### Bug Fixes

* restore indicator pages after filter regressions ([edc28a0](https://github.com/QaraLabs/adalqarau/commit/edc28a0bd499dcef04c0022fc2731a3b5f02e7f3))

## [6.5.6](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.5.5...frontend-v6.5.6) (2026-08-03)


### Tests

* **frontend:** verify encoded filter parameters ([59c0e43](https://github.com/QaraLabs/adalqarau/commit/59c0e432c5a8ca81b7d655b50f833c595b9660fa))

## [6.5.5](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.5.4...frontend-v6.5.5) (2026-08-03)


### Tests

* **frontend:** align production e2e assertions ([da36836](https://github.com/QaraLabs/adalqarau/commit/da36836232a09b65b78b97c6d6156c65a34af329))

## [6.5.4](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.5.3...frontend-v6.5.4) (2026-08-03)


### Bug Fixes

* **frontend:** repair production e2e harness ([77782e0](https://github.com/QaraLabs/adalqarau/commit/77782e0d9ffacdd3fffbbcb313894f80d4711685))

## [6.5.3](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.5.2...frontend-v6.5.3) (2026-08-03)


### Bug Fixes

* **frontend:** restore indicator states and risk details ([24e7547](https://github.com/QaraLabs/adalqarau/commit/24e754783dae7c78f19a3eb8c1d97f35d7f1091a))

## [6.5.2](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.5.1...frontend-v6.5.2) (2026-08-02)


### Bug Fixes

* **backend:** fix errors with indicators ([5ed4e80](https://github.com/QaraLabs/adalqarau/commit/5ed4e80c7cbc27358c317088ce3eb3501b7db1f5))

## [6.5.1](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.5.0...frontend-v6.5.1) (2026-08-02)


### Bug Fixes

* **frontend:** align read-only analytics contracts ([b54b8e0](https://github.com/QaraLabs/adalqarau/commit/b54b8e0ce5988c5788416ab1cfd90a111d2ee4b0))

## [6.5.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.4.0...frontend-v6.5.0) (2026-08-01)


### Features

* **frontend:** add unified read-only analytics filters ([08ae19a](https://github.com/QaraLabs/adalqarau/commit/08ae19aaf20a3d0d1bc079a59b4c738767e620dd))

## [6.4.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.3.0...frontend-v6.4.0) (2026-08-01)


### Features

* update login page ([97563e2](https://github.com/QaraLabs/adalqarau/commit/97563e20b284cff785cac1a928e40d01b22eff50))

## [6.3.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.2.0...frontend-v6.3.0) (2026-08-01)


### Features

* update auth ([ea226ed](https://github.com/QaraLabs/adalqarau/commit/ea226ed3740958e52c9aefabbb1be0622b43da4e))

## [6.2.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.1.0...frontend-v6.2.0) (2026-07-31)


### Features

* update auth setup ([24ac23e](https://github.com/QaraLabs/adalqarau/commit/24ac23e00d68e10b9147dc9ab5951ec3b03b9af2))

## [6.1.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v6.0.0...frontend-v6.1.0) (2026-07-31)


### Features

* publish three risk indicators ([967b1d0](https://github.com/QaraLabs/adalqarau/commit/967b1d027b96c999d433cc7824e43835654d5057))

## [6.0.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.39.2...frontend-v6.0.0) (2026-07-26)


### ⚠ BREAKING CHANGES

* **protobuf:** RiskIndicatorsService no longer exposes the retired pre-payment multiplier RPCs or their dedicated request and response messages.

### Features

* **protobuf:** remove retired pre-payment RPCs ([ff61c31](https://github.com/QaraLabs/adalqarau/commit/ff61c3176e1cd3f0b948cec174d92c68de456c92))


### Miscellaneous Chores

* **frontend:** remove obsolete scaffold readme ([fd0e437](https://github.com/QaraLabs/adalqarau/commit/fd0e4378309c701bddfc86b93f43ee6587fbc5fa))

## [5.39.2](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.39.1...frontend-v5.39.2) (2026-07-23)


### Performance Improvements

* **backend:** bound PostgreSQL workloads and deployment risk ([#333](https://github.com/QaraLabs/adalqarau/issues/333)) ([b7366e4](https://github.com/QaraLabs/adalqarau/commit/b7366e452fb004c9ed79264f5de8a7f7208268d7))
* bound interactive analysis latency ([#330](https://github.com/QaraLabs/adalqarau/issues/330)) ([e254858](https://github.com/QaraLabs/adalqarau/commit/e25485846791f482a6e263e357b922a6d2196efe))

## [5.39.1](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.39.0...frontend-v5.39.1) (2026-07-16)


### Bug Fixes

* **visualization:** restore protected yearly series ([#325](https://github.com/QaraLabs/adalqarau/issues/325)) ([80f5b36](https://github.com/QaraLabs/adalqarau/commit/80f5b36f04271c9ec2a7d3e9f39a5138524c2d91))


### Performance Improvements

* **api:** enforce latency SLO guardrails ([#329](https://github.com/QaraLabs/adalqarau/issues/329)) ([1b17f91](https://github.com/QaraLabs/adalqarau/commit/1b17f9122d5a7a3ab56fe42917a179419bdd6bfc))

## [5.39.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.38.0...frontend-v5.39.0) (2026-07-16)


### Features

* **e2e:** add isolated password-auth test harness ([#322](https://github.com/QaraLabs/adalqarau/issues/322)) ([e0a8368](https://github.com/QaraLabs/adalqarau/commit/e0a836897dcf1ec59fe83a1ba918f54ae64d9475))

## [5.38.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.37.1...frontend-v5.38.0) (2026-07-16)


### Features

* **visualization:** secure admin-only indicators across analytics ([#319](https://github.com/QaraLabs/adalqarau/issues/319)) ([f8941a8](https://github.com/QaraLabs/adalqarau/commit/f8941a89270ec507a3ebed6ecac263db091b1a4e))

## [5.37.1](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.37.0...frontend-v5.37.1) (2026-07-15)


### Bug Fixes

* **backend:** pass E2E marker configuration ([e3f9669](https://github.com/QaraLabs/adalqarau/commit/e3f96697524671bca4e2b09042aa3afefafca55f))


### Miscellaneous Chores

* **frontend:** restore 5.37.0 release metadata ([3ba0fc0](https://github.com/QaraLabs/adalqarau/commit/3ba0fc0efb4bb19410fe65eeb3d4ae6404295567))

## [5.37.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.36.1...frontend-v5.37.0) (2026-07-15)


### Features

* **frontend:** make live E2E rollback-safe ([bb2cea1](https://github.com/QaraLabs/adalqarau/commit/bb2cea18abc2c102827ee62be7e91587dec20748))


### Bug Fixes

* **frontend:** isolate SSR query clients ([9bddeab](https://github.com/QaraLabs/adalqarau/commit/9bddeab4ca97f55d7e9728e9863ed8092fcfc395))


### Documentation

* align architecture and test conventions ([1b300f4](https://github.com/QaraLabs/adalqarau/commit/1b300f439e71f8bd1c86a0b544d9e81a44d68b2f))


### Miscellaneous Chores

* **build:** stop tracking generated and Nix files ([cfbfdda](https://github.com/QaraLabs/adalqarau/commit/cfbfdda70105e6bfef986a0e121ae812900c9151))


### Code Refactoring

* **backend:** keep cron composition in bootstrap ([a26bc2d](https://github.com/QaraLabs/adalqarau/commit/a26bc2d1a2deb4770418a2c8be50c4fe4a4b95f9))
* **frontend:** decompose company search route ([659ae34](https://github.com/QaraLabs/adalqarau/commit/659ae34a05d9c15206acf8198adde6d6fd42b0f0))
* **frontend:** decompose remaining indicator routes ([2a87ac0](https://github.com/QaraLabs/adalqarau/commit/2a87ac0d13ac093d1e004a1b6fc0ab07ec79f46d))
* **frontend:** decompose suspicious contracts route ([71cb9c4](https://github.com/QaraLabs/adalqarau/commit/71cb9c41a3e0ad42a2b8aa9569f4a24459c9752c))
* **frontend:** exclude route support modules ([0ffd855](https://github.com/QaraLabs/adalqarau/commit/0ffd85562d95c7150af9e6f08f3f7bfb7b32802f))
* **frontend:** isolate admin tab orchestration ([946aeaf](https://github.com/QaraLabs/adalqarau/commit/946aeaf7b83cd2e9ffbf3dd98aa204b394062d80))
* **frontend:** split landing visualization models ([c4800a7](https://github.com/QaraLabs/adalqarau/commit/c4800a72f821325ee8e8ab4e249474ea98a7773b))
* **frontend:** split large analyst route models ([f8a13de](https://github.com/QaraLabs/adalqarau/commit/f8a13de938fb759675eda6b9acb7c25d413d4773))
* **frontend:** split visualization dashboard tabs ([b8268d3](https://github.com/QaraLabs/adalqarau/commit/b8268d3b47c6f2d3ba8be82de78ca7a443fbb617))


### Tests

* tighten service and API probe contracts ([8c38c23](https://github.com/QaraLabs/adalqarau/commit/8c38c236b47b451c6fa17e5d94a55c6d98920b1c))


### Continuous Integration

* enforce generation and full test gates ([2f3ae27](https://github.com/QaraLabs/adalqarau/commit/2f3ae27243a009c8bbd81e66f42924097c964a37))

## [5.36.1](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.36.0...frontend-v5.36.1) (2026-07-14)


### Performance Improvements

* **risk-indicators:** bound comparison query work ([b707edd](https://github.com/QaraLabs/adalqarau/commit/b707edd1bb62705f1d1a3ac36653382be0d8ce6f))

## [5.36.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.35.2...frontend-v5.36.0) (2026-07-14)


### Features

* **risk-indicators:** make admin signals explainable ([ba052a3](https://github.com/QaraLabs/adalqarau/commit/ba052a3756f1290fcc67069e057199d97bc12c75))

## [5.35.2](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.35.1...frontend-v5.35.2) (2026-07-14)


### Bug Fixes

* restore admin indicator sorting and local e2e ([#304](https://github.com/QaraLabs/adalqarau/issues/304)) ([5708815](https://github.com/QaraLabs/adalqarau/commit/57088151f09c475398aac450718a3aa6689ff9ee))

## [5.35.1](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.35.0...frontend-v5.35.1) (2026-07-13)


### Bug Fixes

* harden admin-only risk indicators ([#301](https://github.com/QaraLabs/adalqarau/issues/301)) ([d31ff47](https://github.com/QaraLabs/adalqarau/commit/d31ff47c5b6833df32c552a6aa6d663da7a7a893))

## [5.35.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.34.0...frontend-v5.35.0) (2026-07-09)


### Features

* add admin-gated risk indicators ([1ee3945](https://github.com/QaraLabs/adalqarau/commit/1ee39451bf1b9fbda022feea19bce4c6e4e81605))

## [5.34.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.33.0...frontend-v5.34.0) (2026-07-02)


### Features

* update frontend ([54c4704](https://github.com/QaraLabs/adalqarau/commit/54c4704bd0f20ac8a28feb5826842443e4bb0de2))

## [5.33.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.32.0...frontend-v5.33.0) (2026-07-02)


### Features

* update frontend ([e993e91](https://github.com/QaraLabs/adalqarau/commit/e993e914ba7fb71aa34afec640a632c396327d3c))

## [5.32.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.31.6...frontend-v5.32.0) (2026-07-02)


### Features

* update landing page ([4bb305f](https://github.com/QaraLabs/adalqarau/commit/4bb305f580b3b8abfb40aa9aac04e0d4f576a4ab))

## [5.31.6](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.31.5...frontend-v5.31.6) (2026-07-01)


### Bug Fixes

* **frontend:** gate extreme anomalous price filter ([25e7da8](https://github.com/QaraLabs/adalqarau/commit/25e7da85231d193a0cbfc92b2cb6efed45356cae))

## [5.31.5](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.31.4...frontend-v5.31.5) (2026-06-30)


### Bug Fixes

* **frontend:** hide joint bidders from public region chart ([b7976f5](https://github.com/QaraLabs/adalqarau/commit/b7976f5f964ee6ba06380542340edc00fe85ff2b))

## [5.31.4](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.31.3...frontend-v5.31.4) (2026-06-30)


### Bug Fixes

* **frontend:** clarify regional indicator chart ([3fec2b8](https://github.com/QaraLabs/adalqarau/commit/3fec2b8661a10b5eb2773a5eb646d6177a1167a4))

## [5.31.3](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.31.2...frontend-v5.31.3) (2026-06-30)


### Bug Fixes

* **frontend:** remove misleading public analytics panels ([c9c6e7a](https://github.com/QaraLabs/adalqarau/commit/c9c6e7a40330f49958ec840faa864d7680e7b295))

## [5.31.2](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.31.1...frontend-v5.31.2) (2026-06-30)


### Bug Fixes

* **frontend:** hide misleading analytics charts ([a9e959e](https://github.com/QaraLabs/adalqarau/commit/a9e959e9ba364f98e9dd2ff740458f7906e4a0e8))

## [5.31.1](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.31.0...frontend-v5.31.1) (2026-06-30)


### Bug Fixes

* **frontend:** avoid empty visualization defaults ([64fc974](https://github.com/QaraLabs/adalqarau/commit/64fc9747bf8c5ba7be5072026c072833784c2a42))

## [5.31.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.30.0...frontend-v5.31.0) (2026-06-30)


### Features

* **frontend:** add anomalous price threshold control ([e93649d](https://github.com/QaraLabs/adalqarau/commit/e93649df56f7f679beb6d44232b84f1f90a34f0a))

## [5.30.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.29.0...frontend-v5.30.0) (2026-06-29)


### Features

* **frontend:** expand help methodology ([37e71d7](https://github.com/QaraLabs/adalqarau/commit/37e71d7ea813859d90a985638e7b524725221112))

## [5.29.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.28.0...frontend-v5.29.0) (2026-06-29)


### Features

* **frontend:** explain extreme anomalous prices ([71da704](https://github.com/QaraLabs/adalqarau/commit/71da70446a0c45de4df056a32a735021755da4fc))

## [5.28.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.27.5...frontend-v5.28.0) (2026-06-29)


### Features

* **backend:** remove realtime indicator recompute ([ced9409](https://github.com/QaraLabs/adalqarau/commit/ced9409ab4732bb383c3982c76958bd52747a2f2))

## [5.27.5](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.27.4...frontend-v5.27.5) (2026-06-27)


### Bug Fixes

* **frontend:** show anomalous price comparison modal ([83204ee](https://github.com/QaraLabs/adalqarau/commit/83204ee6d508d3c42869d6f20b096f146a0f81ba))

## [5.27.4](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.27.3...frontend-v5.27.4) (2026-06-27)


### Bug Fixes

* **frontend:** show company indicators by selected year ([1057a89](https://github.com/QaraLabs/adalqarau/commit/1057a89210c14ad001cc5a120eb62844e6b8b005))

## [5.27.3](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.27.2...frontend-v5.27.3) (2026-06-26)


### Bug Fixes

* **frontend:** show realtime indicator data ([2837362](https://github.com/QaraLabs/adalqarau/commit/2837362dc947761c4b03016fcb329a839095762d))

## [5.27.2](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.27.1...frontend-v5.27.2) (2026-06-26)


### Bug Fixes

* **frontend:** improve export report flow ([805a894](https://github.com/QaraLabs/adalqarau/commit/805a8949e70f54627d81d280053888af06bfec5a))
* **frontend:** restrict viewer indicator queues ([7a209ee](https://github.com/QaraLabs/adalqarau/commit/7a209ee8bb70cf16c9bad3bd36866eb059d62069))

## [5.27.1](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.27.0...frontend-v5.27.1) (2026-06-24)


### Bug Fixes

* **auth:** issue Authula session cookie after OAuth ([b9cbd66](https://github.com/QaraLabs/adalqarau/commit/b9cbd66f25f86509b467897d27097c823c892e4b))

## [5.27.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.26.10...frontend-v5.27.0) (2026-06-24)


### Features

* **auth:** make Authula sessions authoritative ([b19678e](https://github.com/QaraLabs/adalqarau/commit/b19678ecdbe047bdd5b963d670fc15c3f714c3cb))

## [5.26.10](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.26.9...frontend-v5.26.10) (2026-06-24)


### Bug Fixes

* **frontend:** simplify auth session handling ([ac0b7df](https://github.com/QaraLabs/adalqarau/commit/ac0b7df50552359476de07ab31e75646b9c985db))

## [5.26.9](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.26.8...frontend-v5.26.9) (2026-06-24)


### Bug Fixes

* **frontend:** update e2e coverage for oauth-only auth ([dbf56a2](https://github.com/QaraLabs/adalqarau/commit/dbf56a2ad495efbec6ca6d98c3bd14cdf82de2bf))

## [5.26.8](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.26.7...frontend-v5.26.8) (2026-06-24)


### Bug Fixes

* **frontend:** allow clearing account regions ([efffdbc](https://github.com/QaraLabs/adalqarau/commit/efffdbc4f38fb27072601697a25e86b3e887cc11))

## [5.26.7](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.26.6...frontend-v5.26.7) (2026-06-24)


### Bug Fixes

* **auth:** restore google viewer onboarding ([bc55f16](https://github.com/QaraLabs/adalqarau/commit/bc55f161ea4e2c3c5bbada6b369f7d4f1c7aaa97))

## [5.26.6](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.26.5...frontend-v5.26.6) (2026-06-24)


### Bug Fixes

* **frontend:** use worker-safe connect fetch ([65860c5](https://github.com/QaraLabs/adalqarau/commit/65860c5e64f5f6c17f11daf78e26e9360ae6d082))

## [5.26.5](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.26.4...frontend-v5.26.5) (2026-06-24)


### Bug Fixes

* **frontend:** serialize public market stats for workers ([bf6f36d](https://github.com/QaraLabs/adalqarau/commit/bf6f36d3486c2ae76e013af385f471d1c18c9232))

## [5.26.4](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.26.3...frontend-v5.26.4) (2026-06-24)


### Bug Fixes

* **frontend:** use worker-safe connect transport ([de28bd0](https://github.com/QaraLabs/adalqarau/commit/de28bd03d0fca31f46a104ed30cbcf1d206c6599))

## [5.26.3](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.26.2...frontend-v5.26.3) (2026-06-24)


### Bug Fixes

* **frontend:** align auth session guard with query cache ([717e721](https://github.com/QaraLabs/adalqarau/commit/717e721f13f82cb7d9611c9a2e9fa4c5e4c06c73))

## [5.26.2](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.26.1...frontend-v5.26.2) (2026-06-24)


### Bug Fixes

* **auth:** support google-only viewer accounts ([eedeae0](https://github.com/QaraLabs/adalqarau/commit/eedeae0a6617baa8de8325d018ce49a0a5b4dea4))

## [5.26.1](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.26.0...frontend-v5.26.1) (2026-06-23)


### Bug Fixes

* update frontend url ([3a76d1d](https://github.com/QaraLabs/adalqarau/commit/3a76d1dd1e009996a8212e9d626f4c03cd25c8f2))

## [5.26.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.25.1...frontend-v5.26.0) (2026-06-23)


### Features

* **auth:** add Authula Google OAuth and server-side API session bridge ([1b7f60b](https://github.com/QaraLabs/adalqarau/commit/1b7f60bf427ef291037fa3ee2b9bdf75446eb371))

## [5.25.1](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.25.0...frontend-v5.25.1) (2026-06-23)


### Bug Fixes

* **frontend:** use live public landing metrics ([4e7149d](https://github.com/QaraLabs/adalqarau/commit/4e7149ddefde5ea99d3abaa32811827e90e973c0))

## [5.25.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.24.0...frontend-v5.25.0) (2026-06-23)


### Features

* add scrollspy on landing page ([51760c0](https://github.com/QaraLabs/adalqarau/commit/51760c014f78b91105cba096d7a6d0aff8ffbdfe))
* change locale without page reload ([42de8ff](https://github.com/QaraLabs/adalqarau/commit/42de8ff1a2aeeb0451057ab8654de367ede3f5db))
* **frontend:** add help video lessons ([f67c486](https://github.com/QaraLabs/adalqarau/commit/f67c4868c1efdf5d4d8a57017fe14695e9ea1389))
* **frontend:** expand public analytics period ([b473e8a](https://github.com/QaraLabs/adalqarau/commit/b473e8a560f3c47e5a8309cc28726e496c916a83))
* generate frontend grpc stubs ([f878df1](https://github.com/QaraLabs/adalqarau/commit/f878df1fa7a820f3091fbedcf398397040f94559))
* update dashboard ([6218df0](https://github.com/QaraLabs/adalqarau/commit/6218df0cb11d18aa0ba933bd4a99fda5b7c81736))
* update frontend ([1d7e900](https://github.com/QaraLabs/adalqarau/commit/1d7e90071830816e865652ce8774a42dfb1f6b68))
* update frontend ([73e4ba2](https://github.com/QaraLabs/adalqarau/commit/73e4ba2623971c89a07dd87a55f8fe203e472343))
* update i18n ([80bc640](https://github.com/QaraLabs/adalqarau/commit/80bc64095ae666b7f0bb2730e339a76189d6de88))
* update landing ([43c78c1](https://github.com/QaraLabs/adalqarau/commit/43c78c157f07d9477189d4cd6308f6f6641f2167))
* update landing and i18n ([524920c](https://github.com/QaraLabs/adalqarau/commit/524920c1a368e96164bd8ed20b5341f0c28c8892))
* update landing page ([1505e5d](https://github.com/QaraLabs/adalqarau/commit/1505e5d474604f4d61775c13ae11a7fc0b8139aa))
* update landing page ([ca5fca1](https://github.com/QaraLabs/adalqarau/commit/ca5fca19cb066ca681a29c9c4e8dcb045b895b8b))
* update landings ([743be17](https://github.com/QaraLabs/adalqarau/commit/743be171c4a912c4a974da9f6597692271061d3c))
* update pages ([d54d0a3](https://github.com/QaraLabs/adalqarau/commit/d54d0a38b6674f0ba8009e0df6a96afed5fdf405))
* update primitives ([82efe3c](https://github.com/QaraLabs/adalqarau/commit/82efe3c222d5e0fbbdd8eace2b90810c5c688d7f))
* update susp contracts page ([d5f338e](https://github.com/QaraLabs/adalqarau/commit/d5f338e667bc8f480b0725771777911e6c5961e8))
* update ui ([8ec54b4](https://github.com/QaraLabs/adalqarau/commit/8ec54b4e95fb843bb09f15082c1180f0f6518403))
* use paraglide for i18n and configure ssr properly ([e59a1e6](https://github.com/QaraLabs/adalqarau/commit/e59a1e6d12f974cf354000cabcfa6b4658ba2bc0))
* write unit tests for frontend ([1634642](https://github.com/QaraLabs/adalqarau/commit/1634642980ceb1d444f60746db40a342e420bef6))


### Bug Fixes

* **frontend:** localize public analytics api labels ([eee94a3](https://github.com/QaraLabs/adalqarau/commit/eee94a39f973a77507f7f37df6efa2edd5288f25))
* remove useless comments ([cc5b72c](https://github.com/QaraLabs/adalqarau/commit/cc5b72cc7b225ffac9fe0657c6c81c5558df4972))
* update unloads page ([5b4c727](https://github.com/QaraLabs/adalqarau/commit/5b4c7272a7e738fee2f0091a1e709381730005dc))


### Documentation

* improve agent instructions ([064f8ea](https://github.com/QaraLabs/adalqarau/commit/064f8eaa2f7804566bfe26ad8e7b229cb5962fdb))


### Miscellaneous Chores

* allow some build scripts ([7ec595e](https://github.com/QaraLabs/adalqarau/commit/7ec595e1c4e01c16f61069b8d36dea41a63194b2))
* bump pnpm and node versions ([978ae8e](https://github.com/QaraLabs/adalqarau/commit/978ae8e56252af44963910794549d5fdda088c65))
* install agent skills ([8a3fd41](https://github.com/QaraLabs/adalqarau/commit/8a3fd41a74e5c069916a4459ea0c8f2e10147e78))
* install agent skills ([e6828bc](https://github.com/QaraLabs/adalqarau/commit/e6828bcb86fae7397874443c66bdc0f9a2590e86))
* remove legacy agent artifacts ([94cf0c2](https://github.com/QaraLabs/adalqarau/commit/94cf0c2ae835af891b17f94d235f8d8776e0c5aa))
* **trunk:** release  frontend (deploy-as: release-5.12.0) ([#154](https://github.com/QaraLabs/adalqarau/issues/154)) ([78f6bf0](https://github.com/QaraLabs/adalqarau/commit/78f6bf035840d2616f366869aeccbaae2e79176d))
* **trunk:** release  frontend (deploy-as: release-5.12.1) ([#155](https://github.com/QaraLabs/adalqarau/issues/155)) ([fc9009a](https://github.com/QaraLabs/adalqarau/commit/fc9009adc0b71e5f99e8632610f2474213d9c5e0))
* **trunk:** release  frontend (deploy-as: release-5.13.0) ([#158](https://github.com/QaraLabs/adalqarau/issues/158)) ([99c68d8](https://github.com/QaraLabs/adalqarau/commit/99c68d839f1ae1c9bb72f057033671b6b3917058))
* **trunk:** release  frontend (deploy-as: release-5.14.0) ([#159](https://github.com/QaraLabs/adalqarau/issues/159)) ([03fc21c](https://github.com/QaraLabs/adalqarau/commit/03fc21cb74b9c3c9a38bb1de044a10b00b1672c3))
* **trunk:** release  frontend (deploy-as: release-5.15.0) ([#160](https://github.com/QaraLabs/adalqarau/issues/160)) ([27462cf](https://github.com/QaraLabs/adalqarau/commit/27462cfa0655bb471905ebbf5229d45da94f195f))
* **trunk:** release  frontend (deploy-as: release-5.16.0) ([#161](https://github.com/QaraLabs/adalqarau/issues/161)) ([592198c](https://github.com/QaraLabs/adalqarau/commit/592198cc3ad6ac1aa67e4e9a448c255673cc2fc4))
* **trunk:** release  frontend (deploy-as: release-5.16.1) ([#162](https://github.com/QaraLabs/adalqarau/issues/162)) ([6b523fd](https://github.com/QaraLabs/adalqarau/commit/6b523fdff69ccb99c71b5b5dae3cf071fd64ab75))
* **trunk:** release  frontend (deploy-as: release-5.17.0) ([#164](https://github.com/QaraLabs/adalqarau/issues/164)) ([ae9bb60](https://github.com/QaraLabs/adalqarau/commit/ae9bb6087b913cf4f8abdf0396b16e8fc3755ffb))
* **trunk:** release  frontend (deploy-as: release-5.18.0) ([#167](https://github.com/QaraLabs/adalqarau/issues/167)) ([535cf97](https://github.com/QaraLabs/adalqarau/commit/535cf97c7159ea0f100eafae260b317e443a31a3))
* **trunk:** release  frontend (deploy-as: release-5.19.0) ([#168](https://github.com/QaraLabs/adalqarau/issues/168)) ([f2a3cbf](https://github.com/QaraLabs/adalqarau/commit/f2a3cbf473f8221c4ec145dbc4047c152412a562))
* **trunk:** release  frontend (deploy-as: release-5.19.1) ([#169](https://github.com/QaraLabs/adalqarau/issues/169)) ([e173e42](https://github.com/QaraLabs/adalqarau/commit/e173e42c6e951f0a9601f34890c1cbe189096062))
* **trunk:** release  frontend (deploy-as: release-5.20.0) ([#170](https://github.com/QaraLabs/adalqarau/issues/170)) ([9c1ed01](https://github.com/QaraLabs/adalqarau/commit/9c1ed01251c78623fefbf52a32ec830a5423d414))
* **trunk:** release  frontend (deploy-as: release-5.21.0) ([#171](https://github.com/QaraLabs/adalqarau/issues/171)) ([948d457](https://github.com/QaraLabs/adalqarau/commit/948d4578c7c6000cd041667a2c23b2f8104f3be5))
* **trunk:** release  frontend (deploy-as: release-5.22.0) ([#175](https://github.com/QaraLabs/adalqarau/issues/175)) ([db7a620](https://github.com/QaraLabs/adalqarau/commit/db7a620326cd0b48534f9c0dc707ac643493e024))
* **trunk:** release  frontend (deploy-as: release-5.23.0) ([#176](https://github.com/QaraLabs/adalqarau/issues/176)) ([de1cc71](https://github.com/QaraLabs/adalqarau/commit/de1cc7197df734016739228402c9d3d454232af4))
* **trunk:** release  frontend (deploy-as: release-5.24.0) ([#215](https://github.com/QaraLabs/adalqarau/issues/215)) ([35669b2](https://github.com/QaraLabs/adalqarau/commit/35669b278be4ad5a50f0f3ab683504730cfef0ed))


### Code Refactoring

* clean up frontend smells ([ff62083](https://github.com/QaraLabs/adalqarau/commit/ff62083e98b394ecf92ff79695321f3fd5129fe5))
* **frontend:** improve i18n and shadcn composition ([185848d](https://github.com/QaraLabs/adalqarau/commit/185848d39324e2e7217d5b063a5ea2921c3a6e99))
* update components composition ([0e76bef](https://github.com/QaraLabs/adalqarau/commit/0e76bef1597207de8f7c2da3d2c2ede9035a3cde))


### Build System

* **frontend:** generate artifacts during checks ([c65ebbd](https://github.com/QaraLabs/adalqarau/commit/c65ebbd07f4bb5dcff2906c7ec4b7e28e468a679))
* **frontend:** generate paraglide before checks ([5e0c0ee](https://github.com/QaraLabs/adalqarau/commit/5e0c0eec92c30fd805cba577a9b773433e750e2b))

## [5.24.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.23.0...frontend-v5.24.0) (2026-06-23)


### Features

* **frontend:** expand public analytics period ([b473e8a](https://github.com/QaraLabs/adalqarau/commit/b473e8a560f3c47e5a8309cc28726e496c916a83))

## [5.23.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.22.0...frontend-v5.23.0) (2026-06-11)


### Features

* update landings ([743be17](https://github.com/QaraLabs/adalqarau/commit/743be171c4a912c4a974da9f6597692271061d3c))


### Code Refactoring

* **frontend:** improve i18n and shadcn composition ([185848d](https://github.com/QaraLabs/adalqarau/commit/185848d39324e2e7217d5b063a5ea2921c3a6e99))

## [5.22.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.21.0...frontend-v5.22.0) (2026-06-10)


### Features

* add scrollspy on landing page ([51760c0](https://github.com/QaraLabs/adalqarau/commit/51760c014f78b91105cba096d7a6d0aff8ffbdfe))

## [5.21.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.20.0...frontend-v5.21.0) (2026-06-10)


### Features

* update landing ([43c78c1](https://github.com/QaraLabs/adalqarau/commit/43c78c157f07d9477189d4cd6308f6f6641f2167))

## [5.20.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.19.1...frontend-v5.20.0) (2026-06-09)


### Features

* update landing page ([1505e5d](https://github.com/QaraLabs/adalqarau/commit/1505e5d474604f4d61775c13ae11a7fc0b8139aa))

## [5.19.1](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.19.0...frontend-v5.19.1) (2026-06-08)


### Bug Fixes

* update unloads page ([5b4c727](https://github.com/QaraLabs/adalqarau/commit/5b4c7272a7e738fee2f0091a1e709381730005dc))

## [5.19.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.18.0...frontend-v5.19.0) (2026-06-08)


### Features

* update pages ([d54d0a3](https://github.com/QaraLabs/adalqarau/commit/d54d0a38b6674f0ba8009e0df6a96afed5fdf405))
* update susp contracts page ([d5f338e](https://github.com/QaraLabs/adalqarau/commit/d5f338e667bc8f480b0725771777911e6c5961e8))


### Bug Fixes

* remove useless comments ([cc5b72c](https://github.com/QaraLabs/adalqarau/commit/cc5b72cc7b225ffac9fe0657c6c81c5558df4972))

## [5.18.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.17.0...frontend-v5.18.0) (2026-06-08)


### Features

* generate frontend grpc stubs ([f878df1](https://github.com/QaraLabs/adalqarau/commit/f878df1fa7a820f3091fbedcf398397040f94559))

## [5.17.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.16.1...frontend-v5.17.0) (2026-06-08)


### Features

* update dashboard ([6218df0](https://github.com/QaraLabs/adalqarau/commit/6218df0cb11d18aa0ba933bd4a99fda5b7c81736))
* update frontend ([1d7e900](https://github.com/QaraLabs/adalqarau/commit/1d7e90071830816e865652ce8774a42dfb1f6b68))
* update ui ([8ec54b4](https://github.com/QaraLabs/adalqarau/commit/8ec54b4e95fb843bb09f15082c1180f0f6518403))


### Documentation

* improve agent instructions ([064f8ea](https://github.com/QaraLabs/adalqarau/commit/064f8eaa2f7804566bfe26ad8e7b229cb5962fdb))


### Code Refactoring

* update components composition ([0e76bef](https://github.com/QaraLabs/adalqarau/commit/0e76bef1597207de8f7c2da3d2c2ede9035a3cde))

## [5.16.1](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.16.0...frontend-v5.16.1) (2026-06-06)


### Miscellaneous Chores

* remove legacy agent artifacts ([94cf0c2](https://github.com/QaraLabs/adalqarau/commit/94cf0c2ae835af891b17f94d235f8d8776e0c5aa))


### Build System

* **frontend:** generate artifacts during checks ([c65ebbd](https://github.com/QaraLabs/adalqarau/commit/c65ebbd07f4bb5dcff2906c7ec4b7e28e468a679))
* **frontend:** generate paraglide before checks ([5e0c0ee](https://github.com/QaraLabs/adalqarau/commit/5e0c0eec92c30fd805cba577a9b773433e750e2b))

## [5.16.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.15.0...frontend-v5.16.0) (2026-06-05)


### Features

* update frontend ([73e4ba2](https://github.com/QaraLabs/adalqarau/commit/73e4ba2623971c89a07dd87a55f8fe203e472343))
* update primitives ([82efe3c](https://github.com/QaraLabs/adalqarau/commit/82efe3c222d5e0fbbdd8eace2b90810c5c688d7f))

## [5.15.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.14.0...frontend-v5.15.0) (2026-06-04)


### Features

* change locale without page reload ([42de8ff](https://github.com/QaraLabs/adalqarau/commit/42de8ff1a2aeeb0451057ab8654de367ede3f5db))
* write unit tests for frontend ([1634642](https://github.com/QaraLabs/adalqarau/commit/1634642980ceb1d444f60746db40a342e420bef6))


### Miscellaneous Chores

* bump pnpm and node versions ([978ae8e](https://github.com/QaraLabs/adalqarau/commit/978ae8e56252af44963910794549d5fdda088c65))
* install agent skills ([8a3fd41](https://github.com/QaraLabs/adalqarau/commit/8a3fd41a74e5c069916a4459ea0c8f2e10147e78))


### Code Refactoring

* clean up frontend smells ([ff62083](https://github.com/QaraLabs/adalqarau/commit/ff62083e98b394ecf92ff79695321f3fd5129fe5))

## [5.14.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.13.0...frontend-v5.14.0) (2026-06-03)


### Features

* update i18n ([80bc640](https://github.com/QaraLabs/adalqarau/commit/80bc64095ae666b7f0bb2730e339a76189d6de88))
* update landing and i18n ([524920c](https://github.com/QaraLabs/adalqarau/commit/524920c1a368e96164bd8ed20b5341f0c28c8892))
* update landing page ([ca5fca1](https://github.com/QaraLabs/adalqarau/commit/ca5fca19cb066ca681a29c9c4e8dcb045b895b8b))
* use paraglide for i18n and configure ssr properly ([e59a1e6](https://github.com/QaraLabs/adalqarau/commit/e59a1e6d12f974cf354000cabcfa6b4658ba2bc0))


### Miscellaneous Chores

* allow some build scripts ([7ec595e](https://github.com/QaraLabs/adalqarau/commit/7ec595e1c4e01c16f61069b8d36dea41a63194b2))
* install agent skills ([e6828bc](https://github.com/QaraLabs/adalqarau/commit/e6828bcb86fae7397874443c66bdc0f9a2590e86))

## [5.13.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.12.1...frontend-v5.13.0) (2026-06-02)


### Features

* **frontend:** add help video lessons ([f67c486](https://github.com/QaraLabs/adalqarau/commit/f67c4868c1efdf5d4d8a57017fe14695e9ea1389))

## [5.12.1](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.12.0...frontend-v5.12.1) (2026-05-29)


### Bug Fixes

* **frontend:** localize public analytics api labels ([eee94a3](https://github.com/QaraLabs/adalqarau/commit/eee94a39f973a77507f7f37df6efa2edd5288f25))

## [5.12.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.11.0...frontend-v5.12.0) (2026-05-29)


### Features

* **frontend:** localize interface across languages ([e7ea136](https://github.com/QaraLabs/adalqarau/commit/e7ea1368d07c4573d348bee1e2d6cc677b24ff95))

## [5.11.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.10.0...frontend-v5.11.0) (2026-05-29)


### Features

* **frontend:** add multilingual interface ([3dfc7a6](https://github.com/QaraLabs/adalqarau/commit/3dfc7a60aad2431876fbf8d2170d7c94efd222d1))

## [5.10.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.9.0...frontend-v5.10.0) (2026-05-27)


### Features

* **frontend:** improve analytics workflows ([9bd9cff](https://github.com/QaraLabs/adalqarau/commit/9bd9cffceec699c97793f1c70fed7a6d6fd75e52))


### Bug Fixes

* **frontend:** format public analytics chart ([f8a2889](https://github.com/QaraLabs/adalqarau/commit/f8a2889b31c1e132b0d9c4a617b2039fcdffa1d7))
* **frontend:** hide anomalous prices in yearly charts by default ([65926c4](https://github.com/QaraLabs/adalqarau/commit/65926c40e28d8ca4a2a85e43091175da425d05e7))
* **frontend:** use row year for partnership contracts ([aeeb2e3](https://github.com/QaraLabs/adalqarau/commit/aeeb2e38e4f6731a5e61a04de318a5b840306a39))

## [5.9.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v5.8.0...frontend-v5.9.0) (2026-05-25)


### Features

* **backend:** migrate scheduled jobs to hatchet ([#95](https://github.com/QaraLabs/adalqarau/issues/95)) ([89952d1](https://github.com/QaraLabs/adalqarau/commit/89952d1a6b4ed9536474cae1d091433937542266))
* **frontend:** add e2e status workflow coverage ([7e67ea2](https://github.com/QaraLabs/adalqarau/commit/7e67ea27619377b65199aa019a1e8a4fba2c7ffd))
* **frontend:** expose linked contracts in risk indicators ([ded914d](https://github.com/QaraLabs/adalqarau/commit/ded914dd297a94c9e2ca8ab04300cd6bb3cd7359))
* update frontend layout ([0b6933c](https://github.com/QaraLabs/adalqarau/commit/0b6933ce89d27af817cfa5cf939d9b5b041e2d3a))
* update frontend UI ([d541c93](https://github.com/QaraLabs/adalqarau/commit/d541c93823747d3acffcba638449a6acc9aef601))


### Bug Fixes

* align anomalous price deviation source ([11f682d](https://github.com/QaraLabs/adalqarau/commit/11f682d0608223a33a6523a1e712684f422a5628))
* **backend:** cap status notification latency ([f1dd719](https://github.com/QaraLabs/adalqarau/commit/f1dd7193fd69d3fc5f2ce26573520e909b6b53eb))
* **backend:** keep search requests under one second ([b6e436d](https://github.com/QaraLabs/adalqarau/commit/b6e436d60719cb32feb75f7359f18eafae118eb1))
* **backend:** optimize status workflow endpoints ([3fd5b84](https://github.com/QaraLabs/adalqarau/commit/3fd5b8471d8bbfc06676b300ca2d465f254cbff9))
* **backend:** process unloads in background ([ba01a82](https://github.com/QaraLabs/adalqarau/commit/ba01a82a9e6cb340eae86542e3eb871345d57a4f))
* **backend:** repair contract fragmentation and region flows ([fdc071b](https://github.com/QaraLabs/adalqarau/commit/fdc071bb2839a43d54147bd2631d77a5057ed6db))
* **frontend:** clarify company indicator yearly counts ([c99b1a4](https://github.com/QaraLabs/adalqarau/commit/c99b1a4d1104f4a6231fc353c0e37a82c54a02dd))
* **frontend:** handle numeric BIN deep links ([ed86976](https://github.com/QaraLabs/adalqarau/commit/ed86976a9c9a0edf7d6a4eea47f11e04e54a90ff))
* **frontend:** update footer branding ([711e7c1](https://github.com/QaraLabs/adalqarau/commit/711e7c1ee442acf6f16977022778719c5982989a))


### Miscellaneous Chores

* bump frontend dependecies ([053d3b5](https://github.com/QaraLabs/adalqarau/commit/053d3b5b59c5afc5cfbf6d1f6e54bee24239b9fd))
* **trunk:** release  frontend (deploy-as: release-5.5.0) ([#96](https://github.com/QaraLabs/adalqarau/issues/96)) ([55d4282](https://github.com/QaraLabs/adalqarau/commit/55d428264bdd33159b1e601eea39445ffa1b33db))
* **trunk:** release  frontend (deploy-as: release-5.6.0) ([#103](https://github.com/QaraLabs/adalqarau/issues/103)) ([0e12e8e](https://github.com/QaraLabs/adalqarau/commit/0e12e8ec2b7761a1cc965a77aeeee3b20d693f76))
* **trunk:** release  frontend (deploy-as: release-5.7.0) ([#106](https://github.com/QaraLabs/adalqarau/issues/106)) ([6de502e](https://github.com/QaraLabs/adalqarau/commit/6de502ef76b7463c908ffdff45c0b81aa072bbe1))
* **trunk:** release  frontend (deploy-as: release-5.7.1) ([#113](https://github.com/QaraLabs/adalqarau/issues/113)) ([ead1fde](https://github.com/QaraLabs/adalqarau/commit/ead1fdef1fd63f01563661259e267aa063f1ad24))
* **trunk:** release  frontend (deploy-as: release-5.7.10) ([#136](https://github.com/QaraLabs/adalqarau/issues/136)) ([50947bc](https://github.com/QaraLabs/adalqarau/commit/50947bc33229218ba3dbf522723bcd1f464ee9ac))
* **trunk:** release  frontend (deploy-as: release-5.7.2) ([#117](https://github.com/QaraLabs/adalqarau/issues/117)) ([f5c4770](https://github.com/QaraLabs/adalqarau/commit/f5c4770d483ef172582669bfa1dc473158bd7f99))
* **trunk:** release  frontend (deploy-as: release-5.7.3) ([#120](https://github.com/QaraLabs/adalqarau/issues/120)) ([6041a1b](https://github.com/QaraLabs/adalqarau/commit/6041a1b70787b234b4e81f717ad31702325bcb70))
* **trunk:** release  frontend (deploy-as: release-5.7.4) ([#123](https://github.com/QaraLabs/adalqarau/issues/123)) ([d44d574](https://github.com/QaraLabs/adalqarau/commit/d44d5740183afc67db0812245d2a0047949821a9))
* **trunk:** release  frontend (deploy-as: release-5.7.5) ([#125](https://github.com/QaraLabs/adalqarau/issues/125)) ([18a291e](https://github.com/QaraLabs/adalqarau/commit/18a291ea5b7c4a6f051fb436a93aed2590b1b1b0))
* **trunk:** release  frontend (deploy-as: release-5.7.6) ([#127](https://github.com/QaraLabs/adalqarau/issues/127)) ([d234794](https://github.com/QaraLabs/adalqarau/commit/d2347945cb66d5e56ae21c153ecf89003199d291))
* **trunk:** release  frontend (deploy-as: release-5.7.7) ([#128](https://github.com/QaraLabs/adalqarau/issues/128)) ([47885a2](https://github.com/QaraLabs/adalqarau/commit/47885a2ace22dfea0377c3adcc4ed514e5118595))
* **trunk:** release  frontend (deploy-as: release-5.7.8) ([#130](https://github.com/QaraLabs/adalqarau/issues/130)) ([a79543c](https://github.com/QaraLabs/adalqarau/commit/a79543c0a5347415522eb303777bcb1ccf007f42))
* **trunk:** release  frontend (deploy-as: release-5.7.9) ([#131](https://github.com/QaraLabs/adalqarau/issues/131)) ([55cd439](https://github.com/QaraLabs/adalqarau/commit/55cd439a7b58f4ac0f7b2ab7a2e1c25ba313858d))
* **trunk:** release  frontend (deploy-as: release-5.7.9) ([#134](https://github.com/QaraLabs/adalqarau/issues/134)) ([8184112](https://github.com/QaraLabs/adalqarau/commit/818411206b38df0e21de0e927e3023231f9cd695))
* **trunk:** release frontend 5.8.0 ([3c3d4a9](https://github.com/QaraLabs/adalqarau/commit/3c3d4a989b0bd4b37ac652b06f172e1323310cf1))


### Code Refactoring

* update stuff ([a808272](https://github.com/QaraLabs/adalqarau/commit/a8082723976f229a367e66089e977ffb92faa97e))


### Tests

* **frontend:** cover primary app routes with e2e ([b51842a](https://github.com/QaraLabs/adalqarau/commit/b51842a5ec4f56263ff88dfbe591dfbd9063344f))
* **frontend:** retry production performance seed ([5b66113](https://github.com/QaraLabs/adalqarau/commit/5b66113afb3588d2b949227ea6da1a82469b4874))
* **frontend:** stabilize company search year selector ([995203f](https://github.com/QaraLabs/adalqarau/commit/995203f6076f5f3d8c08d9f37da1c28ff31f83e3))


### Build System

* rename GitHub org and repo to QaraLabs/adalqarau ([2a1c38d](https://github.com/QaraLabs/adalqarau/commit/2a1c38d2da78255e53390c7b0562d3f11a3bc212))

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

* **admin:** add suspicious contracts manual refresh target ([f157661](https://github.com/QaraLabs/adalqarau/commit/f15766136102a8e6be77fbdb94f6b985c0f0f720))
* **backend:** add admin-triggered refresh status flow for indicators ([6fc016b](https://github.com/QaraLabs/adalqarau/commit/6fc016b86fa3fae2acbba8c3b00ad28503456fa0))
* **backend:** extend access token to 1h, make refresh token indefinite, remove remember me ([1289450](https://github.com/QaraLabs/adalqarau/commit/1289450e4e8d397e6c7b3a54af26ec697d6707f0))
* **backend:** harden suspicious contracts access and enrich case data ([e08fd41](https://github.com/QaraLabs/adalqarau/commit/e08fd41d08933be75d7a2652b9baa834bd39fbba))
* **frontend:** add suspicious contracts status filter ([a2f6ed1](https://github.com/QaraLabs/adalqarau/commit/a2f6ed166254cd6ef427bf87752a45f499be8857))
* **frontend:** implement suspicious contracts workspace ([#52](https://github.com/QaraLabs/adalqarau/issues/52)) ([c6ef39d](https://github.com/QaraLabs/adalqarau/commit/c6ef39d2f466e6565846a5d4ac93c3f6c7bf1b63))
* **frontend:** link suspicious companies to company search ([c5f7df9](https://github.com/QaraLabs/adalqarau/commit/c5f7df910955800e13267caf6f4baa80dc1df045))
* **frontend:** refresh sessions automatically on access expiry ([df9cc6b](https://github.com/QaraLabs/adalqarau/commit/df9cc6b0b05cdbd80c6fd6c22d53fb496be55a5b))
* suspicious contracts — region access, 12h cron, standard export, improved UI ([#58](https://github.com/QaraLabs/adalqarau/issues/58)) ([a566f17](https://github.com/QaraLabs/adalqarau/commit/a566f174c8b6956272cc5b9cec09cea101430adb))


### Bug Fixes

* **backend,frontend:** ignore stale running jobs and show last update date ([22157b7](https://github.com/QaraLabs/adalqarau/commit/22157b7d04989dc268fd560eb7953dfd63da480f))
* **backend:** replace unbounded isFetchAll export with paginated limit ([2a45fe1](https://github.com/QaraLabs/adalqarau/commit/2a45fe1e983ae7171581782763fee4ad19320794))
* **frontend:** improve suspicious contracts table readability ([a650607](https://github.com/QaraLabs/adalqarau/commit/a650607ceba9f624d5e62927650b1e84cc4b3547))
* **frontend:** translate remaining English UI text to Russian ([094956e](https://github.com/QaraLabs/adalqarau/commit/094956efa884932c975c0cf4f33c52f8572230b4))


### Performance Improvements

* **backend:** optimize analytics refresh and postgres tuning ([6915f92](https://github.com/QaraLabs/adalqarau/commit/6915f92d7a307d59f719f58b7113a17cf3945616))
* **frontend:** reduce initial bundle for heavy analytics pages ([a5d1e35](https://github.com/QaraLabs/adalqarau/commit/a5d1e35e8c8114ef1b5dd12c99948deae3e5ea89))


### Miscellaneous Chores

* initialize frontend rewrite ([d768055](https://github.com/QaraLabs/adalqarau/commit/d768055689a2004484f1d1a32bf345d39e101339))
* move protobuf definitions outside backend ([#68](https://github.com/QaraLabs/adalqarau/issues/68)) ([44ba4cf](https://github.com/QaraLabs/adalqarau/commit/44ba4cf7af97dcf439fd1a32c3ad223e5af86ce6))
* **trunk:** release  frontend (deploy-as: release-4.27.0) ([#26](https://github.com/QaraLabs/adalqarau/issues/26)) ([c5ae291](https://github.com/QaraLabs/adalqarau/commit/c5ae2914522d9e838355cb208a35a5b6e2ab76b0))
* **trunk:** release  frontend (deploy-as: release-4.27.1) ([#29](https://github.com/QaraLabs/adalqarau/issues/29)) ([5801235](https://github.com/QaraLabs/adalqarau/commit/5801235334a6d9b966664dbdc828afd5dd33c60a))
* **trunk:** release  frontend (deploy-as: release-4.28.0) ([#31](https://github.com/QaraLabs/adalqarau/issues/31)) ([df23a44](https://github.com/QaraLabs/adalqarau/commit/df23a444691ab82b6ebfcd6a6d5a8dffbe0b6806))
* **trunk:** release  frontend (deploy-as: release-4.28.1) ([#33](https://github.com/QaraLabs/adalqarau/issues/33)) ([ea9ff0a](https://github.com/QaraLabs/adalqarau/commit/ea9ff0ab1d820aede7d44eb3724127d0ea62f045))
* **trunk:** release  frontend (deploy-as: release-4.28.2) ([#34](https://github.com/QaraLabs/adalqarau/issues/34)) ([6c9f6c2](https://github.com/QaraLabs/adalqarau/commit/6c9f6c2483c310584375e46fdb2f1df1b0eddb77))
* **trunk:** release  frontend (deploy-as: release-4.28.3) ([#36](https://github.com/QaraLabs/adalqarau/issues/36)) ([1385d1b](https://github.com/QaraLabs/adalqarau/commit/1385d1b621dc5fdc28a2cd00524f634f312a8d63))
* **trunk:** release  frontend (deploy-as: release-4.28.4) ([#38](https://github.com/QaraLabs/adalqarau/issues/38)) ([b86be1d](https://github.com/QaraLabs/adalqarau/commit/b86be1d0b14118273f2633de4005e506cb457860))
* **trunk:** release  frontend (deploy-as: release-4.28.5) ([#49](https://github.com/QaraLabs/adalqarau/issues/49)) ([bdcd0d6](https://github.com/QaraLabs/adalqarau/commit/bdcd0d6c2b507204f8fa3cc9db50e01152a0cc6d))
* **trunk:** release  frontend (deploy-as: release-4.29.0) ([#53](https://github.com/QaraLabs/adalqarau/issues/53)) ([df57ac7](https://github.com/QaraLabs/adalqarau/commit/df57ac71291cd0f9b1b42479769622d0afccf49e))
* **trunk:** release  frontend (deploy-as: release-4.30.0) ([#61](https://github.com/QaraLabs/adalqarau/issues/61)) ([d6c9d1d](https://github.com/QaraLabs/adalqarau/commit/d6c9d1dda5f506f15de4cd780f98c027872e08b2))
* **trunk:** release  frontend (deploy-as: release-4.31.0) ([#62](https://github.com/QaraLabs/adalqarau/issues/62)) ([afcd307](https://github.com/QaraLabs/adalqarau/commit/afcd30791f2086319f22b28fa3bc12fe5750514e))
* **trunk:** release  frontend (deploy-as: release-4.32.0) ([#65](https://github.com/QaraLabs/adalqarau/issues/65)) ([42b6a8a](https://github.com/QaraLabs/adalqarau/commit/42b6a8a38dfa32dec2d610c7a543702c224fe71e))
* **trunk:** release  frontend (deploy-as: release-4.33.0) ([#70](https://github.com/QaraLabs/adalqarau/issues/70)) ([a1dfc67](https://github.com/QaraLabs/adalqarau/commit/a1dfc678b7d1d1b9dd1a41a8d6c6c94016d36976))
* update frontend version ([d7b9d78](https://github.com/QaraLabs/adalqarau/commit/d7b9d788b262ab39361104bac9498ec0ddd030ef))
* update grpc gen ([8a7fce6](https://github.com/QaraLabs/adalqarau/commit/8a7fce6fa28c76fd6a759c525cd1edcc258f67c8))


### Code Refactoring

* **frontend:** replace vue app with react frontend ([5034c6d](https://github.com/QaraLabs/adalqarau/commit/5034c6dba205fb57f708cd2682d66decb1ceff43))


### Build System

* **backend,frontend:** update Go to 1.25.5, bump all dependencies ([4e03928](https://github.com/QaraLabs/adalqarau/commit/4e0392896aefea18cbfa8a7a29175dc7d43217a1))

## [4.33.0](https://github.com/QaraLabs/adalqarau/compare/frontend-v4.32.0...frontend-v4.33.0) (2026-03-21)


### Features

* **backend:** extend access token to 1h, make refresh token indefinite, remove remember me ([1289450](https://github.com/QaraLabs/adalqarau/commit/1289450e4e8d397e6c7b3a54af26ec697d6707f0))


### Miscellaneous Chores

* initialize frontend rewrite ([d768055](https://github.com/QaraLabs/adalqarau/commit/d768055689a2004484f1d1a32bf345d39e101339))
* move protobuf definitions outside backend ([#68](https://github.com/QaraLabs/adalqarau/issues/68)) ([44ba4cf](https://github.com/QaraLabs/adalqarau/commit/44ba4cf7af97dcf439fd1a32c3ad223e5af86ce6))
* update grpc gen ([8a7fce6](https://github.com/QaraLabs/adalqarau/commit/8a7fce6fa28c76fd6a759c525cd1edcc258f67c8))


### Code Refactoring

* **frontend:** replace vue app with react frontend ([5034c6d](https://github.com/QaraLabs/adalqarau/commit/5034c6dba205fb57f708cd2682d66decb1ceff43))
