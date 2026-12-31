# Contributing to releasename

The [shared rules](https://github.com/escarcelle/.github/blob/dev/CONTRIBUTING.md) for commits, releases and checks apply here.

## Rules

- Do not edit `upstream/patterns_gen.go`, `upstream/testdata/upstream.json`, or `fixtures.json` and `labels.json` in `upstream/testdata/golden/`. Change `internal/cmd/release-patterns/patterns.manifest.json` or the generator beside it, then run `go generate ./upstream`. It reads the pinned upstream commits from GitHub, so it needs a network connection.
- Keep code or patterns from Sonarr and Radarr inside `upstream`. The other packages are Apache-2.0 and cannot hold GPL code.
- When you copy or port something from another project, add it to the notices of the package that holds it and to the root `THIRD_PARTY_NOTICES.md`. `TestThirdPartyNotices` compares the two.
- When upstream expects another reading of a name than `Parse` gives, add the name to `upstream/testdata/fixture_exceptions.json` with the reason. The tests fail on a difference that is not listed.
- The generator is a module of its own, so its dependencies stay out of yours. Run its tests in `internal/cmd/release-patterns`.
