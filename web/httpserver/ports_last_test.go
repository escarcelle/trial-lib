package httpserver_test

import (
	"errors"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/escarcelle/trial-lib/core/slogx/capture"
	"github.com/escarcelle/trial-lib/web/httpserver"
)

// answers are those to a person who comes by the name app.example, and to a monitoring
// program that calls the operations port by its own.
type answers struct{ https, throughProxy, ops, byNumber int }

func askByName(t *testing.T, c *app, r *running) answers {
	t.Helper()
	return answers{
		https:        r.send(t, http.MethodGet, r.https("/"), "app.example").StatusCode,
		throughProxy: byProxy(t, r.plain("/"), "app.example"),
		ops:          r.send(t, http.MethodGet, "http://"+c.Addrs.Ops+"/healthz", "prometheus.example").StatusCode,
		byNumber:     r.send(t, http.MethodGet, r.https("/"), c.Addrs.HTTPS).StatusCode,
	}
}

// proxy is the address that byProxy calls from.
const proxy = "127.0.0.2"

func byProxy(t *testing.T, url, host string) int {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, url, http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	req.Host = host
	req.Header.Set("X-Forwarded-For", "192.0.2.7")
	req.Header.Set("X-Forwarded-Proto", "https")
	tr := &http.Transport{DialContext: (&net.Dialer{LocalAddr: &net.TCPAddr{IP: net.ParseIP(proxy)}}).DialContext}
	defer tr.CloseIdleConnections()
	resp, err := tr.RoundTrip(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	return resp.StatusCode
}

var (
	everybody   = answers{200, 200, 200, 200}
	numberAlone = answers{403, 403, 403, 200}
)

// again is the same app at its next start, without settings, and what it logs.
func (a *app) again(unknown bool) (*app, *capture.Recorder) {
	next := *a
	log, rec := capture.New()
	next.Settings, next.SettingsUnknown, next.Logger = httpserver.PortSettings{}, unknown, log
	return &next, rec
}

func wantPath(t *testing.T, rec *capture.Recorder, msg capture.Message, path string) {
	t.Helper()
	if got, _ := rec.AttrValueExact(msg, "path"); got != path {
		t.Errorf("%s names %q, want %s, since a person may have to delete it", msg, got, path)
	}
}

// An app whose accounts do not open answers by the names, the proxies and the monitoring names
// of the last time, and with the certificate it had.
func TestOpenPorts_settingsUnknown(t *testing.T) {
	first := portsOf(t)
	first.Settings = httpserver.PortSettings{
		Aliases: []string{"https://owner:sentinel@app.example"}, PublicURLs: []string{"https://app.example/?key=sentinel"}, TrustedProxies: []string{proxy, "sentinel"},
		OpsHosts: []string{"prometheus.example"},
		Files:    httpserver.CertFiles{Certificate: filepath.Join(t.TempDir(), "fullchain.pem"), Key: filepath.Join(t.TempDir(), "privkey.pem")},
	}
	cert, key := httpserver.PEMPair(t, time.Now().Add(-time.Hour), 90, "app.example")
	if err := errors.Join(os.WriteFile(first.Settings.Files.Certificate, []byte(cert), 0o600), os.WriteFile(first.Settings.Files.Key, []byte(key), 0o600)); err != nil {
		t.Fatal(err)
	}
	p, r, stop := openPorts(t, first)
	if got := askByName(t, first, r); got != everybody {
		t.Fatalf("with its settings: %+v", got)
	}
	served := p.Certs().ServingFingerprint()
	if err := stop(); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(first.DataDir, "tls", "ports-last.json")
	b, err := os.ReadFile(file)
	if info, statErr := os.Stat(file); err != nil || statErr != nil || info.Mode().Perm() != 0o600 || strings.Contains(string(b), "sentinel") {
		t.Errorf("the file: %v, %v, %v\n%s\nwant mode 0600, and nothing that only a person typed", err, statErr, info, b)
	}

	bad, said := first.again(true)
	p, r, stop = openPorts(t, bad)
	if got := askByName(t, bad, r); got != everybody {
		t.Errorf("on a day without its settings: %+v, want the names of the last time", got)
	}
	if p.Certs().ServingFingerprint() != served || !httpserver.FromOutside(t, p.Certs(), "app.example") {
		t.Error("the certificate was made anew, or the one from outside is not used")
	}
	wantPath(t, said, "httpserver.settings.remembered", file)
	if err := stop(); err != nil {
		t.Fatal(err)
	}

	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	bare, said := first.again(true)
	_, r, stop = openPorts(t, bare)
	if got := askByName(t, bare, r); got != numberAlone || said.CountExact("httpserver.settings.unknown") != 1 {
		t.Errorf("without the file: %+v, want the number alone, and one line", got)
	}
	if err := stop(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(file); !errors.Is(err, fs.ErrNotExist) {
		t.Error("settings that nobody knows are kept as if they were the app's")
	}
}

// A start that fails has served nobody, so its settings are not those of the last time. What
// was pasted into the field of a path is never written down.
func TestOpenPorts_whatIsNotRemembered(t *testing.T) {
	first := portsOf(t)
	first.Settings.Aliases = []string{"https://app.example"}
	first.Settings.Files = httpserver.CertFiles{Certificate: filepath.Join(t.TempDir(), "fullchain.pem"), Key: "sentinel"}
	_, _, stop := openPorts(t, first)
	if err := stop(); err != nil {
		t.Fatal(err)
	}
	taken, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", first.Addrs.Ops)
	if err != nil {
		t.Fatal(err)
	}
	next, _ := first.again(false)
	next.Settings.Aliases = []string{"https://other.example"}
	if _, err := httpserver.OpenPorts(t.Context(), &next.PortsConfig); err == nil {
		t.Fatal("a port that is taken was opened")
	}
	if err := taken.Close(); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(first.DataDir, "tls", "ports-last.json"))
	if text := string(b); err != nil || !strings.Contains(text, "app.example") || strings.Contains(text, "other.example") || strings.Contains(text, "sentinel") {
		t.Errorf("%v\n%s\nwant the names that were served, and no text that is no path", err, b)
	}
}

// Settings that can be read and are empty are what the person wants, as after a reset.
func TestOpenPorts_emptySettingsAreKnown(t *testing.T) {
	first := portsOf(t)
	first.Settings = httpserver.PortSettings{Aliases: []string{"https://app.example"}, TrustedProxies: []string{proxy}, OpsHosts: []string{"prometheus.example"}}
	_, _, stop := openPorts(t, first)
	if err := stop(); err != nil {
		t.Fatal(err)
	}
	for _, unknown := range []bool{false, true} {
		next, _ := first.again(unknown)
		_, r, stop := openPorts(t, next)
		if got := askByName(t, next, r); got != numberAlone {
			t.Errorf("unknown %v: %+v, want the number alone", unknown, got)
		}
		if err := stop(); err != nil {
			t.Fatal(err)
		}
	}
}

// What a person takes out does not count again on a bad day, also when the disk was full as
// they saved.
func TestPortsApply_isRemembered(t *testing.T) {
	first := portsOf(t)
	log, rec := capture.New()
	first.Logger = log
	first.Settings = httpserver.PortSettings{Aliases: []string{"https://app.example"}, TrustedProxies: []string{proxy}}
	full := httpserver.FailKeyFileWrites(t, "ports-last.json")
	p, _, stop := openPorts(t, first)
	file := filepath.Join(first.DataDir, "tls", "ports-last.json")

	full(true)
	next := httpserver.PortSettings{Aliases: []string{"https://app.example"}}
	if err := p.Apply(t.Context(), &next); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(file); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Stat = %v; the file still trusts the proxy that was taken out", err)
	}
	wantPath(t, rec, "httpserver.settings.not_remembered", file)
	full(false)
	if err := p.Apply(t.Context(), &next); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(file); err != nil || strings.Contains(string(b), proxy) || !strings.Contains(string(b), "app.example") {
		t.Errorf("the same settings once more: %v\n%s\nwant the file back", err, b)
	}
	full(true)
	if err := p.Apply(t.Context(), &next); err != nil || rec.CountExact("httpserver.settings.not_remembered") != 1 {
		t.Errorf("Apply = %v; a file that is right was written again", err)
	}
	if err := stop(); err != nil {
		t.Fatal(err)
	}
}

// A file that is damaged, or that somebody else put there, counts as none.
func TestOpenPorts_aLastFileNobodyCanRead(t *testing.T) {
	first := portsOf(t)
	_, _, stop := openPorts(t, first)
	if err := stop(); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(first.DataDir, "tls", "ports-last.json")
	if err := os.WriteFile(file, []byte(`{"aliases":["https://app.example"],"trusted`), 0o600); err != nil {
		t.Fatal(err)
	}
	bad, said := first.again(true)
	_, r, _ := openPorts(t, bad)
	if got := askByName(t, bad, r); got != numberAlone {
		t.Errorf("%+v, want the number alone", got)
	}
	wantPath(t, said, "httpserver.settings.unknown", file)
}

// An operations port that opens before the app can read its settings goes by the last names,
// until the ports are open and say something newer.
func TestListenOps_theNamesOfTheLastTime(t *testing.T) {
	first := portsOf(t)
	first.Settings.OpsHosts = []string{"prometheus.example"}
	_, _, stop := openPorts(t, first)
	if err := stop(); err != nil {
		t.Fatal(err)
	}
	var ports atomic.Pointer[httpserver.Ports]
	c := opsConfig("127.0.0.1:0")
	c.DataDir, c.HostPolicy = first.DataDir, func() *httpserver.HostPolicy { return ports.Load().OpsHosts() }
	o := listenOps(t, c)
	runOps(t, o)
	ask := func(o *httpserver.Ops, host string) int {
		return opsDo(t, http.MethodGet, o.Addr().String(), "/healthz", host).Code
	}
	if got := ask(o, "prometheus.example"); got != http.StatusOK {
		t.Errorf("before the ports are open: %d, want the name of the last time", got)
	}
	if got := ask(o, "other.example"); got != http.StatusForbidden {
		t.Errorf("another name: %d, want 403", got)
	}
	next, _ := first.again(false)
	next.Addrs.Ops, next.Metrics, next.Healthz, next.Readyz = "", nil, nil, nil
	p, _, _ := openPorts(t, next)
	ports.Store(p)
	if got := ask(o, "prometheus.example"); got != http.StatusForbidden {
		t.Errorf("a name that is not in the settings any more: %d, want 403", got)
	}

	for _, wrong := range []func(*httpserver.OpsConfig){
		func(c *httpserver.OpsConfig) { c.DataDir = "data" },
		func(c *httpserver.OpsConfig) { c.HostPolicy, c.Hosts = nil, []string{"prometheus.example"} },
	} {
		with := c
		wrong(&with)
		if o, err := httpserver.ListenOps(t.Context(), with); err == nil {
			t.Errorf("DataDir %q beside Hosts %v: no error for %v", with.DataDir, with.Hosts, o.Addr())
		}
	}
	empty := opsConfig("127.0.0.1:0")
	said, lines := capture.New()
	empty.Logger, empty.DataDir = said, t.TempDir()
	o = listenOps(t, empty)
	runOps(t, o)
	if got := ask(o, "prometheus.example"); got != http.StatusForbidden || lines.Count("httpserver.settings") != 0 {
		t.Errorf("on a first start: %d, want 403 and no line", got)
	}
}
