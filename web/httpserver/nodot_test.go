package httpserver_test

import (
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"testing"
	"time"

	"github.com/escarcelle/trial-lib/core/errcode"
	"github.com/escarcelle/trial-lib/web/httpserver"
)

// An app with a sign-in is reached by the name of its container without an entry, and by no
// other name that nobody has entered.
func TestPorts_aNameWithoutADot(t *testing.T) {
	const name = "seadex_scout:8443"
	key := []string{"Authorization", "Bearer made-up"}
	type ask struct {
		method, port, path string
		fields             []string
		host               string
		want               int
		code               errcode.Code // "" for host_not_allowed
	}
	asks := []ask{
		{http.MethodGet, "https", "/", nil, name, http.StatusOK, ""},
		{http.MethodGet, "https", "/", nil, "Notes.", http.StatusOK, ""},
		{http.MethodGet, "https", "/", nil, "notes.example", http.StatusForbidden, ""},
		{http.MethodGet, "https", "/", nil, "notes.local", http.StatusForbidden, ""},
		{http.MethodGet, "https", "/", []string{"X-Forwarded-For", "192.0.2.7"}, name, http.StatusForbidden, ""},
		{http.MethodGet, "https", "/", []string{"Via", "1.1 proxy"}, name, http.StatusForbidden, ""},
		{http.MethodGet, "plain", "/torznab?t=caps", nil, name, http.StatusOK, ""},
		{http.MethodPost, "plain", "/torznab", nil, name, http.StatusForbidden, "auth_https_required"},
		{http.MethodPost, "plain", "/items", key, name, http.StatusOK, ""},
		{http.MethodGet, "plain", "/items", key, name, http.StatusOK, ""},
		{http.MethodGet, "plain", "/items", key, "notes.example", http.StatusForbidden, ""},
		{http.MethodPost, "plain", "/items", nil, name, http.StatusForbidden, "auth_https_required"},
		{http.MethodGet, "plain", "/items", []string{"Cookie", "sid=1"}, name, http.StatusForbidden, "auth_https_required"},
		{http.MethodGet, "plain", "/hello?a=1", nil, name, http.StatusPermanentRedirect, ""},
		{http.MethodGet, "ops", "/healthz", nil, name, http.StatusForbidden, ""},
		// A page opened by that name is the app's own only where the browser says so.
		{http.MethodPost, "https", "/", []string{"Cookie", "sid=1", "Sec-Fetch-Site", "same-origin"}, name, http.StatusOK, ""},
		{http.MethodPost, "https", "/", []string{"Cookie", "sid=1", "Origin", "https://" + name}, name, http.StatusForbidden, "cross_origin_refused"},
	}
	for mode, c := range map[string]struct {
		signIn, asksNobody bool
	}{
		"with a sign-in": {signIn: true}, "without one": {}, "with one that asks nobody yet": {true, true},
	} {
		for _, saved := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s, an address saved %v", mode, saved), func(t *testing.T) {
				a := portsOf(t)
				a.HomeKeys, a.SignIn = true, c.signIn
				if c.asksNobody {
					a.NoSignIn = func() bool { return true }
				}
				a.Surfaces = []httpserver.ProtocolSurface{{Prefix: "/torznab", Refuse: func(w http.ResponseWriter, _ *http.Request, _ errcode.Code) { w.WriteHeader(http.StatusTeapot) }}}
				entry := ""
				if saved {
					a.Settings.PublicURLs, entry = []string{"https://app.example:9443", "https://other.example"}, "app.example:9443"
				}
				a.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					matched, _ := httpserver.MatchedAuthority(r.Context())
					_, _ = io.WriteString(w, matched)
				})
				_, app, _ := openPorts(t, a)
				for _, ask := range asks {
					url := map[string]string{"https": app.https(ask.path), "plain": app.plain(ask.path), "ops": "http://" + a.Addrs.Ops + ask.path}[ask.port]
					want, wantCode := ask.want, ask.code
					if !c.signIn || c.asksNobody || want == http.StatusPermanentRedirect && !saved {
						want, wantCode = http.StatusForbidden, ""
					}
					got := app.send(t, ask.method, url, ask.host, ask.fields...)
					if got.StatusCode != want {
						t.Errorf("%s %s on the %s port, Host %s, %q: %d, want %d", ask.method, ask.path, ask.port, ask.host, ask.fields, got.StatusCode, want)
						continue
					}
					switch want {
					case http.StatusForbidden:
						if wantCode == "" {
							wantCode = "host_not_allowed"
						}
						if code := errorCode(t, got); code != wantCode {
							t.Errorf("%s %s on the %s port, Host %s, %q: %s, want %s", ask.method, ask.path, ask.port, ask.host, ask.fields, code, wantCode)
						}
					case http.StatusOK:
						if string(got.Body) != entry {
							t.Errorf("%s %s: MatchedAuthority is %q, want %q", ask.method, ask.path, got.Body, entry)
						}
					case http.StatusPermanentRedirect:
						if to := got.Header.Get("Location"); to != "https://app.example:9443/hello?a=1" || got.Header.Get("Cache-Control") != "no-store" {
							t.Errorf("the plain port leads to %s, %q, want the saved address, which a browser does not keep", to, got.Header.Get("Cache-Control"))
						}
					}
				}
			})
		}
	}
}

// What the app is told about such a name holds on every way to its routes, and a name that is
// entered is as any other.
func TestByNameWithoutDot(t *testing.T) {
	c := portsOf(t)
	c.SignIn, c.HomeKeys = true, true
	c.Settings.PublicURLs = []string{"https://app.example", "https://nas"}
	c.Surfaces = []httpserver.ProtocolSurface{{Prefix: "/torznab", Refuse: func(http.ResponseWriter, *http.Request, errcode.Code) {}}}
	c.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, httpserver.ByNameWithoutDot(r.Context()), " ", httpserver.CountsAsHTTPS(r.Context()))
	})
	_, app, _ := openPorts(t, c)
	for host, byName := range map[string]bool{"notes": true, "nas": false, "app.example": false, "127.0.0.1": false, "localhost": false} {
		for url, https := range map[string]bool{app.https("/"): true, app.plain("/torznab"): false, app.plain("/items"): false} {
			var key []string
			if url == app.plain("/items") {
				key = []string{"Authorization", "Bearer made-up"}
			}
			if got, want := app.send(t, http.MethodGet, url, host, key...), fmt.Sprint(byName, " ", https); string(got.Body) != want {
				t.Errorf("%s by %s: %d %s, want %s", url, host, got.StatusCode, got.Body, want)
			}
		}
	}
	if httpserver.ByNameWithoutDot(t.Context()) {
		t.Error("true outside a gate")
	}
}

// Whoever came by such a name does not lose it with a save, since it is in no list.
func TestPortsCheck_aNameWithoutADot(t *testing.T) {
	c := portsOf(t)
	c.SignIn = true
	var p *httpserver.Ports
	var got httpserver.PortsCheck
	c.Handler = http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		got = p.Check(r.Context(), &httpserver.PortSettings{PublicURLs: []string{"https://app.example"}})
	})
	p, app, _ := openPorts(t, c)
	if status := app.send(t, http.MethodGet, app.https("/"), "notes").StatusCode; status != http.StatusOK || got.LosesName || got.LosesProxy {
		t.Errorf("%d and %+v, want 200 and no warning", status, got)
	}
}

// A proxy that is entered brings nobody in by such a name, with its headers or without.
func TestPorts_aNameWithoutADotByAnEnteredProxy(t *testing.T) {
	c := portsOf(t)
	c.SignIn = true
	c.Settings.TrustedProxies = []string{"127.0.0.1"}
	_, app, _ := openPorts(t, c)
	for _, fields := range [][]string{nil, {"X-Forwarded-For", "192.0.2.7", "X-Forwarded-Proto", "https"}} {
		for port, url := range map[string]string{"HTTPS": app.https("/"), "plain": app.plain("/")} {
			if got := app.send(t, http.MethodGet, url, "seadex_scout", fields...); got.StatusCode != http.StatusForbidden || errorCode(t, got) != "host_not_allowed" {
				t.Errorf("the %s port, %q: %d, want 403 host_not_allowed", port, fields, got.StatusCode)
			}
		}
	}
}

// Wrong keys by such a name hold up what comes by it, and not the same machine by the IP address.
func TestPorts_wrongKeysByANameWithoutADot(t *testing.T) {
	c := portsOf(t)
	c.SignIn, c.HomeKeys = true, true
	limiter, err := httpserver.NewFailureLimiter(httpserver.FailureLimits{
		PerKey: 2, PerKeyWindow: time.Hour, Global: 2, GlobalWindow: time.Hour, MaxKeys: 10, TrustPerGroup: 1, TrustWindow: time.Hour,
	})
	if err != nil {
		t.Fatal(err)
	}
	right := func(r *http.Request) bool { return r.Header.Get("Authorization") == "Bearer right" }
	c.Handler = limiter.Middleware(
		func(r *http.Request) netip.Addr { return httpserver.ResolveClient(r).IP },
		func(r *http.Request) (presented, valid bool) { return true, right(r) }, nil,
	)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !right(r) {
			w.WriteHeader(http.StatusUnauthorized)
		}
	}))
	_, app, _ := openPorts(t, c)
	for i, ask := range []struct {
		host, key string
		want      int
	}{
		{"notes", "wrong", http.StatusUnauthorized},
		{"notes", "wrong", http.StatusUnauthorized},
		{"notes", "right", http.StatusTooManyRequests},
		{"", "right", http.StatusOK},
		{"", "wrong", http.StatusUnauthorized},
	} {
		if got := app.send(t, http.MethodPost, app.plain("/items"), ask.host, "Authorization", "Bearer "+ask.key); got.StatusCode != ask.want {
			t.Errorf("request %d, a %s key by %q: %d, want %d", i, ask.key, ask.host, got.StatusCode, ask.want)
		}
	}
}
