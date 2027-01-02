# Upgrading

This page lists, newest first, what a change asks of you. A version that asks nothing has no section here.

## deadset is called potence now

potence is the program that was called deadset, and it lives at [escarcelle/potence](https://github.com/escarcelle/potence). Its versions begin again at v1.0.0. It finds the same dead code as the newest test version of deadset 2, and every name around it is new. If you come from deadset 1.12 or older, read the next section first.

| Before | Now |
| --- | --- |
| `go install github.com/cplieger/deadset/v2/cmd/deadset@<version>` | `go install go.escarcelle.dev/potence/cmd/potence@<version>` |
| `npm install --global @cplieger/deadset-ts@<version>` | `npm install --global @escarcelle/potence-js@<version>`, always the version of `potence` |
| `deadset.json`, `deadset-ignore.json`, `deadset-baseline.json`, `deadset-edges.json` | `potence.json`, `potence-ignore.json`, `potence-baseline.json`, `potence-edges.json` |
| a comment `deadset:ignore DS1002 -- <reason>` | `potence:ignore PT1002 -- <reason>` |
| the codes `DS1001` to `DS9006` | `PT1001` to `PT9006`, with the same numbers |
| the language `ts`, its settings such as `ts.entry_files`, and refs such as `ts://./src/a.ts#f` | `js`, `js.entry_files`, `js://./src/a.ts#f` |

To change a repository, run the program for it at the top of a clean checkout. It needs Python 3.

```sh
curl -fsSLO https://raw.githubusercontent.com/escarcelle/potence/dev/scripts/from_deadset.py
python3 from_deadset.py --write
```

It renames the settings files, and changes what they hold and each comment in the code. It then lists every other line that names deadset, such as a step of a workflow. Without `--write` it only shows what it would do.

potence reads no old name. A target that still holds an old settings file, and not the new one, ends the run with exit code 2 and names the file.

- **If a script reads the exit code**, 4 is not used any more: a run ends with 0, 1, 2 or 3.
- **If you upload the SARIF file to GitHub**, every alert is opened once more, because its identity holds the code and the ref. Delete the analyses of the old category `deadset` to close the old ones.
- **If you installed deadset-go by itself**, install `potence`. It analyzes Go without any other program.

## deadset 1 had other settings

Between deadset 1.12 and potence more has changed than names, and the program above does not change it for you. Do this first:

- **If you have a `deadset-edges.json`**, turn its list `edges` into an object, with each edge under its `id`. [Cross-language edges](edges.md) shows one.
- **Remove `providers` from `deadset.json`.** Nothing but the JavaScript worker is installed beside potence, and a run that finds the key ends with exit code 2.
- **If you call `deadset analyze` with `--run-dir`**, read the report on standard output instead, in the format `--formats=json` gives, and the SARIF file at the path `--sarif` names.
- **Expect some notes to be out of date**, because a few codes have changed. potence names each comment and each entry that fits nothing any more, and says what to do with it.
