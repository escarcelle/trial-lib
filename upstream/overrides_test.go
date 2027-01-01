// SPDX-License-Identifier: GPL-3.0-or-later
// SPDX-FileCopyrightText: 2026 cplieger

package upstream

import (
	"slices"
	"strings"
	"testing"
)

// The expected groups follow the upstream pattern itself: its lookahead's
// "." stops at a line end, and its lookbehind takes any number of digits.
func TestGroupPort_reach(t *testing.T) {
	for name, tc := range map[string]struct {
		in   string
		want []string
	}{
		"a resolution further on":           {"Movie-GRP x264 1080p", nil},
		"a resolution on the next line":     {"Movie-GRP\n1080p", []string{"GRP"}},
		"a resolution right after the name": {"Movie-GRP-1080p", nil},
		"an id of many digits":              {"Movie tmdb-" + strings.Repeat("7", 60), nil},
		"an id is no first part of a group": {"Movie tmdb-777-GRP", []string{"GRP"}},
	} {
		t.Run(name, func(t *testing.T) {
			var got []string
			for _, m := range releaseGroupMovie.findAll(tc.in) {
				got = append(got, tc.in[m[2]:m[3]])
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("groups of %q = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}
