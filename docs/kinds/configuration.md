# potence configuration: `PT9000` to `PT9099`

A suppression, root, declaration or edge potence was given no longer matches anything. Suppressions, configured roots, configured declarations and declared edges that no longer match anything: the run checks its own inputs. Generated from `contract/kinds.json`; the [issue kinds](../kinds.md) page lists every family.

| Code | Name | Languages | Default | Severity | Fixability |
| --- | --- | --- | --- | --- | --- |
| `PT9001` | `suppression-without-reason` | `go`, `js` | `on` | `deny` | `none` |
| `PT9002` | `unscoped-ignore-entry` | `go`, `js` | `on` | `deny` | `none` |
| `PT9003` | `stale-suppression` | `go`, `js` | `on` | `deny`, fixed | `none` |
| `PT9004` | `unmatched-root` | `go`, `js` | `on` | `deny`, fixed | `none` |
| `PT9005` | `stale-cross-language-edge` | `go`, `js` | `on` | `deny` | `none` |
| `PT9006` | `unmatched-configured-declaration` | `js` | `on` | `deny`, fixed | `none` |

## PT9001 suppression-without-reason

A suppression that gives no reason: nobody can later tell whether it still holds.

Before:

```go
//potence:ignore PT1002
func legacy() {}
```

After:

```go
//potence:ignore PT1002 -- kept for the plugin loader, which calls it by name
func legacy() {}
```

How to fix it: Add the reason after the code, or delete the suppression. The finding's fixability is `none`.

The rule: A suppression that carries no reason, in any of the three documents: an inline directive, an ignore-file entry or a baseline row. For the ignore file and the baseline, an entry or a row whose reason field is absent, empty or whitespace only is refused and reported rather than matched.

What lowers its confidence:

- The kind's ceiling, `max_class`, is `certain`.
- A finding about a member of a dead component carries no higher confidence than the component's root members.

## PT9002 unscoped-ignore-entry

An ignore-file entry that names no path, so it can bind more than the one site it was written for.

Before:

```go
{"code": "PT1001", "symbol": "go://example.com/app#Run", "reason": "called by the scheduler"}
```

After:

```go
{"code": "PT1001", "symbol": "go://example.com/app#Run", "path": "run.go", "reason": "called by the scheduler"}
```

How to fix it: Give the entry the path of the file it is about. The finding's fixability is `none`.

The rule: An ignore-file entry or a baseline row that names a symbol and no file path. The entry is reported rather than matched, so a bare name cannot mask a match anywhere else in the project. The inline directive is scoped by its position and cannot be unscoped.

What lowers its confidence:

- The kind's ceiling, `max_class`, is `certain`.
- A finding about a member of a dead component carries no higher confidence than the component's root members.

## PT9003 stale-suppression

A suppression that no longer withholds any finding: the code it names would not be reported there any more.

Before:

```js
// potence:ignore PT1002 -- used by the old router
function route(): void {} // route is now called, so nothing is reported here
```

After:

```js
function route(): void {}
```

How to fix it: Delete the suppression. The finding's fixability is `none`.

The rule: A suppression record that is stale, as grammar/suppression.md defines it, at either mechanism and in the baseline alike. The run exits with the findings code when at least one is reported. The kind is fixed on at deny: no flag, no severity setting and no per-mechanism exception reduces it below a finding, and a configuration naming this code under a severity key is an unimplemented key.

What lowers its confidence:

- The kind's ceiling, `max_class`, is `certain`.
- A finding about a member of a dead component carries no higher confidence than the component's root members.

## PT9004 unmatched-root

A configured root that names no declaration: the declaration was renamed or deleted.

Before:

```go
"roots": { "patterns": ["go://example.com/app#OldHandler"] }
```

After:

```go
"roots": { "patterns": ["go://example.com/app#Handler"] }
```

How to fix it: Correct the root to the declaration's present reference, or delete it. The finding's fixability is `none`.

The rule: A configured root that matches no symbol, or a configured root pattern that matches no symbol. A root set nobody checks silently changes every result, so a stale one is a finding. The kind is fixed on at deny: no flag, no severity setting and no exception reduces it below a finding, and a configuration naming this code under a severity key is an unimplemented key.

What lowers its confidence:

- The kind's ceiling, `max_class`, is `certain`.
- A finding about a member of a dead component carries no higher confidence than the component's root members.

## PT9005 stale-cross-language-edge

A declared cross-language edge whose side names nothing any analyzer found.

Before:

```go
{"id": "render", "because": "generated", "provides": "go://example.com/app#RenderOld", "used_by": "js://@example/web/src/render.ts#render"}
```

After:

```go
{"id": "render", "because": "generated", "provides": "go://example.com/app#Render", "used_by": "js://@example/web/src/render.ts#render"}
```

How to fix it: Correct the edge to the present references, or delete it. The finding's fixability is `none`.

The rule: A declared cross-language edge with a side that is absent: the front end of its language read the package the reference names completely, in every configuration that applies, and no declaration carries the reference. Emitted by the host, once per edge, so a stale edge is visible rather than silently inert. The other side is held live, and the edge is the reported defect: a misspelled reference must not turn a live pairing into a deletion.

What lowers its confidence:

- The kind's ceiling, `max_class`, is `certain`.
- A finding about a member of a dead component carries no higher confidence than the component's root members.

## PT9006 unmatched-configured-declaration

A configuration entry that names a declaration the analysis does not hold.

Before:

```js
"js": { "serializers": [{ "module": "@example/codec", "name": "encodeOld" }] }
```

After:

```js
"js": { "serializers": [{ "module": "@example/codec", "name": "encode" }] }
```

How to fix it: Correct the entry to the declaration's present reference, or delete it. The finding's fixability is `none`.

The rule: An entry of a configuration key that names a declaration, being an entry of js.injection_registrations, of the components or the bases of an entry of js.lifecycle_contracts, or of js.serializers, that names no declaration in any project of the run, by the resolution the ts section of contract/config.schema.json states for its shape. An entry that names a declaration no call reaches matches. An exemption whose configured declarations nobody checks silently retains nothing, so a stale entry is a finding. The kind is fixed on at deny: no flag, no severity setting and no exception reduces it below a finding, and a configuration naming this code under a severity key is an unimplemented key.

What lowers its confidence:

- The kind's ceiling, `max_class`, is `certain`.
- A finding about a member of a dead component carries no higher confidence than the component's root members.
