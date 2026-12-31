package netregex

import (
	"regexp/syntax"
	"slices"
	"strings"
	"unicode/utf8"
)

// maxWords bounds a set of words: a longer one tells little and costs more.
const maxWords = 64

// words are texts of ASCII in lower case, one of which stands in every match of the
// prefilter re whatever its case, or nil where none is known. whole reports that a match is one
// of them and nothing else.
func words(re *syntax.Regexp) (set []string, whole bool) {
	switch re.Op {
	case syntax.OpEmptyMatch, syntax.OpBeginText, syntax.OpEndText, syntax.OpEndLine:
		return []string{""}, true
	case syntax.OpLiteral:
		text := string(re.Rune)
		if strings.IndexFunc(text, func(r rune) bool { return r >= utf8.RuneSelf }) >= 0 {
			return nil, false
		}
		return []string{strings.ToLower(text)}, true
	case syntax.OpCharClass:
		return classWords(re.Rune)
	case syntax.OpPlus:
		set, _ = words(re.Sub[0])
		return set, false
	case syntax.OpRepeat:
		if re.Min > 0 {
			set, _ = words(re.Sub[0])
		}
		return set, false
	case syntax.OpQuest:
		if set, whole = words(re.Sub[0]); whole {
			return append(set, ""), true
		}
	case syntax.OpAlternate:
		return alternateWords(re.Sub)
	case syntax.OpConcat:
		return concatWords(re.Sub)
	default:
		// a star or any character states no word
	}
	return nil, false
}

// alternateWords needs a word from every branch.
func alternateWords(subs []*syntax.Regexp) (set []string, whole bool) {
	whole = true
	for _, sub := range subs {
		more, all := words(sub)
		if more == nil || len(set)+len(more) > maxWords {
			return nil, false
		}
		set, whole = append(set, more...), whole && all
	}
	return set, whole
}

// classWords are the characters of a small ASCII class.
func classWords(ranges []rune) (set []string, whole bool) {
	for i := 0; i < len(ranges); i += 2 {
		for r := ranges[i]; r <= ranges[i+1]; r++ {
			if r >= utf8.RuneSelf || len(set) == 8 {
				return nil, false
			}
			if c := strings.ToLower(string(r)); !slices.Contains(set, c) {
				set = append(set, c)
			}
		}
	}
	return set, true
}

// concatWords joins neighbours that are whole and returns the set whose shortest word
// is longest.
func concatWords(subs []*syntax.Regexp) (set []string, whole bool) {
	run := []string{""}
	whole = true
	take := func(more []string) {
		if shortest(more) > shortest(set) {
			set = more
		}
	}
	for _, sub := range subs {
		more, all := words(sub)
		if all && len(run)*len(more) <= maxWords {
			var joined []string
			for _, a := range run {
				for _, b := range more {
					joined = append(joined, a+b)
				}
			}
			run = joined
			continue
		}
		take(run)
		take(more)
		run, whole = []string{""}, false
	}
	if whole {
		return run, true
	}
	take(run)
	return set, false
}

func shortest(set []string) int {
	n := 0
	for i, w := range set {
		if i == 0 || len(w) < n {
			n = len(w)
		}
	}
	return n
}

// finder looks for one of its words.
type finder struct {
	byFirst [256][]string // by the first byte, in both cases
}

// newFinder returns nil where a match need not hold a word.
func newFinder(set []string) *finder {
	if shortest(set) == 0 {
		return nil
	}
	f := &finder{}
	for _, w := range set {
		f.byFirst[w[0]] = append(f.byFirst[w[0]], w)
	}
	for c := byte('a'); c <= 'z'; c++ {
		f.byFirst[c-'a'+'A'] = f.byFirst[c]
	}
	return f
}

// in reports whether s can hold one of the words. The long s and the Kelvin sign fold
// to ASCII letters, so a name with one of them can.
func (f *finder) in(s string) bool {
	if f == nil {
		return true
	}
	for i := range len(s) {
		for _, w := range f.byFirst[s[i]] {
			if len(s)-i >= len(w) && strings.EqualFold(s[i:i+len(w)], w) {
				return true
			}
		}
		if s[i] >= utf8.RuneSelf && (strings.HasPrefix(s[i:], "\u017f") || strings.HasPrefix(s[i:], "\u212a")) {
			return true
		}
	}
	return false
}
