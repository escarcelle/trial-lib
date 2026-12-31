// Package episode reads which season and episodes a release, file or subtitle name
// states. It reads the name once into runs of ASCII letters and digits; every
// notation is case-insensitive, and an underscore counts as a space:
//
//   - S##E##, S## E## and ##x##, with a range such as S01E01-E12;
//   - S##, Season N, and an episode after them (S2 - 05, S2 01-12);
//   - with no season, " - 05", E05, EP05, Episode 5, [第05话], a 05 alone in a bracket
//     and a spaced 05.
//
// It never guesses from a year, a resolution, a bit depth, a checksum or an aspect
// ratio, and it decides nothing: each program draws its own conclusion.
package episode

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Reading is what a name states. The zero Reading is a name that states nothing.
type Reading struct {
	// Episodes is each mark that names a season and its episodes, in the order of
	// the name.
	Episodes []Span
	// Marks is where the name states its seasons and episodes, in order and apart
	// from each other: "S01E05", "Season 2", the "05" of " - 05". Three that
	// this Reading does not hold are there too: the whole "S01E21.5", the "S03" of
	// "S01-S03" and the number of the whole show in "- 027 - S02E01". Leading has none.
	// The title is in what stands before the first one. Where Bare is set, the one of
	// Absolute can be the title's own number.
	Marks []Mark
	// Absolute is the episode or range the name states apart from a season, when
	// HasAbsolute. A name with one of Episodes has none. Where HasSeason is set too
	// ("Season 11 01"), the number may count in that season: do not take it for one of
	// the whole show.
	Absolute Range
	// Leading is a bare number at the very start ("6 - A Golden Crown"), when
	// HasLeading. It is an episode only where the season is known from elsewhere.
	Leading int
	// Season is the first season the name states, when HasSeason. A name can hold an
	// episode of another one ("Show S03 Bonus S01E02"): see Episodes.
	Season      int
	HasAbsolute bool
	// Bare is an Absolute that can also belong to the title: a spaced one ("Gintama
	// 127", but "Mob Psycho 100") or one with more words behind it ("- 05 The Title",
	// but "- 100 Years Quest"). Believe it where the files of a release count up in it.
	Bare       bool
	HasLeading bool
	HasSeason  bool
	// Pack is a season with no episode, no number, no part and no Extra beside it.
	Pack bool
	// Extra is what the name says it is in place of an episode. A special with its
	// season has no number here; one with none keeps it as Absolute.
	Extra Extra
	// Complete is a word for a release that holds everything (Complete, Batch).
	Complete bool
}

// Span is the episodes First to Last of a season, both included. Its length has no
// limit: "S01E0001-E9999" is one of 9,999, so bound what you count through.
type Span struct{ Season, First, Last int }

// Range is the episodes First to Last, both included, and has no limit either.
type Range struct{ First, Last int }

// Mark is the bytes From up to but not including To of the name, without a version
// behind its last number: of "- 05v2" it is the "05".
type Mark struct{ From, To int }

// Extra is a kind of video beside the episodes.
type Extra uint8

// The extras; the zero value is none. A "+ OVA" behind a season is none: the
// release holds both.
const (
	ExtraSpecial Extra = iota + 1 // SP, OVA, OAD, Special, Extras
	ExtraTheme                    // an opening or ending: NCOP, ED 2, Clean Opening
	ExtraClip                     // PV, CM, Menu, Trailer, Preview, Music Video
)

// String is the extra's word for a log: "special", "theme", "clip", or "none".
func (e Extra) String() string {
	switch e {
	case ExtraSpecial:
		return "special"
	case ExtraTheme:
		return "theme"
	case ExtraClip:
		return "clip"
	}
	return "none"
}

var (
	// markerRe reads S##E## inside one token, so a marker glued to its title
	// ("TheOfficeS01E05") still reads: the digits after both letters delimit it,
	// and an audio tag ("DTS5.1") or a word ("Edition") lacks one of them.
	markerRe = regexp.MustCompile(`(?i)s(\d+)e(\d{1,5})`)
	// halfRe is a half whose point an uploader wrote as "_" among spaces ("- 06_5 [").
	halfRe     = regexp.MustCompile(`(\d)_5( |$)`)
	completeRe = regexp.MustCompile(`(?i)(?:^|[^a-z0-9])(?:batch|complete)(?:[^a-z0-9]|$)`)
)

// A file suffix after a spaced number is at most three dotted tokens of up to
// six bytes, as in ".eng.forced.srt": a longer dotted tail is a title's words.
const (
	maxSuffixes  = 3
	maxSuffixLen = 6
)

// maxLooseEpisode ends a range of bare digits and one whose numbers have different
// lengths, so a year is none: "S01E01-1923" would span 1 to 1923.
const maxLooseEpisode = 999

// maxName bounds what a reading costs, as releasename.MaxNameLen does for Parse.
const maxName = 512

// maxDigits is the longest bare number that can be an episode.
const maxDigits = 4

// maxLettered is the longest number behind an E: one of six digits is a date.
const maxLettered = 5

// Read reads what name states. A range counts only when it does not run
// backwards, and past episode 999 only behind a letter, a word or a dash and when
// both its numbers have as many digits ("E1000-E1010"); of any other the first number counts alone. A half ("12.5") is
// no number. It reads at most 512 bytes of a name.
func Read(name string) Reading {
	name = name[:min(len(name), maxName)]
	if strings.Contains(name, " - ") {
		name = halfRe.ReplaceAllString(name, "$1.5$2")
	}
	name = strings.ReplaceAll(name, "_", " ")
	r := read(name)
	out := Reading{Extra: r.extra(), Episodes: r.spans()}
	out.Season, out.HasSeason = r.season()
	if len(out.Episodes) == 0 {
		if len(r.shapes) == 0 {
			r.readAbsolute(&out)
		}
		out.Leading, out.HasLeading = leading(name)
		out.Pack = out.HasSeason && !out.HasAbsolute && !r.partial && !r.isPart() && out.Extra == 0
	}
	out.Complete = !out.isOne() && completeRe.MatchString(name)
	out.Marks = r.marks()
	return out
}

// readAbsolute writes the number of a name with no mark to out.
func (r *reading) readAbsolute(out *Reading) {
	e, u, bare := r.absolute()
	if u == nil {
		return
	}
	out.Absolute, out.HasAbsolute, out.Bare = e, true, bare
	if u.extra && out.Extra == 0 {
		out.Extra = ExtraSpecial
	}
	r.used = append(r.used, u.mark)
}

// isOne reports the name of one episode, where a word such as "Complete" belongs
// to its title.
func (r *Reading) isOne() bool {
	if len(r.Episodes) == 1 {
		return r.Episodes[0].First == r.Episodes[0].Last
	}
	return r.HasAbsolute && !r.Bare && r.Absolute.First == r.Absolute.Last
}

// spans are the marks and, under a season stated before them, the episodes in
// another notation.
func (r *reading) spans() []Span {
	var out []Span
	for i := range r.runs {
		u := &r.runs[i]
		if len(r.shapes) > 0 && u.form == byDash && u.alone && !u.extra {
			r.used = append(r.used, u.mark) // "- 027 - S02E01"
		}
		// Beside a marker, which numbers the name, a lone number is a tag or a
		// group's ("x264-E02") and bare digits a title's ("Part.1-2"), so only
		// a lettered run of numbers adds episodes.
		if u.extra || u.form != byMarker && len(r.shapes) > 0 && (len(u.nums) == 1 || !u.form.lettered()) || !u.states() {
			continue
		}
		season, seasoned := r.seasonOf(u)
		if e, ok := u.episodes(); ok && seasoned {
			out = append(out, Span{Season: season, First: e.First, Last: e.Last})
			r.used = append(r.used, u.mark)
		}
	}
	return out
}

// isPart reports a part, volume or disc beside the season ("S02 Part 2", "S06.P1"),
// which is not the whole of it.
func (r *reading) isPart() bool {
	for k := range r.toks {
		before := k+2 < len(r.toks) && len(r.stated) > 0 && r.stated[0].mark.From == r.toks[k+2].at // "Vol.1.S04"
		if !r.behindSeason(k) && !before {
			continue
		}
		text := r.toks[k].text
		word := cutNumber(text)
		_, glued := number(text[len(word):])
		switch strings.ToLower(word) {
		case "p", "d":
			if glued {
				return true
			}
		case "part", "pt", "vol", "volume", "cour", "disc", "disk":
			if glued || k+1 < len(r.toks) && isCount(r.toks[k+1].text) {
				return true
			}
		}
	}
	return false
}

// isCount reports a number as "Part" has it behind it: "2", "II" or "Two".
func isCount(s string) bool {
	if _, ok := number(s); ok {
		return true
	}
	switch strings.ToLower(s) {
	case "i", "ii", "iii", "iv", "v", "one", "two", "three", "four", "five":
		return true
	}
	return false
}

// season is that of the first S## token, a marker's included, else of "Season N",
// else of the cross form. The first form present decides, whether or not its
// digits fit an int: falling through would answer with another notation's season.
func (r *reading) season() (season int, ok bool) {
	if st, found := r.seasonStatement(); found {
		n, err := strconv.Atoi(st.digits)
		if err != nil {
			return 0, false
		}
		return n, true
	}
	for _, s := range r.shapes {
		if s.cross {
			n, _ := strconv.Atoi(s.season) // at most two digits
			return n, true
		}
	}
	return 0, false
}

// absolute is the episode of a name with no season beside it, and its run, or nil:
// the one of the lowest rank.
func (r *reading) absolute() (e Range, u *run, bare bool) {
	var best [spacedNumber + 1]*run
	for i := range r.runs {
		u := &r.runs[i]
		// Of spaced numbers and those in brackets the last counts, since a title's comes
		// first ("Mob Psycho 100 05.mkv", "[86][05]"), of the others the first.
		if k, ok := r.rank(u); ok && (best[k] == nil || k >= enclosed) {
			best[k] = u
		}
	}
	for k, u := range best {
		if u == nil {
			continue
		}
		if e, ok := u.episodes(); ok {
			return e, u, k == spacedNumber || k == dashed
		}
	}
	return Range{}, nil, false
}

// The ranks of a number with no season: behind a word ("Episode 7 - 42"), behind a
// dash with no more words after it ("- 01 ["), behind a word in a bracket, behind a
// dash ("- 100 Years Quest"), behind an E, alone in a bracket, spaced.
const (
	spelledOut = iota
	dashedAlone
	bracketed
	dashed
	lettered
	enclosed
	spacedNumber
)

func (r *reading) rank(u *run) (rank int, ok bool) {
	if !r.countsAlone(u) {
		return 0, false
	}
	switch {
	case u.form == byWord && !u.inside && !u.extra:
		return spelledOut, true
	case u.form == byWord:
		return bracketed, true
	case u.form == byDash && u.alone:
		return dashedAlone, true
	case u.form == byDash:
		return dashed, true
	case u.form == byE:
		return lettered, true
	case u.form != byBracket && u.form != bySpace:
		return 0, false // a mark has its season, and a bare range in a bracket counts files
	}
	// Before the season such a number is the title's ("Show 99 - S01").
	ok = len(r.stated) == 0 || r.afterSeason(u)
	if u.form == byBracket {
		// Beside a range the bracket is the title's ("[86][01-12]").
		return enclosed, ok && !slices.ContainsFunc(r.runs, func(o run) bool { return o.form == byRange })
	}
	return spacedNumber, ok
}

// countsAlone reports whether u can number an episode with no season: it reads by its
// own digits, is no special of a season, and bare numbers in a row are a range.
func (r *reading) countsAlone(u *run) bool {
	_, _, isRange := u.span()
	return u.readsAlone() && (!u.extra || len(r.stated) == 0) && (len(u.nums) == 1 || isRange || u.form.lettered())
}

// leading is the number a name begins with: one to three digits and one of
// " ._-", so a resolution ("1080p") or a year ("2011 - ") is none, nor is one that a
// second number follows ("4-13 Title", "12.5").
func leading(name string) (int, bool) {
	end := digitEnd(name, 0)
	if end == 0 || end > 3 || end == len(name) || !strings.ContainsRune(" ._-", rune(name[end])) {
		return 0, false
	}
	if name[end] != ' ' && end+1 < len(name) && isDigit(name[end+1]) {
		return 0, false
	}
	n, _ := strconv.Atoi(name[:end]) // at most three digits
	return n, true
}

// marks are the seasons, the marks and the runs that count, those that touch as one.
func (r *reading) marks() []Mark {
	all := r.used
	for _, s := range r.shapes {
		all = append(all, s.mark)
	}
	for _, s := range r.stated {
		all = append(all, s.mark)
	}
	slices.SortFunc(all, func(a, b Mark) int { return a.From - b.From })
	var out []Mark
	for _, m := range all {
		if n := len(out); n > 0 && m.From <= out[n-1].To {
			out[n-1].To = max(out[n-1].To, m.To)
			continue
		}
		out = append(out, m)
	}
	return out
}
