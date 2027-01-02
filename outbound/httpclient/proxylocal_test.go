package httpclient_test

import (
	"net/http"
	"testing"

	"github.com/escarcelle/trial-lib/outbound/httpclient"
)

// A proxy that is asked for localhost would connect to itself, however the name is written.
func TestProxyFunc_neverProxiesLocalhost(t *testing.T) {
	proxy, err := httpclient.ProxyFunc("http://proxy.example:3128", "http://proxy.example:3128", "")
	if err != nil {
		t.Fatal(err)
	}
	for url, proxied := range map[string]bool{
		"https://localhost/": false, "https://LOCALHOST/": false, "http://LocalHost:8080/": false, "https://localhost./": false,
		"https://127.0.0.1/": false, "https://[::1]/": false,
		"https://localhost.example/": true, "https://my-localhost/": true, "https://example.com/": true,
	} {
		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, url, http.NoBody)
		if err != nil {
			t.Fatal(err)
		}
		if by, err := proxy(req); err != nil || (by != nil) != proxied {
			t.Errorf("%s by %v, %v; want by the proxy %v", url, by, err, proxied)
		}
	}
}
