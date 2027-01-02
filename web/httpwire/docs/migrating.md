# Upgrading

This page lists, newest first, each change of httpwire that asks you to make an edit, and the edit. A section is named by its change, not by a release.

## Whoever asks for the same work again gets the number of the job

[Jobs over the API](jobs.md) has one list of words for the state of a job and one answer to a second start, the same in every app. `Derive` takes a `start` row without the code `job_running`, and everything else is up to your app. Do it with the next change of these calls.

1. Use the nine words, also for your backups: `queued`, `running`, `ending`, `succeeded`, `partial`, `failed`, `cancelled`, `interrupted` and `unknown`.
2. Answer a start for work that waits or runs with that job's receipt and `already: true`, in place of `job_running`. If something has changed since the job began, let one more run follow.
3. Answer a full line with `queue_full` and 429, in place of `job_capacity` and 503.
4. Answer a cancel of a job that is stopping or cancelled with the job as it is.

## A code that only stands at a field or warns has a place of its own

A rule refuses a field with a code of your app, such as `profile_unknown`. The document listed that code among the answers of the call, under a status that no answer ever had, and a program that reads it waited for that answer. It did not say either what the code of a warning means. Mark such a code in your catalog now:

```go
"profile_unknown": {Finding: true, Remediation: "Choose a profile that the list has."},
```

1. Look at each code that a rule gives to `Refuse` or `Close`, and at each that a type of a body or a query answers from `Refusal`. Where no handler answers with it alone, write its `Spec` with `Finding` and its `Remediation`, and without `Status`, `NoEffect` and `Detail`. It stays in the `Codes` of the row.
2. Give each code in the `Warns` of a row a line in the catalog, with `Finding` if it is no answer too. `Derive` refuses a warning without one. A row that answers a `Checked` by itself, such as the check of a file, can have `Warns` now too.
3. A handler that answers with a finding alone now fails with `internal_error`. Answer an `invalid_body` that names the field, or keep the `Status`.
4. Raise the second number of your table's `Version`, then generate again. The document lists the codes under `x-finding-codes`, at the 400 of the call and at the 200 of a check, and says under `x-findings` at its root what each means. The client has `FINDING_CODES` beside `ERROR_CODES`, so take the words of such a code from there.

`Catalog.Lookup` finds no finding, since none is an answer. `Catalog.Finding` does.

## Whoever may change something can also read it

A row's `Access` has a new field, `Or`. It names more of your app's permissions, each of which opens the row in place of its `Scope`. Somebody can give an API key one right alone, such as the right to change your settings. Such a key needs the tag of the settings before it can save them. With a read that asks for the right `view` it got no tag, so it could save nothing.

```go
Access: httpwire.Access{Class: httpwire.Scoped, Schemes: both, Scope: "view", Or: []string{"settings"}},
```

Nothing changes for a table without `Or`. To use it:

1. Let your guard ask for any one of `a.Scopes()` where it asked for `a.Scope`, in `Admit` and in `MayRead`, and name them all in its refusal. A guard that does not know the field goes on asking for `Scope` alone.
2. On each read, name the rights that change what this read shows, and no others. `Derive` refuses `Or` on a write and on a `Socket`.
3. Raise the second number of your table's `Version`, then generate again. The document says all rights of a row in `x-access` and in `security`.
4. Call `httpwiretest.AccessReads(t, api)` in a test. It finds each write with `If-Match` where your table does not let an API key with its one right make the read at the same path. It does not ask your guard. So give `AccessMatrix` and `AccessDocument` a key with that right alone, and let your `Expect` ask for any one of `row.Access.Scopes()`.

## httpwire has a new name

`github.com/cplieger/go/httpwire` is `github.com/escarcelle/trial-lib/web/httpwire` now. [The new names](../../../docs/moved.md) has the steps, and the names of all the others.

If your version is older than the last one under the old name, take [the steps up to there](https://github.com/escarcelle/lib/blob/a72f792bddb27988ce8ff6ed86ccd89e9d895a0c/httpwire/docs/migrating.md) first.
