# Changelog

## [1.16.0](https://github.com/beaesthetic/beaesthetic-backend/compare/customer-service-v1.15.11...customer-service-v1.16.0) (2026-12-11)


### Features

* **telemetry:** OpenTelemetry instrumentation for appointment, customer and identity ([#267](https://github.com/beaesthetic/beaesthetic-backend/issues/267)) ([e85fcec](https://github.com/beaesthetic/beaesthetic-backend/commit/e85fcec661b8425556cd087463be2cfeab957a30))


### Code Refactoring

* **lifecycle:** the DI container releases its own resources, telemetry stops last ([#269](https://github.com/beaesthetic/beaesthetic-backend/issues/269)) ([c73f071](https://github.com/beaesthetic/beaesthetic-backend/commit/c73f0710faa876db33dbb00d123fccbc9e1c1417))

## [1.15.11](https://github.com/beaesthetic/beaesthetic-backend/compare/customer-service-v1.15.10...customer-service-v1.15.11) (2026-12-11)


### Bug Fixes

* **customer:** update golang docker tag to v1.27.5 ([#258](https://github.com/beaesthetic/beaesthetic-backend/issues/258)) ([4cf3e21](https://github.com/beaesthetic/beaesthetic-backend/commit/4cf3e21570d9672d466d062d4929a1918e2bab0f))

## [1.15.10](https://github.com/beaesthetic/beaesthetic-backend/compare/customer-service-v1.15.9...customer-service-v1.15.10) (2026-12-08)


### Bug Fixes

* **customer:** update module github.com/oapi-codegen/runtime to v1.10.0 ([#251](https://github.com/beaesthetic/beaesthetic-backend/issues/251)) ([fd735cf](https://github.com/beaesthetic/beaesthetic-backend/commit/fd735cf362d27dfa4add264b672cf12406de877e))

## [1.15.9](https://github.com/beaesthetic/beaesthetic-backend/compare/customer-service-v1.15.8...customer-service-v1.15.9) (2026-12-03)


### Bug Fixes

* **deps:** bump vulnerable golang.org/x and klauspost/compress ([#231](https://github.com/beaesthetic/beaesthetic-backend/issues/231)) ([251133c](https://github.com/beaesthetic/beaesthetic-backend/commit/251133c87d1643c67133ed97b0b874bda8848e72))
* **security:** set pod level securityContext ([#233](https://github.com/beaesthetic/beaesthetic-backend/issues/233)) ([83056b2](https://github.com/beaesthetic/beaesthetic-backend/commit/83056b2d0415f89bcf8071a77227f9fe97fa9d2b))

## [1.15.8](https://github.com/beaesthetic/beaesthetic-backend/compare/customer-service-v1.15.7...customer-service-v1.15.8) (2026-12-03)


### Bug Fixes

* **security:** run containers as non-root with hardened security context ([#232](https://github.com/beaesthetic/beaesthetic-backend/issues/232)) ([230d61c](https://github.com/beaesthetic/beaesthetic-backend/commit/230d61cc5bdb56833fbabecc888d4fefca4cd364))

## [1.15.7](https://github.com/beaesthetic/beaesthetic-backend/compare/customer-service-v1.15.6...customer-service-v1.15.7) (2026-11-28)


### Bug Fixes

* **core-contracts-appointment:** update google.golang.org/genproto/googleapis/api digest to 1e707ab ([#205](https://github.com/beaesthetic/beaesthetic-backend/issues/205)) ([875c43f](https://github.com/beaesthetic/beaesthetic-backend/commit/875c43f70b2b28b5e1c0cedb7765b69ad0baa61e))
* **customer:** update customer dependencies ([#207](https://github.com/beaesthetic/beaesthetic-backend/issues/207)) ([a86828c](https://github.com/beaesthetic/beaesthetic-backend/commit/a86828c2a3b38165de66e8ce21108b205f7cbd5b))

## [1.15.6](https://github.com/beaesthetic/beaesthetic-backend/compare/customer-service-v1.15.5...customer-service-v1.15.6) (2026-11-15)


### Bug Fixes

* align service token issuers ([0fdfd09](https://github.com/beaesthetic/beaesthetic-backend/commit/0fdfd096f7688cadba03ced6e054e65c5e5794b5))
* **customer:** update module github.com/knadh/koanf/providers/env to v2 ([#195](https://github.com/beaesthetic/beaesthetic-backend/issues/195)) ([2a33d85](https://github.com/beaesthetic/beaesthetic-backend/commit/2a33d85ff6b7f4d09e4ea8bd6611266865d1ad4f))
* **customer:** update module github.com/oapi-codegen/runtime to v1.9.0 ([#189](https://github.com/beaesthetic/beaesthetic-backend/issues/189)) ([12e2258](https://github.com/beaesthetic/beaesthetic-backend/commit/12e2258fc9f8113a19a1a990b1e6f3d12348868f))
* read direct redis secret value ([359ccca](https://github.com/beaesthetic/beaesthetic-backend/commit/359cccacd37542e2dce3643a5a03840997c39929))
* remove obsolete identity secret references ([165893a](https://github.com/beaesthetic/beaesthetic-backend/commit/165893aff52502f519c0aff643e1dd32de0aa6ce))
* use complete identity public key ([043600e](https://github.com/beaesthetic/beaesthetic-backend/commit/043600eca913e46315edab94ea3c8fa0653de583))

## [1.15.5](https://github.com/beaesthetic/beaesthetic-backend/compare/customer-service-v1.15.4...customer-service-v1.15.5) (2026-11-14)


### Bug Fixes

* **auth:** discover Identity public keys at startup ([#180](https://github.com/beaesthetic/beaesthetic-backend/issues/180)) ([2147d8b](https://github.com/beaesthetic/beaesthetic-backend/commit/2147d8b8d8621a8f4731a07a95b4ae50a3d45f63))

## [1.15.4](https://github.com/beaesthetic/beaesthetic-backend/compare/customer-service-v1.15.3...customer-service-v1.15.4) (2026-11-14)


### Bug Fixes

* force patch release for all services ([#178](https://github.com/beaesthetic/beaesthetic-backend/issues/178)) ([70e5a01](https://github.com/beaesthetic/beaesthetic-backend/commit/70e5a016b6aa46cc4005259a854dc686b767d9cf))

## [1.15.3](https://github.com/beaesthetic/beaesthetic-backend/compare/customer-service-v1.15.2...customer-service-v1.15.3) (2026-11-14)


### Bug Fixes

* **customer:** register internal customer lookup ([#175](https://github.com/beaesthetic/beaesthetic-backend/issues/175)) ([6f3b54d](https://github.com/beaesthetic/beaesthetic-backend/commit/6f3b54d91e8c14069b218e2cb983cee6b501739c))

## [1.15.2](https://github.com/beaesthetic/beaesthetic-backend/compare/customer-service-v1.15.1...customer-service-v1.15.2) (2026-11-12)


### Bug Fixes

* bump Go to 1.27.4 ([#171](https://github.com/beaesthetic/beaesthetic-backend/issues/171)) ([d19f048](https://github.com/beaesthetic/beaesthetic-backend/commit/d19f0486c90b33a43f18f51ea9ecb9ce505ac0a9))

## [1.15.1](https://github.com/beaesthetic/beaesthetic-backend/compare/customer-service-v1.15.0...customer-service-v1.15.1) (2026-11-12)


### Bug Fixes

* force patch release for all services ([#169](https://github.com/beaesthetic/beaesthetic-backend/issues/169)) ([713b71c](https://github.com/beaesthetic/beaesthetic-backend/commit/713b71c674e66a3569e43f028d3508b5cb94163f))

## [1.15.0](https://github.com/beaesthetic/beaesthetic-backend/compare/customer-service-v1.14.0...customer-service-v1.15.0) (2026-07-22)


### Features

* add wallet operations and credit lots migration scripts ([6f0d785](https://github.com/beaesthetic/beaesthetic-backend/commit/6f0d7852de00b8c3756c65cf057cea6155b05d36))

## [1.14.0](https://github.com/beaesthetic/beaesthetic-backend/compare/customer-service-v1.13.0...customer-service-v1.14.0) (2026-07-22)


### Features

* add PostgreSQL queries and models for customers, fidelity cards, and wallets ([2457883](https://github.com/beaesthetic/beaesthetic-backend/commit/2457883a40d60bd3cd775baae793a38c1623f781))

## [1.13.0](https://github.com/beaesthetic/beaesthetic-backend/compare/customer-service-v1.12.0...customer-service-v1.13.0) (2026-07-11)


### Features

* add discriminator type to wallet events and implement related tests ([2164093](https://github.com/beaesthetic/beaesthetic-backend/commit/2164093696c16a17f2a7a86c1fadd89b7a76aebd))
* add redis URI to external secrets and update values.yaml for secret reference ([3f3cc58](https://github.com/beaesthetic/beaesthetic-backend/commit/3f3cc5823a25da04e889aa7f13a1a416d2a77f80))
* normalize trailing slash handling and add route aliases for fidelity and wallet APIs ([59ee46d](https://github.com/beaesthetic/beaesthetic-backend/commit/59ee46d07c6ca67e390ab21ee3a5f5d345f1e479))
* update email field type to string in customer models and adjust related tests ([888646f](https://github.com/beaesthetic/beaesthetic-backend/commit/888646f1e9472fefd0cdaab363c9d2c91e579fd0))


### Bug Fixes

* update fidelity card API endpoints to remove trailing slashes ([1eee7b5](https://github.com/beaesthetic/beaesthetic-backend/commit/1eee7b55c2295dc5e7d5e506a723bb940bfe61c7))

## [1.12.0](https://github.com/beaesthetic/beaesthetic-backend/compare/customer-service-v1.11.0...customer-service-v1.12.0) (2026-07-09)


### Features

* add backfill command for MongoDB data to PostgreSQL and update config for MongoDB settings ([bfad929](https://github.com/beaesthetic/beaesthetic-backend/commit/bfad92972d5c639374be24828a9ec0c00cc71aa6))
* integrate Redis caching for customer data and update related configurations ([ceec999](https://github.com/beaesthetic/beaesthetic-backend/commit/ceec9999dbb77709f430b646d1c2e15affb926b4))

## [1.11.0](https://github.com/beaesthetic/beaesthetic-backend/compare/customer-service-v1.10.1...customer-service-v1.11.0) (2026-07-07)


### Features

* add Helm values files for appointment, customer, notification, and scheduler services ([611f314](https://github.com/beaesthetic/beaesthetic-backend/commit/611f31424ffe45ac75de9028cf1da9450fb54958))
* update MongoDB database name to remove environment suffix in values-dev.yaml ([1c3106f](https://github.com/beaesthetic/beaesthetic-backend/commit/1c3106f4303cfe7ec89e52c353d809c6dd4ed896))

## [1.10.1](https://github.com/beaesthetic/beaesthetic-backend/compare/customer-service-v1.10.0...customer-service-v1.10.1) (2025-12-15)


### Bug Fixes

* gradle improve customers ([77da985](https://github.com/beaesthetic/beaesthetic-backend/commit/77da9850a6e3556d33374f89c9de272fad3007b1))
* gradle improve customers ([8ffe7f2](https://github.com/beaesthetic/beaesthetic-backend/commit/8ffe7f2b4ec02fc2eeb84585f93083750291b098))
