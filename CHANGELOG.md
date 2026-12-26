# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## 0.8.0 (2026-12-25)
### Minor Changes
- chore: Updating generated SDK to match latest OpenAPI spec ([#41](https://github.com/Tohaker/omada-go-sdk/pull/41) by @github-actions[bot])

## 0.7.0 (2026-12-19)
### Minor Changes
- chore: Updating generated SDK to match latest OpenAPI spec ([#35](https://github.com/Tohaker/omada-go-sdk/pull/35) by @github-actions[bot])

## 0.6.0 (2026-07-20)
### Minor Changes
- chore: Updating generated SDK to match latest OpenAPI spec ([#29](https://github.com/Tohaker/omada-go-sdk/pull/29) by @github-actions[bot])

## 0.5.0 (2026-05-24)
### Minor Changes
- chore: Updating generated SDK to match latest OpenAPI spec ([#23](https://github.com/Tohaker/omada-go-sdk/pull/23) by @github-actions[bot])

## 0.4.0 (2026-04-11)
### Minor Changes
- feat: Updating spec to latest remote version ([#16](https://github.com/Tohaker/omada-go-sdk/pull/16) by @Tohaker)

### Patch Changes
- fix: Making fields in DstTimeDTO schema optional ([#20](https://github.com/Tohaker/omada-go-sdk/pull/20) by @Tohaker)

## 0.3.1 (2026-04-06)
### Patch Changes
- chore: Publishing tags compatible with go modules

## 0.3.0 (2026-04-06)
### Minor Changes
- feat: Patch CreateNewSite to return correct API response ([#13](https://github.com/Tohaker/omada-go-sdk/pull/13) by @Tohaker)

## 0.2.1 (2026-04-05)
### Patch Changes
- ci: Adding changeset management process and using makefile to build project ([#9](https://github.com/Tohaker/omada-go-sdk/pull/9) by @Tohaker)

## 0.2.0 (2026-04-03)
### Added
- Documentation is now available at https://tohaker.github.io/omada-go-sdk

### Changed
- SDK is now generated with `openapi-generator-cli` v7.21.0
- Multipart requests now defer the closing of files when calling the `addFile` method.

## 0.1.0 (2026-03-29)
### Added
- Initial generation of Omada SDK from source
- Created Auth spec to fill the gaps in the original source spec
