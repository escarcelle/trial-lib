# Conformance, platforms and non-goals

This page states what the Go half of potence implements, what it declines, where it runs and what it is built on. It is for anyone who pins a contract version or gates CI on a report.

## The contract version

potence implements potence contract version 9.0.0, and writes and reads report schema version 11.0.0. Every report names both in its `contract_version` and `schema_version` members, beside potence's own version. A consumer that requires a particular contract version reads it there rather than from potence's version number. The two move independently.

## The corpus

The repository's corpus, under `corpus/fixtures`, is a set of fixtures each carrying its own expectation. Its version is the repository's version. The Go test suite answers every fixture that carries a Go rendering, and a fixture or expectation that fails fails the build, so a release answers the corpus of its own commit. A pending fixture states a rule the contract has adopted and this release does not meet yet, and its `expect.json` names the rule; the run records what the analyzer answers and fails on none of them.

Four codes of the contract are not about Go. `PT1004`, `PT1503` and `PT9006` apply to TypeScript and JavaScript, so the corpus fixtures for them carry no Go rendering, and `PT9005` is about an edge between two languages. All four are listed in [Issue kinds](kinds.md#kinds-this-analyzer-does-not-report). The contract also declares four exemption classes for TypeScript alone. The nine Go classes are all implemented and are in [Exemption classes](exemptions.md).

## Platforms

potence supports Linux, and its supported environment is a GitHub Actions Ubuntu runner with the Go toolchain that runner provides. The binary links no C code, so a host with no C toolchain runs it. A cgo package in the target is analyzed with the C half opaque rather than skipped, as [How the analysis decides](analysis.md#cgo-files-with-the-c-half-opaque) describes.

The analyzer is held to a budget of 250,000 lines in 60 seconds on four cores. A measurement analyzed a generated module of 250,803 lines in 3.7 seconds on a 20-core amd64 machine.

Running needs the `go` toolchain on `PATH`, which is what loads the target's packages. The load never downloads a module, so the local module cache must already hold every module the target and each consumer require. Run `go mod download` in each of them before the first run. No language server is needed and none is started.

## Dependencies

The built binary links the Go standard library, `golang.org/x/tools`, and the modules `golang.org/x/tools` itself links. `x/tools` supplies the package loader and the type information no reimplementation can, which is the whole reason it is there. `go version -m` on an installed binary lists nothing else. The conformance corpus and the property-testing instrument are read by the test suite alone and reach no binary.

## Non-goals

Each of these is declined rather than unbuilt, and each names what provides the capability instead.

### No source edit, in any mode

Every verb reports and edits no file, and a flag asking for an edit exits with the usage code. A run leaves every file of the target byte-identical. The report is the interface for an edit. Per finding, the JSON report carries the position, the size of the declaration in lines, the symbol kind, the symbol name, the parent symbol, the dead component and the fixability. An external codemod can act on those fields without re-running the analysis.

### No runtime liveness

Coverage profiles, production logs and tombstones are not inputs. Every verdict comes from type information and the reference graph, so two runs over one tree produce one report and a symbol's liveness does not depend on what happened to run.

### No network request and no cache between runs

The consumer set comes from the scope document the invocation names, which holds local paths. The toolchain's `go list` runs with `GOPROXY=off`, so a module the local module cache does not hold ends the load with the toolchain's own message instead of being downloaded. Nothing is written to disk between runs, so no cached state changes an answer.

### No kind whose answer needs a guess

A kind ships only where what it reports is deletable, or narrowable, without a behavior change, and where the answer follows exactly from type information and the graph. A question whose use site lives outside anything a type checker or a module graph reads gets no kind, and neither does a defect that belongs to a linter rather than to a dead-code analyzer.
