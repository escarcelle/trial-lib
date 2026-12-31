package episode_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/cplieger/releasename/episode"
)

// text writes what r states: "S1E1-12" for each of Episodes, then "abs 26",
// "bare", "lead 6", "season 2", "pack", the extra and "complete".
func text(r episode.Reading) string {
	var out []string
	numbers := func(first, last int) string {
		if first == last {
			return fmt.Sprint(first)
		}
		return fmt.Sprintf("%d-%d", first, last)
	}
	for _, s := range r.Episodes {
		out = append(out, fmt.Sprintf("S%dE%s", s.Season, numbers(s.First, s.Last)))
	}
	if r.HasAbsolute {
		out = append(out, "abs "+numbers(r.Absolute.First, r.Absolute.Last))
	}
	for _, f := range []struct {
		word string
		set  bool
	}{
		{"bare", r.Bare},
		{fmt.Sprint("lead ", r.Leading), r.HasLeading},
		{fmt.Sprint("season ", r.Season), r.HasSeason && len(r.Episodes) == 0},
		{"pack", r.Pack},
		{r.Extra.String(), r.Extra != 0},
		{"complete", r.Complete},
	} {
		if f.set {
			out = append(out, f.word)
		}
	}
	return strings.Join(out, ", ")
}

func TestRead(t *testing.T) {
	for _, c := range []struct{ name, want string }{
		// Marks with their season.
		{"Show.S01E05.1080p.WEB-DL.DDP5.1.H.264-GRP", "S1E5"},
		{"show.s01e05.720p", "S1E5"},
		{"TheOfficeS01E05", "S1E5"},
		{"Show S01 E05", "S1E5"},
		{"Show.S02.E01.REPACK.1080p", "S2E1"},
		{"Show S01 - E05", "S1E5"},
		{"Show - 1x05 - Title", "S1E5"},
		{"[Grp] Show - 01x08 [1080p]", "S1E8"},
		{"Show.S00E00.Special", "S0E0"},
		{"Show S01E15v2 [1080p]", "S1E15"},
		{"Show.S2024E101.720p", "S2024E101"},
		{"Show.S01E01-E12.1080p", "S1E1-12"},
		{"Show.S01E01-12.1080p", "S1E1-12"},
		{"Show.S01E01E02.1080p", "S1E1-2"},
		{"Show S01E01 ~ E12", "S1E1-12"},
		{"Show S01E1000-E1010", "S1E1000-1010"},
		{"Show.S01E01-1923.1080p", "S1E1"},
		{"Show S01E05-E03", "S1E5"},
		{"One Piece S16E01 S10E05 (579) - Arriving!", "S16E1, S10E5"},
		{"Show S02E03 S01E01-E12", "S2E3, S1E1-12"},
		{"Show S12E03-E04, S12E09", "S12E3-4, S12E9"},
		{"Show S01E05 - 2 [1080p]", "S1E5"},
		{"Show S01E05 x264-E02", "S1E5"},

		// An episode behind a season.
		{"[Grp] Show S2 - 05 [1080p]", "S2E5"},
		{"[Grp] Show S2 - 05v2 (1080p)", "S2E5"},
		{"[Grp] Show 2nd Season - 05 [1080p]", "S2E5"},
		{"[Grp] Show Second Season - 05 [1080p]", "S2E5"},
		{"[Grp] Show 2nd Season 36 [1080p]", "abs 36, bare, season 2"},
		{"[Grp] Show Final Season - 05 [1080p]", "abs 5"},
		{"Show Season 2 - 05", "S2E5"},
		{"Show.Season.1.Episode.2.1080p", "S1E2"},
		{"Show (Season 1, episodes 1-5) (2022)", "S1E1-5"},
		{"[Grp] Show S2 [01-12] [1080p]", "S2E1-12"},
		{"[Grp] Show S2 [01 ~ 12] [1080p]", "S2E1-12"},
		{"Show S2 01-12", "S2E1-12"},
		{"[BD Menu 01] Show - Season 02 [2022-2023]", "season 2, clip"},
		{"Show - Season 02 [2022-2023]", "season 2, pack"},

		// A season alone.
		{"Show.S02.1080p.BluRay.x264-GRP", "season 2, pack"},
		{"Show Season 2 Complete 1080p", "season 2, pack, complete"},
		{"Show.S100.1080p.WEB-DL-GRP", "season 100, pack"},
		{"S01.1080p.WEB-DL-GRP", "season 1, pack"},
		{"Show.S01.1440p.WEB-DL-GRP", "season 1, pack"},
		{"Show.S01.10bit.1080p.WEB-DL-GRP", "season 1, pack"},
		{"Show S02 2013 WEB-DL 4k H265", "season 2, pack"},
		{"Show Five 0 S01 720p WEB DL DD5 1 H 264 NT", "season 1, pack"},
		{"[Grp] Show 99 - S01 (BD 1080p)", "season 1, pack"},

		// A number with no season.
		{"[Grp] Show - 26 [1080p]", "abs 26"},
		{"[Grp] Show - 26v2 [1080p]", "abs 26"},
		{"[Grp] Show - 1008 [1080p]", "abs 1008"},
		{"[Grp] Show - 5 [1080p]", "abs 5"},
		{"[Grp]_Show_-_43_[1080p][E62A3EF1]", "abs 43"},
		{"[Grp] Show - 00 [1080p]", "abs 0"},
		{"[Grp] Show - 01-12 [1080p]", "abs 1-12"},
		{"[Grp] Show - 109 - 110 [1080p]", "abs 109-110"},
		{"[CBM]_Monster_-_11_-_511_Kinderheim_[6C70C4E4]", "abs 11"},
		{"[Grp] Show - 082 - Yusei Fudo - 100% Chance of Defeat", "abs 82"},
		{"[Grp] Show - 100 Years Quest - 01 (1080p)", "abs 1"},
		{"[Grp] Show - 05 The Title", "abs 5, bare"},
		{"[Grp] Fairy Tail - 100 Years Quest [1080p]", "abs 100, bare"},
		{"Show.E05.1080p", "abs 5"},
		{"Show EP05 1080p", "abs 5"},
		{"Show - Episode 22 - Tip Off", "abs 22"},
		{"Show.E03-E04.1080p", "abs 3-4"},
		{"[CBT] Gintama 127 [DVDrip 760x576 x264 FLAC]", "abs 127, bare"},
		{"Mob Psycho 100 05", "abs 5, bare"},
		{"Mob Psycho 100 - 05 [1080p]", "abs 5"},
		{"Show 05.en.forced", "abs 5, bare"},

		// No number: a half, a year, a tag, an opening.
		{"Show - 12.5 [1080p]", ""},
		{"[Grp] Show S2 - 06.5 [1080p]", "season 2"},
		{"[Grp] Show 2nd Season 36.5 [1080p]", "season 2"},
		{"[Grp] Show - 05.75 OVA [1080p]", "special"},
		{"Show - Episode 22.5 - Tip Off", ""},
		{"Kizumonogatari 2016 1080p [G]", ""},
		{"Show 2014-06-02 720p", ""},
		{"Show 02 10 bits", "abs 2, bare"},
		{"Movie 10 bit", ""},
		{"Movie x 264", ""},
		{"Movie (1920x1080 4x3 16x9)", ""},
		{"Movie [E0123456]", ""},
		{"Movie Vol.1-6", ""},
		{"Movie DTS5.1", ""},
		{"Movie - 99999 [1080p]", ""},
		{"[Grp] Show NCED 01 (1080p)", "theme"},
		{"[Grp] Show - NC OP (1080p)", "theme"},
		{"[Grp] Show Creditless ED - 03 [1080p]", "theme"},
		{"[Grp] Show Clean Opening [1080p]", "theme"},
		{"[Grp] ED - 2 [BD]", "theme"},
		{"Opening 07", "theme"},
		{"[Grp] Show [ED142E86]", ""},
		{"", ""},

		// A half behind a mark, two episodes apart, tags with a point, a year, a part.
		{"[Erai-raws] Bucchigiri - 06_5 [1080p][Multiple Subtitle].mkv", ""},
		{"[Grp]_Show_-_06_5_[1080p]", "abs 6, bare"},
		{"Show - 24-Hour Race [1080p]", "abs 24, bare"},
		{"Air.Gear.S01E21.5.en", "season 1"},
		{"Show S01 E21.5 [1080p]", "season 1"},
		{"Show.S01E05.5.1.AAC", "S1E5"},
		{"Doctor.Who.2005.S01E01E03", "S1E1, S1E3"},
		{"Show.S01E01E02E03E07", "S1E1-3, S1E7"},
		{"[Grp] Fallout S01 [2160p AAC 2.0]", "season 1, pack"},
		{"Fallout S01 1080p AAC 2.0 x264", "season 1, pack"},
		{"Fallout S01 - 2024 [2160p]", "season 1, pack"},
		{"[Grp] Re:ZERO S02 Part 2 [1080p]", "season 2"},
		{"[Grp] Sword Art Online NCOP E02 [BD]", "theme"},
		{"Show OVA02", "abs 2, special"},
		{"Pop.Team.Epic.SP06.Episode.11.Story.Part.Clean.1080p", "abs 11, special"},
		{"Pop.Team.Epic.SP04.Felt.Model.Female.Version.1080p", "abs 4, special"},
		{"One Piece - 0570 v2 (WEB 1080p)", "abs 570"},
		{"Dirty Pair - 26 END (BDRip 1440x1080p)", "abs 26"},

		// Alone in a bracket, as groups from China and Japan write it.
		{"[Urahara][04][BDRIP][1080P][H264_FLAC].mkv", "abs 4"},
		{"[GSK_kun] Sagrada Reset [07] [1080p] [x265] [FLAC] [9B5B6BCF].mkv", "abs 7"},
		{"[OPFans][ANIME SERIES][第1008話][1080P][MKV]", "abs 1008"},
		{"【喵萌奶茶屋】★10月新番★[Series Title][12END][720p]", "abs 12"},
		{"[GM-Team][国漫][Series Title][2019][215 END][AVC][GB][1080P]", "abs 215"},
		{"[Group][86][05v2][1080p]", "abs 5"},
		{"[风车字幕组][名侦探柯南][857][米花町反复变化之谜][1080P]", "abs 857"},
		{"[86] 05.mkv", "abs 5, bare"},
		{"[86].mkv", ""},
		{"[Group][86][01-12][1080p][BDRip]", ""},
		{"[Group] Series Title [05] S2 [1080p].mkv", "season 2, pack"},
		{"【Group】【Series Title】【05】", "abs 5"},
		{"[Group][Series Title][12完][1080p]", "abs 12"},
		{"[Group][Series Title][第05集][1080p]", "abs 5"},
		{"[Group][Series Title][第12話 Fin][1080p]", "abs 12"},
		{"[Series Title][第4話][1080p]", "abs 4"},
		{"One Piece [1080p][第1008話].mkv", "abs 1008"},
		{"[Group][Title S2][第05話][1080p]", "S2E5"},
		{"[XKsub] Series Title S2 [05][1080p]", "abs 5, season 2"},
		{"[KH] Bungo Stray Dogs S2 - OVA [25] - He Walks Alone.mkv", "season 2, special"},
		{"[KH] Bungo Stray Dogs S2 - 05 [17] - Three Companies Conflict.mkv", "S2E5"},
		{"[Group] Series Title [2019][1080][BDRip]", ""},
		{"Shisha no Teikoku (BD Remux 1080p FLAC) [727].mkv", ""},
		{"Shisha no Teikoku (BD 1920x1080 FLAC) [727].mkv", ""},

		// No pack: a number behind the season, a part, a disc, several seasons.
		{"The.Witcher.S01.07", "season 1"},
		{"Boku no Hero Academia 87 (S4-24)", "season 4"},
		{"The.Series.S06.P1.1080p", "season 6"},
		{"Lupin.S01.Part1.1080p", "season 1"},
		{"Show S02 Part II 1080p", "season 2"},
		{"Show S02 Part Two 1080p", "season 2"},
		{"Show.S01.DISC1.1080p", "season 1"},
		{"Show.S01.D1.1080p", "season 1"},
		{"The Wire Season 1 - 5 1080p BluRay", "season 1"},
		{"Coupling Season 1 - 4 Complete", "season 1, complete"},
		{"Show.S01-S03.1080p", "season 1, pack"},
		{"Show.S01.P2P.1080p", "season 1, pack"},

		// Ranges in other forms.
		{"Pokemon Black & White E10 - E17 [CW]", "abs 10-17"},
		{"Show Episodes 1 - 12 [1080p]", "abs 1-12"},
		{"Show S01E01-S01E12 1080p", "S1E1-12"},
		{"Show S01E01 - S02E03", "S1E1, S2E3"},
		{"Hell on Series S02E09 E10", "S2E9-10"},
		{"Show - 1x01-x03 - Title", "S1E1-3"},
		{"Show - 1x01x02 - Title", "S1E1-2"},
		{"Show - 1x01-1x03 - Title", "S1E1-3"},
		{"Show - Episode 5 - 12 Angry Men", "abs 5"},

		{"Doctor.Who.2005.S01E01+E03.1080p", "S1E1, S1E3"},
		{"Doctor.Who.2005.S01E01-E03E05.1080p", "S1E1-3, S1E5"},
		{"Air.Gear.S01E01-S01E12v2.1080p", "S1E1-12"},
		{"[Grp] One Piece - 109 - 110.mkv", "abs 109-110"},
		{"One.Piece.E999-E1000.1080p", "abs 999-1000"},
		{"The.Office.US.S02E01-x264.en.srt", "S2E1"},
		{"Air.Gear.S01E20-S01E21.5.1080p.BluRay", "S1E20"},
		{"Air.Gear.S01E20-E21.5.1080p.BluRay", "S1E20"},
		{"Air.Gear.1x21.5.1080p.BluRay", "season 1"},

		// An episode behind its word, and a season with its letter or part apart.
		{"Doctor Who - Episode 7 - 42.en.srt", "abs 7"},
		{"[Grp] Show - 05 (Ep 17) [1080p]", "abs 5"},
		{"Severance.Season.2.E5.1080p.WEB-DL", "S2E5"},
		{"Stranger.Things.Vol.1.S04.1080p.NF.WEB-DL", "season 4"},

		// A file suffix, a title that begins with a number, a date, the latest season.
		{"[Grp] Uma Musume Pretty Derby - 01.mkv", "abs 1"},
		{"House.S06E14.5.to.9.720p.BluRay", "S6E14"},
		{"Air.Gear.S01E21.5.1080p.BluRay", "season 1"},
		{"Jimmy Kimmel Live 2020 09 24 Norman Reedus 720p", ""},
		{"Show S01 S02 - 05 [1080p]", "S2E5"},
		{"Show E12.5 [1080p]", ""},
		{"NCIS Season 11 01", "abs 1, bare, season 11"},
		{"Mob Psycho 100 (01-12) [1080p] (Batch)", "abs 100, bare, complete"},
		{"Toradora! - 07v2 - Pool Opening [BD]", "abs 7"},
		{"Show S2 - 05 - The Ending [BD]", "S2E5"},
		{"[Grp] Show - 16 Ending (Credited)", "abs 16, bare, theme"},
		{"[ANE] Yosuga no Sora - Ep01 Preview (Yorihime ver) [BDRip]", "abs 1, clip"},

		// Two episodes in one file, and a mark without its E.
		{"[aro] Hourou Musuko - 10+11 [BD 1080p HEVC FLAC]", "abs 10-11"},
		{"[Kagura] Urusei Yatsura - 001&002 [BDRip 1280x960]", "abs 1-2"},
		{"Show S01E01+E02 1080p", "S1E1-2"},
		{"Show - 01+07 [1080p]", "abs 1"},
		{"[Crow] Futatsu no Spica - S0107 [DVD 848x480]", "S1E7"},
		{"SANDA.S0101.1080p.Blu-ray", "S1E1"},
		{"[0x539] One Punch Man - OAD v2 (DVD 480p x264 AC3)", "special"},
		{"GT_OP_16mm_CAL_E100618_1080p", ""},

		// Extras.
		{"[KH] Baka and Test S1 - SP - 01", "season 1, special"},
		{"[sam] One Punch Man S2 - OVA - 01 [BD 1080p FLAC]", "season 2, special"},
		{"[Grp] Show Season 2 Specials - 1 (BD 1080p)", "season 2, special"},
		{"[Okay-Subs] Assassination Classroom S1 - OVA", "season 1, special"},
		{"Show.S02.EXTRAS.1080p.BluRay.x264-GRP", "season 2, special"},
		{"[Grp] Show OVA - 01 [1080p]", "abs 1, special"},
		{"[Grp] Show S01 + OVA [BD 1080p]", "season 1, pack"},
		{"[Grp] Show S01+SP [BD 1080p]", "season 1, pack"},
		{"Show.S01.Special.Edition.1080p", "season 1, pack"},
		{"[Grp] Special A - 05 [1080p]", "abs 5"},
		{"Show S01E05 The Special One", "S1E5"},
		{"Show.S01E07.Opening.Up.1080p", "S1E7"},
		{"[FFF] Dog Days S3 - ED01 [BD]", "season 3, theme"},
		{"Welcome.to.Demon.School.Iruma-kun.S02.Ending.1080p", "season 2, theme"},
		{"[ReDone] To Heart ~Remember My Memories~ Clean ED Episode 13 (DVD)", "abs 13, theme"},
		{"Textless Ep01 Opening", "abs 1, theme"},
		{"Episode 16 Ending (Credited)", "abs 16, theme"},
		{"My Unique Skill Makes Me OP Even at Level 1 S01E02", "S1E2"},
		{"[Flugel] Kaguya-sama wa Kokurasetai - S03 - PV", "season 3, clip"},
		{"Arknights.S02.Fleeting.Wish.Music.Video.1080p", "season 2, clip"},
		{"Trailer Park Boys S01 1080p", "season 1, pack"},
		{"[Grp] Show - OVA - NCED [1080p]", "theme"},
		{"nced2", "theme"},
		{"Nokotan.S01.Bonus.Video.1080p", "season 1, special"},
		{"Kuroko's_Basketball_Bloopers_S1_Vol_1", "season 1"},
		{"[BKC] Gintama Shinyaku Benizakura Hen (Special) [DVDrip 1024x576]", "special"},
		{"[Grp] Show 21v2 (BD 1080p) [ED38807C]", "abs 21, bare"},
		{"[HorribleSubs] Special 7 - Special Crime Investigation Unit - 12 [1080p]", "abs 12"},
		{"[KH] Infinite Stratos - Special 01 (DVD)", "abs 1, bare, special"},

		// A number at the start, and a word for a whole release.
		{"6 - A Golden Crown", "lead 6"},
		{"00 - Prologue", "lead 0"},
		{"12.5 - Interlude", ""},
		{"2011 - Title", ""},
		{"4-13 Cursed (HD)", ""},
		{"11-02 The Series Reaction (HD)", ""},
		{"06 S01E05", "S1E5"},
		{"[Grp] Show - 01-12 [Batch]", "abs 1-12, complete"},
		{"[Grp] Show [Batch]", "complete"},
		{"Show - 1x04 - And Complete the Free Program", "S1E4"},
	} {
		if got := text(episode.Read(c.name)); got != c.want {
			t.Errorf("Read(%q) states %q, want %q", c.name, got, c.want)
		}
	}
}

// TestRead_marks: the braces show where each name states its seasons and episodes.
func TestRead_marks(t *testing.T) {
	for _, want := range []string{
		"Show.{S01E05}.1080p",
		"Show.{S01E05}v2.1080p",
		"Show.{S01E01-E12}.1080p",
		"Show.{S01E01-S01E12}.1080p",
		"Show.{S01E01+E03}.1080p",
		"Show.{S01E05}-2019.1080p",
		"Show.{E05}-2019.1080p",
		"Show.{S01}-{S03}.1080p",
		"Show.{S02E01E12}.1080p",
		"Show {S01 E05} 720p",
		"Show.{Season.2.E5}.720p",
		"TheOffice{S01E05}",
		"Show.{S0107}.720p",
		"Show - {1x05} - Title",
		"Show {S03} Bonus {S01E02}",
		"[Grp] Show - {027} - {S02E01} [1080p]",
		"[Grp] Show - {04} ({S01E04}) (Dual Audio)",
		"Show (2019) - {S01E04} - {004} - The Title",
		"Show - {S04E17} - 100 Against 1",
		"Show - {S02E27} - 24-Hour Race [1080p]",
		"[Grp] Show - 17.5 ({S00E01}) [1080p]",
		"Show.{S02}.1080p",
		"Show {S2} - {05} [1080p]",
		"Show {Season 2} - {05}v2 [1080p]",
		"Show {2nd Season} - {05} [1080p]",
		"[Grp] Show - {26} [1080p]",
		"[Grp] Show - {05}v2 [1080p]",
		"[Grp] Show - {109 - 110} [BD]",
		"[Grp]_Show_-_{26}_[1080p]",
		"[Grp] Show {127} [1080p]",
		"[Grp][Show][{12}END][1080p]",
		"[Grp] Show {S2} [{05}v2][1080p]",
		"Fairy Tail - {100} Years Quest {S01} [1080p]",
		"[Grp] Show {S2} [{01-12}] [1080p]",
		"Show {Episode 5} 720p",
		"Show.{EP05}.720p",
		"Show.{E05}.720p",
		"[Grp] Show {SP01} [1080p]",
		"Show.{S01E21.5}.720p",
		"Show.{S01E05}.x264-E02",
		"6 - A Golden Crown",
		"Movie 1080p",
	} {
		name := strings.NewReplacer("{", "", "}", "").Replace(want)
		var got strings.Builder
		at := 0
		for _, m := range episode.Read(name).Marks {
			got.WriteString(name[at:m.From] + "{" + name[m.From:m.To] + "}")
			at = m.To
		}
		got.WriteString(name[at:])
		if got.String() != want {
			t.Errorf("the marks of %q: %s, want %s", name, got.String(), want)
		}
	}
}

func TestRead_twoSeasons(t *testing.T) {
	if r := episode.Read("Show S03 Bonus S01E02"); r.Season != 3 || len(r.Episodes) != 1 || r.Episodes[0].Season != 1 {
		t.Errorf("a name of two seasons = %+v, want season 3 and an episode of season 1", r)
	}
}

// FuzzRead_bounds: no name stops the reading, and what it states is in order and in
// the name.
func FuzzRead_bounds(f *testing.F) {
	for _, s := range []string{"Show.S01E05-E12", "[G] Show - 05v2 [BD]", "1x02 - 3 ~ 4", "S99999999999999999999E01", "12.", "- 5.", "\xff_- 1", "S1 [01 - 02"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, name string) {
		r := episode.Read(name)
		for _, s := range r.Episodes {
			if s.Season < 0 || s.First < 0 || s.Last < s.First {
				t.Errorf("Read(%q) holds %+v", name, s)
			}
		}
		if r.Absolute.Last < r.Absolute.First || r.HasAbsolute && len(r.Episodes) > 0 || r.Pack && !r.HasSeason {
			t.Errorf("Read(%q) = %+v", name, r)
		}
		if states := len(r.Episodes) > 0 || r.HasAbsolute || r.HasSeason; states && len(r.Marks) == 0 {
			t.Errorf("Read(%q) = %+v, without a mark", name, r)
		}
		at := -1
		for _, m := range r.Marks {
			if m.From <= at || m.To <= m.From || m.To > len(name) {
				t.Errorf("Read(%q).Marks = %v", name, r.Marks)
			}
			at = m.To
		}
	})
}
