package httpserver_test

import (
	"net"
	"net/http"
	"slices"
	"testing"

	"github.com/escarcelle/trial-lib/web/httpserver"
)

// ownAddress is an address of this machine that is not loopback, under which rootless
// Podman hands strangers on.
func ownAddress(t *testing.T) string {
	t.Helper()
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range addrs {
		if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil && n.IP.IsPrivate() {
			return n.IP.String()
		}
	}
	return ""
}

// Which visit is told, through the ports as an app opens them. from is the address the
// connection comes from.
func TestPortsConditions_visitors(t *testing.T) {
	const home, internet = "192.168.77.9", "8.8.8.8"
	always, never := func() bool { return true }, func() bool { return false }
	handedOn := []string{"X-Forwarded-For", "192.168.77.20"}
	secure := []string{"X-Forwarded-For", "9.9.9.9", "X-Forwarded-Proto", "https"}
	for _, tt := range []struct {
		noSignIn func() bool
		name     string
		from     string
		want     string
		host     string
		header   []string
		trusted  []string
		plain    bool
	}{
		{name: "a proxy at home, HTTPS port", from: home, header: handedOn, want: "proxy_not_named"},
		{name: "a proxy at home, plain port", from: home, header: handedOn, want: "proxy_not_named", plain: true},
		{name: "a proxy at home that is turned away under the app's own name", from: home, header: handedOn, want: "proxy_not_named", host: "app.internal"},
		{name: "a proxy at home under a name nobody entered", from: home, header: handedOn, host: "elsewhere.example"},
		{name: "a machine at home", from: home, noSignIn: always},
		{name: "a proxy that is named", from: home, header: secure, trusted: []string{home}, noSignIn: always},
		{name: "a proxy in the internet", from: internet, header: handedOn},
		{name: "the machine's own address", from: ownAddress(t), header: handedOn},
		{name: "a stranger, no sign-in", from: internet, noSignIn: always, want: "open_to_strangers"},
		{name: "a stranger with a proxy's header, no sign-in", from: internet, header: handedOn, noSignIn: always, want: "open_to_strangers"},
		{name: "a stranger, an app that always asks", from: internet},
		{name: "a stranger, an app that asks now", from: internet, noSignIn: never},
		{name: "a stranger on the plain port", from: internet, noSignIn: always, plain: true},
		{name: "a stranger over IPv6", from: "2606:4700:4700::1111", noSignIn: always},
		{name: "a stranger who calls for himself from a trusted network", from: internet, trusted: []string{"8.8.8.0/24"}, noSignIn: always, want: "open_to_strangers"},
		{name: "a stranger through a named proxy in the internet", from: internet, header: secure, trusted: []string{internet}, noSignIn: always},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if tt.from == "" {
				t.Skip("this machine has no private IPv4 address")
			}
			c := portsOf(t)
			c.NoSignIn, c.Settings.TrustedProxies = tt.noSignIn, tt.trusted
			c.Outer = []httpserver.Middleware{httpserver.ComesFrom(&tt.from)}
			p, client, _ := openPorts(t, c)
			if got := p.Conditions(); len(got) != 0 {
				t.Fatalf("before the first visit: %v", got)
			}
			url, want := client.https("/"), http.StatusOK
			if tt.plain {
				url, want = client.plain("/"), http.StatusPermanentRedirect
			}
			if tt.host != "" {
				want = http.StatusForbidden
			}
			if got := client.send(t, http.MethodGet, url, tt.host, tt.header...); got.StatusCode != want {
				t.Fatalf("GET %s = %d, want %d", url, got.StatusCode, want)
			}
			var got []string
			for _, cond := range p.Conditions() {
				if err := httpserver.ConditionCodes().Check(cond); err != nil {
					t.Error(err)
				}
				got = append(got, cond.Code)
				if a := string(cond.Facts["address"]); cond.Code == "proxy_not_named" && a != `"`+home+`"` {
					t.Errorf("address = %s, want %s", a, home)
				}
			}
			if want := slices.DeleteFunc([]string{tt.want}, func(s string) bool { return s == "" }); !slices.Equal(got, want) {
				t.Errorf("Conditions = %q, want %q", got, want)
			}
		})
	}
}

// Both end with what caused them: the proxy is named, and the app asks for a password.
func TestPortsConditions_visitorsRepaired(t *testing.T) {
	c := portsOf(t)
	asks := false
	c.NoSignIn = func() bool { return !asks }
	from := "192.168.77.9"
	c.Outer = []httpserver.Middleware{httpserver.ComesFrom(&from)}
	p, client, _ := openPorts(t, c)
	client.send(t, http.MethodGet, client.https("/"), "", "X-Forwarded-For", "192.168.77.20")
	from = "8.8.8.8"
	client.send(t, http.MethodGet, client.https("/"), "")
	codes := func() []string {
		var got []string
		for _, cond := range p.Conditions() {
			got = append(got, cond.Code)
		}
		return got
	}
	if got := codes(); !slices.Equal(got, []string{"proxy_not_named", "open_to_strangers"}) {
		t.Fatalf("Conditions = %q, want both", got)
	}
	if err := p.Apply(t.Context(), &httpserver.PortSettings{TrustedProxies: []string{"192.168.77.0/24"}}); err != nil {
		t.Fatal(err)
	}
	if got := codes(); !slices.Equal(got, []string{"open_to_strangers"}) {
		t.Errorf("once the proxy's network is named: %q", got)
	}
	asks = true
	if got := codes(); len(got) != 0 {
		t.Errorf("once the app asks for a password: %q", got)
	}
	asks = false
	if got := codes(); len(got) != 0 {
		t.Errorf("the password is gone again, and nobody came since: %q", got)
	}
}

// Who came while the app asked for a password was no danger, also when it asks no more.
func TestPortsConditions_aVisitWhileTheAppAsked(t *testing.T) {
	c := portsOf(t)
	asks := true
	c.NoSignIn = func() bool { return !asks }
	c.Outer = []httpserver.Middleware{func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			r.RemoteAddr = "8.8.8.8:40000"
			next.ServeHTTP(w, r)
		})
	}}
	p, client, _ := openPorts(t, c)
	client.send(t, http.MethodGet, client.https("/"), "")
	asks = false
	if got := p.Conditions(); len(got) != 0 {
		t.Errorf("Conditions = %v, want none before the next visit", got)
	}
}

// A request that the app turns away for its Host says nothing about a proxy of yours.
func TestPortsConditions_aNameTheAppDoesNotKnow(t *testing.T) {
	c := portsOf(t)
	p, client, _ := openPorts(t, c)
	header := []string{"X-Forwarded-For", "192.168.77.20"}
	if got := client.send(t, http.MethodGet, client.https("/"), "elsewhere.example", header...); got.StatusCode != http.StatusForbidden {
		t.Fatalf("GET with a Host that is not listed = %d", got.StatusCode)
	}
	if got := p.Conditions(); len(got) != 0 {
		t.Errorf("Conditions = %v", got)
	}
	client.send(t, http.MethodGet, client.https("/"), "", header...)
	if got := p.Conditions(); len(got) != 1 || string(got[0].Facts["address"]) != `"127.0.0.1"` {
		t.Errorf("Conditions = %v, want the proxy on this machine", got)
	}
}
