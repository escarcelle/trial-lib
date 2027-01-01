// Command passkeys is an app on account and accesshttp that wires passkeys
// alone.
package main

import (
	"context"
	"log"

	"go.escarcelle.dev/access/account"
	"go.escarcelle.dev/access/account/testdata/links/internal/mount"
	"go.escarcelle.dev/access/webauthn"
)

func main() {
	rp, err := webauthn.New(webauthn.RPConfig{ID: "app.example", DisplayName: "Example"})
	if err != nil {
		log.Fatal(err)
	}
	passkeys := webauthn.Method(rp)
	log.Fatal(mount.Serve(context.Background(), passkeys, account.OIDCMethod{}, account.TOTPConfig{}))
}
