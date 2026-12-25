# Changelog

## [0.5.3](https://github.com/rendobar/rendobar-go/compare/v0.5.2...v0.5.3) (2026-12-25)


### Bug Fixes

* regenerate from the published spec ([#27](https://github.com/rendobar/rendobar-go/issues/27)) ([f14e171](https://github.com/rendobar/rendobar-go/commit/f14e171a4e39e63fe9093b915ba8b696f58c529d))

## [0.5.2](https://github.com/rendobar/rendobar-go/compare/v0.5.1...v0.5.2) (2026-12-25)


### Bug Fixes

* regenerate from the published spec ([#25](https://github.com/rendobar/rendobar-go/issues/25)) ([04a9d3a](https://github.com/rendobar/rendobar-go/commit/04a9d3a8c3b4bed19c5f8256c16cbc50d7b1295d))

## [0.5.1](https://github.com/rendobar/rendobar-go/compare/v0.5.0...v0.5.1) (2026-12-25)


### Bug Fixes

* generate array job params ([#23](https://github.com/rendobar/rendobar-go/issues/23)) ([ec13cd9](https://github.com/rendobar/rendobar-go/commit/ec13cd9cf35efaf6fc23f91cd4c8886c7565c307))

## [0.5.0](https://github.com/rendobar/rendobar-go/compare/v0.4.0...v0.5.0) (2026-12-18)


### Features

* regenerate from the published spec ([#12](https://github.com/rendobar/rendobar-go/issues/12)) ([25fba48](https://github.com/rendobar/rendobar-go/commit/25fba48e8aab25cc1de74d2caff51988b0a327a3))

## [0.4.0](https://github.com/rendobar/rendobar-go/compare/v0.3.1...v0.4.0) (2026-12-18)


### Features

* add the API's newer error codes ([#17](https://github.com/rendobar/rendobar-go/issues/17)) ([435fd7d](https://github.com/rendobar/rendobar-go/commit/435fd7d31aba584a7e996a68aceab79901ade275))


### Bug Fixes

* keep Replayed when the submit response gains a field ([#19](https://github.com/rendobar/rendobar-go/issues/19)) ([49b4098](https://github.com/rendobar/rendobar-go/commit/49b40984f40239ffeea799da46d736fac9d40aea))

## [0.3.1](https://github.com/rendobar/rendobar-go/compare/v0.3.0...v0.3.1) (2026-12-18)


### Performance Improvements

* let the API hold job wait polls ([#14](https://github.com/rendobar/rendobar-go/issues/14)) ([5f65aa8](https://github.com/rendobar/rendobar-go/commit/5f65aa88a245fca8ef227bee2e5334e5ed6a5a79))

## [0.3.0](https://github.com/rendobar/rendobar-go/compare/v0.2.0...v0.3.0) (2026-12-07)


### Features

* Client.Status, regenerated from the published spec ([#8](https://github.com/rendobar/rendobar-go/issues/8)) ([37a0860](https://github.com/rendobar/rendobar-go/commit/37a086043ece803aebf6ff5031f7a829a8005c83))

## [0.2.0](https://github.com/rendobar/rendobar-go/compare/v0.1.0...v0.2.0) (2026-11-29)


### Features

* Max plan, CPU core and GPU card limits ([#5](https://github.com/rendobar/rendobar-go/issues/5)) ([66224c2](https://github.com/rendobar/rendobar-go/commit/66224c210d2bc72e6ac7698d2ebfcb6f6edbb3fe))

## [0.1.0](https://github.com/rendobar/rendobar-go/compare/v0.1.0...v0.1.0) (2026-11-22)


### Features

* name every job status type and the schema type ([ad6f1ad](https://github.com/rendobar/rendobar-go/commit/ad6f1ad4089134dc5ce424b49dcd3cad64d19034))
* Rendobar Go SDK ([40d4fb5](https://github.com/rendobar/rendobar-go/commit/40d4fb5b9548690db9123b74b6e350a5d0357423))


### Bug Fixes

* make waiting, errors and paging behave as documented ([c69de1a](https://github.com/rendobar/rendobar-go/commit/c69de1ac396f5779f733753a7a59f1024606babb))
* own retries and keep options off the caller's client ([4ac16f0](https://github.com/rendobar/rendobar-go/commit/4ac16f0db315d49401dea8a6897dc74dd3e4d55f))
* reject an empty webhook secret and sync the shared vectors ([c7e632f](https://github.com/rendobar/rendobar-go/commit/c7e632ff942fa1522d860a5a7d96c9f42c29c5a8))
* self-documenting job types, job ids on context errors and a runnable quickstart ([#3](https://github.com/rendobar/rendobar-go/issues/3)) ([454beb8](https://github.com/rendobar/rendobar-go/commit/454beb87e1fd33a397f6b0403dd7f45df1dba4cf))
