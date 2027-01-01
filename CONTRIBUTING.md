# Contributing to potence

The [shared rules](https://github.com/escarcelle/.github/blob/dev/CONTRIBUTING.md) for commits, releases and checks apply here.

## Checks

CI tests the Go module and the npm package each by itself. The workflow "Worker" then runs potence with its JavaScript worker over every project of `corpus/`.

To run those tests yourself, install the packages of the worker once with `npm ci` in `internal/frontends/js/npm`. Then run this at the top of the repository:

```sh
export POTENCE_JS="$PWD/internal/frontends/js/npm/bin/potence-js.ts" POTENCE_JS_BUILD=unbuilt
go test -count=1 -timeout 60m . ./cmd/potence ./internal/corpus
```

Without `POTENCE_JS`, `go test ./...` skips the JavaScript half of these tests.

The tests in `tools/release` install both halves from your last commit and run them together. Run them after a change to how potence finds or starts its worker.
