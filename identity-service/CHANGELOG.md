# Changelog

## [0.5.0](https://github.com/beaesthetic/beaesthetic-backend/compare/identity-service-v0.4.7...identity-service-v0.5.0) (2026-12-11)


### Features

* **telemetry:** OpenTelemetry instrumentation for appointment, customer and identity ([#267](https://github.com/beaesthetic/beaesthetic-backend/issues/267)) ([e85fcec](https://github.com/beaesthetic/beaesthetic-backend/commit/e85fcec661b8425556cd087463be2cfeab957a30))


### Code Refactoring

* **lifecycle:** the DI container releases its own resources, telemetry stops last ([#269](https://github.com/beaesthetic/beaesthetic-backend/issues/269)) ([c73f071](https://github.com/beaesthetic/beaesthetic-backend/commit/c73f0710faa876db33dbb00d123fccbc9e1c1417))

## [0.4.7](https://github.com/beaesthetic/beaesthetic-backend/compare/identity-service-v0.4.6...identity-service-v0.4.7) (2026-12-11)


### Bug Fixes

* **identity-service:** update golang docker tag to v1.27.5 ([#259](https://github.com/beaesthetic/beaesthetic-backend/issues/259)) ([5ca33c5](https://github.com/beaesthetic/beaesthetic-backend/commit/5ca33c5898c63f3484bb184f904b59c3348803de))
* **identity-service:** update module google.golang.org/grpc to v1.85.1 ([#260](https://github.com/beaesthetic/beaesthetic-backend/issues/260)) ([d51c7fb](https://github.com/beaesthetic/beaesthetic-backend/commit/d51c7fb340f5944d9e561dcb415890e03f1034e7))

## [0.4.6](https://github.com/beaesthetic/beaesthetic-backend/compare/identity-service-v0.4.5...identity-service-v0.4.6) (2026-12-03)


### Bug Fixes

* **deps:** bump vulnerable golang.org/x and klauspost/compress ([#231](https://github.com/beaesthetic/beaesthetic-backend/issues/231)) ([251133c](https://github.com/beaesthetic/beaesthetic-backend/commit/251133c87d1643c67133ed97b0b874bda8848e72))
* **identity-service:** update module github.com/coreos/go-oidc/v3 to v3.22.0 ([#240](https://github.com/beaesthetic/beaesthetic-backend/issues/240)) ([63238d4](https://github.com/beaesthetic/beaesthetic-backend/commit/63238d4db17801c4efd27692f9e9157ab0f0fbd8))
* **security:** set pod level securityContext ([#233](https://github.com/beaesthetic/beaesthetic-backend/issues/233)) ([83056b2](https://github.com/beaesthetic/beaesthetic-backend/commit/83056b2d0415f89bcf8071a77227f9fe97fa9d2b))

## [0.4.5](https://github.com/beaesthetic/beaesthetic-backend/compare/identity-service-v0.4.4...identity-service-v0.4.5) (2026-12-03)


### Bug Fixes

* **security:** run containers as non-root with hardened security context ([#232](https://github.com/beaesthetic/beaesthetic-backend/issues/232)) ([230d61c](https://github.com/beaesthetic/beaesthetic-backend/commit/230d61cc5bdb56833fbabecc888d4fefca4cd364))

## [0.4.4](https://github.com/beaesthetic/beaesthetic-backend/compare/identity-service-v0.4.3...identity-service-v0.4.4) (2026-11-28)


### Bug Fixes

* **core-contracts-appointment:** update google.golang.org/genproto/googleapis/api digest to 1e707ab ([#205](https://github.com/beaesthetic/beaesthetic-backend/issues/205)) ([875c43f](https://github.com/beaesthetic/beaesthetic-backend/commit/875c43f70b2b28b5e1c0cedb7765b69ad0baa61e))

## [0.4.3](https://github.com/beaesthetic/beaesthetic-backend/compare/identity-service-v0.4.2...identity-service-v0.4.3) (2026-11-15)


### Bug Fixes

* **identity-service:** update module github.com/jackc/pgx/v5 to v5.13.0 ([#190](https://github.com/beaesthetic/beaesthetic-backend/issues/190)) ([2f34f2a](https://github.com/beaesthetic/beaesthetic-backend/commit/2f34f2ab75ecb46c1f3e63ded5e0d96ce1735693))

## [0.4.2](https://github.com/beaesthetic/beaesthetic-backend/compare/identity-service-v0.4.1...identity-service-v0.4.2) (2026-11-14)


### Bug Fixes

* force patch release for all services ([#178](https://github.com/beaesthetic/beaesthetic-backend/issues/178)) ([70e5a01](https://github.com/beaesthetic/beaesthetic-backend/commit/70e5a016b6aa46cc4005259a854dc686b767d9cf))

## [0.4.1](https://github.com/beaesthetic/beaesthetic-backend/compare/identity-service-v0.4.0...identity-service-v0.4.1) (2026-11-12)


### Bug Fixes

* bump Go to 1.27.4 ([#171](https://github.com/beaesthetic/beaesthetic-backend/issues/171)) ([d19f048](https://github.com/beaesthetic/beaesthetic-backend/commit/d19f0486c90b33a43f18f51ea9ecb9ce505ac0a9))

## [0.4.0](https://github.com/beaesthetic/beaesthetic-backend/compare/identity-service-v0.3.1...identity-service-v0.4.0) (2026-11-12)


### Features

* **identity:** integrate shared core/auth (SBR-86) ([#113](https://github.com/beaesthetic/beaesthetic-backend/issues/113)) ([08feb23](https://github.com/beaesthetic/beaesthetic-backend/commit/08feb23b6779ed9c0ad3d7710686951e8d7d9626))


### Bug Fixes

* force patch release for all services ([#169](https://github.com/beaesthetic/beaesthetic-backend/issues/169)) ([713b71c](https://github.com/beaesthetic/beaesthetic-backend/commit/713b71c674e66a3569e43f028d3508b5cb94163f))

## [0.3.1](https://github.com/beaesthetic/beaesthetic-backend/compare/identity-service-v0.3.0...identity-service-v0.3.1) (2026-10-16)


### Bug Fixes

* **identity:** bootstrap Centro Beaesthetic owner ([cb6f4b6](https://github.com/beaesthetic/beaesthetic-backend/commit/cb6f4b6b1fd78a1b058b5f7bb23e19a77f246c93))
* **identity:** delete memberships instead of deactivating ([a885a58](https://github.com/beaesthetic/beaesthetic-backend/commit/a885a58fc18f55da5166593c66713788c8534bfa))

## [0.3.0](https://github.com/beaesthetic/beaesthetic-backend/compare/identity-service-v0.2.0...identity-service-v0.3.0) (2026-10-10)


### Features

* **identity:** add membership management APIs ([#108](https://github.com/beaesthetic/beaesthetic-backend/issues/108)) ([b50a18f](https://github.com/beaesthetic/beaesthetic-backend/commit/b50a18f4b0bb2ad6e22ba947ae157807d3eb4203))
