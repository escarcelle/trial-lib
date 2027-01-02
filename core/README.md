# core

[![Go Reference](https://pkg.go.dev/badge/github.com/escarcelle/trial-lib/core.svg)](https://pkg.go.dev/github.com/escarcelle/trial-lib/core) [![Go version](https://img.shields.io/github/go-mod/go-version/escarcelle/lib?filename=core%2Fgo.mod)](https://github.com/escarcelle/lib/blob/dev/core/go.mod)

core is one Go module with the small building blocks an app needs again and again: safe files, hidden secrets, text from strangers, settings and logs. It supports Linux only.

Each part is a package of its own and can be used alone. All of them use only the standard library and each other, make no network calls and start nothing, but for the two that are made for tests. They are licensed under Apache-2.0.

## Install

```sh
go get github.com/escarcelle/trial-lib/core@latest
```

Your program holds only the packages you import.

## Packages

### What comes from outside

| Package | What it does |
| --- | --- |
| [`textsafe`](textsafe) | Keeps untrusted text from forging your log lines or steering a terminal, and takes your keys out of a text |
| [`urlform`](urlform) | Tells which host a browser opens for an untrusted URL |
| [`jsonx`](jsonx) | Decodes a stranger's JSON within limits, and integers in every form an API sends them |
| [`xmlx`](xmlx) | Caps what an untrusted XML document can cost |
| [`pathinside`](pathinside) | Checks that an untrusted path stays inside its root |
| [`secretscan`](secretscan) | Tells whether a text someone is about to send holds a credential |
| [`ratelimit`](ratelimit) | A token bucket for one loop, such as the one that reads a WebSocket |
| [`keyenc`](keyenc) | Joins untrusted texts into one key that no field can forge, in Go and in [TypeScript](web) |

### What an app holds

| Package | What it does |
| --- | --- |
| [`envx`](envx) | Reads settings from environment variables and Docker secrets |
| [`masked`](masked) | Holds a password or a key so that nothing prints it |
| [`sealed`](sealed) | Keeps the app's key file, and seals cookies and stored secrets under it |
| [`filesafe`](filesafe) | Writes a file whole or not at all, and tells who can read a folder |
| [`keylock`](keylock) | Gives one lock for each key |
| [`memlimit`](memlimit) | Tells Go how much memory the app's container has |
| [`slogx`](slogx) | Sets up `log/slog` the same way in every app |
| [`lifecycle`](lifecycle) | Runs the parts of an app side by side, and stops them in one order |
| [`errcode`](errcode) | Holds the words for what went wrong that a program can read |
| [`systembin`](systembin) | Runs a program of the image, never one from a writable folder |

### For your tests

| Package | What it does |
| --- | --- |
| [`importrules`](importrules) | Holds the package imports of your module to your rules |
| [`fixtures`](fixtures) | Replays recorded answers of another service, and checks them for credentials |

## Upgrading

[Upgrading](docs/migrating.md) lists what a release asks you to change. Each package lists its own changes in `docs/migrating.md`. To see all of them between two versions, run `git diff core/<your version>..core/<new version> -- 'core/**/migrating.md'` in a clone of escarcelle/lib.

## Contributing

Issues and pull requests are welcome. The [shared contributing rules](https://github.com/escarcelle/.github/blob/dev/CONTRIBUTING.md) apply. What belongs in core is small, useful to any app, and uses nothing but the standard library and core itself. A test holds that.

## Disclaimer

This project is built with care and follows security best practices, but it is intended for personal / self-hosted use. No guarantees of fitness for production environments. Use at your own risk.

This project was built with AI assistance. The human maintainer defines architecture, supervises implementation, and makes all final decisions.

## License

Apache-2.0. See [LICENSE](LICENSE). Third-party attributions are in [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).
