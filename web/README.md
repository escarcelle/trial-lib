# web

[![Go Reference](https://pkg.go.dev/badge/github.com/escarcelle/trial-lib/web.svg)](https://pkg.go.dev/github.com/escarcelle/trial-lib/web) [![Go version](https://img.shields.io/github/go-mod/go-version/escarcelle/lib?filename=web%2Fgo.mod)](https://github.com/escarcelle/lib/blob/dev/web/go.mod)

web is one Go module for an app that answers requests: its ports and certificates, its page, its JSON API and the live events its browser tabs listen to. It supports Linux only.

Each part is a package of its own and can be used alone. They use the standard library, `golang.org/x/net`, `golang.org/x/sync`, and [core](../core), [process](../process), [outbound](../outbound) and [textfold](../textfold) of this repository. They are licensed under Apache-2.0.

## Install

```sh
go get github.com/escarcelle/trial-lib/web@latest
```

Your program holds only the packages you import.

## Packages

| Package | What it does |
| --- | --- |
| [`httpserver`](httpserver) | Opens the app's ports, guards them, and serves its page under a strict Content-Security-Policy |
| [`httpwire`](httpwire) | Declares the JSON API once, as a table of rows, for the handlers, the document and the browser |
| [`sse`](sse) | Keeps browser tabs in step with the server through sleep, reconnects and restarts |
| [`callwire`](callwire) | Answers the refusals of [callgate](../outbound/callgate) through httpwire |

Each package has a page of its own, with its log lines and errors, and lists its changes in `docs/migrating.md`.

The browser halves of httpwire and sse are one npm package, [`@escarcelle/web`](web).

## Coming from the old names

These packages were Go modules of their own below `github.com/cplieger/go`. [The table of names](../docs/moved.md) has the new name of each.

## Contributing

Issues and pull requests are welcome. The [shared contributing rules](https://github.com/escarcelle/.github/blob/main/CONTRIBUTING.md) apply. What belongs in web answers requests. A test holds that.

## Disclaimer

This project is built with care and follows security best practices, but it is intended for personal / self-hosted use. No guarantees of fitness for production environments. Use at your own risk.

This project was built with AI assistance. The human maintainer defines architecture, supervises implementation, and makes all final decisions.

## License

Apache-2.0. See [LICENSE](LICENSE).
