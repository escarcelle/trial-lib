# Issue kinds

Every finding carries a code that names its kind. A code is `PT` and four digits: the first two name the family, the question a reader asks of the finding, and the last two the kind within it. A kind is a concept, not a language, so a language joins the codes whose concept it has. A code names at most one kind for the life of the code space, and a retired code is never reused. This page and the family pages are generated from `contract/kinds.json`, `contract/confidence.json` and the examples in `authoring/kinds-guide.json`; the normative rule of each kind is its row in `contract/kinds.json`.

PT19 to PT89 are left for families not yet defined, and PT90 to PT99 hold the findings about potence's own configuration.

| Family | Codes | The question it answers | Kinds |
| --- | --- | --- | --- |
| [Unused](kinds/unused.md) | `PT1000` to `PT1099` | Nothing refers to it. | `PT1001`, `PT1002`, `PT1003`, `PT1004`, `PT1005`, `PT1006` |
| [Only dead code or tests use it](kinds/dead-or-test-only.md) | `PT1100` to `PT1199` | Something refers to it, but only dead code or tests. | `PT1101`, `PT1102`, `PT1103`, `PT1104` |
| [Interfaces](kinds/interfaces.md) | `PT1200` to `PT1299` | The interface or its method is never used through the interface. | `PT1201`, `PT1202`, `PT1203` |
| [Data nobody reads](kinds/unread-data.md) | `PT1300` to `PT1399` | It is written, but nothing reads what it stores. | `PT1301` |
| [Inside functions](kinds/inside-functions.md) | `PT1400` to `PT1499` | A part of a function does nothing. | `PT1401`, `PT1402`, `PT1403`, `PT1404`, `PT1405`, `PT1406` |
| [Too visible](kinds/too-visible.md) | `PT1500` to `PT1599` | It is used, but exposed more widely than its uses need. | `PT1501`, `PT1502`, `PT1503` |
| [Files](kinds/files.md) | `PT1600` to `PT1699` | The file is never built or never imported. | `PT1601`, `PT1602` |
| [Dependencies and module files](kinds/dependencies.md) | `PT1700` to `PT1799` | The declared dependency or module directive changes nothing. | `PT1701`, `PT1702` |
| [potence configuration](kinds/configuration.md) | `PT9000` to `PT9099` | A suppression, root, declaration or edge potence was given no longer matches anything. | `PT9001`, `PT9002`, `PT9003`, `PT9004`, `PT9005`, `PT9006` |

## The columns

- Languages are the languages that report the kind: `go` is Go, `js` is TypeScript.
- Default is `default_enabled`: `on` means an analyzer reports the kind unless a configuration disables it.
- Severity is `default_severity`, one of `allow`, `warn` and `deny`. A finding at or above `reporters.fail_on`, `deny` by default, fails the run.
- Fixability is `fixability`: what a mechanical edit may do with the finding. A finding in a generated file carries `none` under every kind.
- Confidence is the finding's reachability class capped by the kind's `max_class` and lowered by the evidence each family page lists. `analysis.min_confidence`, `probable` by default, withholds the findings below it.

## Retired codes

| Code | Name |
| --- | --- |
| `PT1801` | `unused-schema-type` |
| `PT1802` | `unread-schema-field` |
| `PT1803` | `unused-schema-enum-value` |
| `PT1804` | `unused-schema-service` |
| `PT1805` | `uncalled-schema-operation` |
