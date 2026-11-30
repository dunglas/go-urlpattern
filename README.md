# Go URL Pattern

[![Go Reference](https://pkg.go.dev/badge/github.com/dunglas/go-urlpattern.svg)](https://pkg.go.dev/github.com/dunglas/go-urlpattern)
[![Coverage Status](https://coveralls.io/repos/github/dunglas/go-urlpattern/badge.svg)](https://coveralls.io/github/dunglas/go-urlpattern)

A spec-compliant implementation of [the WHATWG URL Pattern Living Standard](https://urlpattern.spec.whatwg.org/)
written in [Go](https://go.dev).

Tested with [web-platform-test](https://web-platform-tests.org) test suite.

## Docs

[Read the docs on Go Packages](https://pkg.go.dev/github.com/dunglas/go-urlpattern).

## Untrusted patterns

Regexp groups such as `:id(\d+)` compile to Go regular expressions whose size and matching time can grow much faster than the pattern itself.
For patterns from untrusted sources, set `Options.Untrusted`: it refuses patterns or base URLs longer than `MaxUntrustedLength` and regexp groups whose cost can grow faster than their length (inline flags like `(?i)` and alternations or repetitions inside counted repetitions are refused, while `Options.IgnoreCase` stays supported), keeping common ones such as `(\d+)`, `(news|alerts)` or `([0-9a-f]{8})`.
These safeguards may change in any release, with no backward compatibility promise.
Each pattern's cost then grows linearly with its length, so also bound how many patterns you compile, or their total length.
Set `Options.RejectRegexpGroups` instead to refuse all regexp groups, as RFC 9842 requires.

## Limitations

* Some [advanced unicode features (JavaScript's `v` mode)](https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/RegExp/unicodeSets) are not supported, because they are not supported by Go regular expressions.

## Credits

Created by [Kévin Dunglas](https://dunglas.fr).

Sponsored by:

* [Mercure.rocks](https://mercure.rocks)
* [Les-Tilleuls.coop](https://les-tilleuls.coop)
