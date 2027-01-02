# The new names

These libraries lay in the repository `cplieger/go` and were imported from `github.com/cplieger/go`. They lie in `escarcelle/lib` now and are imported from `go.escarcelle.dev`. The old names go on building at the versions they have. New versions come under the new names.

What a package does and what its functions are called is the same as before. Only the names change:

1. Replace each import path by the table. The new ones have no `/v2` or `/v3`.
2. In `go.mod`, replace each old module by the new one, and run `go mod tidy`. Do it for all of them at once. A program that holds both names of one package has two of it, and their types do not fit each other.
3. Take the newest version of each. The numbers begin anew.

| Old import | New import | Module |
| --- | --- | --- |
| `github.com/cplieger/go/apptest/fixtures` | `go.escarcelle.dev/trial-lib/core/fixtures` | `go.escarcelle.dev/trial-lib/core` |
| `github.com/cplieger/go/apptest/importrules` | `go.escarcelle.dev/trial-lib/core/importrules` | `go.escarcelle.dev/trial-lib/core` |
| `github.com/cplieger/go/apptest` | `go.escarcelle.dev/trial-lib/apptest` | `go.escarcelle.dev/trial-lib/apptest` |
| `github.com/cplieger/go/callgate/callwire` | `go.escarcelle.dev/trial-lib/web/callwire` | `go.escarcelle.dev/trial-lib/web` |
| `github.com/cplieger/go/callgate` | `go.escarcelle.dev/trial-lib/outbound/callgate` | `go.escarcelle.dev/trial-lib/outbound` |
| `github.com/cplieger/go/chartdata` | `go.escarcelle.dev/trial-lib/chartdata` | `go.escarcelle.dev/trial-lib/chartdata` |
| `github.com/cplieger/go/core` | `go.escarcelle.dev/trial-lib/core` | `go.escarcelle.dev/trial-lib/core` |
| `github.com/cplieger/go/health` | `go.escarcelle.dev/trial-lib/process/health` | `go.escarcelle.dev/trial-lib/process` |
| `github.com/cplieger/go/httpcache` | `go.escarcelle.dev/trial-lib/outbound/httpcache` | `go.escarcelle.dev/trial-lib/outbound` |
| `github.com/cplieger/go/httpclient` | `go.escarcelle.dev/trial-lib/outbound/httpclient` | `go.escarcelle.dev/trial-lib/outbound` |
| `github.com/cplieger/go/httpserver` | `go.escarcelle.dev/trial-lib/web/httpserver` | `go.escarcelle.dev/trial-lib/web` |
| `github.com/cplieger/go/httpwire` | `go.escarcelle.dev/trial-lib/web/httpwire` | `go.escarcelle.dev/trial-lib/web` |
| `github.com/cplieger/go/keyenc` | `go.escarcelle.dev/trial-lib/core/keyenc` | `go.escarcelle.dev/trial-lib/core` |
| `github.com/cplieger/go/kirocli` | `go.escarcelle.dev/trial-lib/kirocli` | `go.escarcelle.dev/trial-lib/kirocli` |
| `github.com/cplieger/go/measure` | `go.escarcelle.dev/trial-lib/process/measure` | `go.escarcelle.dev/trial-lib/process` |
| `github.com/cplieger/go/ownersock` | `go.escarcelle.dev/trial-lib/process/ownersock` | `go.escarcelle.dev/trial-lib/process` |
| `github.com/cplieger/go/proxyrule` | `go.escarcelle.dev/trial-lib/outbound/proxyrule` | `go.escarcelle.dev/trial-lib/outbound` |
| `github.com/cplieger/go/scheduler` | `go.escarcelle.dev/trial-lib/process/scheduler` | `go.escarcelle.dev/trial-lib/process` |
| `github.com/cplieger/go/sqlitestore` | `go.escarcelle.dev/trial-lib/sqlitestore` | `go.escarcelle.dev/trial-lib/sqlitestore` |
| `github.com/cplieger/go/sse` | `go.escarcelle.dev/trial-lib/web/sse` | `go.escarcelle.dev/trial-lib/web` |
| `github.com/cplieger/go/ssrf` | `go.escarcelle.dev/trial-lib/outbound/ssrf` | `go.escarcelle.dev/trial-lib/outbound` |
| `github.com/cplieger/go/storewire` | `go.escarcelle.dev/trial-lib/storewire` | `go.escarcelle.dev/trial-lib/storewire` |
| `github.com/cplieger/go/textfold` | `go.escarcelle.dev/trial-lib/textfold` | `go.escarcelle.dev/trial-lib/textfold` |
| `github.com/cplieger/go/toast` | `go.escarcelle.dev/trial-lib/toast` | `go.escarcelle.dev/trial-lib/toast` |
| `github.com/cplieger/go/unpack` | `go.escarcelle.dev/trial-lib/unpack` | `go.escarcelle.dev/trial-lib/unpack` |
| `github.com/cplieger/go/webhook` | `go.escarcelle.dev/trial-lib/outbound/webhook` | `go.escarcelle.dev/trial-lib/outbound` |
| `github.com/cplieger/go/webpush` | `go.escarcelle.dev/trial-lib/outbound/webpush` | `go.escarcelle.dev/trial-lib/outbound` |
| `github.com/cplieger/go/wiregen` | `go.escarcelle.dev/trial-lib/wiregen` | `go.escarcelle.dev/trial-lib/wiregen` |
| `github.com/cplieger/go/yamlenv` | `go.escarcelle.dev/trial-lib/yamlenv` | `go.escarcelle.dev/trial-lib/yamlenv` |

`github.com/cplieger/go/webbundle` has no new name. Its last version stays where it is.

## The packages on npm

The TypeScript halves lie in two packages, one for each Go module they belong to. Each old package is a part of one now:

| Old import | New import | Package |
| --- | --- | --- |
| `@cplieger/httpwire` | `@escarcelle/web/httpwire` | `@escarcelle/web` |
| `@cplieger/httpwire/lists` | `@escarcelle/web/httpwire/lists` | `@escarcelle/web` |
| `@cplieger/httpwire/lists/worker` | `@escarcelle/web/httpwire/lists/worker` | `@escarcelle/web` |
| `@cplieger/httpwire/testing` | `@escarcelle/web/httpwire/testing` | `@escarcelle/web` |
| `@cplieger/sse` | `@escarcelle/web/sse` | `@escarcelle/web` |
| `@cplieger/keyenc` | `@escarcelle/core/keyenc` | `@escarcelle/core` |
| `@cplieger/keyenc/sha256` | `@escarcelle/core/keyenc/sha256` | `@escarcelle/core` |

They are on npm alone, and no longer on JSR. Each has the number of its Go module.
