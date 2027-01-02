# process

[![Go Reference](https://pkg.go.dev/badge/github.com/escarcelle/trial-lib/process.svg)](https://pkg.go.dev/github.com/escarcelle/trial-lib/process) [![Go version](https://img.shields.io/github/go-mod/go-version/escarcelle/lib?filename=process%2Fgo.mod)](https://github.com/escarcelle/lib/blob/dev/process/go.mod)

process is one Go module for a program that runs for months in a container: whether it is healthy, what it measures, when its jobs start and who may give it orders on its own machine. It supports Linux only.

Each part is a package of its own and can be used alone. They use the standard library and [core](../core) alone. They are licensed under Apache-2.0.

## Install

```sh
go get github.com/escarcelle/trial-lib/process@latest
```

Your program holds only the packages you import.

## Packages

| Package | What it does |
| --- | --- |
| [`health`](health) | Gives the app one health verdict, at `GET /healthz` and for Docker, without a shell in the image, and the list of what is wrong now |
| [`measure`](measure) | Serves Prometheus metrics, each declared once with its unit |
| [`scheduler`](scheduler) | Starts a job on an interval or on a trigger from outside, never twice at the same time |
| [`ownersock`](ownersock) | Opens an admin socket that only programs of the app's own user can reach |

Each package has a page of its own, with its log lines and errors, and lists its changes in `docs/migrating.md`.

## Coming from the old names

These packages were Go modules of their own below `github.com/cplieger/go`. [The table of names](../docs/moved.md) has the new name of each.

## Contributing

Issues and pull requests are welcome. The [shared contributing rules](https://github.com/escarcelle/.github/blob/main/CONTRIBUTING.md) apply. What belongs in process is about the running program itself, and needs neither the network nor a web page. A test holds that.

## Disclaimer

This project is built with care and follows security best practices, but it is intended for personal / self-hosted use. No guarantees of fitness for production environments. Use at your own risk.

This project was built with AI assistance. The human maintainer defines architecture, supervises implementation, and makes all final decisions.

## License

Apache-2.0. See [LICENSE](LICENSE). Third-party attributions are in [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).
