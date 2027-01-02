# Upgrading

This page lists, newest first, each change of health that asks you to make an edit, and the edit. A section is named by its change, not by a release.

## The last log lines have names too

Seven messages were sentences still. Each is a name now, and its fields are the same. If a test, an alert, a log query or the smoke test of your image looks for an old message, look for the name. A test that wants an old message to be absent passes without proving anything, so change it too.

| Old message | Name |
| --- | --- |
| `health state changed` | `health.state.changed` |
| `health marker directory not writable, marker in degraded mode` | `health.marker.folder_unwritable` |
| `health marker not writable, marker in degraded mode` | `health.marker.file_unwritable` |
| `health marker writable again, leaving degraded mode` | `health.marker.writable_again` |
| `health marker write recovered` | `health.marker.write_recovered` |
| `failed to create health marker` | `health.marker.create_failed` |
| `failed to remove health marker` | `health.marker.remove_failed` |

## The path kind `export` is gone

`Codes.Check` refuses a `data_reach_wide` condition whose `path_kind` is `export`. An app that raised it for a folder into which it delivers files stops reporting that folder, since who may read there is the choice of whoever set it up. Report a file that you delivered with a mode of your own choosing as `data`.

## health has a new name

`github.com/cplieger/go/health` is `github.com/escarcelle/trial-lib/process/health` now. [The new names](../../../docs/moved.md) has the steps, and the names of all the others.

If your version is older than the last one under the old name, take [the steps up to there](https://github.com/escarcelle/lib/blob/a72f792bddb27988ce8ff6ed86ccd89e9d895a0c/health/docs/migrating.md) first.
