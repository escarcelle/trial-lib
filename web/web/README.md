# @escarcelle/web

> The browser half of a Go app's API: typed errors, lists that stay live, and a Server-Sent-Events client that resumes exactly where it stopped.

The TypeScript half of the Go module [web](https://github.com/escarcelle/lib/tree/dev/web). Each part is an entry of its own, and your bundle holds only what you import. It has no runtime dependencies.

| Entry | What it does |
| --- | --- |
| [`@escarcelle/web/httpwire`](docs/httpwire.md) | Reads the error of a refused request and the instants in an answer, and writes the tag of a conditional save |
| [`@escarcelle/web/httpwire/lists`](docs/httpwire.md) | Keeps the lists on a page the same as on the server |
| [`@escarcelle/web/httpwire/lists/worker`](docs/httpwire.md) | The script that holds one line to the server for all tabs, as an entry of your bundle |
| [`@escarcelle/web/httpwire/testing`](docs/httpwire.md) | A fake server and the cases that a client is held to |
| [`@escarcelle/web/sse`](docs/sse.md) | Reads Server-Sent Events, resumes after a break, and shares one connection between tabs |

## Install

```sh
npm i @escarcelle/web
```

The package ships TypeScript source written to ES2024 (it calls `String.prototype.isWellFormed`), so the project compiling it needs `target` and `lib` at ES2024 or later. A lower `lib` fails with TS2550. It type-checks with `exactOptionalPropertyTypes` and `noUncheckedIndexedAccess` each on or off. It runs on Node.js 22 or later.

The Go module and this package share one version number. npm gets a version only when the browser half has changed, so take the newest npm version that is not above your Go version.

## Usage

```ts
import { decodeEnvelope } from "@escarcelle/web/httpwire";
import { createStream } from "@escarcelle/web/sse";
```

## Coming from the old names

- `@cplieger/httpwire` is `@escarcelle/web/httpwire`, and its `/lists`, `/lists/worker` and `/testing` stand behind that.
- `@cplieger/sse` is `@escarcelle/web/sse`.

Nothing else has changed: each entry exports what the last version under the old name did.

## Disclaimer

This project is built with care and follows security best practices, but it is intended for personal / self-hosted use. No guarantees of fitness for production environments. Use at your own risk.

This project was built with AI assistance. The human maintainer defines architecture, supervises implementation, and makes all final decisions.

## License

Apache-2.0. See [LICENSE](LICENSE). Third-party attributions are in [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).
