# Changelog

## [2.11.0](https://github.com/beaesthetic/beaesthetic-backend/compare/notification-service-v2.10.7...notification-service-v2.11.0) (2026-12-13)


### Features

* **notification:** export OpenTelemetry metrics like the other services ([#274](https://github.com/beaesthetic/beaesthetic-backend/issues/274)) ([85d3023](https://github.com/beaesthetic/beaesthetic-backend/commit/85d3023de414eda723883da6f28ce668a9844055))

## [2.10.7](https://github.com/beaesthetic/beaesthetic-backend/compare/notification-service-v2.10.6...notification-service-v2.10.7) (2026-12-11)


### Bug Fixes

* **notification:** update golang docker tag to v1.27.5 ([#261](https://github.com/beaesthetic/beaesthetic-backend/issues/261)) ([7816f3e](https://github.com/beaesthetic/beaesthetic-backend/commit/7816f3eff89f7dd2eb48e0ffcb5837a0269b8343))
* **notification:** update module github.com/petretiandrea/outbox-go/pkg/outbox to v1.10.3 ([#264](https://github.com/beaesthetic/beaesthetic-backend/issues/264)) ([534a62e](https://github.com/beaesthetic/beaesthetic-backend/commit/534a62ecc6902be3c3c07382b115b66f5f08587f))
* **notification:** update petretiandrea/outbox-forwarder docker tag to v1.10.3 ([#265](https://github.com/beaesthetic/beaesthetic-backend/issues/265)) ([c736a82](https://github.com/beaesthetic/beaesthetic-backend/commit/c736a82d522bd0d0ce1d06ef46230005777e9eb4))

## [2.10.6](https://github.com/beaesthetic/beaesthetic-backend/compare/notification-service-v2.10.5...notification-service-v2.10.6) (2026-12-08)


### Bug Fixes

* **notification:** update notification dependencies ([#252](https://github.com/beaesthetic/beaesthetic-backend/issues/252)) ([55d7cf6](https://github.com/beaesthetic/beaesthetic-backend/commit/55d7cf6ceddd12b44fd75482d27a494d5b2cf13b))
* **notification:** update petretiandrea/outbox-forwarder docker tag to v1.9.14 ([#249](https://github.com/beaesthetic/beaesthetic-backend/issues/249)) ([93d221d](https://github.com/beaesthetic/beaesthetic-backend/commit/93d221d8aa6b02406c123adf4066885e5b8cf585))

## [2.10.5](https://github.com/beaesthetic/beaesthetic-backend/compare/notification-service-v2.10.4...notification-service-v2.10.5) (2026-12-03)


### Bug Fixes

* **deps:** bump vulnerable golang.org/x and klauspost/compress ([#231](https://github.com/beaesthetic/beaesthetic-backend/issues/231)) ([251133c](https://github.com/beaesthetic/beaesthetic-backend/commit/251133c87d1643c67133ed97b0b874bda8848e72))
* **notification:** update module github.com/petretiandrea/outbox-go/pkg/outbox to v1.9.7 ([#237](https://github.com/beaesthetic/beaesthetic-backend/issues/237)) ([cbe315e](https://github.com/beaesthetic/beaesthetic-backend/commit/cbe315e28be439e2197112fc69f4bea4a57a2656))
* **notification:** update petretiandrea/outbox-forwarder docker tag to v1.9.7 ([#238](https://github.com/beaesthetic/beaesthetic-backend/issues/238)) ([6b7d9a1](https://github.com/beaesthetic/beaesthetic-backend/commit/6b7d9a1f4ddf445fe4b3fa92bef0a4cba4b39576))
* **security:** set pod level securityContext ([#233](https://github.com/beaesthetic/beaesthetic-backend/issues/233)) ([83056b2](https://github.com/beaesthetic/beaesthetic-backend/commit/83056b2d0415f89bcf8071a77227f9fe97fa9d2b))

## [2.10.4](https://github.com/beaesthetic/beaesthetic-backend/compare/notification-service-v2.10.3...notification-service-v2.10.4) (2026-12-03)


### Bug Fixes

* **notification:** update module github.com/petretiandrea/outbox-go/pkg/outbox to v1.9.3 ([#220](https://github.com/beaesthetic/beaesthetic-backend/issues/220)) ([aaafcb7](https://github.com/beaesthetic/beaesthetic-backend/commit/aaafcb76f1a3e35ddfc7c6b23baa2349971a1af0))
* **notification:** update notification dependencies ([#229](https://github.com/beaesthetic/beaesthetic-backend/issues/229)) ([5b80fe7](https://github.com/beaesthetic/beaesthetic-backend/commit/5b80fe772d999971690e88b2b0c68ccb63bd39a9))
* **notification:** update petretiandrea/outbox-forwarder docker tag to v1.9.3 ([#221](https://github.com/beaesthetic/beaesthetic-backend/issues/221)) ([051d94d](https://github.com/beaesthetic/beaesthetic-backend/commit/051d94d688f6cf89b543c32c1079576d6a13ca54))
* **notification:** update petretiandrea/outbox-forwarder docker tag to v1.9.6 ([#230](https://github.com/beaesthetic/beaesthetic-backend/issues/230)) ([c6a7275](https://github.com/beaesthetic/beaesthetic-backend/commit/c6a7275df2aaeee394ea21c698d11bc9ed9e81af))
* **security:** run containers as non-root with hardened security context ([#232](https://github.com/beaesthetic/beaesthetic-backend/issues/232)) ([230d61c](https://github.com/beaesthetic/beaesthetic-backend/commit/230d61cc5bdb56833fbabecc888d4fefca4cd364))

## [2.10.3](https://github.com/beaesthetic/beaesthetic-backend/compare/notification-service-v2.10.2...notification-service-v2.10.3) (2026-11-28)


### Bug Fixes

* **core-contracts-appointment:** update google.golang.org/genproto/googleapis/api digest to 1e707ab ([#205](https://github.com/beaesthetic/beaesthetic-backend/issues/205)) ([875c43f](https://github.com/beaesthetic/beaesthetic-backend/commit/875c43f70b2b28b5e1c0cedb7765b69ad0baa61e))
* **notification:** update notification dependencies ([#208](https://github.com/beaesthetic/beaesthetic-backend/issues/208)) ([fe8947f](https://github.com/beaesthetic/beaesthetic-backend/commit/fe8947f9254ac801af9b62539522ce588c329f5d))
* **notification:** update petretiandrea/outbox-forwarder docker tag to v1.9.0 ([#211](https://github.com/beaesthetic/beaesthetic-backend/issues/211)) ([6f17981](https://github.com/beaesthetic/beaesthetic-backend/commit/6f1798105fc17a4069878b87b519061812ae01f1))

## [2.10.2](https://github.com/beaesthetic/beaesthetic-backend/compare/notification-service-v2.10.1...notification-service-v2.10.2) (2026-11-15)


### Bug Fixes

* **notification:** update module github.com/knadh/koanf/providers/env to v2 ([#197](https://github.com/beaesthetic/beaesthetic-backend/issues/197)) ([cb358de](https://github.com/beaesthetic/beaesthetic-backend/commit/cb358dea1f22952cfb22d80318b4b3a501182e28))
* **notification:** update notification dependencies ([#191](https://github.com/beaesthetic/beaesthetic-backend/issues/191)) ([55d5316](https://github.com/beaesthetic/beaesthetic-backend/commit/55d531655d9433ed569ebbef32ac89d373ffd84b))
* **notification:** update petretiandrea/outbox-forwarder docker tag to v1.7.1 ([#192](https://github.com/beaesthetic/beaesthetic-backend/issues/192)) ([41be267](https://github.com/beaesthetic/beaesthetic-backend/commit/41be267212ddb346faf98843c3fa767e05c4dede))

## [2.10.1](https://github.com/beaesthetic/beaesthetic-backend/compare/notification-service-v2.10.0...notification-service-v2.10.1) (2026-11-14)


### Bug Fixes

* force patch release for all services ([#178](https://github.com/beaesthetic/beaesthetic-backend/issues/178)) ([70e5a01](https://github.com/beaesthetic/beaesthetic-backend/commit/70e5a016b6aa46cc4005259a854dc686b767d9cf))

## [2.10.0](https://github.com/beaesthetic/beaesthetic-backend/compare/notification-service-v2.9.3...notification-service-v2.10.0) (2026-11-13)


### Features

* migrate appointment and notification customer clients ([#173](https://github.com/beaesthetic/beaesthetic-backend/issues/173)) ([6f7eb8e](https://github.com/beaesthetic/beaesthetic-backend/commit/6f7eb8e6878e6d906aa10b7c49413b398ad91ce0))

## [2.9.3](https://github.com/beaesthetic/beaesthetic-backend/compare/notification-service-v2.9.2...notification-service-v2.9.3) (2026-11-12)


### Bug Fixes

* bump Go to 1.27.4 ([#171](https://github.com/beaesthetic/beaesthetic-backend/issues/171)) ([d19f048](https://github.com/beaesthetic/beaesthetic-backend/commit/d19f0486c90b33a43f18f51ea9ecb9ce505ac0a9))

## [2.9.2](https://github.com/beaesthetic/beaesthetic-backend/compare/notification-service-v2.9.1...notification-service-v2.9.2) (2026-11-12)


### Bug Fixes

* force patch release for all services ([#169](https://github.com/beaesthetic/beaesthetic-backend/issues/169)) ([713b71c](https://github.com/beaesthetic/beaesthetic-backend/commit/713b71c674e66a3569e43f028d3508b5cb94163f))

## [2.9.1](https://github.com/beaesthetic/beaesthetic-backend/compare/notification-service-v2.9.0...notification-service-v2.9.1) (2026-08-14)


### Bug Fixes

* typo ([02f294b](https://github.com/beaesthetic/beaesthetic-backend/commit/02f294bd89ec8cb1c599e7d80364cde8abbc1512))

## [2.9.0](https://github.com/beaesthetic/beaesthetic-backend/compare/notification-service-v2.8.0...notification-service-v2.9.0) (2026-07-23)


### Features

* implement runtime process management with new runner and adapters ([23c7861](https://github.com/beaesthetic/beaesthetic-backend/commit/23c7861f94a53062770f5211431425369a5eceeb))

## [2.8.0](https://github.com/beaesthetic/beaesthetic-backend/compare/notification-service-v2.7.0...notification-service-v2.8.0) (2026-07-22)


### Features

* implement SQL queries and repository methods for customer notifications ([f923935](https://github.com/beaesthetic/beaesthetic-backend/commit/f92393525729a9c7f0312c1ab711ed14ef9e2087))
* refactor customer notification repository to use context-aware database and outbox publisher ([0a1ae51](https://github.com/beaesthetic/beaesthetic-backend/commit/0a1ae519b7067ecba25187899b9f199a362b0606))

## [2.7.0](https://github.com/beaesthetic/beaesthetic-backend/compare/notification-service-v2.6.0...notification-service-v2.7.0) (2026-07-18)


### Features

* implement outbox pattern for customer notifications with correlation key ([20c9933](https://github.com/beaesthetic/beaesthetic-backend/commit/20c9933a58b62de9d2b18c7a740bf306be250f3e))

## [2.6.0](https://github.com/beaesthetic/beaesthetic-backend/compare/notification-service-v2.5.0...notification-service-v2.6.0) (2026-07-18)


### Features

* remove legacy notification domain and related infrastructure ([ef4086a](https://github.com/beaesthetic/beaesthetic-backend/commit/ef4086a2fe1ba1d9c62e88acb6f8fe40e79a1cca))

## [2.5.0](https://github.com/beaesthetic/beaesthetic-backend/compare/notification-service-v2.4.0...notification-service-v2.5.0) (2026-07-18)


### Features

* implement customer notification service with SMS support ([5a7d9b2](https://github.com/beaesthetic/beaesthetic-backend/commit/5a7d9b20ae9e72804889ca1de4c3b94434ce4e3c))
* implement protobuf-based customer notification system with AMQP integration ([d37a1b0](https://github.com/beaesthetic/beaesthetic-backend/commit/d37a1b07838113ae3979b2dffa79a135577a835c))
* notification revamp ([#86](https://github.com/beaesthetic/beaesthetic-backend/issues/86)) ([c9249a6](https://github.com/beaesthetic/beaesthetic-backend/commit/c9249a62602357eb0cd7edfce3f662f3b2070ce7))
* update release notification workflow and helm values for notification service ([7f612c9](https://github.com/beaesthetic/beaesthetic-backend/commit/7f612c93c74082be2b6d29617f6a62f65803ac52))
* update release notification workflow, enhance ApplicationSet for notification service, and set image tag in Helm values ([b949d50](https://github.com/beaesthetic/beaesthetic-backend/commit/b949d50fe0934854921fca0d17abf970f19ee34d))

## [2.4.0](https://github.com/beaesthetic/beaesthetic-backend/compare/notification-service-v2.3.0...notification-service-v2.4.0) (2026-07-09)


### Features

* enhance notification error handling and add unit test for SMS gateway notification ([ef28dd7](https://github.com/beaesthetic/beaesthetic-backend/commit/ef28dd74c9610ad6035437d587e2fb3fc2c182d9))
* refactor database name generation in helm templates for appointment, notification, and scheduler ([e952752](https://github.com/beaesthetic/beaesthetic-backend/commit/e952752b1f73d4d60522e57e2da64ac82197b2b1))
* set default environment for rabbitmqVhost in helm templates ([277c8ce](https://github.com/beaesthetic/beaesthetic-backend/commit/277c8cee2e68524a2abf6eaae1f6b6b49e485a76))
* update external secret configuration for SMS gateway API key ([58573c2](https://github.com/beaesthetic/beaesthetic-backend/commit/58573c2e4df377c68fe7385491112078248301f7))

## [2.3.0](https://github.com/beaesthetic/beaesthetic-backend/compare/notification-service-v2.2.0...notification-service-v2.3.0) (2026-07-07)


### Features

* add Helm templates and configuration for appointment, notification, and scheduler services ([121f6d2](https://github.com/beaesthetic/beaesthetic-backend/commit/121f6d2b8faa7e97cf10caa92570710213003b1b))
* add Helm values files for appointment, customer, notification, and scheduler services ([611f314](https://github.com/beaesthetic/beaesthetic-backend/commit/611f31424ffe45ac75de9028cf1da9450fb54958))
* add RabbitMQ vhost helpers and update configurations for appointment, notification, and scheduler services ([a2d8f6d](https://github.com/beaesthetic/beaesthetic-backend/commit/a2d8f6d7442c45be20315491438106fe0b846acb))
* add renderEnvConfig helper for appointment, notification, and scheduler services ([cb048a7](https://github.com/beaesthetic/beaesthetic-backend/commit/cb048a75e659c8b7c116075ae10b096057339e36))
* refactor Helm templates to use common labels and environment configurations for appointment, notification, and scheduler services ([5f8d8ab](https://github.com/beaesthetic/beaesthetic-backend/commit/5f8d8abff7de64687ac30c653ccf31839bd2efe6))
* update database name formatting and add common labels for appointment, notification, and scheduler services ([1b1646e](https://github.com/beaesthetic/beaesthetic-backend/commit/1b1646e431d23b2e58f6b683cc95cb9288374a2b))


### Bug Fixes

* ensure file source is imported for database migrations ([0f8a9a8](https://github.com/beaesthetic/beaesthetic-backend/commit/0f8a9a8abc74a169726515e8c1c0babb57f6f6a4))
* update build command to include all cmd subdirectories ([178542c](https://github.com/beaesthetic/beaesthetic-backend/commit/178542c6a5b7ee61c0857c4bf82df7ad17f8b4af))

## [2.2.0](https://github.com/beaesthetic/beaesthetic-backend/compare/notification-service-v2.1.2...notification-service-v2.2.0) (2026-07-04)


### Features

* add health check endpoint and SMS webhook handling ([2a11f5e](https://github.com/beaesthetic/beaesthetic-backend/commit/2a11f5e2cea086ff73919abfd47b5172117c94fc))
* add OpenAPI specifications for notification and SMS webhook APIs ([ae279cf](https://github.com/beaesthetic/beaesthetic-backend/commit/ae279cf4f37fa74c602bbfeddec67a06157694fb))
* implement dependency injection for notification service and HTTP server ([2a11f5e](https://github.com/beaesthetic/beaesthetic-backend/commit/2a11f5e2cea086ff73919abfd47b5172117c94fc))
* refactor HTTP server initialization to use net/http package ([6fb425e](https://github.com/beaesthetic/beaesthetic-backend/commit/6fb425ea7db4442501cb3d8a1968568acd10ab6f))


### Code Refactoring

* restructure notification service and remove deprecated container code ([2a11f5e](https://github.com/beaesthetic/beaesthetic-backend/commit/2a11f5e2cea086ff73919abfd47b5172117c94fc))

## [2.1.2](https://github.com/beaesthetic/beaesthetic-backend/compare/notification-service-v2.1.1...notification-service-v2.1.2) (2026-07-02)


### Code Refactoring

* remove backfill command and related dependencies ([4fd7001](https://github.com/beaesthetic/beaesthetic-backend/commit/4fd70019fa44ded62c7177e7bb3fed16ef19e12c))

## [2.1.1](https://github.com/beaesthetic/beaesthetic-backend/compare/notification-service-v2.1.0...notification-service-v2.1.1) (2026-07-02)


### Bug Fixes

* enable schema initialization in outbox configuration ([1509358](https://github.com/beaesthetic/beaesthetic-backend/commit/15093587fd765c5d36e01fe0cf6be66845881e46))
* update NewNotification to require only id and content, allow empty title ([c6e4347](https://github.com/beaesthetic/beaesthetic-backend/commit/c6e43471c223f154a11200576b2874e6f24a9453))

## [2.1.0](https://github.com/beaesthetic/beaesthetic-backend/compare/notification-service-v2.0.0...notification-service-v2.1.0) (2026-07-02)


### Features

* refactor notification service and integrate outbox pattern with RabbitMQ ([eef38cd](https://github.com/beaesthetic/beaesthetic-backend/commit/eef38cd5d3aadc116c1fee2360583e62d4a84dc2))

## [2.0.0](https://github.com/beaesthetic/beaesthetic-backend/compare/notification-service-v1.1.2...notification-service-v2.0.0) (2026-07-02)


### ⚠ BREAKING CHANGES

* **notification:** migrate notification service to Go

### Features

* **notification:** migrate notification service to Go ([d7b2387](https://github.com/beaesthetic/beaesthetic-backend/commit/d7b238786623c1bdc05f85706e442a7fa414e0eb))

## [1.1.2](https://github.com/beaesthetic/beaesthetic-backend/compare/notification-service-v1.1.1...notification-service-v1.1.2) (2025-12-16)


### Bug Fixes

* docker image base ([860a009](https://github.com/beaesthetic/beaesthetic-backend/commit/860a0090b2f1fc20fb07626cef234a8e217beff6))

## [1.1.1](https://github.com/beaesthetic/beaesthetic-backend/compare/notification-service-v1.1.0...notification-service-v1.1.1) (2025-12-15)


### Bug Fixes

* **deps:** update notification service ([#36](https://github.com/beaesthetic/beaesthetic-backend/issues/36)) ([149fc6b](https://github.com/beaesthetic/beaesthetic-backend/commit/149fc6b69d501aa0033d231c1b791ce99e48f95c))
* gradle improve customers ([77da985](https://github.com/beaesthetic/beaesthetic-backend/commit/77da9850a6e3556d33374f89c9de272fad3007b1))
* gradle improve notification ([9590245](https://github.com/beaesthetic/beaesthetic-backend/commit/9590245481640e445b0f714740e485a39927637c))
