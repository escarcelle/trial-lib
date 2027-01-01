package episode_test

import (
	"fmt"

	"github.com/cplieger/releasename/episode"
)

func Example() {
	r := episode.Read("[Group] Show S2 - 05 [1080p].mkv")
	for _, e := range r.Episodes {
		fmt.Println(e.Season, e.First, e.Last)
	}

	r = episode.Read("[Group] Show - 26 [1080p].mkv")
	if r.HasAbsolute && !r.Bare {
		fmt.Println(r.Absolute.First)
	}
	// Output:
	// 2 5 5
	// 26
}
