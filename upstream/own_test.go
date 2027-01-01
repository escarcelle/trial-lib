// SPDX-License-Identifier: GPL-3.0-or-later
// SPDX-FileCopyrightText: 2026 cplieger

package upstream

import (
	"testing"

	"github.com/cplieger/releasename"
)

// TestReadOwnSpellings: the spellings upstream reads as nothing, or a "[Web"
// that upstream reads as a source.
func TestReadOwnSpellings(t *testing.T) {
	const (
		bluRay = releasename.BluRay
		webDL  = releasename.WebDL
		dvd    = releasename.DVDSource
	)
	for _, c := range []struct {
		name string
		want facts
	}{
		{"[Grp] Show - 01 (BD 1920x816 x264 FLAC)", facts{Source: bluRay, Resolution: releasename.R1080p, Codec: releasename.CodecH264}},
		{"[Grp] Show - 01 (BD 1440x1080)", facts{Source: bluRay, Resolution: releasename.R1080p}},
		{"[Grp] Show - 01 (1440X1080p)", facts{Resolution: releasename.R1080p}},
		{"[Grp] Show - 01 (1920×804)", facts{Resolution: releasename.R1080p}},
		{"[Grp] Show - 01 (1912x1036)", facts{Resolution: releasename.R1080p}},
		{"[Grp] Show - 01 (1280x716)", facts{Resolution: releasename.R720p}},
		{"[Grp] Show - 01 (1280x540)", facts{Resolution: releasename.R720p}},
		{"[Grp] Show - 01 (960x720)", facts{Resolution: releasename.R720p}},
		{"[Grp] Show - 01 (768x576)", facts{Resolution: releasename.R576p}},
		{"[Grp] Show - 01 (1024x436)", facts{Resolution: releasename.R576p}},
		{"[Grp] Show - 01 (640x476)", facts{Resolution: releasename.R480p}},
		{"[Grp] Show - 01 (854x360)", facts{Resolution: releasename.R480p}},
		{"[Grp] Show - 01 (3840x1608)", facts{Resolution: releasename.R2160p}},
		{"[Grp] Show - 01 (2880x2160)", facts{Resolution: releasename.R2160p}},
		{"[Grp] Show - 01 (2560x1080)", facts{Resolution: releasename.R1080p}},

		{"[Grp] Show - 01 (2560x1440)", facts{Resolution: releasename.R1440p}},
		{"[Grp] Show - 01 (1280x960)", facts{Resolution: releasename.R960p}},
		{"[Grp] Show - 01 (720x540)", facts{Resolution: releasename.R540p}},
		{"[Grp] Show - 01 (640x360)", facts{Resolution: releasename.R360p}},

		{"[Grp] Show - 01 (720x264 1920x816)", facts{Resolution: releasename.R1080p, Codec: releasename.CodecH264}},
		{"[Grp] Show - 01 (1080x264)", facts{Codec: releasename.CodecH264}},
		{"[Grp] Show - 01 (1920x8160)", facts{}},
		{"[Grp] Show - 01 (11920x816)", facts{}},
		{"[Grp] Show - 01 (100x100)", facts{}},
		{"Show (1280x540 BluRay1080p)", facts{Source: bluRay, Resolution: releasename.R1080p}},
		{"[Grp] Show - 01 (720p 1920x816)", facts{Resolution: releasename.R720p}},

		{"[Grp] Show - 01 (R2DVD)", facts{Source: dvd}},
		{"Show.S01.R1DVD-GRP", facts{Source: dvd}},
		{"[Grp] Show - 01 [R2DVDRip]", facts{Source: dvd}},
		{"[Grp] Show - 01 [JPBD]", facts{Source: bluRay}},
		{"[Grp] Show - 01 (USBD 1080p)", facts{Source: bluRay, Resolution: releasename.R1080p}},
		{"[Grp] Show - 01 [ITBDRip]", facts{Source: releasename.BDRip}},
		{"[Grp] Show - 01 [jpbd]", facts{}},
		{"[Grp] Show - 01 [XJPBD]", facts{}},
		{"[Grp] Show - 01 [JPBD2]", facts{}},
		{"[Grp] Show - 01 [BDBD]", facts{}},
		{"[Grp] Show - 01 (HDDVD)", facts{Source: bluRay}},

		{"[Grp] Show - 01 (1080p WEB)", facts{Source: webDL, Resolution: releasename.R1080p}},
		{"[Grp] Show - 01 [HEVC WEB]", facts{Source: webDL, Codec: releasename.CodecH265}},
		{"[Grp] Show - 01 (WEB)", facts{Source: webDL}},
		{"[Grp] Show - 01 [WEB]", facts{Source: webDL}},
		{"[Grp] Show - 01 [WEB Remux][1080p]", facts{Source: webDL, Resolution: releasename.R1080p, Remux: true}},
		{"[Grp] Show - 01 [WEB HDR][2160p]", facts{Source: webDL, Resolution: releasename.R2160p}},
		{"[Grp] Show - 01 (WEB VOSTFR)", facts{Source: webDL}},
		{"[Grp] Show - 01 (Web Rip)", facts{Source: webDL}},
		{"[Grp] Show - 01 (Web HBO)", facts{Source: webDL}},
		{"[Grp] Show - 01 [Web 4K]", facts{Source: webDL}},
		{"[Grp] Show - 01 [Web 1080p]", facts{Source: webDL, Resolution: releasename.R1080p}},
		{"[Grp] Show - 01 [WEB AAC]", facts{Source: webDL}},
		{"[Grp] Show - 01 [WEB E-AC-3]", facts{Source: webDL}},
		{"[Grp] Show - 01 [Web DTSHDMA]", facts{Source: webDL}},
		{"[Grp] Show - 01 [Web 2xEAC3]", facts{Source: webDL}},
		{"[Grp] Show - 01 [Web AAC2.0]", facts{Source: webDL}},
		{"[Grp] Show - 01 [Web 10bit]", facts{Source: webDL}},
		{"[Grp] Show - 01 [Web Dual-Audio]", facts{Source: webDL}},
		{"[Grp] Show - 01 [Web AMZN]", facts{Source: webDL}},
		{"[Grp] Show - 01 [WEB ]", facts{Source: webDL}},
		{"[Grp] Show - 01 [WEB 1920x816]", facts{Source: webDL, Resolution: releasename.R1080p}},
		{"Movie (WEB Special Edition)", facts{Source: webDL}},
		{"[Grp] Show - 01 (Charlotte's Web)", facts{}},
		{"[Web Episode Preview 04] Show", facts{}},
		{"[Grp] Show - 04 [Web Preview]", facts{}},
		{"[Grp] Show [Web CM 01]", facts{}},
		{"[Grp] Show [Web Preview [WEB]]", facts{Source: webDL}},
		{"[Web Preview] Show [WEB 1080p]", facts{Source: webDL, Resolution: releasename.R1080p}},

		{"[Vodes] Series Title - 01 [BDRemux][1080p]", facts{Source: bluRay, Resolution: releasename.R1080p, Remux: true}},
		{"[Grp] Show - 01 (BD-Remux)", facts{Source: bluRay, Remux: true}},
		{"[Grp] Show - 01 [UHD Remux]", facts{Source: bluRay, Resolution: releasename.R2160p, Remux: true}},
		{"[Grp] Show - 01 [Remux]", facts{Remux: true}},
		{"[Grp] Show - 01 [Remuxed]", facts{}},
	} {
		for _, k := range both {
			if got := factsOf(Parse(c.name, k)); got != c.want {
				t.Errorf("Parse(%q, %d) = %+v, want %+v", c.name, k, got, c.want)
			}
		}
	}
}

// TestWebServiceKeepsItsLabel: a service whose upstream pattern ends in the
// bracket is still read beside the WEB that opens it.
func TestWebServiceKeepsItsLabel(t *testing.T) {
	for _, label := range []string{"HBO", "MAX", "AMZN", "NF"} {
		got := Parse("[Grp] Show - 01 [Web "+label+"][1080p]", releasename.Episode)
		if got.Source != releasename.WebDL || got.Service != label {
			t.Errorf("[Web %s] reads source %d and service %q, want WebDL and %s", label, got.Source, got.Service, label)
		}
	}
}
