package netregex

import (
	"regexp/syntax"
	"slices"
	"testing"
)

func TestWords(t *testing.T) {
	for pattern, want := range map[string][]string{
		`\b(AMZN|Amazon(HD)?)\b`: {"amazon", "amazonhd", "amzn"},
		`26[45]`:                 {"264", "265"},
		`(Blu[-_. ]?ray)+ \d`:    {"blu ray", "blu-ray", "blu.ray", "blu_ray", "bluray"},
		`a.*bcd|efg`:             {"bcd", "efg"},
		`ab{2,}cde`:              {"cde"},
		`(ab){0,3}c`:             {"c"},
		`x|\d+`:                  nil,
		`(web)?`:                 nil,
		`(web)*`:                 nil,
		`é`:                      nil,
		`[^a]`:                   nil,
	} {
		tree, err := syntax.Parse("(?i)"+pattern, parseFlags)
		if err != nil {
			t.Fatal(err)
		}
		set, _ := words(prefilter(tree))
		if newFinder(set) == nil {
			set = nil
		}
		if slices.Sort(set); !slices.Equal(slices.Compact(set), want) {
			t.Errorf("words of %q = %q, want %q", pattern, set, want)
		}
	}
}

func TestFinder(t *testing.T) {
	f := newFinder([]string{"mask", "web"})
	for s, want := range map[string]bool{"Show.WeB.1080p": true, "MASK": true, "a we b": false, "we": false, "": false, "ma\u017fk": true, "mas\u212a": true, "é": false} {
		if got := f.in(s); got != want {
			t.Errorf("a word in %q: %t, want %t", s, got, want)
		}
	}
}
