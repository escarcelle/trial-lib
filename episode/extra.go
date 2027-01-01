package episode

import "strings"

// extra is what the name says it is in place of an episode. A word that a title
// can hold too counts behind the season, or where a number, a bracket or the end
// follows it; behind a mark such as S01E05 it is the episode's title. An opening
// of a special is an opening.
func (r *reading) extra() Extra {
	var found Extra
	for k := range r.toks {
		kind := extraWord(r.toks, k)
		if kind == 0 || r.joined(k) {
			continue
		}
		if ownsNoTitle(r.toks, k) || len(r.shapes) == 0 && !r.inTitle(k) && (r.behindSeason(k) || standsLast(r.toks, k)) {
			if kind == ExtraTheme {
				return kind
			}
			if found == 0 {
				found = kind
			}
		}
	}
	return found
}

// inTitle reports whether token k stands behind an episode's number with a word
// between them, in the episode's title ("- 07 - Pool Opening").
func (r *reading) inTitle(k int) bool {
	for i := range r.runs {
		u := &r.runs[i]
		if u.form == bySpace || u.extra || u.mark.From >= r.toks[k].at {
			continue
		}
		if before := r.toks[k-1].text; !isDigit(before[len(before)-1]) {
			return true
		}
	}
	return false
}

// joined reports whether token k is one more thing in a release ("S01 + OVA").
func (r *reading) joined(k int) bool {
	if strings.ContainsAny(r.toks[k].before, "+&") {
		return true
	}
	return k > 0 && (strings.EqualFold(r.toks[k-1].text, "with") || strings.EqualFold(r.toks[k-1].text, "and"))
}

func (r *reading) behindSeason(k int) bool {
	return len(r.stated) > 0 && r.stated[0].mark.To <= r.toks[k].at
}

// standsLast reports whether a number, a bracket or nothing follows token k.
func standsLast(toks []token, k int) bool {
	if k+1 == len(toks) || strings.ContainsAny(toks[k].after, "[(])") {
		return true
	}
	_, ok := number(toks[k+1].text)
	return ok
}

// ownsNoTitle reports whether token k is a word that no title holds.
func ownsNoTitle(toks []token, k int) bool {
	word := cutNumber(toks[k].text)
	switch strings.ToUpper(word) {
	case "NCOP", "NCED", "OVA", "OAD", "CREDITLESS", "TEXTLESS":
		return true
	}
	if word == "SP" && word != toks[k].text {
		return true // "SP06"
	}
	return isThemeWord(word) && k > 0 && (strings.EqualFold(toks[k-1].text, "clean") || toks[k-1].text == "NC")
}

// extraWord is the kind that token k names, a number glued to it left out ("ED01",
// "OVA2").
func extraWord(toks []token, k int) Extra {
	t := toks[k]
	if t.inside && crc(t.text) {
		return 0
	}
	word := cutNumber(t.text)
	if isThemeWord(word) {
		return ExtraTheme
	}
	kind := shortExtras[word]
	if kind == 0 {
		kind = extraWords[strings.ToLower(word)]
	}
	switch {
	case strings.EqualFold(word, "music") && !nextIs(toks, k, "video"):
		return 0
	case strings.EqualFold(word, "special") && (nextIs(toks, k, "edition") || k == 0 || toks[k-1].inside && !t.inside):
		return 0 // as the first word it is the title's ("Special 7 - 12")
	}
	return kind
}

func nextIs(toks []token, k int, word string) bool {
	return k+1 < len(toks) && strings.EqualFold(toks[k+1].text, word)
}

// shortExtras count in capitals alone, extraWords in any case.
var (
	shortExtras = map[string]Extra{"SP": ExtraSpecial, "PV": ExtraClip, "CM": ExtraClip, "MV": ExtraClip}
	extraWords  = map[string]Extra{
		"creditless": ExtraTheme, "textless": ExtraTheme,
		"ova": ExtraSpecial, "ovas": ExtraSpecial, "oad": ExtraSpecial, "oads": ExtraSpecial,
		"special": ExtraSpecial, "specials": ExtraSpecial, "extras": ExtraSpecial, "bonus": ExtraSpecial, "bloopers": ExtraSpecial,
		"menu": ExtraClip, "menus": ExtraClip, "trailer": ExtraClip, "teaser": ExtraClip, "preview": ExtraClip, "music": ExtraClip,
	}
)

func isThemeWord(word string) bool {
	switch strings.ToLower(word) {
	case "ncop", "nced", "opening", "ending":
		return true
	}
	return word == "OP" || word == "ED"
}

// cutNumber is a word without the number glued to it, also one with a letter or a
// version behind it: "ED1b" is ED, and the checksum "ED142E86" stays whole.
func cutNumber(s string) string {
	i := 0
	for i < len(s) && isLetter(s[i]) {
		i++
	}
	if end := digitEnd(s, i); end > i && (len(s)-end <= 1 || version(s[end:])) {
		return s[:i]
	}
	return s
}

// ordinal is the number of a word before "Season" ("2nd", "Second"); "Final" is one
// without a number.
func ordinal(s string) (digits string, ok bool) {
	lower := strings.ToLower(s)
	for i, word := range []string{"final", "first", "second", "third", "fourth", "fifth"} {
		if lower == word {
			return "012345"[i : i+1][:min(i, 1)], true
		}
	}
	if end := digitEnd(lower, 0); end > 0 {
		switch lower[end:] {
		case "st", "nd", "rd", "th":
			return lower[:end], true
		}
	}
	return "", false
}
