# Upgrading

This page lists, newest first, each change of storewire that asks you to make an edit, and the edit. A section is named by its change, not by a release.

## A stored secret no longer follows a new address by itself

A save of a section that changed the host and sent no password sent the stored password to the new host from then on. Whoever had only the right to change your connections could send it to a server of their own. Such a save is refused now, at the secret, with `secret_address_changed` ([The calls](settings.md#the-calls)).

1. Look at `Secret.For` of each secret: it names every field that decides where the secret goes, the path and a proxy among them.
2. Set `MoveAction` of the set to the action by which your guard knows an owner who has just signed in, with access `"secret_retarget"`, if such a person should take a secret along without typing it. Your guard then needs `Person`, and `KeyMay` for keys.
3. On your page, show the refusal at the field of the secret. Its sentence is in `FINDING_CODES`.
4. If a script of yours changes an address, let it send the secret in the same save.
5. Hold your own calls to the same: those of a section with `OwnCalls`, those of a table, its `Take`, and a button that tests a connection. `Section.Set` and `Section.Try` of the store refuse it by themselves, unless you set `NewAddress`.

## The app starts anew for a restore only while its key file is there

You have to do nothing. `Restart` of the `backupapi.Config` is called beside the request now, and while `KeyGone` of the `backup.Config` says true it is not called at all: your app alone has the key then, so it goes on, and the wish waits. If a test of yours counts the calls of `Restart`, let it wait for them.

## The ports open by the names of the last time when nobody can read them

You have to do nothing. When the section of `reachapi` or your app's names cannot be read at a start, `OpenPorts` goes by the addresses, the trusted proxies and the names for monitoring that were in force last, and no longer by the IP address alone. The steps for your own ports are in httpserver's `docs/migrating.md`.

## What waits for you has a kind in place of a level

`level` of an entry is `kind` now, on the wire and in Go, because the level of a condition has other words. The words are `problem` for `broken`, `decision` for `decide` and `warning` for `stale`. The tables change by themselves. A condition that was muted before comes up once more, because its mark has the new word.

1. In Go, write `Kind` for `Level`, and `needsapi.Problem`, `Decision` and `Warning` for `Broken`, `Decide` and `Stale`.
2. In your page and your programs, read `kind` in place of `level`, with the three new words, also in the query (`?kind=problem`) and in `counts`.
3. If your own row embeds `needsapi.Need` and has a field `kind`, give that field another name.
4. If you serve `needs.list` yourself, filter and count by `kind`.
5. Where `since_at_least` is true, let your page say "for at least" before the time ([needs.md](needs.md)).

## A code that only stands at a field says so

Your document listed a code such as `mail_no_password` as an answer with a status of its own, although it only ever stands at a field of a 400, and it said nothing about the meaning of `save_deletes`. Both have a place of their own now ([the steps of httpwire](../../web/httpwire/docs/migrating.md)).

1. In the catalog of your table, write each code that your `Rule`, your section's `Check` or your `Saved` refuses a field with as `httpwire.Spec{Finding: true, Remediation: "..."}`, without `Status` and `NoEffect`. Keep the `Status` of a code that one of your calls answers by itself as well.
2. Add such a line for each code in the `Warns` of a section. Your program refuses to start without it. The document lists these codes for `settings.import.check` too. `settingsapi` brings the one for `save_deletes`, so take out a line of your own for it.
3. The codes of `reachapi.Specs` are findings now. If a call of your own answers with one of them alone, answer an `invalid_body` that names the field in place of it.

## An API key with the right to save a section can read it

Somebody gives an API key the right for your settings and nothing else. Where `Read` and `Save` of your set ask for two rights, such a key could read no section, got no tag and could save nothing. Each `.get` of a section now opens with the right of its save as well. So a `ReadRight` no longer keeps the values of a section from whoever may save it. The check of a save warns such a key that something would be deleted, and says how much only to whoever has the right to read. A section that only a person may save stays as it was.

1. Let your guard ask for any one of `a.Scopes()` where it asked for `a.Scope` ([the steps of httpwire](../../web/httpwire/docs/migrating.md)). Do this first: your document will say that such a key may read, and a guard that asks for `a.Scope` refuses it.
2. On the reads of your own tables, name the rights that change them in `Access.Or`.
3. Raise the second number of your table's `Version`, then generate your document again.

## The address of another service has one check in every app

You have to do nothing. If your app has a check and codes of its own for such an address, you can take them out and use `settingsapi.Address` with `AddressCodes` and `AddressSpecs` ([The address of another service](settings.md#the-address-of-another-service)). The eight codes are the same in every app, and the shared pages get their sentences.

## storewire has a new name

`github.com/cplieger/go/storewire` is `github.com/escarcelle/trial-lib/storewire` now. [The new names](../../docs/moved.md) has the steps, and the names of all the others.

If your version is older than the last one under the old name, take [the steps up to there](https://github.com/escarcelle/lib/blob/a72f792bddb27988ce8ff6ed86ccd89e9d895a0c/storewire/docs/migrating.md) first.
