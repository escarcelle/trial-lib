# The new names

These libraries lay in the repository `cplieger/go` and were imported from `github.com/cplieger/go`. They lie in `escarcelle/lib` now and are imported from `go.escarcelle.dev`. The old names go on building at the versions they have. New versions come under the new names.

What a package does and what its functions are called is the same as before. Only the names change:

1. Replace each import path by the table. The new ones have no `/v2` or `/v3`.
2. In `go.mod`, replace each old module by the new one, and run `go mod tidy`. Do it for all of them at once. A program that holds both names of one package has two of it, and their types do not fit each other.
3. Take the newest version of each. The numbers begin anew.

| Old import | New import | Module |
| --- | --- | --- |
| `github.com/cplieger/go/apptest/fixtures` | `github.com/escarcelle/trial-lib/core/fixtures` | `github.com/escarcelle/trial-lib/core` |
| `github.com/cplieger/go/apptest/importrules` | `github.com/escarcelle/trial-lib/core/importrules` | `github.com/escarcelle/trial-lib/core` |
| `github.com/cplieger/go/apptest` | `github.com/escarcelle/trial-lib/apptest` | `github.com/escarcelle/trial-lib/apptest` |
| `github.com/cplieger/go/callgate/callwire` | `github.com/escarcelle/trial-lib/web/callwire` | `github.com/escarcelle/trial-lib/web` |
| `github.com/cplieger/go/callgate` | `github.com/escarcelle/trial-lib/outbound/callgate` | `github.com/escarcelle/trial-lib/outbound` |
| `github.com/cplieger/go/chartdata` | `github.com/escarcelle/trial-lib/chartdata` | `github.com/escarcelle/trial-lib/chartdata` |
| `github.com/cplieger/go/core` | `github.com/escarcelle/trial-lib/core` | `github.com/escarcelle/trial-lib/core` |
| `github.com/cplieger/go/health` | `github.com/escarcelle/trial-lib/process/health` | `github.com/escarcelle/trial-lib/process` |
| `github.com/cplieger/go/httpcache` | `github.com/escarcelle/trial-lib/outbound/httpcache` | `github.com/escarcelle/trial-lib/outbound` |
| `github.com/cplieger/go/httpclient` | `github.com/escarcelle/trial-lib/outbound/httpclient` | `github.com/escarcelle/trial-lib/outbound` |
| `github.com/cplieger/go/httpserver` | `github.com/escarcelle/trial-lib/web/httpserver` | `github.com/escarcelle/trial-lib/web` |
| `github.com/cplieger/go/httpwire` | `github.com/escarcelle/trial-lib/web/httpwire` | `github.com/escarcelle/trial-lib/web` |
| `github.com/cplieger/go/keyenc` | `github.com/escarcelle/trial-lib/core/keyenc` | `github.com/escarcelle/trial-lib/core` |
| `github.com/cplieger/go/kirocli` | `github.com/escarcelle/trial-lib/kirocli` | `github.com/escarcelle/trial-lib/kirocli` |
| `github.com/cplieger/go/measure` | `github.com/escarcelle/trial-lib/process/measure` | `github.com/escarcelle/trial-lib/process` |
| `github.com/cplieger/go/ownersock` | `github.com/escarcelle/trial-lib/process/ownersock` | `github.com/escarcelle/trial-lib/process` |
| `github.com/cplieger/go/proxyrule` | `github.com/escarcelle/trial-lib/outbound/proxyrule` | `github.com/escarcelle/trial-lib/outbound` |
| `github.com/cplieger/go/scheduler` | `github.com/escarcelle/trial-lib/process/scheduler` | `github.com/escarcelle/trial-lib/process` |
| `github.com/cplieger/go/sqlitestore` | `github.com/escarcelle/trial-lib/sqlitestore` | `github.com/escarcelle/trial-lib/sqlitestore` |
| `github.com/cplieger/go/sse` | `github.com/escarcelle/trial-lib/web/sse` | `github.com/escarcelle/trial-lib/web` |
| `github.com/cplieger/go/ssrf` | `github.com/escarcelle/trial-lib/outbound/ssrf` | `github.com/escarcelle/trial-lib/outbound` |
| `github.com/cplieger/go/storewire` | `github.com/escarcelle/trial-lib/storewire` | `github.com/escarcelle/trial-lib/storewire` |
| `github.com/cplieger/go/textfold` | `github.com/escarcelle/trial-lib/textfold` | `github.com/escarcelle/trial-lib/textfold` |
| `github.com/cplieger/go/toast` | `github.com/escarcelle/trial-lib/toast` | `github.com/escarcelle/trial-lib/toast` |
| `github.com/cplieger/go/unpack` | `github.com/escarcelle/trial-lib/unpack` | `github.com/escarcelle/trial-lib/unpack` |
| `github.com/cplieger/go/webhook` | `github.com/escarcelle/trial-lib/outbound/webhook` | `github.com/escarcelle/trial-lib/outbound` |
| `github.com/cplieger/go/webpush` | `github.com/escarcelle/trial-lib/outbound/webpush` | `github.com/escarcelle/trial-lib/outbound` |
| `github.com/cplieger/go/wiregen` | `github.com/escarcelle/trial-lib/wiregen` | `github.com/escarcelle/trial-lib/wiregen` |
| `github.com/cplieger/go/yamlenv` | `github.com/escarcelle/trial-lib/yamlenv` | `github.com/escarcelle/trial-lib/yamlenv` |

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
