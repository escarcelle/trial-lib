# outbound

[![Go Reference](https://pkg.go.dev/badge/github.com/escarcelle/trial-lib/outbound.svg)](https://pkg.go.dev/github.com/escarcelle/trial-lib/outbound) [![Go version](https://img.shields.io/github/go-mod/go-version/escarcelle/lib?filename=outbound%2Fgo.mod)](https://github.com/escarcelle/lib/blob/dev/outbound/go.mod)

outbound is one Go module for the calls your app makes to other services: over a flaky network, to an address a stranger gave, or with a credential that must not leak. It supports Linux only.

Each part is a package of its own and can be used alone. They use the standard library, `golang.org/x/net`, `golang.org/x/text` and [core](../core), and nothing that answers requests. They are licensed under Apache-2.0.

## Install

```sh
go get github.com/escarcelle/trial-lib/outbound@latest
```

Your program holds only the packages you import.

## Packages

| Package | What it does |
| --- | --- |
| [`httpclient`](httpclient) | Makes HTTP calls survive flaky servers, with retries, backoff and `Retry-After` built in |
| [`callgate`](callgate) | Sends every call to one service through one gate, which waits out a rate limit and stops sending a refused credential |
| [`ssrf`](ssrf) | Keeps your calls off private networks and cloud metadata, for a URL that somebody else gave |
| [`httpcache`](httpcache) | Answers a repeated `GET` from memory when the server says that nothing changed |
| [`proxyrule`](proxyrule) | Tells whether a forward proxy URL from a setting can be used |
| [`webhook`](webhook) | Sends one message to a chat, a phone service or a program, as a JSON file describes it |
| [`webpush`](webpush) | Sends a notification to the browsers of the people who use your app |

Each package has a page of its own, with its log lines and errors, and lists its changes in `docs/migrating.md`.

## Coming from the old names

These packages were Go modules of their own below `github.com/cplieger/go`. [The table of names](../docs/moved.md) has the new name of each.

## Contributing

Issues and pull requests are welcome. The [shared contributing rules](https://github.com/escarcelle/.github/blob/main/CONTRIBUTING.md) apply. What belongs in outbound calls another service, and does not answer requests. A test holds that.

## Disclaimer

This project is built with care and follows security best practices, but it is intended for personal / self-hosted use. No guarantees of fitness for production environments. Use at your own risk.

This project was built with AI assistance. The human maintainer defines architecture, supervises implementation, and makes all final decisions.

## License

Apache-2.0. See [LICENSE](LICENSE).
