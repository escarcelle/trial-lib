// SPDX-License-Identifier: GPL-3.0-or-later AND GPL-3.0-only
// SPDX-FileCopyrightText: 2026 cplieger
// SPDX-FileCopyrightText: Sonarr contributors
// SPDX-FileCopyrightText: Radarr contributors
//
// Modified by cplieger in 2026: frameHeight holds the limits of Sonarr's and
// Radarr's AugmentQualityFromMediaInfo.cs, listed in THIRD_PARTY_NOTICES.md.

package upstream

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/cplieger/releasename"
)

// The spellings Parse reads beyond upstream's. Only webTag replaces an
// upstream pattern; the others are asked where upstream's state nothing.
var (
	// regionDisc is a disc with its region or country in front (R2DVD, JPBD).
	// The country does not end in D: HDDVD, SDDVD and BDBD hold none.
	regionDisc = regexp.MustCompile(`(?:^|[^\p{L}\p{N}])(?:R[0-9]|[A-Z][A-CE-Z])(BD|DVD)((?i:Rip))?(?:$|[^\p{L}\p{N}])`)
	// bracketRemux is a remux token that opens a bracket ([BDRemux]).
	bracketRemux = regexp.MustCompile(`(?i)[\[(](?:(BD|UHD)[-_. ]?)?Remux(?:$|[^\p{L}\p{N}])`)
	webOpens     = regexp.MustCompile(`(?i)[\[(](WEB)(?:[ .]([^\[\]()]*)|[\])])`)
	webCloses    = regexp.MustCompile(`(?i)[\[(]([^\[\]()]*)[ .]WEB[\])]`)
	// fact is a height, a bit depth or another tag, as they stand beside WEB.
	fact        = regexp.MustCompile(`(?i)(?:^|[^\p{L}\p{N}])(?:[a-z]*[0-9]{3,4}[pi]|(?:8|10|12)-?bits?|Hi10P?|Rip|Remux|Dual[-. ]?Audio|[0-9]?x?(?:AAC|FLAC|E?-?AC-?3|DDP?|DTS(?:-?HD)?(?:-?MA)?|OPUS|TrueHD|MP[23]|L?PCM|Vorbis|OGG)[0-9]*)(?:$|[^\p{L}\p{N}])`)
	pictureSize = regexp.MustCompile(`(\d{3,4})[xX×](\d{3,4})p?`)
)

// ownSource is the source of a remux or a disc spelled as upstream reads none.
func ownSource(s string) releasename.Source {
	if m := bracketRemux.FindStringSubmatch(s); len(m) > 1 && m[1] != "" {
		return releasename.BluRay
	}
	m := regionDisc.FindStringSubmatch(s)
	switch {
	case m == nil:
		return releasename.SourceUnknown
	case m[1] == "DVD":
		return releasename.DVDSource
	case m[2] != "":
		return releasename.BDRip
	}
	return releasename.BluRay
}

// webTag reports a WEB that marks a stream: one that opens a bracket in capitals
// or alone in it, or one that opens or closes a bracket beside a fact. "[Web
// Preview]" opens a title. Upstream reads every WEB that opens a bracket, in any
// case, and none that closes one.
func (t *kindTables) webTag(s string) bool {
	for _, m := range webOpens.FindAllStringSubmatch(s, -1) {
		if m[1] == "WEB" || strings.TrimSpace(m[2]) == "" || t.statesFact(m[2]) {
			return true
		}
	}
	for _, m := range webCloses.FindAllStringSubmatch(s, -1) {
		if strings.TrimSpace(m[1]) == "" || t.statesFact(m[1]) {
			return true
		}
	}
	return false
}

// statesFact reports a height, a codec, a tag, a service or a cut in a bracket's
// text. Some of upstream's patterns end in the bracket itself.
func (t *kindTables) statesFact(text string) bool {
	s := "[" + text + "]"
	return fact.MatchString(s) || t.resolution(s) != 0 || t.codec(s) != 0 ||
		t.service(s, "", releasename.WebDL) != "" ||
		len(tables().editions(s, byteRange{})) > 0
}

// sizeHeight is the height the first picture size in s stands for. x264 to
// x266 are codecs, and no picture has the shape of "1080x264".
func sizeHeight(s string) releasename.Resolution {
	for _, m := range pictureSize.FindAllStringSubmatchIndex(s, -1) {
		before, _ := utf8.DecodeLastRuneInString(s[:m[0]])
		after, _ := utf8.DecodeRuneInString(s[m[1]:])
		if unicode.IsDigit(before) || unicode.IsDigit(after) {
			continue
		}
		w, _ := strconv.Atoi(s[m[2]:m[3]])
		h, _ := strconv.Atoi(s[m[4]:m[5]])
		if h >= 264 && h <= 266 || w*10 < h*12 || w*10 > h*28 {
			continue
		}
		return frameHeight(w, h)
	}
	return 0
}

// frameHeight is the height of the full picture a w by h one is cut from, by
// upstream's limits for a measured picture. One no wider than 16:9 keeps its own
// height where names also spell that as a word ("960p").
func frameHeight(w, h int) releasename.Resolution {
	if w*9 <= h*16 {
		for _, own := range allHeights {
			if int(own) == h {
				return own
			}
		}
	}
	switch {
	case w >= 3200 || h >= 2100:
		return releasename.R2160p
	case w >= 1800 || h >= 1000:
		return releasename.R1080p
	case w >= 1200 || h >= 700:
		return releasename.R720p
	case w >= 1000 || h >= 560:
		return releasename.R576p
	}
	return releasename.R480p
}
