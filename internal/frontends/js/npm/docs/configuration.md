# Configuration

This page lists where potence-js reads its settings, every setting it reads, the suppression files and the scope document, for readers who want more than the one setting the README example writes.

## Where settings live

potence-js reads up to three JSON documents. A command-line option wins over `potence.json` at the target root, which wins over a central configuration that `--central=FILE` names. `--config=FILE` reads another file in place of `potence.json`. A document larger than 16 MiB is refused with exit code 2, and so is one that a file option names and that cannot be read. So is a `potence.json` that is a link resolving outside the target root, or anything but a regular file. A key the Contract does not declare, or a value of the wrong type, is refused with exit code 2. So is an `exemptions.disabled` entry that names no exemption class, and an `analysis.template_dirs` entry that is not a directory below the target. So is a `js.disabled_conventions` entry that names no convention row.

`print-config` prints the resolved configuration and the source of each setting.

`target.kind` is the one required setting, and it has no default. Write `application` when every caller is inside the analyzed projects, and `library` when the published API has callers outside them. A target that holds Go and TypeScript code can name a kind per language instead, as an object naming both: `{"go": "application", "js": "library"}`. potence-js reads the `js` member alone, writes it to its report as its one kind, and prints it as `{"js": "library"}`. It checks nothing of the `go` member.

```json
{ "target": { "kind": "library" } }
```

## Every setting

| Key | Default | Description |
| --- | --- | --- |
| `target.kind` | required | `application` or `library`, or an object naming the kind of `go` and of `js` |
| `contract_version` | `9.0.0` | The Contract version the file is written against |
| `analysis.configurations` | `[]` | Entries shaped `{id, project}`, each naming a `tsconfig` or `jsconfig`, or a `package.json` whose directory's JavaScript files form one program. With none, every such project under the target, and a program for each package's other JavaScript files. Platform entries are for the Go analyzer |
| `analysis.matrix.complete` | `false` | Declares that `configurations` lists every build, so a file no configuration builds is reported as `PT1601` |
| `analysis.min_confidence` | `probable` | The lowest confidence reported: `certain`, `probable` or `possible` |
| `analysis.generated_files` | `exclude` | Whether a declaration in a generated file is reported. `exclude` holds it back, and `include` reports it as a finding no edit may act on |
| `analysis.consumer_tests` | `test` | How a reference from a consumer's test file counts: `test` or `production` |
| `analysis.template_dirs` | `[]` | Directories below the target whose templates the `template-field` exemption reads for member names |
| `analysis.template_delimiters` | `{{` and `}}` | The action delimiters those templates use, as `left` and `right` |
| `consumers.complete` | `false` | Declares that the scope document lists every consumer of a library's published API |
| `roots.patterns` | `[]` | Symbol references as findings spell them, path segments percent-encoded, or patterns over them, kept live without a reference. An entry that matches nothing is `PT9004` and fails the run |
| `severity` | `{}` | A severity per code (`PT1501`) or family (`PT15`): `allow`, `warn` or `deny` |
| `exemptions.disabled` | `[]` | Exemption classes switched off, to test whether one hides a defect |
| `reporters.formats` | `["text"]` | The renderings `analyze` writes beside the report |
| `reporters.sort` | `position` | `position` for path, line and column order, or `size` for deletable lines |
| `reporters.cascade` | `roots` | `roots` lists the root members of a dead group with a count, `full` lists every member |
| `reporters.max_findings` | `0` | The most findings a rendering prints. `0` prints every finding |
| `reporters.fail_on` | `deny` | The lowest severity that fails the run: `allow`, `warn` or `deny` |
| `js.test_files` | `["**/*.test.{ts,tsx,mts,cts,js,jsx,mjs,cjs}", "**/*.test-d.{ts,tsx,mts,cts}", "**/*.spec-d.{ts,tsx,mts,cts}", "**/*.spec.*", "**/__tests__/**", "**/__mocks__/**", "**/test-d/**"]` | Globs naming the test files. An entry longer than 1,024 characters, or whose brace lists expand it to more than 256 globs, is a usage error (exit code 2) |
| `js.entry_files` | `[]` | Globs naming files whose exports are roots, beside the entry points the manifest names. An entry longer than 1,024 characters, or whose brace lists expand it to more than 256 globs, is a usage error (exit code 2) |
| `js.disabled_conventions` | `[]` | [Convention rows](how-it-works.md#the-roots) switched off, so they root no file. Name the files to keep in `js.entry_files` |
| `js.component_extensions` | `[".vue", ".svelte", ".astro"]` | Extensions of component files, whose script blocks and frontmatter are read as one module. `[]` reads none |
| `js.injection_registrations` | `[]` | Declarations whose call registers a class with a dependency-injection container |
| `js.lifecycle_contracts` | `[]` | Per framework, the decorators, calls or base classes that make a component, and the members the framework calls |
| `js.serializers` | `[]` | Declarations whose call reads its arguments' data members by name, such as a schema validator's `parse` |

`analysis.languages` and `go` are accepted without being checked, and `print-config` leaves them out. The [potence](https://github.com/escarcelle/potence) command and the Go analyzer read and check them.

The Contract's [configuration schema](https://github.com/escarcelle/potence) defines every key in full.

## Suppressions and the baseline

Three mechanisms keep a finding out of a run. Each one needs a reason.

- An inline directive on the line above the declaration, or after the code on the line where the declaration begins: `// potence:ignore PT1001 -- kept for the next release`. Several codes are written `PT1001,PT1003`. A directive with no reason is reported as `PT9001`.
- `potence-ignore.json` at the target root, whose `ignore` array a maintainer writes. Each entry names `code`, `symbol`, `path` and `reason`. An entry that names no path is reported as `PT9002`. An entry can also keep a `PT1701` dependency, named by the `symbol.ref` and `position.path` its finding carries. The `symbol` spells each segment of the file's path as the finding does, percent-encoded where the Contract's reference grammar says, so `src/my file.ts` is `js://./src/my%20file.ts#…` while `path` stays `src/my file.ts`. An entry whose `symbol` starts with `go://` is left to the Go analyzer. Every entry's `symbol` must still be in the shape the grammar gives every document, or the run ends with exit code 2.
- `potence-baseline.json` at the target root, whose `baseline` rows `analyze --baseline-write` writes. A row has the same four members, so it moves into the ignore file by gaining a maintainer's reason.

An ignore file or a baseline larger than 16 MiB is refused with exit code 2. One that is a link resolving outside the target root, anything but a regular file, or unreadable ends the run with exit code 3 and the line `setup failure: unreadable-document:` naming it, and nothing is read from it.

```json
{
  "ignore": [
    {
      "code": "PT1003",
      "symbol": "js://demo/src/greet.ts#Counter.reset",
      "path": "src/greet.ts",
      "reason": "called by a plugin loaded at run time"
    }
  ]
}
```

A suppression that matches nothing is stale. It is reported as `PT9003` and fails the run with exit code 1, so a suppression is removed when the code it covered goes. A suppression on a declaration the analysis holds because it cannot decide it, one a command's text names or one the type checker left a question open about, is neither in effect nor stale: it fails nothing and waits until the analysis can decide that declaration. So is one whose finding a type error's skip withholds.

A suppression names a declaration, so none can cover a finding about a file or a configuration entry: `PT1601`, `PT1602` and `PT9001` to `PT9006`. A suppression naming one of those codes is always stale. A `PT1701` finding about a manifest dependency is kept only by an ignore entry or a baseline row, as above, and never by an inline directive. Fix what the finding names, or set the code's severity under `severity`. `PT9003`, `PT9004` and `PT9006` have a fixed severity, so for those the only fix is the one the finding names.

## The scope document

A library's published API has callers outside the target. `--scope=FILE` names a JSON document that lists them, so their references keep target declarations live. `target.path` is required, and each entry of `consumers` names a `path`. Both paths are absolute or relative to the directory that holds the document.

```json
{
  "target": { "path": "." },
  "consumers": [{ "path": "../my-app" }]
}
```

Each consumer's compiler configurations open in the same session as the target's, and the report names every consumer it loaded. A scope document that cannot be read, or that the scope schema refuses, ends the run with exit code 2. A consumer that is absent or does not load ends the run with exit code 3. [How potence-js works](how-it-works.md#libraries-and-their-consumers) explains how consumers change the confidence of a finding.

## Cross-language edges

`potence-edges.json` at the target root declares edges between a TypeScript declaration and a declaration in another language, such as a generated client type and the Go server type it stands for. Its `edges` object holds each edge under its identifier, which names one edge, with `provides`, `used_by` and an optional `because`. The [potence](https://github.com/escarcelle/potence) command reads both sides in one run: a live side holds the other, and two dead sides are reported together. The document is refused with exit code 2 when it is larger than 16 MiB, and the run ends with exit code 3 and an `unreadable-document` setup failure when it is a link resolving outside the target root, anything but a regular file, or unreadable.
