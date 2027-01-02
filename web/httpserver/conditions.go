package httpserver

import "github.com/escarcelle/trial-lib/process/health"

// ConditionCodes returns the condition codes this package's facts raise, a
// fresh value per call, for an app to append to its own list. The app builds
// each condition from CertFacts, ProxyRefusals, AuthorityRefusals and
// HostSettingRefusals: a trusted_proxy id is the entry's position, and a
// host_entry id is public_url.<n> or alias.<n> (host_list_refused), or
// setting.<n> or source.<n> (host_setting_refused). proxy_not_named, whose id is
// the address, and open_to_strangers come from [Ports.Conditions] alone.
func ConditionCodes() health.Codes {
	return health.Codes{
		{
			Name: "tls_root_expiring", Level: health.LevelWarning,
			Facts: []health.FactSpec{
				{Name: "not_after_at", Kind: health.FactInstant, Meaning: "When the live local root expires."},
				{Name: "root_fingerprint", Kind: health.FactText, Meaning: "The live local root's certificate fingerprint."},
			},
			Meaning: "The local root is inside the last 90 days before it expires, so a successor root is due.",
		},
		{
			Name: "tls_reissue_failed", Level: health.LevelProblem,
			Meaning: "Re-issuing the serving certificate failed, and the previous one is still served.",
		},
		{
			Name: "tls_leaf_file_unwritten", Level: health.LevelWarning,
			Meaning: "The serving certificate in use was not written to its file.",
		},
		{
			Name: "tls_candidate_root_invalid", Level: health.LevelWarning,
			Meaning: "The candidate root file does not load as a certificate and key pair.",
		},
		{
			Name: "tls_files_failing", Level: health.LevelProblem,
			Facts: []health.FactSpec{
				{Name: "file", Kind: health.FactText, Meaning: "The file the reason is about, certificate or key."},
				{Name: "reason", Kind: health.FactText, Meaning: "Why it cannot be used, such as mismatch or expired."},
			},
			Meaning: "The certificate from outside cannot be used as it is now. The last good one stays in use until it runs out. After that, open the app by the address of its machine.",
		},
		{
			Name: "tls_files_expiring", Level: health.LevelProblem,
			Facts: []health.FactSpec{
				{Name: "not_after_at", Kind: health.FactInstant, Meaning: "When the certificate from outside runs out."},
			},
			Meaning: "The certificate from outside runs out soon or has run out, and nobody has renewed it. After its end, open the app by the address of its machine.",
		},
		{
			Name: "trusted_proxies_refused", Subject: "trusted_proxy", Level: health.LevelProblem,
			Meaning: "A trusted proxy entry is not an address or a network, or names everybody, so it counts for nothing. The others do.",
		},
		{
			Name: "trusted_proxies_unverifiable", Level: health.LevelProblem,
			Meaning: "The host's routes and addresses cannot be read or watched, so no trusted network counts. Single addresses do.",
		},
		{
			Name: "host_list_refused", Subject: "host_entry", Level: health.LevelWarning,
			Meaning: "A public URL or owner alias is not a valid https entry and is left out of the host list.",
		},
		{
			Name: "host_list_empty", Level: health.LevelProblem,
			Meaning: "The host list holds no valid entry, so only IP literals and localhost are admitted, and with OpenPorts the app's own name in its certificate. An app with a sign-in is reached by a name without a dot as well.",
		},
		{
			Name: "host_setting_refused", Subject: "host_entry", Level: health.LevelWarning,
			Meaning: "An allowed-hosts entry is not a bare host name or IP address, so it is left out of the host check.",
		},
		{
			Name: "proxy_not_named", Subject: "unnamed_proxy", Level: health.LevelWarning,
			Facts: []health.FactSpec{
				{Name: "address", Kind: health.FactText, Meaning: "The proxy's address, as the app sees it."},
				{Name: "last_seen_at", Kind: health.FactInstant, Reading: true, Meaning: "When it last handed a visitor on."},
			},
			Meaning: "Requests come with the header of a proxy from an address that is not among the trusted proxies, so the app takes all visitors behind it for one. Only if a reverse proxy of yours runs there, enter its address, or the network it shares with the app for one in a container. The warning ends then, or a day after the last such request.",
		},
		{
			Name: "open_to_strangers", Level: health.LevelProblem,
			Facts: []health.FactSpec{
				{Name: "last_seen_at", Kind: health.FactInstant, Reading: true, Meaning: "When somebody last came from the internet."},
			},
			Meaning: "Somebody from the internet reached the app while it asks nobody to sign in. It ends when the app asks, or a day after the last such visit.",
		},
	}
}
