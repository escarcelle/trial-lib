# Installing from a checkout

Every version of potence is published with its worker, so [the two commands of the README](../README.md#install) are all you need. This page is for a commit that has no version.

potence analyzes Go itself and starts the worker `potence-js` for JavaScript and TypeScript. It runs only a worker of its own build: at the start the worker names its build, and with any other build the run ends with exit code 3 and `run failure: frontend-version`, which names both. So build the two from one commit.

```sh
git clone --no-tags https://github.com/escarcelle/potence.git
cd potence
go install ./cmd/potence
cd internal/frontends/js/npm
npm ci
npm install --global --ignore-scripts "./$(npm pack --silent)"
```

The option `--no-tags` matters: on a commit that has a version, Go names the host by that version, and the worker by its commit.

If you installed the host with `go install go.escarcelle.dev/potence/cmd/potence@<commit>`, pack the worker with `BUILD_ID_DIGITS=12 npm pack --silent`, because Go names such a build by 12 digits of the commit.

## Check the pair

```sh
potence version
cat "$(npm root --global)/@escarcelle/potence-js/src/build-id.json"
```

Both name the commit. The first ends with its first 12 digits, and the second has it whole behind `devel+`.
