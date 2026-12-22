# Changes

## [1.4.4](https://github.com/zerok/webmentiond/compare/v1.4.3...v1.4.4) (2026-12-22)


### 🏗️ Build System

* **deps:** bump googleapis/release-please-action from 5.0.0 to 5.0.3 ([#370](https://github.com/zerok/webmentiond/issues/370)) ([5c02bce](https://github.com/zerok/webmentiond/commit/5c02bce855739d5d2b0d937b87a965decb52f442))

## [1.4.3](https://github.com/zerok/webmentiond/compare/v1.4.2...v1.4.3) (2026-12-11)


### 🐛 Bug Fixes

* **security:** reject mentions from private addresses by default. See [GHSA-qc79-25h3-278f](https://github.com/zerok/webmentiond/security/advisories/GHSA-qc79-25h3-278f) for details ([5592dd0](https://github.com/zerok/webmentiond/commit/5592dd0d6ac4d3a25b8564f2cf81be9ab37a42af))

## [1.4.2](https://github.com/zerok/webmentiond/compare/v1.4.1...v1.4.2) (2026-12-10)


### 🐛 Bug Fixes

* use embedded migrations in Docker ([#364](https://github.com/zerok/webmentiond/issues/364)) ([514551e](https://github.com/zerok/webmentiond/commit/514551e0de5ab138a0c488aebcbe0e92d87879ff))

## [1.4.1](https://github.com/zerok/webmentiond/compare/v1.4.0...v1.4.1) (2026-12-10)


### 🐛 Bug Fixes

* make webmentiond binary executable in image ([#362](https://github.com/zerok/webmentiond/issues/362)) ([e6dd2e1](https://github.com/zerok/webmentiond/commit/e6dd2e178df57abda0d8086dfbd7780eb1987016))

## [1.4.0](https://github.com/zerok/webmentiond/compare/v1.3.1-rc3...v1.4.0) (2026-12-10)


### 🎉 Features

* expose webmentiond_build_info metric ([#358](https://github.com/zerok/webmentiond/issues/358)) ([9918d13](https://github.com/zerok/webmentiond/commit/9918d13100b3a3c6e332392264388eb99d4a15dc))


### 🏗️ Build System

* **deps-dev:** bump axios from 1.15.0 to 1.18.0 in /frontend ([#316](https://github.com/zerok/webmentiond/issues/316)) ([1d4f95d](https://github.com/zerok/webmentiond/commit/1d4f95d03ec971f4104c22c218e668d2eceef557))
* **deps-dev:** bump axios from 1.8.2 to 1.15.0 in /frontend ([#278](https://github.com/zerok/webmentiond/issues/278)) ([6457f3c](https://github.com/zerok/webmentiond/commit/6457f3cd6ad3a8df58b0299cf7539378b4ab52fb))
* **deps-dev:** bump webpack from 5.94.0 to 5.104.1 in /frontend ([#256](https://github.com/zerok/webmentiond/issues/256)) ([73be3ba](https://github.com/zerok/webmentiond/commit/73be3ba12443a13c184ac25b127c63e61050c8d2))
* **deps:** bump @babel/plugin-transform-modules-systemjs from 7.16.7 to 7.29.7 in /frontend ([#292](https://github.com/zerok/webmentiond/issues/292)) ([f7cf14d](https://github.com/zerok/webmentiond/commit/f7cf14d7558864064472fbe3c1c08f8bff57894f))
* **deps:** bump @protobufjs/utf8 from 1.1.0 to 1.1.1 in /frontend ([#294](https://github.com/zerok/webmentiond/issues/294)) ([067cea8](https://github.com/zerok/webmentiond/commit/067cea832b69d4f656cd8b01c7b18f413452e3d4))
* **deps:** bump actions/checkout from 6.0.0 to 6.0.1 ([#243](https://github.com/zerok/webmentiond/issues/243)) ([fa7389b](https://github.com/zerok/webmentiond/commit/fa7389b7cea99b4ffd0d6a551cc5b1fe80c8daad))
* **deps:** bump actions/checkout from 6.0.1 to 6.0.2 ([#252](https://github.com/zerok/webmentiond/issues/252)) ([6f0a830](https://github.com/zerok/webmentiond/commit/6f0a830bdeadc750b4e16bff120cd51fc6598396))
* **deps:** bump actions/checkout from 6.0.2 to 7.0.0 ([#310](https://github.com/zerok/webmentiond/issues/310)) ([2778aa7](https://github.com/zerok/webmentiond/commit/2778aa7c0130af21fa994ecf2fdb6a8139019c6f))
* **deps:** bump actions/checkout from 7.0.0 to 7.0.1 ([#321](https://github.com/zerok/webmentiond/issues/321)) ([ffd3da0](https://github.com/zerok/webmentiond/commit/ffd3da05dd932c4d2bcec5f7f7a24c9d9b0adad0))
* **deps:** bump actions/download-artifact from 6.0.0 to 7.0.0 ([#247](https://github.com/zerok/webmentiond/issues/247)) ([1257278](https://github.com/zerok/webmentiond/commit/1257278fec3e7de110ba1e14a3caad8256e6c117))
* **deps:** bump actions/download-artifact from 7.0.0 to 8.0.0 ([#265](https://github.com/zerok/webmentiond/issues/265)) ([38e1ff4](https://github.com/zerok/webmentiond/commit/38e1ff4d2f9bf3549e1459f1616dc5940cdcd267))
* **deps:** bump actions/upload-artifact from 5.0.0 to 6.0.0 ([#246](https://github.com/zerok/webmentiond/issues/246)) ([2a0324a](https://github.com/zerok/webmentiond/commit/2a0324a64340127e5b8b12e1c389bc7436ad0cce))
* **deps:** bump actions/upload-artifact from 6.0.0 to 7.0.0 ([#266](https://github.com/zerok/webmentiond/issues/266)) ([8c1a47a](https://github.com/zerok/webmentiond/commit/8c1a47ad2954f8169b7e804518a41fd6b9257f2e))
* **deps:** bump actions/upload-artifact from 7.0.0 to 7.0.1 ([#282](https://github.com/zerok/webmentiond/issues/282)) ([af934b8](https://github.com/zerok/webmentiond/commit/af934b828e32d21881d353b6510b703efe5e2cc5))
* **deps:** bump actions/upload-artifact from 7.0.1 to 7.0.2 ([#344](https://github.com/zerok/webmentiond/issues/344)) ([73b610b](https://github.com/zerok/webmentiond/commit/73b610bf3e8f4551b07a819ecc9d60a5d746ee9d))
* **deps:** bump alpine from 3.22 to 3.23 ([#242](https://github.com/zerok/webmentiond/issues/242)) ([56404a5](https://github.com/zerok/webmentiond/commit/56404a5fd720cf94ea1c1c697a324b811c2ab805))
* **deps:** bump alpine from 3.23 to 3.24 ([#306](https://github.com/zerok/webmentiond/issues/306)) ([29e62aa](https://github.com/zerok/webmentiond/commit/29e62aa8d252681afe076685ca6d0b115c3aaca8))
* **deps:** bump alpine from 3.24 to 3.25 ([#360](https://github.com/zerok/webmentiond/issues/360)) ([6c60b7d](https://github.com/zerok/webmentiond/commit/6c60b7dfa22e2ac981a92dde4478bc63cbab00b6))
* **deps:** bump brace-expansion from 1.1.11 to 1.1.16 in /frontend ([#317](https://github.com/zerok/webmentiond/issues/317)) ([cec1b67](https://github.com/zerok/webmentiond/commit/cec1b67886ab686d33f8982e74dc624e2e6b4a6a))
* **deps:** bump dagger/dagger-for-github from 8.2.0 to 8.3.0 ([#260](https://github.com/zerok/webmentiond/issues/260)) ([0972c93](https://github.com/zerok/webmentiond/commit/0972c93fa2eb173f7e52bec7aecbe6eba097ae46))
* **deps:** bump dagger/dagger-for-github from 8.3.0 to 8.4.0 ([#267](https://github.com/zerok/webmentiond/issues/267)) ([11b2009](https://github.com/zerok/webmentiond/commit/11b20093a10b58a1a04627fd0cd15ccf268180db))
* **deps:** bump dagger/dagger-for-github from 8.4.0 to 8.4.1 ([#272](https://github.com/zerok/webmentiond/issues/272)) ([c9a2e6c](https://github.com/zerok/webmentiond/commit/c9a2e6c09d580f3538d2c2d1ff451247055a639e))
* **deps:** bump fast-uri from 3.1.0 to 3.1.4 in /frontend ([#319](https://github.com/zerok/webmentiond/issues/319)) ([a912573](https://github.com/zerok/webmentiond/commit/a912573eafeb94c93cb3e77e0f462b16ace208b0))
* **deps:** bump fast-uri from 3.1.4 to 3.1.5 in /frontend ([#324](https://github.com/zerok/webmentiond/issues/324)) ([b9cbb08](https://github.com/zerok/webmentiond/commit/b9cbb08f11184f491875b9178e7c795055bcbfc0))
* **deps:** bump fast-uri from 3.1.5 to 3.1.7 in /frontend ([#334](https://github.com/zerok/webmentiond/issues/334)) ([cf2a7bb](https://github.com/zerok/webmentiond/commit/cf2a7bbadae79d1bcdc31dd630174fe2e521723d))
* **deps:** bump follow-redirects from 1.15.9 to 1.16.0 in /frontend ([#284](https://github.com/zerok/webmentiond/issues/284)) ([03dee1a](https://github.com/zerok/webmentiond/commit/03dee1a09de8f7bfebb9a707c39e488a0accf9d1))
* **deps:** bump github.com/go-chi/chi/v5 from 5.2.3 to 5.2.4 ([#250](https://github.com/zerok/webmentiond/issues/250)) ([46afcb9](https://github.com/zerok/webmentiond/commit/46afcb94d737402616b25ff9cf05ad33237964a6))
* **deps:** bump github.com/go-chi/chi/v5 from 5.2.4 to 5.2.5 ([#257](https://github.com/zerok/webmentiond/issues/257)) ([b34ecea](https://github.com/zerok/webmentiond/commit/b34ecea3c29006e81cec6f2df95e7b9c10d99b22))
* **deps:** bump github.com/go-chi/chi/v5 from 5.2.5 to 5.3.0 ([#297](https://github.com/zerok/webmentiond/issues/297)) ([d1a996c](https://github.com/zerok/webmentiond/commit/d1a996ca5288ecc0042ce94616be0264919b05e7))
* **deps:** bump github.com/go-chi/chi/v5 from 5.3.0 to 5.3.1 ([#312](https://github.com/zerok/webmentiond/issues/312)) ([1484930](https://github.com/zerok/webmentiond/commit/1484930c1ccfb91c351f93b9bf234df63b7e9328))
* **deps:** bump github.com/go-chi/chi/v5 from 5.3.1 to 5.3.2 ([#331](https://github.com/zerok/webmentiond/issues/331)) ([e553dfb](https://github.com/zerok/webmentiond/commit/e553dfb11af6230da8d172103de9d579f9d678ce))
* **deps:** bump github.com/go-chi/chi/v5 from 5.3.2 to 5.4.0 ([#352](https://github.com/zerok/webmentiond/issues/352)) ([6e9e916](https://github.com/zerok/webmentiond/commit/6e9e9160f6bf6bc68466cc06fef04df6ebbee282))
* **deps:** bump github.com/golang-jwt/jwt/v5 from 5.3.0 to 5.3.1 ([#255](https://github.com/zerok/webmentiond/issues/255)) ([19bd09c](https://github.com/zerok/webmentiond/commit/19bd09c7d718ea679e30d7301d79e1652c4d1d59))
* **deps:** bump github.com/mattn/go-sqlite3 from 1.14.32 to 1.14.33 ([#248](https://github.com/zerok/webmentiond/issues/248)) ([371432c](https://github.com/zerok/webmentiond/commit/371432c8471d8f3db67c6bdf9338448f82219ffd))
* **deps:** bump github.com/mattn/go-sqlite3 from 1.14.33 to 1.14.34 ([#259](https://github.com/zerok/webmentiond/issues/259)) ([b03e557](https://github.com/zerok/webmentiond/commit/b03e5578d543caaeb7047953c79d2c7f8f63984c))
* **deps:** bump github.com/mattn/go-sqlite3 from 1.14.34 to 1.14.37 ([#271](https://github.com/zerok/webmentiond/issues/271)) ([00fd3f8](https://github.com/zerok/webmentiond/commit/00fd3f8f7e167bf6c7a3c8e055068fa17b3bb8d4))
* **deps:** bump github.com/mattn/go-sqlite3 from 1.14.37 to 1.14.42 ([#281](https://github.com/zerok/webmentiond/issues/281)) ([452f174](https://github.com/zerok/webmentiond/commit/452f174e368167b673bc8bd823e0116b4d4b4308))
* **deps:** bump github.com/mattn/go-sqlite3 from 1.14.42 to 1.14.44 ([#289](https://github.com/zerok/webmentiond/issues/289)) ([2985a4c](https://github.com/zerok/webmentiond/commit/2985a4c90e96162fd6988210aa2f3ccc9310fe8b))
* **deps:** bump github.com/mattn/go-sqlite3 from 1.14.44 to 1.14.45 ([#303](https://github.com/zerok/webmentiond/issues/303)) ([ca03d46](https://github.com/zerok/webmentiond/commit/ca03d46cf28e829f87fbb17c7230d283eb68aa03))
* **deps:** bump github.com/mattn/go-sqlite3 from 1.14.45 to 1.14.47 ([#308](https://github.com/zerok/webmentiond/issues/308)) ([4f39555](https://github.com/zerok/webmentiond/commit/4f395559255c2d3f0dc41979862e97d9517ea934))
* **deps:** bump github.com/mattn/go-sqlite3 from 1.14.47 to 1.14.48 ([#313](https://github.com/zerok/webmentiond/issues/313)) ([8e515c1](https://github.com/zerok/webmentiond/commit/8e515c1fae9c51337d7add0a5aa0c25f026f5e56))
* **deps:** bump github.com/mattn/go-sqlite3 from 1.14.48 to 1.14.49 ([#323](https://github.com/zerok/webmentiond/issues/323)) ([23176e8](https://github.com/zerok/webmentiond/commit/23176e821f6a0a4dab375643a53bd0ed853faf7e))
* **deps:** bump github.com/mattn/go-sqlite3 from 1.14.49 to 1.14.50 ([#332](https://github.com/zerok/webmentiond/issues/332)) ([064d95c](https://github.com/zerok/webmentiond/commit/064d95cd470c04b926e22ac607eb93500a0a0292))
* **deps:** bump github.com/prometheus/client_golang from 1.23.2 to 1.24.0 ([#315](https://github.com/zerok/webmentiond/issues/315)) ([64ac7ac](https://github.com/zerok/webmentiond/commit/64ac7ac3146011e9617e015f1b7cfa62d3c8ba8a))
* **deps:** bump github.com/prometheus/client_golang from 1.24.0 to 1.24.1 ([#320](https://github.com/zerok/webmentiond/issues/320)) ([07d729c](https://github.com/zerok/webmentiond/commit/07d729c98d9d81a205eb062fcfbe821d0e707b88))
* **deps:** bump github.com/rs/zerolog from 1.34.0 to 1.35.0 ([#274](https://github.com/zerok/webmentiond/issues/274)) ([7630e79](https://github.com/zerok/webmentiond/commit/7630e79427cbc30b62b9b733026dc5c0b8046e6d))
* **deps:** bump github.com/rs/zerolog from 1.35.0 to 1.35.1 ([#287](https://github.com/zerok/webmentiond/issues/287)) ([c3a9e90](https://github.com/zerok/webmentiond/commit/c3a9e902d7133c2608580e647a63ca3bf994f7fe))
* **deps:** bump github.com/spf13/cobra from 1.10.1 to 1.10.2 ([#241](https://github.com/zerok/webmentiond/issues/241)) ([30a7c96](https://github.com/zerok/webmentiond/commit/30a7c96127338fbd76bb47d99c4b96b3db470978))
* **deps:** bump github.com/stretchr/testify from 1.11.1 to 1.12.1 ([#330](https://github.com/zerok/webmentiond/issues/330)) ([53187e4](https://github.com/zerok/webmentiond/commit/53187e4d1f46967bee574a3afe8a35980d3d0836))
* **deps:** bump github.com/testcontainers/testcontainers-go from 0.40.0 to 0.41.0 ([#268](https://github.com/zerok/webmentiond/issues/268)) ([37458fc](https://github.com/zerok/webmentiond/commit/37458fc1b2edd2cd37f4134d2cc66cbfec032d13))
* **deps:** bump github.com/testcontainers/testcontainers-go from 0.41.0 to 0.42.0 ([#279](https://github.com/zerok/webmentiond/issues/279)) ([6e7aec3](https://github.com/zerok/webmentiond/commit/6e7aec3502617bd349c11d597c5ea2fa7d5f925a))
* **deps:** bump github.com/testcontainers/testcontainers-go from 0.42.0 to 0.43.0 ([#309](https://github.com/zerok/webmentiond/issues/309)) ([ab56b51](https://github.com/zerok/webmentiond/commit/ab56b515f80abbe4e692dff2672f6b3d2aa6e569))
* **deps:** bump github.com/testcontainers/testcontainers-go from 0.43.0 to 0.44.0 ([#325](https://github.com/zerok/webmentiond/issues/325)) ([09683bb](https://github.com/zerok/webmentiond/commit/09683bb1f724248dc5e08ec3df1254d1e82393e0))
* **deps:** bump go.opentelemetry.io/otel/sdk from 1.38.0 to 1.40.0 ([#262](https://github.com/zerok/webmentiond/issues/262)) ([83d6d0c](https://github.com/zerok/webmentiond/commit/83d6d0c1699c11abbcce6851d9b60b5c5874a582))
* **deps:** bump go.opentelemetry.io/otel/sdk from 1.41.0 to 1.43.0 ([#285](https://github.com/zerok/webmentiond/issues/285)) ([98efa1c](https://github.com/zerok/webmentiond/commit/98efa1cd410ebddb2064b7af34a370cad675b7e0))
* **deps:** bump golang from 1.25-alpine to 1.26-alpine ([#261](https://github.com/zerok/webmentiond/issues/261)) ([3e747be](https://github.com/zerok/webmentiond/commit/3e747be907510f1e45ad45814a15924eecec7bd5))
* **deps:** bump golang from 1.26-alpine to 1.27-alpine ([#333](https://github.com/zerok/webmentiond/issues/333)) ([080d8b5](https://github.com/zerok/webmentiond/commit/080d8b52c50db97fea57dddd46fbfaa8e4f252bb))
* **deps:** bump golang.org/x/net from 0.47.0 to 0.49.0 ([#249](https://github.com/zerok/webmentiond/issues/249)) ([5305689](https://github.com/zerok/webmentiond/commit/5305689bac689221929d63997fb11d25f498bebe))
* **deps:** bump golang.org/x/net from 0.49.0 to 0.50.0 ([#258](https://github.com/zerok/webmentiond/issues/258)) ([0df8395](https://github.com/zerok/webmentiond/commit/0df83957969c3502e27baf5d999723fd2661ecc6))
* **deps:** bump golang.org/x/net from 0.50.0 to 0.51.0 ([#264](https://github.com/zerok/webmentiond/issues/264)) ([c3c1c99](https://github.com/zerok/webmentiond/commit/c3c1c9959b3884b2f9dabf3fe117648793d9a99c))
* **deps:** bump golang.org/x/net from 0.51.0 to 0.52.0 ([#269](https://github.com/zerok/webmentiond/issues/269)) ([11e0411](https://github.com/zerok/webmentiond/commit/11e0411989bcca11144ed201468f12909d578165))
* **deps:** bump golang.org/x/net from 0.52.0 to 0.53.0 ([#280](https://github.com/zerok/webmentiond/issues/280)) ([42225af](https://github.com/zerok/webmentiond/commit/42225afa827e67c5874fb9afa2ebe782af1774df))
* **deps:** bump golang.org/x/net from 0.53.0 to 0.54.0 ([#293](https://github.com/zerok/webmentiond/issues/293)) ([717b935](https://github.com/zerok/webmentiond/commit/717b9358c10a2bc59bcd14a9c0f010e0c7fd01dd))
* **deps:** bump golang.org/x/net from 0.54.0 to 0.55.0 ([#298](https://github.com/zerok/webmentiond/issues/298)) ([c2ac74e](https://github.com/zerok/webmentiond/commit/c2ac74e6eb37098e4607e1cb67ecdf37956dfe86))
* **deps:** bump golang.org/x/net from 0.55.0 to 0.56.0 ([#305](https://github.com/zerok/webmentiond/issues/305)) ([7369c77](https://github.com/zerok/webmentiond/commit/7369c77221ddbf82677aa3141266f705be839c57))
* **deps:** bump golang.org/x/net from 0.56.0 to 0.57.0 ([#314](https://github.com/zerok/webmentiond/issues/314)) ([9a4d542](https://github.com/zerok/webmentiond/commit/9a4d542603f2004670e336289010e436717b35b0))
* **deps:** bump golang.org/x/net from 0.57.0 to 0.58.0 ([#327](https://github.com/zerok/webmentiond/issues/327)) ([2ff499d](https://github.com/zerok/webmentiond/commit/2ff499df2aaa838d505b003377de9491da070f70))
* **deps:** bump google.golang.org/grpc from 1.79.1 to 1.79.3 ([#270](https://github.com/zerok/webmentiond/issues/270)) ([85becde](https://github.com/zerok/webmentiond/commit/85becdeb66c9122750e790c7dbb67e09e3a7294f))
* **deps:** bump googleapis/release-please-action from 4.4.0 to 4.4.1 ([#283](https://github.com/zerok/webmentiond/issues/283)) ([de0b8f2](https://github.com/zerok/webmentiond/commit/de0b8f25a812c5917e8ca4d7016aef4ac7b3cfd6))
* **deps:** bump googleapis/release-please-action from 4.4.1 to 5.0.0 ([#288](https://github.com/zerok/webmentiond/issues/288)) ([d5aad8b](https://github.com/zerok/webmentiond/commit/d5aad8b0325d6dd553d9625ac8c4073c120c30e5))
* **deps:** bump js-yaml from 3.14.2 to 3.15.0 in /frontend ([#311](https://github.com/zerok/webmentiond/issues/311)) ([763b830](https://github.com/zerok/webmentiond/commit/763b830bc04c5f014cf5f44e3f63afb4019f5b40))
* **deps:** bump js-yaml from 3.15.0 to 3.15.1 in /frontend ([#326](https://github.com/zerok/webmentiond/issues/326)) ([d365a72](https://github.com/zerok/webmentiond/commit/d365a72a56aa0878e9d8c6184db6523bfbcd8e56))
* **deps:** bump launch-editor from 2.3.0 to 2.14.1 in /frontend ([#302](https://github.com/zerok/webmentiond/issues/302)) ([563437b](https://github.com/zerok/webmentiond/commit/563437b05385a95a462c453f0f2868c1f0e6474a))
* **deps:** bump lodash from 4.17.21 to 4.17.23 in /frontend ([#251](https://github.com/zerok/webmentiond/issues/251)) ([58c648a](https://github.com/zerok/webmentiond/commit/58c648a312b9897b6a3697f233a93f00ca58239b))
* **deps:** bump lodash from 4.17.23 to 4.18.1 in /frontend ([#277](https://github.com/zerok/webmentiond/issues/277)) ([61266f7](https://github.com/zerok/webmentiond/commit/61266f7c3b1d58e5e369d41be51ecba0a5762f62))
* **deps:** bump minimatch from 3.0.4 to 3.1.5 in /frontend ([#263](https://github.com/zerok/webmentiond/issues/263)) ([81b5a3e](https://github.com/zerok/webmentiond/commit/81b5a3eb3871611a2b0127a6451bb0e6b987dbbc))
* **deps:** bump picomatch from 2.3.1 to 2.3.2 in /frontend ([#273](https://github.com/zerok/webmentiond/issues/273)) ([160838b](https://github.com/zerok/webmentiond/commit/160838bb39023708c147b9ed2385b88df8b166ea))
* **deps:** bump postcss from 8.4.31 to 8.5.10 in /frontend ([#286](https://github.com/zerok/webmentiond/issues/286)) ([8f7cd45](https://github.com/zerok/webmentiond/commit/8f7cd45106f60d6b77f44c08fe61a6718b8adda5))
* **deps:** bump postcss from 8.5.10 to 8.5.23 in /frontend ([#322](https://github.com/zerok/webmentiond/issues/322)) ([1468996](https://github.com/zerok/webmentiond/commit/1468996eb261b8602ae57e1b441760e138a3f016))
* **deps:** bump shell-quote from 1.7.3 to 1.10.0 in /frontend ([#318](https://github.com/zerok/webmentiond/issues/318)) ([2427f89](https://github.com/zerok/webmentiond/commit/2427f89aa9c0f962d72c9d99eb7dc154d685579f))


### 🔧 Miscellaneous Chores

* update build dependency images ([#361](https://github.com/zerok/webmentiond/issues/361)) ([9635b6f](https://github.com/zerok/webmentiond/commit/9635b6fca8ea388226d6c0fb59d3a540775539cd))

## [1.3.1-rc3](https://github.com/zerok/webmentiond/compare/v1.3.1-rc2...v1.3.1-rc3) (2025-12-03)


### 🤖 Continuous Integration

* fix used token in release pipeline ([#237](https://github.com/zerok/webmentiond/issues/237)) ([57a8528](https://github.com/zerok/webmentiond/commit/57a8528f54d1da6a21d68b0ba110d48a427204e8))

## [1.3.1-rc2](https://github.com/zerok/webmentiond/compare/v1.3.1-rc1...v1.3.1-rc2) (2025-12-03)


### 🤖 Continuous Integration

* fix upload URL in release pipeline ([#235](https://github.com/zerok/webmentiond/issues/235)) ([5e687b1](https://github.com/zerok/webmentiond/commit/5e687b1d2b4ce978b5a36595d6a29867e1d11992))

## [1.3.1-rc1](https://github.com/zerok/webmentiond/compare/v1.3.0...v1.3.1-rc1) (2025-12-03)


### 🏗️ Build System

* **deps:** bump express from 4.21.0 to 4.22.0 in /frontend ([#229](https://github.com/zerok/webmentiond/issues/229)) ([e1d194f](https://github.com/zerok/webmentiond/commit/e1d194f066fc746cf21adba8dee76843260b88cf))


### 🤖 Continuous Integration

* rewrite CI using dagger modules ([#233](https://github.com/zerok/webmentiond/issues/233)) ([c210fa1](https://github.com/zerok/webmentiond/commit/c210fa10a12603a05ed589ca52f818e8f7b96929))


### 🔧 Miscellaneous Chores

* update Go to 1.25.5 ([#234](https://github.com/zerok/webmentiond/issues/234)) ([8da9374](https://github.com/zerok/webmentiond/commit/8da93744fdd3294c148c091863843a52edce05df))

## [1.3.0](https://github.com/zerok/webmentiond/compare/v1.3.0-rc2...v1.3.0) (2025-12-01)


### 🏗️ Build System

* **deps:** bump github.com/golang-migrate/migrate/v4 from 4.19.0 to 4.19.1 ([#225](https://github.com/zerok/webmentiond/issues/225)) ([7e52e7e](https://github.com/zerok/webmentiond/commit/7e52e7e661fb8dc04478b93dafb1b3734d886355))


### 🔧 Miscellaneous Chores

* update Go and Alpine inside Dagger ([#231](https://github.com/zerok/webmentiond/issues/231)) ([5b339bc](https://github.com/zerok/webmentiond/commit/5b339bc1060fd5e7c114ba189f61d7b01db05504))

## [1.3.0-rc2](https://github.com/zerok/webmentiond/compare/v1.3.0-rc1...v1.3.0-rc2) (2025-12-01)


### 🤖 Continuous Integration

* fix release upload URL ([#227](https://github.com/zerok/webmentiond/issues/227)) ([f34bacb](https://github.com/zerok/webmentiond/commit/f34bacb7bf759a3103f41f58b2eb41494a871969))

## [1.3.0-rc1](https://github.com/zerok/webmentiond/compare/v1.2.0...v1.3.0-rc1) (2025-12-01)


### 🎉 Features

* embed migrations ([#221](https://github.com/zerok/webmentiond/issues/221)) ([c0bcaa0](https://github.com/zerok/webmentiond/commit/c0bcaa060bbbf5c309f319250d4e2ae58da7b294))


### 🏗️ Build System

* **deps:** bump actions/checkout from 5.0.0 to 6.0.0 ([#224](https://github.com/zerok/webmentiond/issues/224)) ([2fe7d68](https://github.com/zerok/webmentiond/commit/2fe7d6878e432cc7747b15fde1ab20955ce66e31))
* **deps:** bump actions/setup-go from 6.0.0 to 6.1.0 ([#223](https://github.com/zerok/webmentiond/issues/223)) ([44e4b15](https://github.com/zerok/webmentiond/commit/44e4b154cf7ad34bfe3062fad6c495187f4e7586))
* **deps:** bump dagger.io/dagger from 0.18.19 to 0.19.2 ([#207](https://github.com/zerok/webmentiond/issues/207)) ([b4b5123](https://github.com/zerok/webmentiond/commit/b4b512361b44c99e28ab1370f4eb2548c40378c5))
* **deps:** bump dagger.io/dagger from 0.19.2 to 0.19.4 ([#212](https://github.com/zerok/webmentiond/issues/212)) ([e09774f](https://github.com/zerok/webmentiond/commit/e09774f908436f7d241c2c32d2a34416b97f0ff0))
* **deps:** bump dagger.io/dagger from 0.19.4 to 0.19.6 ([#214](https://github.com/zerok/webmentiond/issues/214)) ([d5c6343](https://github.com/zerok/webmentiond/commit/d5c6343b9d3e68b379cec4289bb451cf0059bb88))
* **deps:** bump dagger.io/dagger from 0.19.6 to 0.19.7 ([#222](https://github.com/zerok/webmentiond/issues/222)) ([093e58c](https://github.com/zerok/webmentiond/commit/093e58cb2d578e093bc774171a4ba630e4c2f87a))
* **deps:** bump docker/setup-qemu-action from 3.6.0 to 3.7.0 ([#216](https://github.com/zerok/webmentiond/issues/216)) ([52885ee](https://github.com/zerok/webmentiond/commit/52885ee837650b694ad95bce1b9c9b0b5df76eaa))
* **deps:** bump github.com/testcontainers/testcontainers-go from 0.39.0 to 0.40.0 ([#213](https://github.com/zerok/webmentiond/issues/213)) ([8431b52](https://github.com/zerok/webmentiond/commit/8431b520972312c4b86906f290b8f4755d345c7e))
* **deps:** bump golang.org/x/crypto from 0.44.0 to 0.45.0 ([#219](https://github.com/zerok/webmentiond/issues/219)) ([72d41a2](https://github.com/zerok/webmentiond/commit/72d41a2a394b820410571fb84c10589519390717))
* **deps:** bump golang.org/x/net from 0.44.0 to 0.46.0 ([#208](https://github.com/zerok/webmentiond/issues/208)) ([f8c5b4d](https://github.com/zerok/webmentiond/commit/f8c5b4dceae2869be25c3d5f6cf22531015d7ae1))
* **deps:** bump golang.org/x/net from 0.46.0 to 0.47.0 ([#217](https://github.com/zerok/webmentiond/issues/217)) ([bf1b8ca](https://github.com/zerok/webmentiond/commit/bf1b8caaafe07ead9405b6df2b66baafb83f1c73))
* **deps:** bump golang.org/x/sync from 0.17.0 to 0.18.0 ([#215](https://github.com/zerok/webmentiond/issues/215)) ([86c77ad](https://github.com/zerok/webmentiond/commit/86c77ad6f0f33fb074deede708b43ec1fc5d3cca))
* **deps:** bump googleapis/release-please-action from 4.3.0 to 4.4.0 ([#211](https://github.com/zerok/webmentiond/issues/211)) ([1ae5150](https://github.com/zerok/webmentiond/commit/1ae5150602c998acec1ceced6d5ee7478408c962))
* **deps:** bump js-yaml from 3.14.1 to 3.14.2 in /frontend ([#218](https://github.com/zerok/webmentiond/issues/218)) ([1ffea07](https://github.com/zerok/webmentiond/commit/1ffea0751725e40309bcf80b0468a147078fb8c7))


### 🤖 Continuous Integration

* attach binaries to release ([#226](https://github.com/zerok/webmentiond/issues/226)) ([a929611](https://github.com/zerok/webmentiond/commit/a929611a3ee5fa70f1bb4640bec2cb1770ba8cbd))

## [1.2.0](https://github.com/zerok/webmentiond/compare/v1.1.1...v1.2.0) (2025-10-11)


### 🎉 Features

* embed UI files ([#198](https://github.com/zerok/webmentiond/issues/198)) ([f18621f](https://github.com/zerok/webmentiond/commit/f18621fe5793654d39d65a90ccf34f79c58bb5e0))


### 🏗️ Build System

* **deps:** bump actions/checkout from 4.2.2 to 5.0.0 ([#182](https://github.com/zerok/webmentiond/issues/182)) ([e302447](https://github.com/zerok/webmentiond/commit/e30244774469f52ad06f3576a35ba19fff90e332))
* **deps:** bump actions/setup-go from 5.5.0 to 6.0.0 ([#197](https://github.com/zerok/webmentiond/issues/197)) ([eecc6d0](https://github.com/zerok/webmentiond/commit/eecc6d086820f635650e841a98738f11a0db78d4))
* **deps:** bump dagger.io/dagger from 0.18.12 to 0.18.14 ([#170](https://github.com/zerok/webmentiond/issues/170)) ([d145576](https://github.com/zerok/webmentiond/commit/d145576841919c26cb712e4ca94adfc75bef80c7))
* **deps:** bump dagger.io/dagger from 0.18.14 to 0.18.16 ([#186](https://github.com/zerok/webmentiond/issues/186)) ([7d268ae](https://github.com/zerok/webmentiond/commit/7d268aec506795cc78e1f89a22ddf0a7c490c16c))
* **deps:** bump dagger.io/dagger from 0.18.16 to 0.18.17 ([#194](https://github.com/zerok/webmentiond/issues/194)) ([c28901a](https://github.com/zerok/webmentiond/commit/c28901a5975e8520dd4c84de381d3aa6494cc48a))
* **deps:** bump dagger.io/dagger from 0.18.17 to 0.18.19 ([#201](https://github.com/zerok/webmentiond/issues/201)) ([dd9498f](https://github.com/zerok/webmentiond/commit/dd9498fc5eff8d99ec13ed3050b16de5f0aef51b))
* **deps:** bump github.com/docker/docker from 28.2.2+incompatible to 28.3.3+incompatible ([#173](https://github.com/zerok/webmentiond/issues/173)) ([2e33846](https://github.com/zerok/webmentiond/commit/2e3384658cfb678ce063c509f9bf707f578c8809))
* **deps:** bump github.com/go-chi/chi/v5 from 5.2.2 to 5.2.3 ([#191](https://github.com/zerok/webmentiond/issues/191)) ([81e2a96](https://github.com/zerok/webmentiond/commit/81e2a9687fa254d5ca27f0e9b4dbca7d4398296a))
* **deps:** bump github.com/go-viper/mapstructure/v2 from 2.3.0 to 2.4.0 ([#183](https://github.com/zerok/webmentiond/issues/183)) ([1e96c24](https://github.com/zerok/webmentiond/commit/1e96c24fe07c6aed468c5eea92f5eb0b5d36df33))
* **deps:** bump github.com/golang-jwt/jwt/v5 from 5.2.2 to 5.2.3 ([#172](https://github.com/zerok/webmentiond/issues/172)) ([dcd7d12](https://github.com/zerok/webmentiond/commit/dcd7d1254201f97946c6f9428c594cc253b1599a))
* **deps:** bump github.com/golang-jwt/jwt/v5 from 5.2.3 to 5.3.0 ([#176](https://github.com/zerok/webmentiond/issues/176)) ([16ac91c](https://github.com/zerok/webmentiond/commit/16ac91cd1e8b4d2a5a31da525ee15e61899424fa))
* **deps:** bump github.com/golang-migrate/migrate/v4 from 4.18.3 to 4.19.0 ([#189](https://github.com/zerok/webmentiond/issues/189)) ([7c04305](https://github.com/zerok/webmentiond/commit/7c0430559d9bc6ac0b8f01403168f28e656d0e88))
* **deps:** bump github.com/mattn/go-sqlite3 from 1.14.28 to 1.14.30 ([#177](https://github.com/zerok/webmentiond/issues/177)) ([37789c9](https://github.com/zerok/webmentiond/commit/37789c94880289f9236046aae56d6f0f45f6087f))
* **deps:** bump github.com/mattn/go-sqlite3 from 1.14.30 to 1.14.32 ([#181](https://github.com/zerok/webmentiond/issues/181)) ([d89cc0f](https://github.com/zerok/webmentiond/commit/d89cc0fe16c5243970ea6f4846f43353ea6f6457))
* **deps:** bump github.com/prometheus/client_golang from 1.22.0 to 1.23.0 ([#175](https://github.com/zerok/webmentiond/issues/175)) ([eeb8472](https://github.com/zerok/webmentiond/commit/eeb8472e5ae1de4fefbec8bfe64931a7b97e169c))
* **deps:** bump github.com/prometheus/client_golang from 1.23.0 to 1.23.2 ([#196](https://github.com/zerok/webmentiond/issues/196)) ([eaa0db3](https://github.com/zerok/webmentiond/commit/eaa0db333f24a0bcfe664023abb6517b01bf445b))
* **deps:** bump github.com/spf13/cobra from 1.9.1 to 1.10.1 ([#190](https://github.com/zerok/webmentiond/issues/190)) ([1b2f492](https://github.com/zerok/webmentiond/commit/1b2f492c8a4731176fe706913f7407bc73109c01))
* **deps:** bump github.com/spf13/pflag from 1.0.6 to 1.0.7 ([#169](https://github.com/zerok/webmentiond/issues/169)) ([e34d28d](https://github.com/zerok/webmentiond/commit/e34d28d7f7f733f967c9143f339cf18db427238b))
* **deps:** bump github.com/spf13/pflag from 1.0.9 to 1.0.10 ([#193](https://github.com/zerok/webmentiond/issues/193)) ([300afaa](https://github.com/zerok/webmentiond/commit/300afaa1338b12e3076a71dfc44a58f34aa8967a))
* **deps:** bump github.com/spf13/viper from 1.20.1 to 1.21.0 ([#199](https://github.com/zerok/webmentiond/issues/199)) ([87a0fc8](https://github.com/zerok/webmentiond/commit/87a0fc8e2ef4dec882df14e57a71c0f1089af56c))
* **deps:** bump github.com/stretchr/testify from 1.10.0 to 1.11.0 ([#187](https://github.com/zerok/webmentiond/issues/187)) ([40b906f](https://github.com/zerok/webmentiond/commit/40b906ffc38fc962ef77df8865c9921f4d467ecb))
* **deps:** bump github.com/stretchr/testify from 1.11.0 to 1.11.1 ([#188](https://github.com/zerok/webmentiond/issues/188)) ([fadce61](https://github.com/zerok/webmentiond/commit/fadce61c1755e7a0215ec5e6af4ec8c4f9c64f66))
* **deps:** bump github.com/testcontainers/testcontainers-go from 0.37.0 to 0.38.0 ([#171](https://github.com/zerok/webmentiond/issues/171)) ([85498cc](https://github.com/zerok/webmentiond/commit/85498cc5bbceab17fd90b99cc0fd4e86700c1d33))
* **deps:** bump github.com/testcontainers/testcontainers-go from 0.38.0 to 0.39.0 ([#202](https://github.com/zerok/webmentiond/issues/202)) ([e504d41](https://github.com/zerok/webmentiond/commit/e504d4192365bc8bf343c67a60bacf0bec4f215b))
* **deps:** bump golang from 1.24-alpine to 1.25-alpine ([#180](https://github.com/zerok/webmentiond/issues/180)) ([39d5f46](https://github.com/zerok/webmentiond/commit/39d5f46ff7074cef728bcb64fe9cf71859af5b44))
* **deps:** bump golang.org/x/net from 0.41.0 to 0.42.0 ([#167](https://github.com/zerok/webmentiond/issues/167)) ([c041e37](https://github.com/zerok/webmentiond/commit/c041e379dc503ea5c0f33e322cecbb410916b96a))
* **deps:** bump golang.org/x/net from 0.42.0 to 0.43.0 ([#178](https://github.com/zerok/webmentiond/issues/178)) ([f161865](https://github.com/zerok/webmentiond/commit/f16186596b3bc01b389ae959cb7dd018cd56014f))
* **deps:** bump golang.org/x/net from 0.43.0 to 0.44.0 ([#200](https://github.com/zerok/webmentiond/issues/200)) ([bb6e378](https://github.com/zerok/webmentiond/commit/bb6e378ab45dae35916e908632bc9adb3aa04b05))
* **deps:** bump golang.org/x/sync from 0.16.0 to 0.17.0 ([#195](https://github.com/zerok/webmentiond/issues/195)) ([fa69fc5](https://github.com/zerok/webmentiond/commit/fa69fc505aa02fe809a4067891c7850a22619101))
* **deps:** bump sha.js from 2.4.11 to 2.4.12 in /frontend ([#184](https://github.com/zerok/webmentiond/issues/184)) ([8652d3d](https://github.com/zerok/webmentiond/commit/8652d3dcbb42044f8a0eeeae742faca96fe1b22c))


### 🤖 Continuous Integration

* pr check should run also when undrafting ([#206](https://github.com/zerok/webmentiond/issues/206)) ([9acf910](https://github.com/zerok/webmentiond/commit/9acf910f40509361492a3590fd5211441871c1c4))


### 🔧 Miscellaneous Chores

* use release-please ([#204](https://github.com/zerok/webmentiond/issues/204)) ([9522345](https://github.com/zerok/webmentiond/commit/9522345fd9cb2aabf00f842ad6ea1a52b4a7a406))

## 1.1.0 (2023-08-26)

- Support for STARTTLS using `EMAIL_USE_STARTTLS` environment variable
- Add `SERVER_AUTH_JWT_SECRET` environment variable ([\#43][gh43])
- Improve detection of likes and comments (in nested `h-like`s)
- JWT secret can now be configured via an environment variable
- Expose metrics only if a `--metrics-addr` is set
- Adding version data to binary (and `--version` flag)

[gh43]: https://github.com/zerok/webmentiond/issues/43

## 1.0.0 (2021-04-04)

Initial release
