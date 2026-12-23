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
For patterns from untrusted sources, set `Options.Untrusted`. It refuses patterns or base URLs longer than `MaxUntrustedLength`, components with more than 32 groups (wildcards included), and regexp groups whose cost can grow faster than their length:

* Unicode classes such as `\p{L}`, which span hundreds of ranges in a few bytes
* inline flags such as `(?i)`, and anchors
* `\Q…\E` quotes
* counted repetitions above 16, or with a maximum such as `{2,4}` (write `\d\d\d?\d?`)
* repetitions, alternations or empty matches inside a counted repetition

Other groups keep working, including non-ASCII characters and classes written out, such as `(\d+)`, `(news|alerts)`, `([0-9a-f]{8})` or `([^/]+)`, and `Options.IgnoreCase` still applies.
These safeguards may change in any release, with no backward compatibility promise.
Each pattern then costs time and memory linear in its length, so also bound how many patterns you compile, or their total length.
Set `Options.RejectRegexpGroups` instead to refuse all regexp groups, as RFC 9842 requires.

## Limitations

* Some [advanced unicode features (JavaScript's `v` mode)](https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/RegExp/unicodeSets) are not supported, because they are not supported by Go regular expressions.

## Credits

Created by [Kévin Dunglas](https://dunglas.fr).

Sponsored by:

* [Mercure.rocks](https://mercure.rocks)
* [Les-Tilleuls.coop](https://les-tilleuls.coop)
