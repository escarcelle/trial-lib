# The key file

This page covers where to put the key file, how one process holds it and how its keys change. It also lists what each error means and where a key file works. Its readers are a developer wiring sealed into an app and the person who runs that app. What a write leaves when the power fails, and how to back up and restore the file, are in [Durability and backups](durability.md).

## Where to put it

- Pass an absolute path from your app's own setting. The module reads no environment variable.
- Put the file in a directory only the app's user can enter, owned by that user, with no group or other access. A key directory others can enter still works, with a warning ([What it logs](#what-it-logs)). `Create` makes a missing directory, one level, asking for 0700. It also syncs the directory's entry into its parent. So the app's user must be able to read the parent at the start that creates the file.
- Pass the directory itself, not a symlink to it. A key directory that is a symlink is refused with `ErrUnsafeKeyFile`. A symlink higher up the path is followed when the `KeyFile` opens the directory.
- The file is written asking for 0600, owned by the app's effective user. An open refuses another user's file, a symlink and anything that is not a regular file. It refuses no mode: a key file everybody can reach opens with a warning, and `OpenKeyFile` writes it again, asking for its permission bits.
- The app's user must be able to write in the directory at every start, on a writable filesystem. The lock file, every open of an existing key file and every rotation write there. A read-only key directory refuses every `OpenKeyFile` of an existing key file, with no key.
- Keep the directory for the key file alone. A `Create` checks that nothing is at the path just before it writes. Anyone who can write in the directory could put a file there in between: the lease keeps out only other sealed callers.

## Opening and creating

`OpenKeyFile` never creates the key file or a directory. For an existing key file it creates the lock file beside it when that is missing, as [One process holds the file](#one-process-holds-the-file) describes. It writes an existing key file again, with the same bytes, asking filesafe for the same permission bits. A setuid, setgid or sticky bit is not kept, and for a file at 0000, which only a privileged user can read, it asks for 0400 instead.

`OpenKeyFile` hands out its keys only once that write is durable, or on a full disk once the disk has confirmed the file it found, as [Writes that survive a power loss](durability.md#writes-that-survive-a-power-loss) describes. A file that somebody puts there during the open is not lost: the open leaves it alone and reads it in its turn. Three in a row end it with `ErrKeyFileChanged`.

Change the key file only while the app is stopped all the same. The app goes by the keys it has read, and sees another file at its next start alone.

An app that starts without its right key file and waits for it looks with [`OpenKeyFileReadOnly`](#a-second-process-that-only-opens-values), as often as it likes. That writes nothing. `KeyIDs` of the `Opener` says which key lies there. Call `OpenKeyFile` once it is the right one.

Where nothing is at the path, it returns a `KeyFile` holding no key. Its `Sealer` answers `ErrNoKey` from every otherwise valid call that needs a key.

Any error from `OpenKeyFile` is a key outage, never a reason to make a new key. `UnusableReason(err)` says in one word what is wrong with the file, `damaged`, `wrong_owner`, `no_access` or `other`, for the condition [`key_file_unusable`](../../../process/health/docs/conditions.md) of your app. An app that keeps running through one hands its stores a nil `*Sealer` and shows its key-file state. A nil `*Sealer` also answers `ErrNoKey` from every otherwise valid call that needs a key. The nil `KeyFile` returned with the error gives a `Sealer` that holds no key from its `Sealer` method.

Pass `WithLongestTTL(d)` to `OpenKeyFile`, with `d` the longest ttl any code passes to `Seal` on the key file's `Sealer`. That code includes the running app and the host command that runs `rotate-key`. That `Sealer` refuses a longer `Seal` with `ErrLongTTL`, and every `Seal` when no bound was declared. `KeyFile.LongestTTL` reads the bound back. [The longest ttl](rotation.md#the-longest-ttl) says why the retire needs it.

Call `Create` only at the app's first start, or when the app gives up what a lost key file sealed. A new key opens nothing sealed before it. Create the file only when the app's store holds no sealed value. A lost key file then shows as an outage instead of a silent new key.

If your store remembers which key it is sealed under, give `Create` the function that notes it, such as `keys.Create(ctx, set.AnnounceKey)` with [sqlitestore](https://github.com/escarcelle/lib/tree/dev/sqlitestore), and call `set.NewKey(ctx, keys.Sealer())` after it as before. It gets a `Sealer` of the new key before the file appears, and seals nothing with it. When it fails, no file is made. When the app is stopped between the two, there is no file either, and the person starts once more. In the other order the next start would take the app's own key file for a stranger's. Pass nil if nothing remembers the key.

`Create` answers `ErrKeyExists` and writes nothing when the `KeyFile` holds a key or anything is at the path. The one exception is a file this `KeyFile` wrote that answered `ErrNotDurable`, as [Writes that survive a power loss](durability.md#writes-that-survive-a-power-loss) describes.

`Create` makes nothing in a folder that is a part of the container, or in a volume that nobody has given a name, and answers `filesafe.ErrNotMounted`. A key made there would be gone when the container is replaced, which is at its next update, and everything sealed with it. A key file that is there already opens as everywhere. Outside a container and below `/tmp` nothing is refused, but for a system whose own root is made of layers, such as OpenWrt. For a trial without a folder of the machine, mount a tmpfs.

## When the key file goes away

Somebody deletes the folder with the key while the app runs, or its disk goes. The app has the key in memory and goes on, but the next start would find none. So the `KeyFile` looks:

- `InPlace(ctx)` answers nil while the file at the path holds the key that seals, and `ErrKeyFileGone` while it does not. Ask it with your app's other conditions, such as once a minute. Any other error says that it could not look, and is no sign that the key is gone. Show one that stays, for example of a disk that answers with faults. `GoneReason(err)` says in one word what the look found, for the condition [`key_file_gone`](../../../process/health/docs/conditions.md) of your app: `missing`, `another_key`, `damaged`, `wrong_owner`, `no_access`, `no_answer` or `other`. That condition stands until `InPlace` answers nil.
- `SealAtRest` looks first and answers `ErrKeyFileGone`, so no secret is told as stored that the next start could not open. It costs one lookup of the file's name each time. Where it cannot look, because a share answers with an error, it goes on.
- `Seal` goes on, so people stay signed in and new ones can sign in. Everything that is sealed already still opens.
- The log has one line when the key goes, `sealed.file.not_in_place`, and one when it is back, `sealed.file.back`.

The key counts and not the file: the same file moved back is in its place again, and so is a copy of it. A file with another key, or no key file at all, counts as gone.

`PutBack(ctx)` writes the keys from memory to the path again. Offer it to a person beside the condition, as a button or a command, and do not call it by yourself: a folder that somebody has emptied on purpose is theirs. It makes a missing folder, one level, takes the lease there and answers nil once the file is durable. It never replaces another key, and with one at the path, or with any other file, it answers `ErrKeyFileChanged`. As with `Create`, a file that somebody puts there while it writes can be replaced, so do not bring a backup back at the same moment. After `ErrNotDurable`, call it again: until it answers nil, the key counts as gone. Where somebody has put a copy of the file into a new folder, `InPlace` answers nil, and `PutBack` takes the lease there, so that a second program is kept out again. Where nobody has mounted the folder it writes nothing and answers `filesafe.ErrNotMounted`, and so it does where the mounted folder itself was deleted on the machine. The lock file and the copies of a rotation are not a part of it: when the folder held copies too, take a new backup of the key file.

**When somebody deletes the mounted folder itself on the machine, `PutBack` cannot help.** The container goes on in what is left of that folder. Nothing can be written there any more, also when a folder of that name is made again. Only a restart finds the new one, and it ends the app and with it the key in memory. So the key has to go elsewhere first:

1. `SaveTo(w)` writes the keys as the text of a key file. Offer it as a command on the server that writes to its standard output, such as `(umask 077; docker exec app /app admin put-back-key --print > sealing.key)`. It needs no room in the container and works in one that has no `/tmp`.
2. The person makes the folder again and puts the file into its place, at 0600 and owned by the app's user.
3. They restart the app, which opens it like every key file, and delete other copies.

That text is the key to all that is stored. Give it to nobody who could not read the key file, so never to a page or a call of your API, refuse to write it to a terminal, and log each time that it was asked for.

It cannot see a share that is mounted over the folder on the host while the container runs. The container goes on in the old folder below it.

## When a lost key file turns up again

Somebody has lost the key file, made a new key and stored some secrets again. Then the old file is found, in a backup or on a disk that came back. Do not put it in the place of the new one: what was stored since would not open any more.

`TakeBack(ctx, path)` keeps the key of the found file as the previous key. What the key file's own `Sealer` sealed with it opens again at once, and so does everything that was sealed since. From then on it is a key change half way, which ends like any other: [`rotate-key`](rotation.md) with the app stopped seals the old values under the new key, and `admin retire-key` lets the found key go. A cookie or a link from before the loss that has not run out opens again until then.

The found file is only read. Put it where the app can read it, with the app's user as its owner. The key file of another installation is taken as well, and opens nothing. If your store notes the keys it is sealed under, look first whether it knows this one: `OpenKeyFileReadOnly` of the found file has `KeyIDs`. When the file can be read and its key is not taken, the answer is a `*FoundKeyError`:

| `Reason` | What it means | What to do |
| --- | --- | --- |
| `key_in_use` | It is the key that seals now | Nothing |
| `two_keys_in_file` | The file was written half way through a key change, so one of its keys would be left out | The first key in it has sealed last. Make a file with that one alone, `(umask 077; head -n 2 found.key > one.key)`, and take it back |
| `rotation_unfinished` | The last key change is not over, so its previous key is still needed | Run `rotate-key`, then `admin retire-key`, then take the key back |

Took the wrong file first? Take back the right one: it gets the place of the other, as long as `rotate-key` has not begun to seal anew.

## One process holds the file

Beside the key file, the module keeps an empty lock file, the key file's name with `.lock` added. `Create`, or an `OpenKeyFile` of an existing key file, creates it at 0600 when it is missing, and nothing removes it. Leave it in place at that mode. A lock file that is a symlink, not a regular file or another user's is refused with `ErrUnsafeKeyFile`. When that user holds it as well, the error also matches `filesafe.ErrLeaseHeld`. Its mode is not judged, as filesafe's lease does not judge it: keep the key directory one only the app's user can enter, as [Where to put it](#where-to-put-it) asks, and no other user reaches the lock file.

A `KeyFile` that holds a key holds an exclusive lease on the lock file, from `OpenKeyFile` or `Create` until `Close`. While the key directory and its lock file stay in place, a second `KeyFile` on the same path waits for the lease. In the same process or another, it waits until its context ends, then answers `ErrKeyFileInUse`. So:

- Open each key file once per process, and share the `*KeyFile` it returns. A copy of the `KeyFile` value is unsupported, and `go vet` reports one.
- Change keys only through `rotate-key`, with the app stopped, and the app's `admin retire-key` and `TakeBack`. A second process that opens the file with `OpenKeyFile` waits, then is refused.
- When an old and a new instance overlap during a restart, the new one waits for the lease within the context it passes to `OpenKeyFile`. The wait ends when the old process exits. It then checks the key directory again, since the directory can change during the wait.
- The lease is taken through the lock file's path. Suppose a process holds the key file or waits for it, and the key directory or its lock file is swapped. An opener can then take the lease on another directory's lock file, while its reads and writes go only to the directory it opened. Two `KeyFile`s can then hold the same key file.
- A retire by one of them can remove the key the other seals under. The opener's write of the file it read can undo a rotation that the other completes in the same moment.
- While any process holds the key file or waits for it, keep the key directory, every directory above it and the lock file in place.
- Close the `KeyFile` last at shutdown, after the stores that use its `Sealer`. `Close` never waits on another holder, and a `Create` still waiting for another holder's lease stops at once with an error matching `fs.ErrClosed`.
- `Close` waits for a key file write by `Create`, `rotate-key` or `RetireKey` whose filesystem step is running, until filesafe returns. Examples are the key directory's check or sync, the read and the write. Such a call that has not begun its write then answers an error matching `fs.ErrClosed` and writes nothing. After `Close`, the `Sealer` holds no key, as after an open where nothing is at the path. `Close` also waits for the function that notes the key of a `Create`, so let it end with its context.

### A second process that only opens values

A process that only opens values while the app holds the file, such as a git credential helper, opens it with `OpenKeyFileReadOnly`. It reads the file once, takes no lease and writes nothing, not even a lock file. Where no key file is, it answers `ErrNoKey`. It refuses an unsafe key file, key directory or lock file with the errors `OpenKeyFile` gives. A missing lock file passes, because only the process that takes the lease needs one.

Its `Opener` has the `Sealer`'s `Open`, `OpenExpiring`, `OpenAtRest` and `KeyIDs`, under the keys the file held at the read. An `Opener` it returns always holds the file's current key, so a store that only opens checks that the `Opener` is not nil. Open the file again after a rotation. The `Opener` cannot seal. `admin retire-key` waits out the longest ttl of the processes that hold the lease, from their `WithLongestTTL`, so a value sealed elsewhere could outlive the key a retire removes.

A read during a rotation finds the old file or the new one whole, since every write renames a new file into place. A read that finds the file replaced between its check and its open reads it again, up to three times. If the third read still finds it replaced, the open fails with an error matching `filesafe.ErrRaced`. Open it again.

## Rotating keys

The key that seals changes through one verb, and a second one ends the change. `rotate-key` (`RunRotateKey`), run with the app stopped, makes a new key and seals every stored value again. The running app's `admin retire-key` (`RetireKey`) removes the previous key once nothing needs it. [Rotating and retiring keys](rotation.md) covers both, the copies they keep and what each holder's re-seal hook must do.

Run key changes one at a time. `rotate-key` starts no rotation until the last retire's copy is taken and checked. `RetireKey` refuses until a rotation is complete and its copy holds both key ids.

Keep the one `Sealer` the `KeyFile` gave you for the life of the process, since it reads the keys at each call. Keep values a store holds on that `Sealer`, never on one from `Derive`.

The key changes of `rotate-key` and `RetireKey` answer `ErrKeyFileChanged` in these cases:

- The file is missing, or is not a file this `KeyFile` installed or wrote, such as a copy of it. They tell a copy from the file by its inode number. A file system such as ext4 can give a freed number to the next file it makes. So a copy made after the file it copies was replaced or removed can get that file's number, and is then taken for it.
- Its lock file was replaced.
- The path names no directory, or another directory of the app's user than the one the `KeyFile` opened. A symlink higher up may now point elsewhere, or a file took the place of a directory above it. Or the key directory was moved or made again.

They check this first, so a changed file answers `ErrKeyFileChanged` even where the change would otherwise have had nothing to do.

A `Create` retried over its own file after `ErrNotDurable` answers it in the same case. It makes no directory at the path, so the moved directory can be put back. Every call, `OpenKeyFile` included, also answers it when the directory moves during its write. It then installs nothing, though the file it wrote can already be in the moved directory. A call that answers it before its write writes nothing.

A person or another tool made the change, so once someone decides which file is right, restart the app. Or close the `KeyFile`, open the path again, and hand every holder of the old `Sealer` the new one.

They check the key directory too, and answer for it before the file and before which directory it is. The key directory's path can name another user's directory, a symlink or a file. While it does, they answer `ErrUnsafeKeyFile` and write nothing, keeping the lease and any file they wrote. That includes a directory another user took, which the app's user can no longer enter. Once it is the app's user's own directory again, the call gives its own answer.

## What it logs

sealed's own lines are about who can reach the key file and the files beside it, about a full disk, and about a key file that goes away. Pass the app's logger with `WithLogger` to `OpenKeyFile` and to `OpenKeyFileReadOnly`. Without it, or with a nil logger, the lines go to `slog.Default()`, read at each line, so `slog.SetDefault` routes them. A `KeyFile` keeps its logger for `Create`, `rotate-key` and `RetireKey`.

- One `sealed.file.reachable` warning for each key file, key directory, rotation directory, rotation record or copy sealed reads that everybody can reach, or whose reach filesafe cannot show. One that only a user or group you admit can reach logs nothing. Its `file` attribute is `key_file`, `key_dir`, `rotation_dir`, `rotation_record` or `rotation_copy`, its `reach` attribute says who, in filesafe's words, and its `detail` attribute names the command that closes it. It holds no path. One call logs each of them once, at the step that judges it, and an open that finds another file reads and logs that one too. An open looks for the key file first, judges the key directory once it has opened it, and judges the key file when it reads it. So an open that finds no key file at its first look logs neither, and one that stops before the read, such as a lease wait that runs out or a key file gone in between, logs only the directory.
- One `sealed.file.no_room` warning for each `OpenKeyFile` that serves the key file it found because the disk was full or the quota was spent, as [Writes that survive a power loss](durability.md#writes-that-survive-a-power-loss) describes. Its `file` attribute is `key_file`, its `error` attribute is the operating system's reason, and its `detail` attribute says what to do. It holds no path. An open that finds room again logs nothing.
- One `sealed.file.not_in_place` at ERROR when `InPlace` or `SealAtRest` finds that the key is not at its path any more, with the `file` attribute `key_file` and a `detail`, and one `sealed.file.back` at INFO when it is there again.
- filesafe's own lines for what sealed makes or writes: a warning for each file it writes that others can reach, except the open's write of the file it read; one for a write filesafe cannot report durable; and debug lines where a cleanup step fails.
- The reach comes from the mode bits and the access-control list.

The open's write of the key file it read adds no filesafe line: its read logged that file, and a write it cannot report durable answers `ErrNotDurable`. If the new file's reach differs from the one read, the open logs a second `key_file` line for it. The lock file is never judged by its mode and logs nothing.

On Linux one of sealed's lines clears once the mode and the access-control list grant everybody nothing, as `chmod go=` does.

## What each error means

The errors `rotate-key` and `RetireKey` add are in [What it prints](rotation.md#what-it-prints) and [Retiring the previous key](rotation.md#retiring-the-previous-key).

| Error | When | What to do |
| --- | --- | --- |
| `ErrNoKey` | An otherwise valid call needs a key, and no key file exists yet or the `KeyFile` is closed. `OpenKeyFileReadOnly` found no key file | Call `Create` at a first start, or show the missing-key state |
| `ErrLongTTL` | A `Seal` on the key file's `Sealer` with a ttl over the bound `WithLongestTTL` declared, or any `Seal` when none was | Raise the bound in the app's configuration to cover that ttl, or seal the value on a `Sealer` from `Derive` |
| `ErrUnsafeKeyFile` | The key file, its directory or its lock file is a symlink, not a regular file or directory, or another user's. Another user's key file the app's user cannot open also matches `fs.ErrPermission` | Give the files to the app's user, or remove the symlink. After a change of the app's user id, give the files to the new user |
| `ErrKeyFileFormat` | Not a key file this release reads, or over 512 bytes | Restore the key file from a backup, or run the release that wrote it |
| `ErrKeyFileInUse` | Another `KeyFile` held the lease until the context ended | Stop the other holder, or wait longer |
| `ErrKeyExists` | `Create` found a key in the `KeyFile`, or another file at the path than its own `ErrNotDurable` write, which on a retry also matches `ErrKeyFileChanged` | Open the existing file instead |
| `ErrKeyFileChanged` | Someone changed, moved or removed the key file, its lock file, its directory or a directory above it, or put another file there during a write, which then wrote nothing | After a `PutBack`, do not restart: the app alone has the right key. Move the other file to another place and call `PutBack` again. In every other case decide which file is right, then restart |
| `ErrKeyFileGone` | `InPlace`, or a `SealAtRest` of the key file's `Sealer`, found that the file at the path does not hold the key that seals | Do not stop the app. Bring the folder or the disk back, or call `PutBack`. Where that answers `filesafe.ErrNotMounted`, call `SaveTo` |
| `filesafe.ErrNotMounted` | `Create` or `PutBack` would write into a folder that is gone with the container, or that was deleted on the machine | For `Create`, mount a folder of the machine or a volume with a name there. After `PutBack`, call `SaveTo` before the app is stopped |
| `ErrNotDurable` | filesafe could not report a write durable, a rename failed, or the write again of a file already at the path failed, as in the write `OpenKeyFile` makes of the file it found, unless that write only had no room and the disk confirmed the file | Fix the disk. After `OpenKeyFile`, open again, and after `rotate-key`, run it again. After `Create`, `PutBack`, `TakeBack` or `RetireKey`, retry it on the same `KeyFile` |
| `io.ErrUnexpectedEOF` | The key file was shorter at the read than at its open | Open again, or retry. If it stays short, restore the key file |
| `fs.ErrClosed` | A write on a `KeyFile` whose `Close` has begun | Nothing at shutdown, since nothing was written |
| `fs.ErrPermission` | The app's user cannot read a directory on the path, such as the parent `Create` syncs, or cannot open its own key file | Make it readable by the app's user |
| `filesafe.ErrEmptyPath`, `filesafe.ErrUnsafePath` | The path is empty, relative or holds a NUL byte | Pass an absolute path |

Three failures around a write answer differently:

- The lease failed: the lock file could not be created or opened, as on a read-only filesystem. The call answers the lease's error, never `ErrNotDurable`, and wrote no key file.
- The write returned an error, before its rename, such as `ENOSPC` or `EACCES` while making the new file, or at the rename. The call answers `ErrNotDurable` wrapping that error. An `OpenKeyFile` whose write failed before its rename only for `ENOSPC` or `EDQUOT` first asks the disk to confirm the file it found, and answers it only where that fails. A `Create` or key change with no unproven write answers an error before the rename bare, since the key file is as it was.
- filesafe could not report the write durable, because the directory sync after the rename failed. The call answers `ErrNotDurable` alone. The sync's own error, such as `EIO`, is not in it. filesafe logs a warning for it on the `KeyFile`'s logger, except for the open's write of the key file it read, whose `ErrNotDurable` says it alone.

An error from a done context wraps the context's error. Only a file operation's failure holds a `*sealed.Error`, whose `File` names the file it concerns: `key file`, `lock file`, `key directory` or `rotation directory`. No error shows or hands back a path sealed derived, a key or a line's text. `errors.Is` matches each class, sentinel and errno. `errors.As` reaches the operating system's error only where it names the key file's own path or its directory's, which the caller passed; the operating system's error at the lock file, the rotation directory and its files, a write's temporary file and rename, or the key directory's parent is reduced to its sentinels and errnos.

## Filesystems and hosts

- The lease is an exclusive `flock(2)` on the lock file, opened for writing, which works on local filesystems, NFS and SMB.
- One host only. In three setups the lease excludes only processes on the same host, as flock(2) and nfs(5) describe:
  - SMB before Linux 5.5, or mounted with `nobrl`.
  - An NFS mount with `local_lock=flock` or `local_lock=all`.
  - An NFS mount with `nolock`.
- An NFS server exported with `async` may lose a key file it reported written, as exports(5) warns.
- On a read-only filesystem, `OpenKeyFile` of an existing key file fails with the filesystem's error, `EROFS`, because the lock file is opened for writing. In a directory the app's user cannot write, it fails with an error matching `fs.ErrPermission`. Where no lock file is there yet, that is the lock file's creation error. Else it is `ErrNotDurable`, because it writes the key file again. `OpenKeyFileReadOnly` opens the key file in both cases.
- On NFS, a rename whose reply the server lost may have taken effect, as rename(2) warns. The call answers `ErrNotDurable`. The `KeyFile` and the next open treat the file at the path as described in [Writes that survive a power loss](durability.md#writes-that-survive-a-power-loss).
- On an NFS `hard` mount whose server is down, a running sync, read or write holds `Close` until the server answers. `InPlace` and `SealAtRest` wait for it as well.

## Systems

sealed builds for Linux alone.
