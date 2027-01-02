# fixtures

[![Go Reference](https://pkg.go.dev/badge/github.com/escarcelle/trial-lib/core/fixtures.svg)](https://pkg.go.dev/github.com/escarcelle/trial-lib/core/fixtures) [![Go version](https://img.shields.io/github/go-mod/go-version/escarcelle/lib?filename=core%2Fgo.mod)](https://github.com/escarcelle/lib/blob/dev/core/go.mod)

fixtures replays recorded answers of another service to your Go client's tests, and checks them for credentials. It supports Linux only.

It replaces the answer format, the replay server and the search for keys that each client would otherwise write for itself. Only test code imports it, so nothing of it reaches your binary. It uses only the standard library and is licensed under Apache-2.0.

## Why use it

fixtures is built for Go clients of an API that are tested against what the real service has answered.

- It keeps each recorded answer in one file with its headers, source and date, whatever its body bytes. It replays each answer's recorded status, headers and body through Go's HTTP server, which controls the framing and connection headers, and refuses a committed credential your policy describes.
- A request that has no recorded answer fails the test, which names it by its number.

## Install

```sh
go get github.com/escarcelle/trial-lib/core@latest
```

## Usage

`Load` reads one answer file, `NewReplay` serves answers by route and `Check` holds every committed answer to your upstream's policy.

```go
func TestSystemInfo(t *testing.T) {
	p := fixtures.NewReplay(t, map[string]fixtures.Answer{
		"GET /System/Info": fixtures.Load(t, os.DirFS("testdata/answers"), "system-info.json"),
	})
	client := example.New(p.Server(t).URL, masked.NewSecret("test-key"))
	// call the client, then read p.Requests()
}

func TestRecordedAnswers(t *testing.T) {
	fixtures.Check(t, os.DirFS("testdata/answers"), fixtures.Policy{
		Markers: []string{"x-example-token", "api_key"},
		Fields:  map[string]*regexp.Regexp{"ServerName": regexp.MustCompile(`^server-test$`)},
		Headers: []string{"Content-Type", "Server"},
	})
}
```

A finding reads like this:

```text
fixtures: system-info.json: body byte 812: field ServerName is not its placeholder
fixtures: session.json: request: marker api_key
```

## API

- `fixtures.Answer` is one recorded answer, and `fixtures.Decode`, `fixtures.Encode` and `fixtures.Load` read and write its file form.
- `fixtures.NewReplay` and `fixtures.ReplayAll` return a `Replay`, an `http.Handler` whose `Server`, `Requests` and `Misses` serve answers and keep each `Request`.
- `fixtures.Check` and `fixtures.Scan` hold every answer under a root to a `Policy` of markers, `Shape` values, fields and allowed headers, reporting each `Finding`.

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/escarcelle/trial-lib/core/fixtures).

## Unsupported by design

| Left out | Reason |
| --- | --- |
| Recording live answers and scrubbing them | What a recorder scrubs and writes in its place belongs to one upstream. The client that records owns that pipeline and writes `fixtures.Answer` files |
| Fakes of an upstream's routing (path templates, GraphQL operations) | Each fake follows its own upstream and stays with its client, serving `fixtures.Answer` values |
| Looking inside compressed or archived bodies | A recorder scrubs a body before it compresses it. Unpacking every archive format would make the check depend on each one |

## Documentation

- [Recorded answers](docs/fixtures.md) describes the answer file format, the replay server and every rule a `Policy` holds an answer to.

## Contributing

Issues and pull requests are welcome. The [shared contributing rules](https://github.com/escarcelle/.github/blob/main/CONTRIBUTING.md) apply. The tests hold no real credential, so every key, token and id in them is synthetic. A change to the answer file format, the replay or the check updates `docs/fixtures.md` in the same change.

## Disclaimer

This project is built with care and follows security best practices, but it is intended for personal / self-hosted use. No guarantees of fitness for production environments. Use at your own risk.

This project was built with AI assistance. The human maintainer defines architecture, supervises implementation, and makes all final decisions.

## License

Apache-2.0. See [LICENSE](../LICENSE).
