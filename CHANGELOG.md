# Changelog

## [0.10.1](https://github.com/defenseunicorns/terraform-provider-uds/compare/v0.10.0...v0.10.1) (2026-12-18)


### Miscellaneous

* **deps:** update application-deps ([#408](https://github.com/defenseunicorns/terraform-provider-uds/issues/408)) ([7b5ebc7](https://github.com/defenseunicorns/terraform-provider-uds/commit/7b5ebc7bdad30c0724d8497a7f979532e71f9787))
* **deps:** update module github.com/docker/docker-credential-helpers to v0.9.14 ([#416](https://github.com/defenseunicorns/terraform-provider-uds/issues/416)) ([5b4c772](https://github.com/defenseunicorns/terraform-provider-uds/commit/5b4c77235144913a03ee05185c5cccc7fb34eeef))
* **deps:** update support dependencies to v2.17.0 ([#422](https://github.com/defenseunicorns/terraform-provider-uds/issues/422)) ([7c557f8](https://github.com/defenseunicorns/terraform-provider-uds/commit/7c557f84cfa83e872142d0c434500e9b8bfa2a80))
* **deps:** update support-deps ([#412](https://github.com/defenseunicorns/terraform-provider-uds/issues/412)) ([df420e9](https://github.com/defenseunicorns/terraform-provider-uds/commit/df420e9396625cf0693c31b5cb6cae5f17c3f143))
* **deps:** update support-deps ([#420](https://github.com/defenseunicorns/terraform-provider-uds/issues/420)) ([07f9825](https://github.com/defenseunicorns/terraform-provider-uds/commit/07f9825c3b994a0093236cb96749e48ea359fb81))
* **deps:** update zarf to v1.1.1 ([#417](https://github.com/defenseunicorns/terraform-provider-uds/issues/417)) ([e4c84c5](https://github.com/defenseunicorns/terraform-provider-uds/commit/e4c84c5be677bc7b9cc998eb446434dfe666805d))
* **deps:** update zarf to v1.2.0 ([#421](https://github.com/defenseunicorns/terraform-provider-uds/issues/421)) ([9470c5f](https://github.com/defenseunicorns/terraform-provider-uds/commit/9470c5fd319027a8d98bfd061360b50137ae3b86))

## [0.10.0](https://github.com/defenseunicorns/terraform-provider-uds/compare/v0.9.1...v0.10.0) (2026-12-16)


### ⚠ BREAKING CHANGES

* reduce binary size by 15 percent and remove k9s ([#413](https://github.com/defenseunicorns/terraform-provider-uds/issues/413))

### Miscellaneous

* reduce binary size by 15 percent and remove k9s ([#413](https://github.com/defenseunicorns/terraform-provider-uds/issues/413)) ([01a12a7](https://github.com/defenseunicorns/terraform-provider-uds/commit/01a12a7b19a23bae2a9f76db42afd8ad27da7366))

## [0.9.1](https://github.com/defenseunicorns/terraform-provider-uds/compare/v0.9.0...v0.9.1) (2026-12-04)


### Miscellaneous

* **deps:** update zarf to v1.1.0 ([#410](https://github.com/defenseunicorns/terraform-provider-uds/issues/410)) ([dafb54c](https://github.com/defenseunicorns/terraform-provider-uds/commit/dafb54cf2b4ff98f4f409dabbab192dc6c06460c))

## [0.9.0](https://github.com/defenseunicorns/terraform-provider-uds/compare/v0.8.1...v0.9.0) (2026-11-18)


### ⚠ BREAKING CHANGES

* Zarf v1 now stores deployment records in compressed form. Redeploying or updating an existing package with this provider rewrites its deployment record in the new format, making it unreadable by older provider versions and pre-v1 Zarf clients. Downgrading the provider alone does not restore compatibility.

### Miscellaneous

* **deps:** update application-deps ([#399](https://github.com/defenseunicorns/terraform-provider-uds/issues/399)) ([84e5822](https://github.com/defenseunicorns/terraform-provider-uds/commit/84e5822121bcfe0b14b2f7554468fd9074c0adb8))
* **deps:** update support dependencies to v2026.11.9 ([#403](https://github.com/defenseunicorns/terraform-provider-uds/issues/403)) ([1bbf861](https://github.com/defenseunicorns/terraform-provider-uds/commit/1bbf86197c2706cc9b149e1539a19c9171dad62a))
* **deps:** update support-deps ([#405](https://github.com/defenseunicorns/terraform-provider-uds/issues/405)) ([5889b2b](https://github.com/defenseunicorns/terraform-provider-uds/commit/5889b2b63535af4ac80336ced702be4b298d2a1a))
* **deps:** update zarf to v1 ([#397](https://github.com/defenseunicorns/terraform-provider-uds/issues/397)) ([bc1345e](https://github.com/defenseunicorns/terraform-provider-uds/commit/bc1345e98c9be2bb1a472ce4f5a3238f76e17477))
* upgrade zarf to v1.0.1 ([#400](https://github.com/defenseunicorns/terraform-provider-uds/issues/400)) ([424e11b](https://github.com/defenseunicorns/terraform-provider-uds/commit/424e11b73fc587b26cdeee893b7b6dc17f1d42da))

## [0.8.1](https://github.com/defenseunicorns/terraform-provider-uds/compare/v0.8.0...v0.8.1) (2026-11-04)


### Miscellaneous

* **deps:** update support-deps ([#392](https://github.com/defenseunicorns/terraform-provider-uds/issues/392)) ([6e7d995](https://github.com/defenseunicorns/terraform-provider-uds/commit/6e7d9952ca36796c8019e21ffaf35e79d2961e07))

## [0.8.0](https://github.com/defenseunicorns/terraform-provider-uds/compare/v0.7.1...v0.8.0) (2026-11-03)


### Features

* support zarf v1beta1 schema ([#388](https://github.com/defenseunicorns/terraform-provider-uds/issues/388)) ([d41fd2c](https://github.com/defenseunicorns/terraform-provider-uds/commit/d41fd2c7ea5123e456560fbcbd02c4a8aec11a03))


### Miscellaneous

* **deps:** update application dependencies to v4.1.6 [security] ([#389](https://github.com/defenseunicorns/terraform-provider-uds/issues/389)) ([3dae80f](https://github.com/defenseunicorns/terraform-provider-uds/commit/3dae80f23a6af898977ac1fb8743f370a23e2eec))
* **deps:** update application-deps ([#383](https://github.com/defenseunicorns/terraform-provider-uds/issues/383)) ([43c02c8](https://github.com/defenseunicorns/terraform-provider-uds/commit/43c02c8030625fd960540a6ab3d145742ef029ae))
* **deps:** update zarf to v0.89.0 ([#387](https://github.com/defenseunicorns/terraform-provider-uds/issues/387)) ([de557d9](https://github.com/defenseunicorns/terraform-provider-uds/commit/de557d9e57e0ac8ff656952029d7dcdc8e65b9de))
* **deps:** update zarf yaml schema to v0.89.0 in tests ([f46a234](https://github.com/defenseunicorns/terraform-provider-uds/commit/f46a234d95b2d95bead46478f48b40c18dfba923))

## [0.7.1](https://github.com/defenseunicorns/terraform-provider-uds/compare/v0.7.0...v0.7.1) (2026-10-21)


### Miscellaneous

* **ci:** validate Renovate configuration ([#367](https://github.com/defenseunicorns/terraform-provider-uds/issues/367)) ([0e8ce01](https://github.com/defenseunicorns/terraform-provider-uds/commit/0e8ce0183faa21b1b9c83c5ac2c65b58db36d0bf))
* **deps:** update application-deps ([#379](https://github.com/defenseunicorns/terraform-provider-uds/issues/379)) ([42f62e9](https://github.com/defenseunicorns/terraform-provider-uds/commit/42f62e94d6d0e4bc3db41559f6156c097ebf882c))
* **deps:** update support-deps ([#378](https://github.com/defenseunicorns/terraform-provider-uds/issues/378)) ([5c7b328](https://github.com/defenseunicorns/terraform-provider-uds/commit/5c7b328994a4ddd620875bdead087776ff537e8e))
* update go to address CVE-2026-111943  [#381](https://github.com/defenseunicorns/terraform-provider-uds/issues/381) ([87d4171](https://github.com/defenseunicorns/terraform-provider-uds/commit/87d417191222d8c31568f7b687ea2e50af5a85a2))

## [0.7.0](https://github.com/defenseunicorns/terraform-provider-uds/compare/v0.6.0...v0.7.0) (2026-10-16)


### ⚠ BREAKING CHANGES

* Signature verification is enabled by default and now requires a public key or keyless verification policy. Unsigned packages fail verification during plan/apply unless verify=false is explicitly configured. This primarily affects unsigned packages; signed packages already failed verification without verification material.

### Bug Fixes

* concurrent uds_package deployments race the shared zarf cache ([4c14af0](https://github.com/defenseunicorns/terraform-provider-uds/commit/4c14af04368096c0f564c1a90c23737d95f96e1a))
* ensure signature verification fails on unsigned packages ([#368](https://github.com/defenseunicorns/terraform-provider-uds/issues/368)) ([c6b2d24](https://github.com/defenseunicorns/terraform-provider-uds/commit/c6b2d2432b67a17fc9dec81221031f3a21d753fb))
* verify package signatures before removing components during update ([#369](https://github.com/defenseunicorns/terraform-provider-uds/issues/369)) ([618f13d](https://github.com/defenseunicorns/terraform-provider-uds/commit/618f13dae22c36e940060c0ba63fed6a8156c239))


### Miscellaneous

* **deps:** update application dependencies to v0.4.1 [security] ([#373](https://github.com/defenseunicorns/terraform-provider-uds/issues/373)) ([5ccec67](https://github.com/defenseunicorns/terraform-provider-uds/commit/5ccec67946aad71646521abac1cb913646b39b62))
* **deps:** update application-deps ([#372](https://github.com/defenseunicorns/terraform-provider-uds/issues/372)) ([a9871f5](https://github.com/defenseunicorns/terraform-provider-uds/commit/a9871f520b5c34f14a638d03f2e77cc995292f1c))
* **deps:** update zarf to v0.88.0- [#377](https://github.com/defenseunicorns/terraform-provider-uds/issues/377) ([4c14af0](https://github.com/defenseunicorns/terraform-provider-uds/commit/4c14af04368096c0f564c1a90c23737d95f96e1a))

## [0.6.0](https://github.com/defenseunicorns/terraform-provider-uds/compare/v0.5.4...v0.6.0) (2026-10-05)


### ⚠ BREAKING CHANGES

* uds_package no longer attempts to manage existing package deployments whose deployed name differs from the configured source package's canonical metadata.name. Previously deployed packages who's name's were overridden, for example by uds-cli, cannot be imported by the provider and must be migrated externally before they can be managed under their canonical identity.

### Bug Fixes

* reject import/management of packages deployed with overridden package name ([#343](https://github.com/defenseunicorns/terraform-provider-uds/issues/343)) ([08be99e](https://github.com/defenseunicorns/terraform-provider-uds/commit/08be99e8bcc3bd1f525e67622f7c11ec7d8878c5))


### Miscellaneous

* add cleaner signature verification example ([#366](https://github.com/defenseunicorns/terraform-provider-uds/issues/366)) ([7b1506f](https://github.com/defenseunicorns/terraform-provider-uds/commit/7b1506fbf07cb7d90709758a53b4ae7ff709c831))
* **deps:** update application-deps ([#354](https://github.com/defenseunicorns/terraform-provider-uds/issues/354)) ([fe1a92d](https://github.com/defenseunicorns/terraform-provider-uds/commit/fe1a92d5a88cd2ba53397b758f9f3fb87582d49a))
* **deps:** update application-deps to v0.37.1 ([#360](https://github.com/defenseunicorns/terraform-provider-uds/issues/360)) ([19b0a1c](https://github.com/defenseunicorns/terraform-provider-uds/commit/19b0a1cda55b8280f5db857b9383755929819351))
* **deps:** update support-deps ([#352](https://github.com/defenseunicorns/terraform-provider-uds/issues/352)) ([94cef75](https://github.com/defenseunicorns/terraform-provider-uds/commit/94cef75dfd0e40515937eb76544f2a14c208bd19))
* **deps:** update support-deps ([#357](https://github.com/defenseunicorns/terraform-provider-uds/issues/357)) ([395064c](https://github.com/defenseunicorns/terraform-provider-uds/commit/395064c139770eb19b2c53f88b511c32be5a9706))
* **deps:** update support-deps ([#359](https://github.com/defenseunicorns/terraform-provider-uds/issues/359)) ([c4b6476](https://github.com/defenseunicorns/terraform-provider-uds/commit/c4b6476712d8fcbf5faa0e79283acd92e38d1ced))
* **deps:** update support-deps ([#362](https://github.com/defenseunicorns/terraform-provider-uds/issues/362)) ([9c6658d](https://github.com/defenseunicorns/terraform-provider-uds/commit/9c6658d0f66e854b199aabfee67bbd72442ddebf))
* **deps:** update support-deps ([#363](https://github.com/defenseunicorns/terraform-provider-uds/issues/363)) ([3696091](https://github.com/defenseunicorns/terraform-provider-uds/commit/369609149ff08062f788d87a9bac230d9d3fe039))
* **deps:** update zarf to v0.87.0 ([#364](https://github.com/defenseunicorns/terraform-provider-uds/issues/364)) ([dca1898](https://github.com/defenseunicorns/terraform-provider-uds/commit/dca18984fe4cc3145ac0c604cfc5790f008263ef))
* improve developer task ergonomics ([#355](https://github.com/defenseunicorns/terraform-provider-uds/issues/355)) ([6b44ec3](https://github.com/defenseunicorns/terraform-provider-uds/commit/6b44ec350b66975e38350e6d913410a37734ae00))
* switch to airgap version of uds-k3d ([#358](https://github.com/defenseunicorns/terraform-provider-uds/issues/358)) ([edd5a2c](https://github.com/defenseunicorns/terraform-provider-uds/commit/edd5a2c359ecd41d3694f9657690052aeee23fa4))

## [0.5.4](https://github.com/defenseunicorns/terraform-provider-uds/compare/v0.5.3...v0.5.4) (2026-09-18)


### Miscellaneous

* **deps:** update support dependencies to v1.13.0 ([#351](https://github.com/defenseunicorns/terraform-provider-uds/issues/351)) ([804f6d6](https://github.com/defenseunicorns/terraform-provider-uds/commit/804f6d669ae23cc1ca0052088614b911bc7760b8))
* **deps:** update support dependencies to v2 ([#349](https://github.com/defenseunicorns/terraform-provider-uds/issues/349)) ([1dc19f2](https://github.com/defenseunicorns/terraform-provider-uds/commit/1dc19f25bb6927d429563ed5d062814e3aeeb5cb))
* **deps:** update support dependencies to v2026.9.10 ([#350](https://github.com/defenseunicorns/terraform-provider-uds/issues/350)) ([a4fa0b4](https://github.com/defenseunicorns/terraform-provider-uds/commit/a4fa0b4e7ed862f35b539f0b3af54f5de5403f9d))
* **deps:** update support dependencies to v2026.9.5 ([#346](https://github.com/defenseunicorns/terraform-provider-uds/issues/346)) ([059cd42](https://github.com/defenseunicorns/terraform-provider-uds/commit/059cd4291cc28a260a5412bab56a1f5e091da2d3))
* **deps:** update support dependencies to v2026.9.9 ([#348](https://github.com/defenseunicorns/terraform-provider-uds/issues/348)) ([c95efd6](https://github.com/defenseunicorns/terraform-provider-uds/commit/c95efd69a6d0ac1c3c5a82b8bbac8992e5e94269))
* **deps:** update support-deps ([#342](https://github.com/defenseunicorns/terraform-provider-uds/issues/342)) ([39bf654](https://github.com/defenseunicorns/terraform-provider-uds/commit/39bf654874325b2c234fcfe6b00155debb3848ec))
* **deps:** update support-deps ([#345](https://github.com/defenseunicorns/terraform-provider-uds/issues/345)) ([fa03110](https://github.com/defenseunicorns/terraform-provider-uds/commit/fa031109e87f92e076f05d83c121675292312559))
* **deps:** update support-deps ([#347](https://github.com/defenseunicorns/terraform-provider-uds/issues/347)) ([8b11b68](https://github.com/defenseunicorns/terraform-provider-uds/commit/8b11b687fa57d3a43d07d6cd3f48b03d8490fc3e))
* **deps:** update zarf to v0.86.0 ([#353](https://github.com/defenseunicorns/terraform-provider-uds/issues/353)) ([af80293](https://github.com/defenseunicorns/terraform-provider-uds/commit/af80293706f0556c02da7fd3b1d423466a3c6097))

## [0.5.3](https://github.com/defenseunicorns/terraform-provider-uds/compare/v0.5.2...v0.5.3) (2026-09-04)


### Miscellaneous

* **deps:** update support-deps ([#336](https://github.com/defenseunicorns/terraform-provider-uds/issues/336)) ([c159a9f](https://github.com/defenseunicorns/terraform-provider-uds/commit/c159a9f325a4cda32cb07f3f0ff4ba5d7a18c92e))
* **deps:** update zarf to v0.85.0 ([#340](https://github.com/defenseunicorns/terraform-provider-uds/issues/340)) ([d7b1363](https://github.com/defenseunicorns/terraform-provider-uds/commit/d7b1363df82d6fe74183823a5d1c65ca482fe477))

## [0.5.2](https://github.com/defenseunicorns/terraform-provider-uds/compare/v0.5.1...v0.5.2) (2026-09-02)


### Bug Fixes

* preserve state after failed package deployments ([#325](https://github.com/defenseunicorns/terraform-provider-uds/issues/325)) ([b849d59](https://github.com/defenseunicorns/terraform-provider-uds/commit/b849d59548b33ae78734b1933a3bc0245aaddc42))


### Miscellaneous

* add go mod tidy check to hk hooks ([#335](https://github.com/defenseunicorns/terraform-provider-uds/issues/335)) ([2adf722](https://github.com/defenseunicorns/terraform-provider-uds/commit/2adf7229608ef008e5dc5db629cfff5d68803c3d))
* add TF_CLI_CONFIG_FILE to mise environment vars ([#316](https://github.com/defenseunicorns/terraform-provider-uds/issues/316)) ([76dd4a0](https://github.com/defenseunicorns/terraform-provider-uds/commit/76dd4a05a551333412cb476117acef9468274a29))
* **deps:** update application-deps ([bc2e5c6](https://github.com/defenseunicorns/terraform-provider-uds/commit/bc2e5c628ff453ba9527b0d392d3e149fadd0003))
* **deps:** update application-deps ([be4706d](https://github.com/defenseunicorns/terraform-provider-uds/commit/be4706d63c21918bc03d90660731ab48744c6bdc))
* **deps:** update support-deps ([#322](https://github.com/defenseunicorns/terraform-provider-uds/issues/322)) ([a82aac1](https://github.com/defenseunicorns/terraform-provider-uds/commit/a82aac1c8d6b20920cdcb7a837d9e54d5a4718e6))
* **deps:** update support-deps ([#327](https://github.com/defenseunicorns/terraform-provider-uds/issues/327)) ([d35d26e](https://github.com/defenseunicorns/terraform-provider-uds/commit/d35d26e3e260ce8dfef22b015fa19f630ec885c0))
* **deps:** update zarf to v0.84.0 ([23ebbde](https://github.com/defenseunicorns/terraform-provider-uds/commit/23ebbde64449b3a90d31676c94bb419aad04dd3c))
* go mod tidy designates direct require ([#334](https://github.com/defenseunicorns/terraform-provider-uds/issues/334)) ([5cf3f54](https://github.com/defenseunicorns/terraform-provider-uds/commit/5cf3f5432a7021f20deb11401d70ec5d776b698b))
* harden release workflows ([#330](https://github.com/defenseunicorns/terraform-provider-uds/issues/330)) ([a56afbf](https://github.com/defenseunicorns/terraform-provider-uds/commit/a56afbfa03cc9f5c339325970e1e5c8d25bf0773))
* remove dead values validation function ([#328](https://github.com/defenseunicorns/terraform-provider-uds/issues/328)) ([607fe2e](https://github.com/defenseunicorns/terraform-provider-uds/commit/607fe2e7dc3dda6cc2b13108903899594b6454f9))
* use chore for all renovate commits ([#337](https://github.com/defenseunicorns/terraform-provider-uds/issues/337)) ([c4b7bfa](https://github.com/defenseunicorns/terraform-provider-uds/commit/c4b7bfa7e3a5f86331c7ed9b0906eeb1b79ce0ec))

## [0.5.1](https://github.com/defenseunicorns/terraform-provider-uds/compare/v0.5.0...v0.5.1) (2026-08-10)


### Bug Fixes

* **deps:** update application dependencies to v0.11.0 ([#309](https://github.com/defenseunicorns/terraform-provider-uds/issues/309)) ([e7dc81b](https://github.com/defenseunicorns/terraform-provider-uds/commit/e7dc81bfcd8ae742c3f7c27949fa0ab1968c09ee))
* **deps:** update zarf to v0.83.0 ([#319](https://github.com/defenseunicorns/terraform-provider-uds/issues/319)) ([c828c1e](https://github.com/defenseunicorns/terraform-provider-uds/commit/c828c1e9462d42dab39aabd7dbfd0194d8b43c23))
* nightly release permissions ([#312](https://github.com/defenseunicorns/terraform-provider-uds/issues/312)) ([e9fbe9f](https://github.com/defenseunicorns/terraform-provider-uds/commit/e9fbe9f0324ba3b4ca913a01e831190b410f2f9e))
* renovate config ([#315](https://github.com/defenseunicorns/terraform-provider-uds/issues/315)) ([2fbfbe2](https://github.com/defenseunicorns/terraform-provider-uds/commit/2fbfbe28b1c307e1a22ac56318029706c8549550))


### Refactoring

* validate values against zarf schemas ([#310](https://github.com/defenseunicorns/terraform-provider-uds/issues/310)) ([b13fb26](https://github.com/defenseunicorns/terraform-provider-uds/commit/b13fb26f0c59673098345bfcd0df5daf3e2987b7))


### Miscellaneous

* add check license to pre-commit and lint workflows ([#313](https://github.com/defenseunicorns/terraform-provider-uds/issues/313)) ([3b58b35](https://github.com/defenseunicorns/terraform-provider-uds/commit/3b58b359144f50a9db6b416952252d52b4aff5b7))
* deprecate components block ([#305](https://github.com/defenseunicorns/terraform-provider-uds/issues/305)) ([1a6e350](https://github.com/defenseunicorns/terraform-provider-uds/commit/1a6e35092b211a44ab59d57068a0cdc1d601335e))
* **deps:** update support-deps ([#306](https://github.com/defenseunicorns/terraform-provider-uds/issues/306)) ([c91ec48](https://github.com/defenseunicorns/terraform-provider-uds/commit/c91ec483ab53f4320ba7d6fc400e37cf9041fd66))
* **deps:** update support-deps ([#318](https://github.com/defenseunicorns/terraform-provider-uds/issues/318)) ([8139ef1](https://github.com/defenseunicorns/terraform-provider-uds/commit/8139ef1d8758db2e461f657576bc211ebfe1c3fc))
* group tasks with support deps ([#320](https://github.com/defenseunicorns/terraform-provider-uds/issues/320)) ([beeb410](https://github.com/defenseunicorns/terraform-provider-uds/commit/beeb410cff0e978d8dfda54a4c726db2cced621d))
* update readme with registry references ([#307](https://github.com/defenseunicorns/terraform-provider-uds/issues/307)) ([9bee6ce](https://github.com/defenseunicorns/terraform-provider-uds/commit/9bee6ce1980724039e22f7a4151acadcc53726e5))

## [0.5.0](https://github.com/defenseunicorns/terraform-provider-uds/compare/v0.4.1...v0.5.0) (2026-07-31)


### Features

* integrate Zarf output with Terraform logs ([#293](https://github.com/defenseunicorns/terraform-provider-uds/issues/293)) ([1e36c78](https://github.com/defenseunicorns/terraform-provider-uds/commit/1e36c78ba675471c2d79155cc714a5b7fd1951a9))


### Bug Fixes

* exclude sboms from release checksums ([#301](https://github.com/defenseunicorns/terraform-provider-uds/issues/301)) ([94875f9](https://github.com/defenseunicorns/terraform-provider-uds/commit/94875f9bdd9e8b3b80c44bc0dae32c874f43fcf1))


### Miscellaneous

* add security.md ([#298](https://github.com/defenseunicorns/terraform-provider-uds/issues/298)) ([fe82e8f](https://github.com/defenseunicorns/terraform-provider-uds/commit/fe82e8ff0b0d43c004c9e77cabf43596065707f8))
* clean up tf docs and add generate docs workflow/lint ([#303](https://github.com/defenseunicorns/terraform-provider-uds/issues/303)) ([3b6d648](https://github.com/defenseunicorns/terraform-provider-uds/commit/3b6d648276199e44459224a05cf80bc6d5ce41e6))
* **deps:** update support dependencies to v1.50.0 ([#302](https://github.com/defenseunicorns/terraform-provider-uds/issues/302)) ([e117bc8](https://github.com/defenseunicorns/terraform-provider-uds/commit/e117bc8eab731dea96905f55e010c4688b6c0a54))
* **deps:** update support-deps ([#296](https://github.com/defenseunicorns/terraform-provider-uds/issues/296)) ([dceca44](https://github.com/defenseunicorns/terraform-provider-uds/commit/dceca4455272b0c086b10e6edfcbdd548f5974d1))
* improve developer ergonomics and tasks ([#294](https://github.com/defenseunicorns/terraform-provider-uds/issues/294)) ([f865465](https://github.com/defenseunicorns/terraform-provider-uds/commit/f865465ec353e47b502060f9f14974c79fbdf11c))
* update nightly release ([#304](https://github.com/defenseunicorns/terraform-provider-uds/issues/304)) ([2742f84](https://github.com/defenseunicorns/terraform-provider-uds/commit/2742f848e8215af867639ce71286e4220959b790))
* update release binary arch/os to recommended ([#299](https://github.com/defenseunicorns/terraform-provider-uds/issues/299)) ([bfe430d](https://github.com/defenseunicorns/terraform-provider-uds/commit/bfe430d24fa04dd46b2c19d9bbe79153a87222ea))
* update renovate to group mise deps ([#300](https://github.com/defenseunicorns/terraform-provider-uds/issues/300)) ([60e0cc1](https://github.com/defenseunicorns/terraform-provider-uds/commit/60e0cc1e8ebdcdcaa81682ba0e1946cfd7aed7bb))

## [0.4.1](https://github.com/defenseunicorns/terraform-provider-uds/compare/v0.4.0...v0.4.1) (2026-07-28)


### Bug Fixes

* breaking changes in zarf v0.81.0 and oras-go v2.6.1 ([#277](https://github.com/defenseunicorns/terraform-provider-uds/issues/277)) ([a96941d](https://github.com/defenseunicorns/terraform-provider-uds/commit/a96941de9d5742e83d53e9202941a44f5ee40bb7))
* **deps:** update application-deps ([#288](https://github.com/defenseunicorns/terraform-provider-uds/issues/288)) ([3d3cf09](https://github.com/defenseunicorns/terraform-provider-uds/commit/3d3cf097483d127b27558365571e313823c1fafe))
* **deps:** update zarf ([#281](https://github.com/defenseunicorns/terraform-provider-uds/issues/281)) ([e27400a](https://github.com/defenseunicorns/terraform-provider-uds/commit/e27400a2586bfcefc76f1513f59d4ed1824780c6))
* **deps:** update zarf to v0.80.0 ([#257](https://github.com/defenseunicorns/terraform-provider-uds/issues/257)) ([a6cb149](https://github.com/defenseunicorns/terraform-provider-uds/commit/a6cb14945b2f02feb30e1cc05140991d9d052d28))
* **deps:** update zarf to v0.81.0 ([#268](https://github.com/defenseunicorns/terraform-provider-uds/issues/268)) ([f690048](https://github.com/defenseunicorns/terraform-provider-uds/commit/f6900488594a7d353c68d1f45211f9c7fdb2245f))
* **deps:** update zarf to v0.81.1 ([#274](https://github.com/defenseunicorns/terraform-provider-uds/issues/274)) ([94abb7d](https://github.com/defenseunicorns/terraform-provider-uds/commit/94abb7d109c00680426db720d5930ee427693679))
* leak in yaml parser ([#276](https://github.com/defenseunicorns/terraform-provider-uds/issues/276)) ([ca6863f](https://github.com/defenseunicorns/terraform-provider-uds/commit/ca6863f638304d8e93b4f529e041c0a21406f1f5))


### Miscellaneous

* add gpg signing to release workflow ([#289](https://github.com/defenseunicorns/terraform-provider-uds/issues/289)) ([f489622](https://github.com/defenseunicorns/terraform-provider-uds/commit/f489622aac51683b66e3d06e7b6c22b7f95d4d51))
* add zarf init to renovate zarf grouping ([#270](https://github.com/defenseunicorns/terraform-provider-uds/issues/270)) ([f55e6a1](https://github.com/defenseunicorns/terraform-provider-uds/commit/f55e6a1f7ca05f3192bc634bb3d8bad0fffa9e2d))
* cleanup readme; add templates; add shim workflow for test ([#290](https://github.com/defenseunicorns/terraform-provider-uds/issues/290)) ([a845910](https://github.com/defenseunicorns/terraform-provider-uds/commit/a8459106dd4a16f9e8516d2547498e61c0a6c980))
* cleanup renovate config/group things better ([#284](https://github.com/defenseunicorns/terraform-provider-uds/issues/284)) ([61861d5](https://github.com/defenseunicorns/terraform-provider-uds/commit/61861d54cc9334ca95daafd6093e005c34ac9e65))
* **deps:** update dependency defenseunicorns/uds-cli to v0.34.0 ([#263](https://github.com/defenseunicorns/terraform-provider-uds/issues/263)) ([3a9e1c2](https://github.com/defenseunicorns/terraform-provider-uds/commit/3a9e1c2a1514c832e83150077dc410f9d41b3a55))
* **deps:** update dependency defenseunicorns/uds-cli to v0.34.1 ([#271](https://github.com/defenseunicorns/terraform-provider-uds/issues/271)) ([87beb1f](https://github.com/defenseunicorns/terraform-provider-uds/commit/87beb1fabee6a78dc559c20af57dc8989e62ec56))
* **deps:** update dependency defenseunicorns/uds-cli to v0.34.2 ([#275](https://github.com/defenseunicorns/terraform-provider-uds/issues/275)) ([bb85066](https://github.com/defenseunicorns/terraform-provider-uds/commit/bb850663af3925c1897e57a4c4a141ea67597435))
* **deps:** update dependency defenseunicorns/uds-cli to v0.34.3 ([#282](https://github.com/defenseunicorns/terraform-provider-uds/issues/282)) ([5c765a3](https://github.com/defenseunicorns/terraform-provider-uds/commit/5c765a39a538778309a47bbf83f8fe9ce3a13582))
* **deps:** update dependency defenseunicorns/uds-k3d to v0.20.2 ([#265](https://github.com/defenseunicorns/terraform-provider-uds/issues/265)) ([843a25f](https://github.com/defenseunicorns/terraform-provider-uds/commit/843a25f44377d463e2f99f1ee462fbafa192cdff))
* **deps:** update ghcr.io/stefanprodan/charts/podinfo docker tag to v6.14.0 ([#248](https://github.com/defenseunicorns/terraform-provider-uds/issues/248)) ([ae75dec](https://github.com/defenseunicorns/terraform-provider-uds/commit/ae75dec440904a6ae239759811d6b661a6b94ce4))
* **deps:** update ghcr.io/stefanprodan/podinfo docker tag to v6.14.0 ([#249](https://github.com/defenseunicorns/terraform-provider-uds/issues/249)) ([083f20f](https://github.com/defenseunicorns/terraform-provider-uds/commit/083f20fbeba41d823b2dd9436f5b9aefb5b08fe0))
* **deps:** update ghcr.io/zarf-dev/packages/init docker tag to v0.80.0 ([#258](https://github.com/defenseunicorns/terraform-provider-uds/issues/258)) ([4a175af](https://github.com/defenseunicorns/terraform-provider-uds/commit/4a175afa2790b821914ee574a846b3e05a1c80ec))
* **deps:** update ghcr.io/zarf-dev/packages/init docker tag to v0.81.0 ([#267](https://github.com/defenseunicorns/terraform-provider-uds/issues/267)) ([3ab4c62](https://github.com/defenseunicorns/terraform-provider-uds/commit/3ab4c625ffa596628c0bb845f69e6ecc44d63e71))
* **deps:** update github actions to v7 ([#254](https://github.com/defenseunicorns/terraform-provider-uds/issues/254)) ([67c70c9](https://github.com/defenseunicorns/terraform-provider-uds/commit/67c70c95099fa45c8ef2b0b777c15952bd78b06d))
* **deps:** update github-actions ([#255](https://github.com/defenseunicorns/terraform-provider-uds/issues/255)) ([19fccac](https://github.com/defenseunicorns/terraform-provider-uds/commit/19fccac783d2509cb294195ef2a87a36c4c089bc))
* **deps:** update github-actions ([#264](https://github.com/defenseunicorns/terraform-provider-uds/issues/264)) ([4e7a4c7](https://github.com/defenseunicorns/terraform-provider-uds/commit/4e7a4c7f76e225aa2531ab82f1d0c350db13a3a6))
* **deps:** update github-actions ([#266](https://github.com/defenseunicorns/terraform-provider-uds/issues/266)) ([7cdd3fd](https://github.com/defenseunicorns/terraform-provider-uds/commit/7cdd3fd9cbb7d9e84561ba276b208c6ea7336a41))
* **deps:** update github-actions ([#269](https://github.com/defenseunicorns/terraform-provider-uds/issues/269)) ([6d29c65](https://github.com/defenseunicorns/terraform-provider-uds/commit/6d29c651c2ee8c3f39e0872971b7b0ff836cfa02))
* **deps:** update github-actions ([#272](https://github.com/defenseunicorns/terraform-provider-uds/issues/272)) ([24da1a1](https://github.com/defenseunicorns/terraform-provider-uds/commit/24da1a167fb8e25c6f26357fd6b48a291cb15d48))
* **deps:** update github-actions ([#280](https://github.com/defenseunicorns/terraform-provider-uds/issues/280)) ([5c010d1](https://github.com/defenseunicorns/terraform-provider-uds/commit/5c010d1047d529d498d63e84adfec4ee3f5058b4))
* **deps:** update github-actions to v7 ([#273](https://github.com/defenseunicorns/terraform-provider-uds/issues/273)) ([8eb5789](https://github.com/defenseunicorns/terraform-provider-uds/commit/8eb5789f85176b725171c46b9d5c5c91d7eac12e))
* **deps:** update support-deps ([#286](https://github.com/defenseunicorns/terraform-provider-uds/issues/286)) ([109d39f](https://github.com/defenseunicorns/terraform-provider-uds/commit/109d39f39cf36f2fe731e8af806efd2346c9012c))
* **deps:** update zarf to v1.3.0 ([#291](https://github.com/defenseunicorns/terraform-provider-uds/issues/291)) ([e4918ec](https://github.com/defenseunicorns/terraform-provider-uds/commit/e4918ec99a5e8fc4c725a20ad1dbddfd98979be6))
* github workflow cleanliness ([#283](https://github.com/defenseunicorns/terraform-provider-uds/issues/283)) ([76588ac](https://github.com/defenseunicorns/terraform-provider-uds/commit/76588ac2366853f6b9264ae0d9f44dc8700ea97f))
* more renovate/release please cleanup/fixes ([#287](https://github.com/defenseunicorns/terraform-provider-uds/issues/287)) ([006acfe](https://github.com/defenseunicorns/terraform-provider-uds/commit/006acfe03704385ad74c23c09eb875e788d8e6b0))
* replace archived go-yamlv2 with goccy/go-yaml ([#292](https://github.com/defenseunicorns/terraform-provider-uds/issues/292)) ([f011aab](https://github.com/defenseunicorns/terraform-provider-uds/commit/f011aab78621f6ff8b81d5521a122781e0c542a2))

## [0.4.0](https://github.com/defenseunicorns/terraform-provider-uds/compare/v0.3.5...v0.4.0) (2026-06-18)


### ⚠ BREAKING CHANGES

* **uds_package:** replace scalar `timeout` with per-operation wall-clock `timeouts` meta attr ([#244](https://github.com/defenseunicorns/terraform-provider-uds/issues/244))
* remove unused bundle_metadata resource ([#237](https://github.com/defenseunicorns/terraform-provider-uds/issues/237))
* keyless package signature verification with zarf dep v0.77.0 update (https://github.com/defenseunicorns/terraform-provider-uds/pull/236)

### Features

* add support for zarf values ([#233](https://github.com/defenseunicorns/terraform-provider-uds/issues/233)) ([0a76103](https://github.com/defenseunicorns/terraform-provider-uds/commit/0a76103eee9ca855fa4d717c5b51e22d8a70c7c0))
* keyless package signature verification with zarf dep v0.77.0 update (https://github.com/defenseunicorns/terraform-provider-uds/pull/236) ([61866ad](https://github.com/defenseunicorns/terraform-provider-uds/commit/61866add0a6a41cf237dc1c61a4ef21fd9317c8d))
* **uds_package:** add alpha `optional_components` for optional component selection ([#238](https://github.com/defenseunicorns/terraform-provider-uds/issues/238)) ([d995f5b](https://github.com/defenseunicorns/terraform-provider-uds/commit/d995f5bc85f46b5dd5856a4a0f8bdb145a26b299))


### Bug Fixes

* **deps:** update go-dependencies to v2.6.1 ([#240](https://github.com/defenseunicorns/terraform-provider-uds/issues/240)) ([efeece4](https://github.com/defenseunicorns/terraform-provider-uds/commit/efeece44f9f9b1830bd3990a9d84e0b95e9ac36e))
* **deps:** update go-dependencies to v3 ([#232](https://github.com/defenseunicorns/terraform-provider-uds/issues/232)) ([5f5f21b](https://github.com/defenseunicorns/terraform-provider-uds/commit/5f5f21b07ba2d4395aee0f2c8dbb912150c547cb))


### Refactoring

* **uds_package:** replace scalar `timeout` with per-operation wall-clock `timeouts` meta attr ([#244](https://github.com/defenseunicorns/terraform-provider-uds/issues/244)) ([6490592](https://github.com/defenseunicorns/terraform-provider-uds/commit/64905922e01145f9a38c3abc530ee02f622eb657))


### Miscellaneous

* **deps:** update dependency defenseunicorns/uds-cli to v0.32.0 ([#234](https://github.com/defenseunicorns/terraform-provider-uds/issues/234)) ([244356d](https://github.com/defenseunicorns/terraform-provider-uds/commit/244356d3c45a00baf1f5adcbee2f57cca2838172))
* **deps:** update dependency defenseunicorns/uds-cli to v0.33.0 ([#246](https://github.com/defenseunicorns/terraform-provider-uds/issues/246)) ([c27e41c](https://github.com/defenseunicorns/terraform-provider-uds/commit/c27e41c1a6776dc7da2d6f7e8c1e077431be62d2))
* **deps:** update dependency defenseunicorns/uds-k3d to v0.20.1 ([#242](https://github.com/defenseunicorns/terraform-provider-uds/issues/242)) ([4c30157](https://github.com/defenseunicorns/terraform-provider-uds/commit/4c30157bb858a334af30709e2b21e009c7f69df8))
* **deps:** update github-actions ([#224](https://github.com/defenseunicorns/terraform-provider-uds/issues/224)) ([7f2c287](https://github.com/defenseunicorns/terraform-provider-uds/commit/7f2c287eb855641628c3216b96fe274736db698d))
* **deps:** update github-actions ([#231](https://github.com/defenseunicorns/terraform-provider-uds/issues/231)) ([d630b77](https://github.com/defenseunicorns/terraform-provider-uds/commit/d630b777042bb8ce40e9d830efcb8e7f05aa8bf7))
* **deps:** update github-actions ([#239](https://github.com/defenseunicorns/terraform-provider-uds/issues/239)) ([a6285f8](https://github.com/defenseunicorns/terraform-provider-uds/commit/a6285f88fe0fcf01aab660e57fc64b80e1cc3a2a))
* **deps:** update github-actions ([#247](https://github.com/defenseunicorns/terraform-provider-uds/issues/247)) ([4fe2a29](https://github.com/defenseunicorns/terraform-provider-uds/commit/4fe2a292216485fb0cc8da290941e2998fe8c7fd))
* **deps:** update github-actions to v0.32.0 ([#235](https://github.com/defenseunicorns/terraform-provider-uds/issues/235)) ([77d600b](https://github.com/defenseunicorns/terraform-provider-uds/commit/77d600b6e168f307b43eef11350fb2bfdc5653bd))
* remove unused bundle_metadata resource ([#237](https://github.com/defenseunicorns/terraform-provider-uds/issues/237)) ([6e89c9e](https://github.com/defenseunicorns/terraform-provider-uds/commit/6e89c9e6e262d5d3ed33c0939418681b3aefc29c))
* rename LICENSE.md to LICENSE for standard tooling recognition ([#225](https://github.com/defenseunicorns/terraform-provider-uds/issues/225)) ([0530c3f](https://github.com/defenseunicorns/terraform-provider-uds/commit/0530c3f43ac209281df373c05342c0f8175db951))
* upgrade zarf to v0.79.0 / add acc test and example using oci ref ([#250](https://github.com/defenseunicorns/terraform-provider-uds/issues/250)) ([68046d8](https://github.com/defenseunicorns/terraform-provider-uds/commit/68046d83fe97291df6ce6ebbf2b0f8d935b30ca6))

## [0.3.5](https://github.com/defenseunicorns/terraform-provider-uds/compare/v0.3.4...v0.3.5) (2026-05-15)


### Bug Fixes

* **deps:** update zarf to v0.76.0 ([#222](https://github.com/defenseunicorns/terraform-provider-uds/issues/222)) ([2101dd7](https://github.com/defenseunicorns/terraform-provider-uds/commit/2101dd7c80c25fe92e5063ce241f01ce59f6bc1c))


### Miscellaneous

* **config:** migrate config renovate.json ([#218](https://github.com/defenseunicorns/terraform-provider-uds/issues/218)) ([4c7775b](https://github.com/defenseunicorns/terraform-provider-uds/commit/4c7775ba54ebf7430510bce5b2b710a59cc9a81d))
* **deps:** update dependency defenseunicorns/uds-cli to v0.31.0 ([#223](https://github.com/defenseunicorns/terraform-provider-uds/issues/223)) ([54b5a57](https://github.com/defenseunicorns/terraform-provider-uds/commit/54b5a570bdf82f8b69f7c760dafeebd1ea86bf3d))
* **deps:** update github actions to v5 ([#211](https://github.com/defenseunicorns/terraform-provider-uds/issues/211)) ([f8bd29b](https://github.com/defenseunicorns/terraform-provider-uds/commit/f8bd29b6c7098db88465bcee4334febce0c630b4))
* **deps:** update github-actions ([#207](https://github.com/defenseunicorns/terraform-provider-uds/issues/207)) ([b8264ba](https://github.com/defenseunicorns/terraform-provider-uds/commit/b8264ba9ad508542d391d03d87f5083226df22e3))
* **deps:** update github-actions ([#221](https://github.com/defenseunicorns/terraform-provider-uds/issues/221)) ([293fe79](https://github.com/defenseunicorns/terraform-provider-uds/commit/293fe7923cacab7710afeaf4fbe1dd8b50f1fa4b))
* **deps:** update github-actions to v21 ([#219](https://github.com/defenseunicorns/terraform-provider-uds/issues/219)) ([f879a5a](https://github.com/defenseunicorns/terraform-provider-uds/commit/f879a5a417a032883e558b296409345ae6f0deec))

## [0.3.4](https://github.com/defenseunicorns/terraform-provider-uds/compare/v0.3.3...v0.3.4) (2026-05-01)


### Bug Fixes

* **deps:** update go-dependencies ([#213](https://github.com/defenseunicorns/terraform-provider-uds/issues/213)) ([a7e952e](https://github.com/defenseunicorns/terraform-provider-uds/commit/a7e952e459ef631bc555d9046a1b75dfb6ed8c1d))
* **deps:** update zarf to v0.75.1 ([#215](https://github.com/defenseunicorns/terraform-provider-uds/issues/215)) ([3404357](https://github.com/defenseunicorns/terraform-provider-uds/commit/340435735cfadb99137dfa5c640b4ba3a8e57752))


### Miscellaneous

* **deps:** update dependency defenseunicorns/uds-cli to v0.30.4 ([#216](https://github.com/defenseunicorns/terraform-provider-uds/issues/216)) ([c317a5c](https://github.com/defenseunicorns/terraform-provider-uds/commit/c317a5c9aef805111089a4e2651ece878a0acac1))
* **deps:** update dependency defenseunicorns/uds-k3d to v0.20.0 ([#210](https://github.com/defenseunicorns/terraform-provider-uds/issues/210)) ([2acb8a8](https://github.com/defenseunicorns/terraform-provider-uds/commit/2acb8a8a2ec6502ef48341680d20211c70a55784))
* **deps:** update go dependencies to v1.3.2 ([#208](https://github.com/defenseunicorns/terraform-provider-uds/issues/208)) ([275f914](https://github.com/defenseunicorns/terraform-provider-uds/commit/275f914312a1629b214236eba26b474abd7dae67))

## [0.3.3](https://github.com/defenseunicorns/terraform-provider-uds/compare/v0.3.2...v0.3.3) (2026-04-17)


### Bug Fixes

* **deps:** update go dependencies to v4.1.4 ([#202](https://github.com/defenseunicorns/terraform-provider-uds/issues/202)) ([04caa41](https://github.com/defenseunicorns/terraform-provider-uds/commit/04caa4109e46fc66eeac26db4e2ccd7a872c5630))
* **deps:** update zarf to v0.75.0 ([#204](https://github.com/defenseunicorns/terraform-provider-uds/issues/204)) ([79d86ed](https://github.com/defenseunicorns/terraform-provider-uds/commit/79d86ed545007d3729441190af65a2627bde2c82))


### Miscellaneous

* **deps:** update dependency defenseunicorns/uds-cli to v0.30.3 ([#205](https://github.com/defenseunicorns/terraform-provider-uds/issues/205)) ([51e714a](https://github.com/defenseunicorns/terraform-provider-uds/commit/51e714adb9469122335b6b27f845215e2d4a04fd))
* **deps:** update github actions to v0.30.3 ([#206](https://github.com/defenseunicorns/terraform-provider-uds/issues/206)) ([07bb566](https://github.com/defenseunicorns/terraform-provider-uds/commit/07bb5668a77865b4b7203d6dc89f0c52551e7079))
* **deps:** update github-actions ([#201](https://github.com/defenseunicorns/terraform-provider-uds/issues/201)) ([542406c](https://github.com/defenseunicorns/terraform-provider-uds/commit/542406ca813565f8c92939d33a5ee390cde79843))

## [0.3.2](https://github.com/defenseunicorns/terraform-provider-uds/compare/v0.3.1...v0.3.2) (2026-04-09)


### Bug Fixes

* **deps:** update zarf to v0.74.2 ([#198](https://github.com/defenseunicorns/terraform-provider-uds/issues/198)) ([dc43720](https://github.com/defenseunicorns/terraform-provider-uds/commit/dc43720a1e0425b46b395168f25db71bc840df16))


### Miscellaneous

* **deps:** update dependency defenseunicorns/uds-cli to v0.30.2 ([#200](https://github.com/defenseunicorns/terraform-provider-uds/issues/200)) ([f374d6d](https://github.com/defenseunicorns/terraform-provider-uds/commit/f374d6d195b8715771cc8c3f8ec2d13db38ef2db))
* **deps:** update github actions to v0.30.2 ([#197](https://github.com/defenseunicorns/terraform-provider-uds/issues/197)) ([cd78b21](https://github.com/defenseunicorns/terraform-provider-uds/commit/cd78b21c1b1b89026a0d23268ac9870dde4297e7))

## [0.3.1](https://github.com/defenseunicorns/terraform-provider-uds/compare/v0.3.0...v0.3.1) (2026-04-03)


### Bug Fixes

* **deps:** update go-dependencies ([#183](https://github.com/defenseunicorns/terraform-provider-uds/issues/183)) ([358d744](https://github.com/defenseunicorns/terraform-provider-uds/commit/358d74413afff97e6b24f0b20029ced8959bdc21))
* **deps:** update zarf to v0.74.1 ([#194](https://github.com/defenseunicorns/terraform-provider-uds/issues/194)) ([0144b8b](https://github.com/defenseunicorns/terraform-provider-uds/commit/0144b8b14016eff391df452c7040a5230c4b1042))


### Miscellaneous

* **deps:** update dependency defenseunicorns/uds-cli to v0.30.1 ([#195](https://github.com/defenseunicorns/terraform-provider-uds/issues/195)) ([2fe5a03](https://github.com/defenseunicorns/terraform-provider-uds/commit/2fe5a0374565fc2bbca4323dd5f6acef4e1fe6d3))
* **deps:** update github-actions ([#196](https://github.com/defenseunicorns/terraform-provider-uds/issues/196)) ([63aa247](https://github.com/defenseunicorns/terraform-provider-uds/commit/63aa247d7ca3df707165aeb1a24e00f020d2f1d3))

## [0.3.0](https://github.com/defenseunicorns/terraform-provider-uds/compare/v0.2.2...v0.3.0) (2026-03-20)


### Features

* force helm ssa conflicts provider flag with zarf v0.74.0 ([#191](https://github.com/defenseunicorns/terraform-provider-uds/issues/191)) ([98b58cd](https://github.com/defenseunicorns/terraform-provider-uds/commit/98b58cd9ec632ffea9f92bd6f1da6f9cebe70953))
* return all variables set during package deploy in `set_variables` attribute for uds_package ([#190](https://github.com/defenseunicorns/terraform-provider-uds/issues/190)) ([8c94a8d](https://github.com/defenseunicorns/terraform-provider-uds/commit/8c94a8d584acc0fd1982b3475468401a6df10795))
* return variables set in package deploy actions for `uds_package` resource ([#175](https://github.com/defenseunicorns/terraform-provider-uds/issues/175)) ([d973bfc](https://github.com/defenseunicorns/terraform-provider-uds/commit/d973bfca43f6e4ae7e6a380938424f8c744afc04))


### Miscellaneous

* **deps:** update github-actions ([#181](https://github.com/defenseunicorns/terraform-provider-uds/issues/181)) ([44b06ac](https://github.com/defenseunicorns/terraform-provider-uds/commit/44b06ac0924893d26202f3b07db173424ab48b19))
* remove invalid/flaky unit test for different-cased map keys in set variables returned from deploy ([#192](https://github.com/defenseunicorns/terraform-provider-uds/issues/192)) ([49873a6](https://github.com/defenseunicorns/terraform-provider-uds/commit/49873a68d68c09d68d0400db6a7411942b83ff4d))

## [0.2.2](https://github.com/defenseunicorns/terraform-provider-uds/compare/v0.2.1...v0.2.2) (2026-03-05)


### Bug Fixes

* regression that blocks non-k8s packages from deploying ([#179](https://github.com/defenseunicorns/terraform-provider-uds/issues/179)) ([b3bbeaa](https://github.com/defenseunicorns/terraform-provider-uds/commit/b3bbeaad69f2a84772132549e1331dc44311cfd0))


### Miscellaneous

* **deps:** update github actions to 88cf7cc ([#178](https://github.com/defenseunicorns/terraform-provider-uds/issues/178)) ([2913eb7](https://github.com/defenseunicorns/terraform-provider-uds/commit/2913eb7f0a54a549c3c78b45d7b4e2a28c04a5a9))

## [0.2.1](https://github.com/defenseunicorns/terraform-provider-uds/compare/v0.2.0...v0.2.1) (2026-03-04)


### Bug Fixes

* **deps:** update go-dependencies ([#172](https://github.com/defenseunicorns/terraform-provider-uds/issues/172)) ([656b512](https://github.com/defenseunicorns/terraform-provider-uds/commit/656b51286a7076a9b317ecc4c1fc542e37eda6d6))
* **deps:** update zarf to v0.73.1 ([#176](https://github.com/defenseunicorns/terraform-provider-uds/issues/176)) ([5a0f177](https://github.com/defenseunicorns/terraform-provider-uds/commit/5a0f177deb52ce360deaeb740bb8e498104d61d5))


### Miscellaneous

* **deps:** update dependency defenseunicorns/uds-cli to v0.28.4 ([#170](https://github.com/defenseunicorns/terraform-provider-uds/issues/170)) ([ac03a96](https://github.com/defenseunicorns/terraform-provider-uds/commit/ac03a96d92d89e011ec4f7f224d3ce1720280429))
* **deps:** update github-actions ([#168](https://github.com/defenseunicorns/terraform-provider-uds/issues/168)) ([37cc4fd](https://github.com/defenseunicorns/terraform-provider-uds/commit/37cc4fd662073998d826479a4c5682f15e7bad38))
* **deps:** update github-actions to v7 ([#165](https://github.com/defenseunicorns/terraform-provider-uds/issues/165)) ([29988d1](https://github.com/defenseunicorns/terraform-provider-uds/commit/29988d19e7838f9e338bb9a181a71cc49d9af939))

## [0.2.0](https://github.com/defenseunicorns/terraform-provider-uds/compare/v0.1.6...v0.2.0) (2026-02-23)


### Features

* import uds_package by ID ([#155](https://github.com/defenseunicorns/terraform-provider-uds/issues/155)) ([f959433](https://github.com/defenseunicorns/terraform-provider-uds/commit/f959433706486f6b8b76e0efe9cf6037984996c7))


### Bug Fixes

* **deps:** update zarf to v0.72.0 ([#157](https://github.com/defenseunicorns/terraform-provider-uds/issues/157)) ([0ec10a1](https://github.com/defenseunicorns/terraform-provider-uds/commit/0ec10a198a179c565faab371dd072587585dc165))
* **deps:** update zarf to v0.73.0 ([#164](https://github.com/defenseunicorns/terraform-provider-uds/issues/164)) ([d52e330](https://github.com/defenseunicorns/terraform-provider-uds/commit/d52e330bd8c741e7faf347e5def79df237a83be6))
* enable destruction of package resources using namespace overrides ([#167](https://github.com/defenseunicorns/terraform-provider-uds/issues/167)) ([c8c8add](https://github.com/defenseunicorns/terraform-provider-uds/commit/c8c8add84e0eaf55985f272e960a75393841b88c))
