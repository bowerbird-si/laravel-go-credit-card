# Getting started

This page will show how to add laravel-go-credit-card to a project; the package is specified but not
implemented yet, so there is nothing to install.

## Status

The repository holds three things, and no implementation:

- `design/SPEC.md` says exactly what the package must do, in prose: the values it accepts, the fifteen
  card brands and how a number is matched to one, the checks and their outcomes, the five validation
  rules for Laravel for Go, and the intended differences from the PHP package.
- `parity.toml` lists the 42 abilities of the PHP package that this port must account for.
- `testdata/conformance` holds 587 fixtures that the PHP package itself produced, copied from the Rust
  port, which owns and regenerates them.

## When it can be used

A first release needs every ability to be covered by tests or to be a reviewed, documented difference.
This page will then carry the install command and a first example that compiles in CI.

## More

- [Migrating from PHP](migrating-from-php.md)
- The [README](https://github.com/bowerbird-si/laravel-go-credit-card) for the parity table and the
  intended differences.
