# laravel-go-credit-card

Go port of laravel-validation-rules/credit-card: validate card numbers, expiration dates and CVC codes.

This package follows the bowerbird-si [package standards](https://github.com/bowerbird-si/package-kit/blob/23086d6ac61598f9590b1d93d0cfd0ee86e18a1d/STANDARDS.md)
at the kit commit pinned in `kit.toml`. The skills in `.agents/skills/` teach the workflows; read the
matching one before you start:

| Task | Skill |
| --- | --- |
| Port an ability, build order, tandem ports | `port-package` |
| Conformance cases, fixtures, `parity.toml` | `php-parity` |
| A new release of laravel-validation-rules/credit-card | `track-upstream` |
| `docs/` | `package-docs` |
| The README, badges, claims | `readme` |
| Version bumps, changelog, deprecations | `versioning` |
| Releases | `release-package` |
| Review before a release | `review-port` |
| Kit upgrades | `adopt-kit` |
| Outside issues and pull requests | `triage-contributions` |
| Framework gaps | `upstream-contribution` |

## Rules

- `scripts/kit ci` passes before every pull request.
- Every public item has a doc comment naming the PHP equivalent, with an example.
- PHP is the oracle. This repository follows the fixtures of `bowerbird-si/laravel-rust-credit-card`:
  `scripts/kit parity sync` copies them into `testdata/conformance`; they are never edited or regenerated here.
- laravel-validation-rules/credit-card is Apache-2.0. This is an independent implementation: never read,
  copy, translate or adapt its source. Work from `design/SPEC.md`, public specifications and the fixtures.
  Never port from php-src.
- Vendored skills in `.agents/skills/` are never edited here; `kit upgrade` replaces them.
- No telemetry, no network calls the package's purpose doesn't need.
- Maintainers' commits and pull requests carry no AI attribution: no `Co-Authored-By:` trailer naming an AI
  tool and no "Generated with …" line. `.claude/settings.json` turns Claude Code's off, and `oss-check` fails
  such a commit when its Git author name is `Bowerbird SI`. Outside contributions are welcome however they
  were written. When merging one, a maintainer may remove AI attribution from a message, keeping the original
  author and every human co-author trailer.

## Layout

| Path | What |
| --- | --- |
| `*.go` | The package `creditcard` |
| `docs/` | User documentation, published on oss.bowerbird.si |
| `design/` | Specs, decisions, threat model |
| `testdata/conformance/` | The PHP parity fixtures, copied from the Rust port (the owner) |
| `parity.toml` | The coverage matrix |
| `design/SPEC.md` | The specification the implementation follows (prose, no code) |
| `kit.toml` | The kit pin and settings |
