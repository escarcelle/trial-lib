// SPDX-License-Identifier: GPL-3.0-or-later
// SPDX-FileCopyrightText: 2026 cplieger

package upstream_test

import (
	"fmt"

	"github.com/cplieger/releasename"
	"github.com/cplieger/releasename/upstream"
)

func ExampleParse() {
	name := "The.Show.S02E05.1080p.AMZN.WEB-DL.DDP5.1.H.264-GROUP"
	p := upstream.Parse(name, releasename.Episode)

	fmt.Println(p.Source == releasename.WebDL, p.Resolution, p.Service, p.Group)
	// Output: true 1080 AMZN GROUP
}

func ExampleParse_movie() {
	p := upstream.Parse("Some.Movie.2019.Extended.2160p.UHD.BluRay.REMUX.HEVC-GRP", releasename.Movie)

	fmt.Println(p.Remux, p.Cut == releasename.CutExtended, p.Codec == releasename.CodecH265)
	// Output: true true true
}
