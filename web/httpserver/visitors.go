package httpserver

import (
	"maps"
	"net/netip"
	"slices"
	"sync"
	"time"

	"github.com/escarcelle/trial-lib/outbound/ssrf"
	"github.com/escarcelle/trial-lib/process/health"
)

const (
	// visitTold is how long one visit keeps its condition. With a day, what comes back every
	// evening is one condition and not a new one each time.
	visitTold = 24 * time.Hour
	// maxUnnamed bounds what anybody at home can fill with addresses.
	maxUnnamed = 4
)

// visits are the first and the last of those that follow each other within visitTold.
type visits struct{ first, last time.Time }

func (v *visits) add(now time.Time) {
	if !v.told(now) {
		v.first = now
	}
	v.last = now
}

func (v *visits) told(now time.Time) bool { return !v.last.IsZero() && now.Sub(v.last) < visitTold }

// visitors keeps the two faults that only a visit shows. A restart forgets them.
type visitors struct {
	noSignIn func() bool           // nil for an app that always asks for one
	unnamed  map[netip.Addr]visits // through each address that sent a proxy's header
	open     visits                // from the internet, while the app asked nobody to sign in
	mu       sync.Mutex
}

// came notes who handed a request on.
func (v *visitors) came(res *ClientResolution, t *TrustedProxies) {
	if v == nil {
		return // a gate that no Ports has made
	}
	if !res.UntrustedForwarding {
		return
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	now := utcSecond(time.Now())
	v.forget(t, now)
	one, known := v.unnamed[res.Peer]
	if !known && len(v.unnamed) == maxUnnamed {
		return
	}
	if v.unnamed == nil {
		v.unnamed = map[netip.Addr]visits{}
	}
	one.add(now)
	v.unnamed[res.Peer] = one
}

// forget drops an address that was silent for long or is trusted by now, and one that is
// never told: any stranger can send the header, so the advice to trust an internet address
// or one of the host's relay addresses would let strangers pass for anybody.
func (v *visitors) forget(t *TrustedProxies, now time.Time) {
	live := t.live.Load().live
	maps.DeleteFunc(v.unnamed, func(at netip.Addr, one visits) bool {
		return !one.told(now) || inTrusted(at, live) || !admittedPeer(at, t)
	})
}

// entered notes a request that the app itself answers and that peer sent for itself. The
// host's own address is no stranger's, and IPv6 does not count: there a phone at home has an
// internet address too.
func (v *visitors) entered(peer netip.Addr, t *TrustedProxies) {
	if v == nil {
		return // a gate that no Ports has made
	}
	if relays, _ := t.relays(); !peer.Is4() || !ssrf.IsPublicAddr(peer) || slices.Contains(relays, peer) || !v.asksNobody() {
		return
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	v.open.add(utcSecond(time.Now()))
}

func (v *visitors) asksNobody() bool {
	v.mu.Lock()
	ask := v.noSignIn
	v.mu.Unlock()
	return ask != nil && ask()
}

func (v *visitors) tell(l *conditionList, t *TrustedProxies) {
	asksNobody := v.asksNobody()
	v.mu.Lock()
	defer v.mu.Unlock()
	now := time.Now()
	v.forget(t, now)
	for _, at := range slices.SortedFunc(maps.Keys(v.unnamed), netip.Addr.Compare) {
		one := v.unnamed[at]
		l.add("proxy_not_named", at.String(), one.first, func(s *health.Facts) {
			s.SetText("address", health.Text(at.String()))
			s.SetInstant("last_seen_at", one.last)
		})
	}
	if !asksNobody {
		v.open = visits{}
	}
	if v.open.told(now) {
		l.add("open_to_strangers", "", v.open.first, func(s *health.Facts) { s.SetInstant("last_seen_at", v.open.last) })
	}
}
