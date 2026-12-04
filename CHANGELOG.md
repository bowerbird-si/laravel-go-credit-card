# Changelog

All notable changes to this package. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow the package standards'
versioning rules: while the version is `0.x`, a minor release may break, a patch never does.

## [Unreleased]

## [0.1.0] - 2026-12-04

### Added

- Card number, CVC, and expiration checks, with Laravel for Go rules.
- Fifteen card brands and custom brand definitions.
- Parity tests against the recorded PHP fixtures and a checkout redirect test for sensitive fields.
- add Laravel for Go checkout rules
- validate card numbers and expiration details

### Fixed

- align validation with the expanded parity specification
- fail closed on an unconfigured validation rule
