package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"runtime/debug"
	"strings"

	"go.escarcelle.dev/potence/internal/failure"
	"go.escarcelle.dev/potence/internal/vocab"
	modversion "golang.org/x/mod/module"
	"golang.org/x/mod/semver"
)

// develVersion is the version of a build the toolchain stamped no module
// version on: a test binary, or a build of a tree that is not under version
// control. It is shaped like every other version this command writes, because a
// merged report names the merging product's version and the report schema
// accepts a semantic version and nothing else.
const develVersion = "0.0.0-devel"

// version is the number of the release this program was built for, which the
// release's build sets with -ldflags "-X main.version=v1.2.3". A build by go
// install or go build alone leaves it empty.
var version string

// buildInfo is what the toolchain recorded about this build, under the
// release's number where the build has one.
func buildInfo() (*debug.BuildInfo, bool) {
	info, ok := debug.ReadBuildInfo()
	if ok && version != "" {
		info.Main.Version = version
	}
	return info, ok
}

// bindVersion binds the version verb, which prints the version of this build
// and the Contract version it implements, one to a line.
func (*command) bindVersion(*flag.FlagSet) runner {
	return func(_ context.Context, stdout, _ io.Writer) (int, error) {
		if _, err := fmt.Fprintf(stdout, "potence %s\ncontract %s\n", productVersion(), vocab.ContractVersion); err != nil {
			return 0, failure.Wrap(vocab.RunUnwrittenOutput, fmt.Errorf("write the version: %w", err))
		}
		return vocab.ExitClean, nil
	}
}

// productVersion is this command's own version, which the build carries rather than
// the source and which moves independently of [vocab.ContractVersion]. It is
// the module version the build stamped with the leading v removed, or
// develVersion for a build that records none. Every verb that names this
// command's version reads this one function.
func productVersion() string {
	info, ok := buildInfo()
	if !ok {
		return develVersion
	}
	return versionOf(info.Main.Version)
}

// versionOf is the version one stamped module version names. A module version
// is the letter v followed by a semantic version, so a value without that
// prefix names none: the toolchain writes (devel) for a main module it has no
// version for, and the empty string where a build carries no module version at
// all.
func versionOf(stamped string) string {
	bare, isVersion := strings.CutPrefix(stamped, "v")
	if !isVersion || bare == "" {
		return develVersion
	}
	return bare
}

// buildIdentity is the one string that names this build of the host and of
// the JS worker built beside it, which the worker's hello must equal. A build
// of a release tag, by go install or in a clean checkout at the tag, is the tag
// without its v; another checkout build is devel+<commit>, +dirty when the tree
// had changes (the toolchain then stamps +dirty on the version too); a go
// install of a pseudo-version carries no VCS stamp and is devel+ its 12-digit
// commit; anything else is devel+unknown, which no worker matches.
func buildIdentity(info *debug.BuildInfo) string {
	var revision, modified string
	for _, s := range info.Settings {
		switch s.Key {
		case "vcs.revision":
			revision = s.Value
		case "vcs.modified":
			modified = s.Value
		}
	}
	stamped := info.Main.Version
	switch {
	case semver.IsValid(stamped) && semver.Build(stamped) == "" && !modversion.IsPseudoVersion(stamped):
		return strings.TrimPrefix(stamped, "v")
	case revision != "" && modified == "true":
		return "devel+" + revision + "+dirty"
	case revision != "":
		return "devel+" + revision
	case modversion.IsPseudoVersion(stamped):
		if rev, err := modversion.PseudoVersionRev(stamped); err == nil {
			return "devel+" + rev
		}
	}
	return "devel+unknown"
}
