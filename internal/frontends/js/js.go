// Package js is the launch settings of the JavaScript and TypeScript front
// end, which runs as the worker process potence-js built from the npm package
// beside this file.
package js

import (
	"strings"

	"go.escarcelle.dev/potence/internal/frontend"
	"go.escarcelle.dev/potence/internal/vocab"
)

// Command is the worker's executable, looked up on PATH.
const Command = "potence-js"

// New is the front end, for a host whose build identity is identity.
func New(identity string) *frontend.Worker {
	return &frontend.Worker{Lang: vocab.JS, Command: Command, Identity: identity, Install: install(identity)}
}

// install says how to install the worker of the build identity: a version's by
// name, a checkout's packed from the same commit as the host.
func install(identity string) string {
	if strings.HasPrefix(identity, "devel+") {
		return "pack the worker from the checkout potence was built from, as docs/install-dev.md shows, and install it"
	}
	return `install it with npm install --global --ignore-scripts --no-audit --no-fund "@escarcelle/potence-js@` + identity + `"`
}
