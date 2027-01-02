package httpserver

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"path/filepath"
	"slices"

	"github.com/escarcelle/trial-lib/core/filesafe"
)

const (
	// lastPortsFile lies beside the keys, since it says which proxies are trusted.
	lastPortsFile = "ports-last.json"
	maxLastPorts  = 1 << 20
)

// lastPorts is what the ports went by last, for a day on which nobody can read the app's
// settings. Of an address it has the origin alone, and nothing of a refused entry, which can
// be anything a person typed.
type lastPorts struct {
	Addresses       []string `json:"addresses"`
	TrustedProxies  []string `json:"trusted_proxies"`
	MonitoringNames []string `json:"monitoring_names"`
	CertificateFile string   `json:"certificate_file"`
	KeyFile         string   `json:"key_file"`
}

// readLastPorts gives the settings that dataDir remembers, empty ones with an error.
func readLastPorts(ctx context.Context, dataDir string) (PortSettings, error) {
	b, _, err := filesafe.ReadPrivateNoFollow(ctx, filepath.Join(dataDir, "tls", lastPortsFile), maxLastPorts)
	if err != nil {
		return PortSettings{}, err
	}
	var l lastPorts
	if json.Unmarshal(b, &l) != nil {
		return PortSettings{}, errors.New("httpserver: it is not the JSON that the app writes")
	}
	return PortSettings{
		PublicURLs: l.Addresses, TrustedProxies: l.TrustedProxies, OpsHosts: l.MonitoringNames,
		Files: CertFiles{Certificate: l.CertificateFile, Key: l.KeyFile},
	}, nil
}

// lastSettings are the settings of an app that cannot read its own now.
func lastSettings(ctx context.Context, dataDir string, logger *slog.Logger) PortSettings {
	s, err := readLastPorts(ctx, dataDir)
	path := filepath.Join(dataDir, "tls", lastPortsFile)
	switch {
	case err == nil:
		orDefault(logger).Warn("httpserver.settings.remembered", "path", path,
			"detail", "The app cannot read its settings now, so it goes by the names, the trusted proxies and the certificate of the last time. If one of them is wrong, delete this file and start the app again. It answers by the IP address of its machine alone then.")
	case errors.Is(err, fs.ErrNotExist):
		orDefault(logger).Warn("httpserver.settings.unknown",
			"detail", "The app cannot read its settings now, and it remembers no names or trusted proxies. Open it by the IP address of its machine.")
	default:
		orDefault(logger).Warn("httpserver.settings.unknown", "path", path, "error", err,
			"detail", "The app cannot read its settings now, and not this file either, which has the names and the trusted proxies of the last time. Open it by the IP address of its machine.")
	}
	return s
}

// remember writes what counts of s. It goes by what the file has, so a write that failed is
// made up for by the next call. A file that cannot be written goes: it may have a proxy or a
// name that somebody has just taken out.
func (p *Ports) remember(ctx context.Context, hosts *Authorities, now *portsInForce, proxies []int) {
	s := &now.settings
	files := s.Files
	if !filepath.IsAbs(files.Certificate) || !filepath.IsAbs(files.Key) {
		files = CertFiles{} // no path, so it can be the key itself, pasted into the wrong field
	}
	b, err := json.MarshalIndent(lastPorts{
		Addresses: append([]string{}, hosts.originList()...), TrustedProxies: counting(s.TrustedProxies, proxies), MonitoringNames: counting(s.OpsHosts, now.opsRefused.Setting),
		CertificateFile: files.Certificate, KeyFile: files.Key,
	}, "", "  ")
	root := p.certs.dir.root
	if err == nil {
		if old, _, readErr := filesafe.ReadPrivateInRootNoFollow(ctx, root, lastPortsFile, maxLastPorts); readErr == nil && bytes.Equal(old, b) {
			return
		}
		err = writeKeyFile(ctx, root, lastPortsFile, b, p.logger)
	}
	if err == nil {
		return
	}
	detail := "The app goes on. On a day on which it cannot read its settings it answers by the IP address of its machine alone. The next start and the next save try to write this file again."
	if gone := filesafe.RemoveFileInRoot(root, lastPortsFile); gone != nil && !errors.Is(gone, fs.ErrNotExist) {
		detail = "The app goes on. This file has older names and trusted proxies, and it counts on a day on which the app cannot read its settings. Delete it if one of them must not count any more."
	}
	orDefault(p.logger).Warn("httpserver.settings.not_remembered", "path", filepath.Join(root.Name(), lastPortsFile), "error", err, "detail", detail)
}

// counting is list without the refused entries, which stand at the positions.
func counting(list []string, positions []int) []string {
	kept := make([]string, 0, len(list))
	for i, entry := range list {
		if !slices.Contains(positions, i) {
			kept = append(kept, entry)
		}
	}
	return kept
}

// opsHostsSinceLast gives the names of the last time as long as live gives none.
func opsHostsSinceLast(ctx context.Context, dataDir string, live func() *HostPolicy, logger *slog.Logger) func() *HostPolicy {
	s, _ := readLastPorts(ctx, dataDir) // without the file a number still works, and OpenPorts says what is wrong with it
	last, _ := ParseHostSetting(opsHostsSetting, s.OpsHosts, WithDirectHosts(true), WithHostAllowlistLogger(logger))
	return func() *HostPolicy {
		if live != nil {
			if now := live(); now != nil {
				return now
			}
		}
		return last
	}
}
