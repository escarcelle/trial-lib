# Upgrading

This page lists, newest first, each change of scheduler that asks you to make an edit, and the edit. A section is named by its change, not by a release.

## The file calls take a root and an entry name

`NewStamp`, `TryLock`, `ReadHolder` and `NewSlotFile` took a path, and `NewExclusive` a directory. They followed a link at that path, so somebody who could write in the directory could have another file of the app written over. They take the open directory now, and the name of the file in it. The files keep their names, their places and their content.

1. Open each directory once at start, with `filesafe.OpenRootNoFollow(dir)` from `github.com/escarcelle/trial-lib/core/filesafe`, and keep it open while the calls are in use. If you check the directory before you use it, check it on the open one, as with `filesafe.CheckDataDirInRoot(root, ".")`.
2. Replace `NewStamp("/data/.last-run")` with `NewStamp(root, ".last-run")`, and change `TryLock`, `ReadHolder` and `NewSlotFile` in the same way. Replace `NewExclusive("/config", ...)` with `NewExclusive(root, ...)`.
3. Let the app write in the directory of its stamp. `Record` puts a new file in the place of the old one, where the right to write the file was enough before. If a stamp, a lock or a slot file is a link, put the file itself there.
4. Sweep the directory of a stamp at start, with `filesafe.CleanupStaleTempsInRoot`. `Record` writes a temp file and renames it, and a crash in between leaves one behind.
5. A record dated after now counts as no record, so the job runs at start, where it waited for its next time. If you worked around such a record, remove that code.
6. New lock and slot files have mode 0600, where they had 0644. If another user of the container reads a lock file with `ReadHolder`, let it run as the app's user.
7. If a test looks for the path in an error of these calls, let it look for the kind, such as `fs.ErrNotExist` or `filesafe.ErrSymlinkTarget`. `errors.As` to `*fs.PathError` finds no path any more.
8. Build and test the package on Linux, or in a container. It builds nowhere else now, where all but `admit` needed a Unix system before.

## scheduler has a new name

`github.com/cplieger/go/scheduler` is `github.com/escarcelle/trial-lib/process/scheduler` now. [The new names](../../../docs/moved.md) has the steps, and the names of all the others.

If your version is older than the last one under the old name, take [the steps up to there](https://github.com/escarcelle/lib/blob/a72f792bddb27988ce8ff6ed86ccd89e9d895a0c/scheduler/docs/migrating.md) first.
