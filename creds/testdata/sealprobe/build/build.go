// Package build names the acquisition the client admits and its builder from
// outside package creds, which must not compile.
package build

import "go.escarcelle.dev/forgeapi/creds"

var (
	_ = creds.acquisition{}
	_ = creds.newAcquisition
)
