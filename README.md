# releasename

[![Go Reference](https://pkg.go.dev/badge/github.com/cplieger/releasename.svg)](https://pkg.go.dev/github.com/cplieger/releasename) [![Go version](https://img.shields.io/github/go-mod/go-version/escarcelle/releasename)](https://github.com/escarcelle/releasename/blob/dev/go.mod) [![Mutation](https://img.shields.io/endpoint?url=https://raw.githubusercontent.com/escarcelle/releasename/badges/mutation.json)](https://github.com/escarcelle/releasename/issues?q=is%3Aissue+%22Changes+that+no+test+notices%22)

releasename tells your Go code what a video release name states: its source, height, codec, release group, streaming service, cut and revision, and in a package of its own the season and episodes.

It replaces the regular expressions you would copy out of Sonarr or Radarr and keep up to date by hand. The parser uses only the standard library. The `releasename` package, which holds the types, and the `episode` package are licensed under Apache-2.0. The `upstream` package, which reads everything but the season and episodes, is GPL-3.0-or-later. If you distribute a program that imports it, the whole program has to follow version 3 of the GPL.

## Why use it

releasename is built for Go tools that compare or sort releases and subtitles for a library Sonarr or Radarr looks after.

- It runs Sonarr's and Radarr's own patterns for source, resolution, codec, revision, release group and edition, and the streaming service patterns of TRaSH-Guides. Go's `regexp` package cannot run some of them, so the module carries a small matcher that behaves as .NET's does for these patterns.
- A monthly job compares the patterns with the newest Sonarr, Radarr and TRaSH-Guides and proposes an update when one changed.
- The tests read the names in Sonarr's and Radarr's own test files for quality, release group and edition, apart from two tests that build their names in code. Where releasename reads another source, group or cut than upstream expects, the name is listed with the reason.
- It reports only what a name states. Sonarr and Radarr also infer a quality from the source or the file extension and file `1440p` under a quality they know. releasename does neither, so its answer can differ from the quality they show.

Consider [rls](https://github.com/autobrr/rls) if you also want the title, year or audio out of a name, or if the GPL does not suit your program.

## Install

```sh
go get github.com/cplieger/releasename@latest
```

## Usage

```go
package main

import (
	"fmt"

	"github.com/cplieger/releasename"
	"github.com/cplieger/releasename/upstream"
)

func main() {
	name := "The.Show.S02E05.1080p.AMZN.WEB-DL.DDP5.1.H.264-GROUP"
	p := upstream.Parse(name, releasename.Episode)

	fmt.Println(p.Source == releasename.WebDL, p.Resolution, p.Service, p.Group)
	// Output: true 1080 AMZN GROUP
}
```

Pass `releasename.Movie` to read a name with Radarr's patterns. If you hold a path, pass its base name.

## API

- `upstream.Parse` reads a name with Sonarr's patterns for `releasename.Episode` and with Radarr's for `releasename.Movie`. The cut is always read with Radarr's, since Sonarr has no pattern for it, and a streaming service that TRaSH-Guides describes for only one of the two is read for both. It returns a `releasename.Parsed`. It never fails: a name nothing matched gives the zero `Parsed`. It reads at most `releasename.MaxNameLen` bytes of a name.
- `releasename.Parsed` holds the source, release group, streaming service, cut, resolution, revision tokens, codec families and remux token.
- `Parsed.Resolution` is the height the name states, as a word or as a picture size. A cropped size stands for the full picture, by the limits Sonarr and Radarr use for a measured one: `1920x816` is 1080p and `1280x540` is 720p. A size no wider than 16:9 keeps its own height where names also spell that height, so `1280x960` is 960p. A written height such as `1080p` wins over a cropped size.
- `upstream` also reads spellings that Sonarr or Radarr does not: `BD720p`, a bare `bd1080`, a disc with its region or country such as `R2DVD` or `JPBD`, a `WEB` that ends a bracket such as `(1080p WEB)`, and `[BDRemux]`. A `[Web Preview]` states no source here: `WEB` in capitals always marks a stream, `Web` only beside a fact, such as a height, a codec, a sound format or a service. Sonarr and Radarr read it as WEB-DL.

- `episode.Read` reads the season and episodes a name states, in the notations of releases, files and subtitles: `S01E05`, `S01E01-E12`, `1x05`, `S2 - 05`, `Season 2`, `- 26`, `Episode 5`, `[26]`. Its rules are its own, and it needs neither of the other packages. It reads at most 512 bytes of a name. It returns an `episode.Reading` that keeps apart an episode with its season, a number with none, and a number that can also belong to the title. A year, a resolution, a bit depth, a checksum and a half such as `12.5` are no episodes, and a special, an opening or a trailer is named as one.

The full reference is on pkg.go.dev, for the [parser](https://pkg.go.dev/github.com/cplieger/releasename/upstream), the [season and episode reader](https://pkg.go.dev/github.com/cplieger/releasename/episode) and the [types](https://pkg.go.dev/github.com/cplieger/releasename).

## Unsupported by design

- **Titles.** Match them with the IDs Sonarr and Radarr report for an item. `episode.Reading.Marks` is where the seasons and episodes stand in the name, so the title is in what stands before the first one. Where `Bare` is set, that number can still belong to the title.
- **Episodes by date and several seasons in one name.** `episode` states none for `Show.2014.06.02` and the first season for `Show.S01-S03`.
- **Scores.** releasename reports facts, and your code decides which release is better.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md).

## Disclaimer

This project is built with care and follows security best practices, but it is intended for personal / self-hosted use. No guarantees of fitness for production environments. Use at your own risk.

This project was built with AI assistance. The human maintainer defines architecture, supervises implementation, and makes all final decisions.

## License

Apache-2.0. See [LICENSE](LICENSE). The `upstream` package is GPL-3.0-or-later and holds code from Sonarr and Radarr under their GPL-3.0-only grant, and TRaSH-Guides' custom formats under the MIT License. See [upstream/LICENSE](upstream/LICENSE). Third-party attributions are in [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).
