package httpserver

import (
	"net/netip"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/escarcelle/trial-lib/process/health"
)

// told is the condition of code, nil when it is not there.
func told(v *visitors, t *TrustedProxies, code string) *health.Condition {
	var l conditionList
	v.tell(&l, t)
	for i := range l {
		if l[i].Code == code {
			return &l[i]
		}
	}
	return nil
}

// unnamed are the addresses that are told, in order.
func unnamed(v *visitors, t *TrustedProxies) []string {
	var l conditionList
	v.tell(&l, t)
	var got []string
	for _, c := range l {
		if c.Code == "proxy_not_named" {
			got = append(got, c.ID)
		}
	}
	return got
}

// A condition stands for a day after the last visit. What comes back after that is new.
func TestVisitors_aDayAfterTheLast(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		proxies, _ := newTrustedProxies(t.Context(), nil, trustOptions{src: func() ([]netip.Addr, error) { return nil, nil }})
		v := &visitors{noSignIn: func() bool { return true }}
		home, stranger := &ClientResolution{Peer: netip.MustParseAddr("192.168.1.9"), UntrustedForwarding: true}, netip.MustParseAddr("8.8.8.8")
		both := func() { v.came(home, proxies); v.entered(stranger, proxies) }
		const day = 24 * time.Hour
		start := time.Now().UTC()
		both()
		time.Sleep(day - time.Second)
		last := time.Now().UTC()
		both()
		time.Sleep(day - time.Second)
		for _, code := range []string{"proxy_not_named", "open_to_strangers"} {
			c := told(v, proxies, code)
			if c == nil || !c.Since.Equal(start) {
				t.Fatalf("%s, a day less a second after the last visit: %+v, want it since %v", code, c, start)
			}
			if got, want := string(c.Facts["last_seen_at"]), last.Format(`"2006-01-02T15:04:05Z"`); got != want {
				t.Errorf("%s: last_seen_at %s, want %s", code, got, want)
			}
		}
		time.Sleep(time.Second)
		for _, code := range []string{"proxy_not_named", "open_to_strangers"} {
			if c := told(v, proxies, code); c != nil {
				t.Errorf("%s stands a day after the last visit", code)
			}
		}
		again := time.Now().UTC()
		both()
		for _, code := range []string{"proxy_not_named", "open_to_strangers"} {
			if c := told(v, proxies, code); c == nil || !c.Since.Equal(again) {
				t.Errorf("%s, seen anew: %+v, want it since %v", code, c, again)
			}
		}
	})
}

// Each machine is told for itself, up to four. A stranger who sends the header takes the
// place of none.
func TestVisitors_severalProxies(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		proxies, _ := newTrustedProxies(t.Context(), nil, trustOptions{src: func() ([]netip.Addr, error) { return nil, nil }})
		v := &visitors{}
		by := func(addrs ...string) {
			for _, a := range addrs {
				v.came(&ClientResolution{Peer: netip.MustParseAddr(a), UntrustedForwarding: true}, proxies)
			}
		}
		want := func(when string, addrs ...string) {
			t.Helper()
			if got := unnamed(v, proxies); !slices.Equal(got, addrs) {
				t.Errorf("%s: %q, want %q", when, got, addrs)
			}
		}
		by("fd00::9", "172.18.0.6", "8.8.8.8", "172.18.0.5", "127.0.0.1", "172.18.0.7")
		want("five of them and a stranger", "127.0.0.1", "172.18.0.5", "172.18.0.6", "fd00::9")
		if _, err := proxies.Replace([]string{"172.18.0.6"}); err != nil {
			t.Fatal(err)
		}
		by("172.18.0.7")
		want("one is named", "127.0.0.1", "172.18.0.5", "172.18.0.7", "fd00::9")
		time.Sleep(23 * time.Hour)
		by("172.18.0.5")
		time.Sleep(time.Hour)
		by("172.18.0.8")
		want("three are silent for a day", "172.18.0.5", "172.18.0.8")
	})
}

// A proxy that was named and is taken out of the list again is told at its next visit. So
// is one whose address was the host's relay for a while.
func TestVisitors_aNamedProxyIsForgotten(t *testing.T) {
	for _, how := range []string{"named", "relay"} {
		t.Run(how, func(t *testing.T) {
			const proxy = "172.18.0.5"
			var relays []netip.Addr
			proxies, _ := newTrustedProxies(t.Context(), nil, trustOptions{src: func() ([]netip.Addr, error) { return relays, nil }})
			v := &visitors{}
			v.came(&ClientResolution{Peer: netip.MustParseAddr(proxy), UntrustedForwarding: true}, proxies)
			set := func(entries ...string) {
				if _, err := proxies.Replace(entries); err != nil {
					t.Fatal(err)
				}
			}
			if how == "named" {
				set(proxy)
			} else {
				relays = []netip.Addr{netip.MustParseAddr(proxy)}
				set()
			}
			if c := told(v, proxies, "proxy_not_named"); c != nil {
				t.Errorf("still told: %+v", c)
			}
			relays = nil
			set()
			if c := told(v, proxies, "proxy_not_named"); c != nil {
				t.Errorf("told again without a visit: %+v", c)
			}
			v.came(&ClientResolution{Peer: netip.MustParseAddr(proxy), UntrustedForwarding: true}, proxies)
			if c := told(v, proxies, "proxy_not_named"); c == nil {
				t.Error("not told at its next visit")
			}
		})
	}
}

// The host's own internet address is no stranger's: a program on it calls the app by the
// name that others use.
func TestVisitors_theHostItself(t *testing.T) {
	own, other := netip.MustParseAddr("8.8.4.4"), netip.MustParseAddr("8.8.8.8")
	proxies, _ := newTrustedProxies(t.Context(), nil, trustOptions{src: func() ([]netip.Addr, error) { return []netip.Addr{own}, nil }})
	v := &visitors{noSignIn: func() bool { return true }}
	v.entered(own, proxies)
	if c := told(v, proxies, "open_to_strangers"); c != nil {
		t.Errorf("the host itself: %+v", c)
	}
	v.entered(other, proxies)
	if c := told(v, proxies, "open_to_strangers"); c == nil {
		t.Error("a stranger is not told")
	}
}
