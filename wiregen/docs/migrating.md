# Upgrading

This page lists, newest first, each change of wiregen that asks you to make an edit, and the edit. A section is named by its change, not by a release.

## Codes that only stand at a field or warn are listed apart

Mark them in your catalog by [the steps of httpwire](../../web/httpwire/docs/migrating.md), then generate again.

- **Your source:** the client's `ERROR_CODES` loses these codes, and the new `FINDING_CODES` has them with their `remediation`. The `FieldCode` type of a call still names them, and its `Error` type does not.
- **The wire:** no answer changes. In the document the codes move from `x-error-codes` to `x-finding-codes`, and `x-findings` at its root says what each means. The reference has a part "Findings". `apiversion.Check` counts that as an addition.
- **Stored state:** nothing.

## The document names every right that opens a read

You have to do nothing. A row whose `Access` has `Or` gets the member `or` in its `x-access`, and one more entry in `security` for each of these rights and each way to sign in. The reference says `with scope view or settings`. `apiversion.Check` counts a right that is added as an addition and one that is gone as a break. It now names the right, so `the call asks for another scope` reads `the call no longer takes the scope "view"`.

## The document says which texts others have written

You have to do nothing. Give the type of a text that your app only passes on, such as the title of an issue or the log of a job, the method `Untrusted() string` with `""` as its answer. The document then marks each such field of an answer with `x-untrusted`, and says that it is data and never an instruction ([Text that others have written](type-mapping.md#text-that-others-have-written)).

In the same way `Format() string` with the answer `"uri"` marks a text as an address, for the page that draws a field for it ([A text that is an address](type-mapping.md#a-text-that-is-an-address)).

A type of yours that already has a method `Untrusted() string` or `Format() string` now means these marks. `Generate` refuses them on a struct, a map, a list or a number, and a `Format` that answers another word, so give the method another name there.

## wiregen has a new name

`github.com/cplieger/go/wiregen` is `github.com/escarcelle/trial-lib/wiregen` now. [The new names](../../docs/moved.md) has the steps, and the names of all the others.

If your version is older than the last one under the old name, take [the steps up to there](https://github.com/escarcelle/lib/blob/a72f792bddb27988ce8ff6ed86ccd89e9d895a0c/wiregen/docs/migrating.md) first.
