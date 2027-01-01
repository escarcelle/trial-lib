// Command oidc is an app on account and accesshttp that wires single
// sign-on alone.
package main

import (
	"context"
	"log"
	"os"

	"github.com/cplieger/go/core/masked"
	"go.escarcelle.dev/access/account"
	"go.escarcelle.dev/access/account/testdata/links/internal/mount"
	"go.escarcelle.dev/access/oidc"
)

func main() {
	ctx := context.Background()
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
	sso := oidc.Method(provider)
	log.Fatal(mount.Serve(ctx, account.PasskeyMethod{}, sso, account.TOTPConfig{}))
}
