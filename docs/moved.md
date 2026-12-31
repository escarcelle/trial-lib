# The new names

These libraries lay in the repository `cplieger/go` and were imported from `github.com/cplieger/go`. They lie in `escarcelle/lib` now and are imported from `go.escarcelle.dev`. The old names go on building at the versions they have. New versions come under the new names.

What a package does and what its functions are called is the same as before. Only the names change:

1. Replace each import path by the table. The new ones have no `/v2` or `/v3`.
2. In `go.mod`, replace each old module by the new one, and run `go mod tidy`. Do it for all of them at once. A program that holds both names of one package has two of it, and their types do not fit each other.
3. Take the newest version of each. The numbers begin anew.

| Old import | New import | Module |
| --- | --- | --- |
| `github.com/cplieger/go/apptest` | `go.escarcelle.dev/apptest` | `go.escarcelle.dev/apptest` |
| `github.com/cplieger/go/callgate/callwire` | `go.escarcelle.dev/web/callwire` | `go.escarcelle.dev/web` |
| `github.com/cplieger/go/callgate` | `go.escarcelle.dev/outbound/callgate` | `go.escarcelle.dev/outbound` |
| `github.com/cplieger/go/chartdata` | `go.escarcelle.dev/chartdata` | `go.escarcelle.dev/chartdata` |
| `github.com/cplieger/go/core` | `go.escarcelle.dev/core` | `go.escarcelle.dev/core` |
| `github.com/cplieger/go/health` | `go.escarcelle.dev/process/health` | `go.escarcelle.dev/process` |
| `github.com/cplieger/go/httpcache` | `go.escarcelle.dev/outbound/httpcache` | `go.escarcelle.dev/outbound` |
| `github.com/cplieger/go/httpclient` | `go.escarcelle.dev/outbound/httpclient` | `go.escarcelle.dev/outbound` |
| `github.com/cplieger/go/httpserver` | `go.escarcelle.dev/web/httpserver` | `go.escarcelle.dev/web` |
| `github.com/cplieger/go/httpwire` | `go.escarcelle.dev/web/httpwire` | `go.escarcelle.dev/web` |
| `github.com/cplieger/go/keyenc` | `go.escarcelle.dev/core/keyenc` | `go.escarcelle.dev/core` |
| `github.com/cplieger/go/kirocli` | `go.escarcelle.dev/kirocli` | `go.escarcelle.dev/kirocli` |
| `github.com/cplieger/go/measure` | `go.escarcelle.dev/process/measure` | `go.escarcelle.dev/process` |
| `github.com/cplieger/go/ownersock` | `go.escarcelle.dev/process/ownersock` | `go.escarcelle.dev/process` |
| `github.com/cplieger/go/proxyrule` | `go.escarcelle.dev/outbound/proxyrule` | `go.escarcelle.dev/outbound` |
| `github.com/cplieger/go/scheduler` | `go.escarcelle.dev/process/scheduler` | `go.escarcelle.dev/process` |
| `github.com/cplieger/go/sqlitestore` | `go.escarcelle.dev/sqlitestore` | `go.escarcelle.dev/sqlitestore` |
| `github.com/cplieger/go/sse` | `go.escarcelle.dev/web/sse` | `go.escarcelle.dev/web` |
| `github.com/cplieger/go/ssrf` | `go.escarcelle.dev/outbound/ssrf` | `go.escarcelle.dev/outbound` |
| `github.com/cplieger/go/storewire` | `go.escarcelle.dev/storewire` | `go.escarcelle.dev/storewire` |
| `github.com/cplieger/go/textfold` | `go.escarcelle.dev/textfold` | `go.escarcelle.dev/textfold` |
| `github.com/cplieger/go/toast` | `go.escarcelle.dev/toast` | `go.escarcelle.dev/toast` |
| `github.com/cplieger/go/unpack` | `go.escarcelle.dev/unpack` | `go.escarcelle.dev/unpack` |
| `github.com/cplieger/go/webhook` | `go.escarcelle.dev/outbound/webhook` | `go.escarcelle.dev/outbound` |
| `github.com/cplieger/go/webpush` | `go.escarcelle.dev/outbound/webpush` | `go.escarcelle.dev/outbound` |
| `github.com/cplieger/go/wiregen` | `go.escarcelle.dev/wiregen` | `go.escarcelle.dev/wiregen` |
| `github.com/cplieger/go/yamlenv` | `go.escarcelle.dev/yamlenv` | `go.escarcelle.dev/yamlenv` |

`github.com/cplieger/go/webbundle` has no new name. Its last version stays where it is.
