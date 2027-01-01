// Command none is an app on account and accesshttp that wires no passkeys,
// no single sign-on and no authenticator-app codes.
package main

import (
	"context"
	"log"

	"go.escarcelle.dev/access/account"
	"go.escarcelle.dev/access/account/testdata/links/internal/mount"
)

func main() {
	log.Fatal(mount.Serve(context.Background(), account.PasskeyMethod{}, account.OIDCMethod{}, account.TOTPConfig{}))
}
