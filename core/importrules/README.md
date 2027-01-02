# importrules

[![Go Reference](https://pkg.go.dev/badge/github.com/escarcelle/trial-lib/core/importrules.svg)](https://pkg.go.dev/github.com/escarcelle/trial-lib/core/importrules) [![Go version](https://img.shields.io/github/go-mod/go-version/escarcelle/lib?filename=core%2Fgo.mod)](https://github.com/escarcelle/lib/blob/dev/core/go.mod)

importrules holds the package imports of your Go module to rules that you write in a test. It supports Linux only.

It replaces the review that has to notice when a package imports what it should not. Only test code imports it, so nothing of it reaches your binary. It uses only the standard library and the `go` command, and is licensed under Apache-2.0.

## Why use it

importrules is built for Go apps and libraries whose packages have borders, such as a core that must not know the web server.

- It parses every source file's imports whatever its build tags, so a file for another OS cannot hide a direct import. An importer pattern that matches nothing fails.
- A rule can look through the dependencies, so a package is found too when another one brings it in.
- Each finding is one test error that names the rule, every finding and not only the first.

## Install

```sh
go get github.com/escarcelle/trial-lib/core@latest
```

## Usage

A pattern starting `./` is a path in your module, `.` is its root package and anything else is an import path. A pattern ending `/...` matches that path and everything beneath it.

```go
func TestImportRules(t *testing.T) {
	pureCore := []string{"./internal/align", "./internal/match"}
	importrules.Check(t, []importrules.Rule{
		importrules.OnlyFrom("./internal/healthmark", ".").Because("only the root starts and stops the health owner"),
		importrules.OnlyImports("./internal/store", "github.com/escarcelle/trial-lib/sqlitestore/...", "github.com/escarcelle/trial-lib/core/slogx"),
		importrules.OnlyFrom("modernc.org/sqlite/...", "github.com/escarcelle/trial-lib/sqlitestore/...").InDependencies(),
		importrules.NeverReach("./internal/store", pureCore...).Production(),
		importrules.NeverReach("github.com/escarcelle/trial-lib/process/scheduler", "./..."),
	}, importrules.WithTags("noui"), importrules.WithGOOS("darwin"))
}
```

A violation reads like this:

```text
importrules: internal/server imports internal/healthmark (rules[0] OnlyFrom: only the root starts and stops the health owner)
importrules: internal/store imports a package outside the module (rules[1] OnlyImports)
importrules: internal/align reaches internal/store through internal/view (rules[3] NeverReach, production)
```

## API

- `importrules.Check` runs `OnlyFrom`, `NotFrom`, `OnlyImports` and `NeverReach` rules, each refined by `Production`, `InDependencies` and `Because`, over the builds `WithTags` and `WithGOOS` add to the default Linux build.

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/escarcelle/trial-lib/core/importrules).

## Unsupported by design

importrules checks imports, not calls or syntax trees.

| Left out | Reason |
| --- | --- |
| Call rules ("only the store calls `Update`") | A call a package must not make is held by a type the package cannot reach: keep the handle unexported in its owning package, or hand a holder a read-only type. Checking calls would need type-checking against export data to hold what a package or type boundary already holds |
| Rules over syntax trees (a raw `http.Client`, a forbidden word) | Each such scan is specific to one app's boundary and stays in that app's tests |
| A register of owners or single writers | Who owns which table is documentation in the app's repository, and the compiler holds a private handle |
| File-grain import rules | Go imports by package, so a rule names packages. Code that only one file may call belongs in a package of its own |

## Documentation

- [Import rules](docs/import-rules.md) describes each rule, the builds `Check` lists and what it reports.

## Contributing

Issues and pull requests are welcome. The [shared contributing rules](https://github.com/escarcelle/.github/blob/main/CONTRIBUTING.md) apply. Each case lives in the planted modules under `testdata`, whose module files are named `go.mod.planted`. A file named `go.mod` there would make the directory a module of its own, which the module zip leaves out, so the self-test would fail from the module cache. A change to a check updates `docs/import-rules.md` in the same change.

## Disclaimer

This project is built with care and follows security best practices, but it is intended for personal / self-hosted use. No guarantees of fitness for production environments. Use at your own risk.

This project was built with AI assistance. The human maintainer defines architecture, supervises implementation, and makes all final decisions.

## License

Apache-2.0. See [LICENSE](../LICENSE).
