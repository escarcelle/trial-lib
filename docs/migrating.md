# Upgrading

This page lists, newest first, what each breaking change of forgeapi changed and the edits a consumer makes for it. To find the steps between your pin and the new one, compare this page at both versions, and do the edits it adds oldest first. The steps up to the old name's last version stand on [its page](https://github.com/escarcelle/forgeapi/blob/v3.0.0-dev.139/docs/migrating.md).

## The module has a new name

`github.com/cplieger/forgeapi/v3` is `go.escarcelle.dev/forgeapi`, and its numbers begin again at `v1.0.0-dev.1`. Nothing else has changed between `v3.0.0-dev.139` and the first version under the new name. The old versions stay where they are and go on working.

### Edits, in order

1. Replace `github.com/cplieger/forgeapi/v3` with `go.escarcelle.dev/forgeapi` in each import. The packages below it keep their names.
2. Run `go get go.escarcelle.dev/forgeapi@latest`, and then `go mod tidy`, which takes the old module out.
3. Do both in one change: the types of the two modules are different to Go, so a program cannot hand a value of the one to the other.
