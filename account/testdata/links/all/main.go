// Command all is an app on account and accesshttp that wires passkeys,
// single sign-on and authenticator-app codes.
package main

import (
	"context"
	"log"
	"os"

	"github.com/cplieger/go/core/masked"
	"github.com/cplieger/go/core/sealed"
	"go.escarcelle.dev/access/account"
	"go.escarcelle.dev/access/account/testdata/links/internal/mount"
	"go.escarcelle.dev/access/oidc"
	"go.escarcelle.dev/access/webauthn"
)

func main() {
	ctx := context.Background()
	rp, err := webauthn.New(webauthn.RPConfig{ID: "app.example", DisplayName: "Example"})
	if err != nil {
		log.Fatal(err)
	}
	provider, err := oidc.NewProvider(ctx, oidc.Config{
		IssuerURL:    "https://id.example",
		ClientID:     "app",
		ClientSecret: masked.NewSecret(os.Getenv("OIDC_CLIENT_SECRET")),
		RedirectURL:  "https://app.example/api/auth/oidc/callback",
		Name:         "Example ID",
	})
	if err != nil {
		log.Fatal(err)
	}
	log.Fatal(mount.Serve(ctx,
		webauthn.Method(rp),
		oidc.Method(provider),
		account.TOTPConfig{Sealer: sealed.NewEphemeral(), Issuer: "Example"}))
}
