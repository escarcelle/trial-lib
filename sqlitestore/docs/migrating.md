# Upgrading

This page lists, newest first, each change of sqlitestore that asks you to make an edit, and the edit. A section is named by its change, not by a release.

## A stored secret of a section stays at its address

Whoever could save a section could point it at a server of their own, and your app sent the stored password there. `Set`, `Try` and `Change` now refuse that at the secret, with `settings.FieldAddressChanged`, unless it is typed again or cleared.

1. Where the owner may move a stored secret after signing in again, set `NewAddress` in the `Input` of `Set` and `Try`. Ask for the owner, not only for a recent sign-in.
2. Give the code `secret_address_changed` its words on your page.
3. If a call of your own changes such a field with `Change`, take `Set` there.

## The command store knows whether a stop loses the key

A command beside your running app said "Stop it first" when the key file held the key of another installation, and a stop lost the right one.

1. In the `backup.Config` that you give `storecmd.Run`, set `KeyFile` to the path of your key file, and take its `KeyGone` out. The one of your server stays.
2. Call `Set.CheckKey` with the sealer that your app goes on with. To look at a file first, give it what `sealed.OpenKeyFileReadOnly` returns. Call it once more after `RetireKey`.

## An app waits before it ends itself for a restore

The key file can go in the seconds between `Backups.Ask` and the end of your app, and the end then lost the key.

1. If you call `Ask` yourself, wait for `Backups.WaitToEnd` before you end your app, and do not end it after an error. An app whose calls come from `backupapi` does nothing.
2. If your app stays up when its store does not open, start `Backups.WaitUntilOpen` beside `Nights`. See [files.md](files.md).

## Left names the folders your app may not look into

`sqlitestore.Left` returns a `Found` in place of a list. An app that finds its data gone and may not look into a folder below `/backups` said nothing of that folder.

1. Take `found.At` where you took the list.
2. If your setup offers the backups, name the folders of `found.Closed` beside them, to nobody who may not see the backups. See [Nightly backups](nightly-backups.md).
3. If you call `Left` only to log what an `ErrLost` has found, take `sqlitestore.LeftOf(err)`.

## sqlitestore has a new name

`github.com/cplieger/go/sqlitestore` is `github.com/escarcelle/trial-lib/sqlitestore` now. [The new names](../../docs/moved.md) has the steps, and the names of all the others.

If your version is older than the last one under the old name, take [the steps up to there](https://github.com/escarcelle/lib/blob/a72f792bddb27988ce8ff6ed86ccd89e9d895a0c/sqlitestore/docs/migrating.md) first.
