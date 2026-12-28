# Changelog

All notable changes to this package. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow the package standards'
versioning rules: while the version is `0.x`, a minor release may break, a patch never does.

## [Unreleased]

## [0.4.0] - 2026-12-28

Requires `go.laravel.com` v0.7.0 (was v0.4.0).

### Changed

- **Breaking:** requires `go.laravel.com` v0.7.0 (was v0.4.0).

### Migration from 0.3

Before, your application's `go.mod` listed:

```go
require (
    github.com/bowerbird-si/laravel-go-credit-card v0.3.0
    go.laravel.com v0.4.0
)
```

Update both dependencies:

```sh
go get go.laravel.com@v0.7.0 github.com/bowerbird-si/laravel-go-credit-card@v0.4.0
go mod tidy
```

After, your `go.mod` should list:

```go
require (
    github.com/bowerbird-si/laravel-go-credit-card v0.4.0
    go.laravel.com v0.7.0
)
```

No package API changes are needed.

## [0.3.0] - 2026-12-17

Requires `go.laravel.com` v0.4.0 (was v0.3.0).

### Changed

- **Breaking:** requires `go.laravel.com` v0.4.0 (was v0.3.0).

### Migration from 0.2

Before, your application's `go.mod` listed:

```go
require (
    github.com/bowerbird-si/laravel-go-credit-card v0.2.0
    go.laravel.com v0.3.0
)
```

Update both dependencies:

```sh
go get go.laravel.com@v0.4.0 github.com/bowerbird-si/laravel-go-credit-card@v0.3.0
go mod tidy
```

After, your `go.mod` should list:

```go
require (
    github.com/bowerbird-si/laravel-go-credit-card v0.3.0
    go.laravel.com v0.4.0
)
```

No package API changes are needed.

## [0.2.0] - 2026-12-11

Requires go.laravel.com v0.3.0 (was v0.2.0).

### Changed

- **Breaking:** requires `go.laravel.com` v0.3.0 (was v0.2.0).

### Migration from 0.1

Before:

```go
require (
    github.com/bowerbird-si/laravel-go-credit-card v0.1.0
    go.laravel.com v0.2.0
)
```

After:

```go
require (
    github.com/bowerbird-si/laravel-go-credit-card v0.2.0
    go.laravel.com v0.3.0
)
```

To update both requirements, run:

```shellscript
go get github.com/bowerbird-si/laravel-go-credit-card@v0.2.0 go.laravel.com@v0.3.0
go mod tidy
```

No package API or configuration changes are required.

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
