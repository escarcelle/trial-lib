package settingsapi

import (
	"errors"
	"slices"

	"github.com/escarcelle/trial-lib/core/errcode"
	"github.com/escarcelle/trial-lib/outbound/httpclient"
	"github.com/escarcelle/trial-lib/sqlitestore/settings"
	"github.com/escarcelle/trial-lib/web/httpwire"
)

// Address is the address of another service, such as https://nas.example:8989/sonarr, in a
// section or in a row of the app's own. An empty one is none, which Check lets pass.
type Address string

// Bytes bounds the address.
func (Address) Bytes() (lo, hi int) { return 0, 2048 }

// Format marks it as an address in the document of the API, for the page that draws its field.
func (Address) Format() string { return "uri" }

// Check refuses at path what [httpclient.ParseBaseURL] refuses, with the code of
// [AddressCodes] for its reason. It changes nothing: a client parses the address again.
func (a Address) Check(f settings.Findings, path string, opts ...httpclient.BaseURLOption) {
	if a == "" {
		return
	}
	_, err := httpclient.ParseBaseURL(string(a), opts...)
	if err == nil {
		return
	}
	code := addressCode(httpclient.BaseURLMalformed)
	if bad, is := errors.AsType[*httpclient.BaseURLError](err); is && slices.Contains(addressReasons, bad.Reason) {
		code = addressCode(bad.Reason)
	}
	f.Refuse(path, code, path)
}

var addressReasons = []httpclient.BaseURLReason{
	httpclient.BaseURLMalformed, httpclient.BaseURLScheme, httpclient.BaseURLPlaintext, httpclient.BaseURLUserInfo,
	httpclient.BaseURLHost, httpclient.BaseURLPort, httpclient.BaseURLQuery, httpclient.BaseURLPath,
}

func addressCode(why httpclient.BaseURLReason) errcode.Code { return errcode.Code("address_" + why) }

// AddressCodes are the codes of [Address.Check], for the Codes of a section or a row that
// calls it.
func AddressCodes() []errcode.Code {
	all := make([]errcode.Code, len(addressReasons))
	for i, why := range addressReasons {
		all[i] = addressCode(why)
	}
	return all
}

// AddressSpecs are these codes with what to change, for the app's catalog
// ([httpwire.NewCatalog]).
func AddressSpecs() map[errcode.Code]httpwire.Spec {
	all := map[errcode.Code]httpwire.Spec{}
	for _, why := range addressReasons {
		e := httpclient.BaseURLError{Reason: why}
		all[addressCode(why)] = httpwire.Spec{Finding: true, Remediation: "Change the address: " + e.Advice() + "."}
	}
	return all
}
