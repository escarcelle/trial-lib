# Upgrading

This page lists, newest first, each change of sealed that asks you to make an edit, and the edit. A section is named by its change, not by a release.

## `Create` tells of the new key before its file appears

`KeyFile.Create` takes a second argument, a function that notes the new key.

1. If your store notes the key after `Create`, such as with sqlitestore's `set.NewKey(ctx, keys.Sealer())`, write `keys.Create(ctx, set.AnnounceKey)` and keep that call. A `new-key` that is stopped half way then repairs itself at the next try.
2. Everywhere else, write `keys.Create(ctx, nil)`.
3. If you have a command for a new key, offer one that takes a found key file back beside it ([When a lost key file turns up again](key-file.md#when-a-lost-key-file-turns-up-again)).

## An app says that its key file is gone

`SealAtRest` of a key file's `Sealer` answers `ErrKeyFileGone` while the file at the path does not hold the key, and `Create` answers `filesafe.ErrNotMounted` in a folder that is gone with the container.

1. Where you save a secret, tell the person that it was not saved because the key file is not in its place. A save without a secret goes on.
2. If you seal short things with `SealAtRest`, such as the start of a sign-in, use `Seal` with an end. It goes on.
3. Ask `InPlace` with your other conditions, and offer `PutBack` beside it.
4. If a trial or a test of yours runs in a container and makes its key outside `/tmp`, mount a folder or a tmpfs there.

## sealed has a new name

`github.com/cplieger/go/core/sealed` is `github.com/escarcelle/trial-lib/core/sealed` now. [The new names](../../../docs/moved.md) has the steps, and the names of all the others.

If your version is older than the last one under the old name, take [the steps up to there](https://github.com/escarcelle/lib/blob/a72f792bddb27988ce8ff6ed86ccd89e9d895a0c/core/sealed/docs/migrating.md) first.
