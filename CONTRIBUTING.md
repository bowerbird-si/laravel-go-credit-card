# Contributing to laravel-go-credit-card

Thank you for helping. Every kind of contribution is welcome: bug reports, reproductions, failing tests,
parity cases, docs and typo fixes, and new features. Small pull requests are fine.

The general guide is the kit's
[CONTRIBUTING.md](https://github.com/bowerbird-si/package-kit/blob/046431d9881ecb6df5c1f49927120ac78da2af93/CONTRIBUTING.md), and the rules
are the [package standards](https://github.com/bowerbird-si/package-kit/blob/046431d9881ecb6df5c1f49927120ac78da2af93/STANDARDS.md). This
page adds what is specific to this package.

## AI-assisted contributions

Pull requests written with AI coding agents are welcome, on the same bar as any other: a behaviour change
includes a test, `scripts/kit ci` passes before merge, and the pull request says what you checked and what
happened. A failing test on its own is welcome too.

## Run the checks

```sh
scripts/kit ci          # everything CI runs
scripts/kit ci --list   # the steps; run one with scripts/kit ci <step>
```

You need git, Python 3.11 or newer and Go 1.27 or newer.

## Don't copy laravel-validation-rules/credit-card

laravel-validation-rules/credit-card is licensed under Apache-2.0, and this package is MIT. Never copy, translate
or adapt its code or data. Work from `design/SPEC.md`, public specifications, its documentation and its
observed output (the fixtures). See the Provenance section of the README.

## Change behaviour

This package follows laravel-validation-rules/credit-card, and PHP is the oracle:

1. Make the Go change and its tests, driven by `design/SPEC.md` and the synced fixtures.
2. Mark the ability in `parity.toml`, naming the tests that cover it.

The fixtures are owned by the Rust port of the same package. Propose new cases there, then move the pin in
`parity.toml` and run `scripts/kit parity sync`. Never edit the copies in `testdata/conformance` by hand.

## Commits and pull requests

Conventional Commits (`fix: …`, `feat(config): …`, `feat!: …` for a breaking change). Describe what you
changed and how you tested it. A breaking change also adds a **Breaking:** line to `CHANGELOG.md`.

If your first CI run is waiting for approval, a maintainer will review it; you don't need to resubmit. A
maintainer reviews every pull request. If you aren't sure where to start, open an issue first.
