package suppress

import (
	"slices"
	"testing"

	"go.escarcelle.dev/potence/internal/vocab"
)

// The records of one site make one finding, records of another mechanism at
// the same position another, in reading order.
func TestStaleSitesGroupByMechanismAndSite(t *testing.T) {
	t.Parallel()

	a := Site{Path: "a.go", File: "a.go", Line: 3, Column: 1}
	records := []Record{
		{Code: "PT1101", Mechanism: Inline, Site: a},
		{Code: "PT1102", Mechanism: Ignore, Site: Site{Path: "potence-ignore.json", Line: 2, Column: 3}},
		{Code: "PT1103", Mechanism: Inline, Site: a},
		{Code: "PT1104", Mechanism: Ignore, Site: a},
	}
	sites := staleSites(records)
	if len(sites) != 3 || len(sites[0]) != 2 || sites[0][1].Code != "PT1103" || sites[1][0].Code != "PT1102" || sites[2][0].Code != "PT1104" {
		t.Errorf("StaleSites = %+v, want the two inline records together, then each ignore record alone", sites)
	}
}

// A stale site names its codes once each in order, and every other code a
// declaration it bound would report, each with its finding's confidence and what
// withholds it, once per distinct entry, never a code of a declaration it did not
// bind or of no declaration.
func TestStaleMessageNamesWhatTheDeclarationReports(t *testing.T) {
	t.Parallel()

	site := []Record{
		{Code: "PT1103", Bound: "a.go:4:3", Mechanism: Inline},
		{Code: "PT1101", Bound: "a.go:4:3", Mechanism: Inline},
		{Code: "PT1101", Bound: "a.go:9:3", Mechanism: Inline},
	}
	would := []Finding{
		{Code: "PT1102", Decl: "a.go:4:3", Confidence: vocab.Possible, Withheld: WithheldByMinConfidence},
		{Code: "PT1101", Decl: "a.go:4:3", Confidence: vocab.Certain},
		{Code: "PT1201", Decl: "a.go:9:3", Confidence: vocab.Certain},
		{Code: "PT1102", Decl: "a.go:9:3", Confidence: vocab.Certain, Withheld: WithheldBySeverity},
		{Code: "PT1102", Decl: "a.go:4:3", Confidence: vocab.Certain},
		{Code: "PT1201", Decl: "a.go:4:3", Confidence: vocab.Certain},
		{Code: "PT1104", Decl: "a.go:20:1", Confidence: vocab.Certain},
		{Code: vocab.StaleSuppression, Confidence: vocab.Certain},
	}
	held := []Finding{
		{Code: "PT1102", Decl: "a.go:4:3", Confidence: vocab.Probable, Withheld: withheldByTypeError},
	}
	for _, c := range []struct {
		name  string
		site  []Record
		would []Finding
		want  string
	}{
		{name: "beside", site: site, would: would, want: "correct the inline directive for PT1101 and PT1103 on R, which matches no current finding, and its declaration reports " +
			"PT1102 at certain; PT1102 at certain, withheld by severity allow; PT1102 at possible, withheld by analysis.min_confidence; and PT1201 at certain"},
		{name: "one-beside", site: site[:1], would: would[:1], want: "correct the inline directive for PT1103 on R, which matches no current finding, and its declaration reports PT1102 at possible, withheld by analysis.min_confidence"},
		{name: "held", site: site[:1], would: held, want: "correct the inline directive for PT1103 on R, which matches no current finding, and its declaration reports PT1102 at probable, withheld by a type error"},
		{name: "nothing-beside", site: site[:1], would: would[6:], want: "remove the inline directive for PT1103 on R, which matches no current finding"},
		{name: "bound-to-nothing", site: []Record{{Code: "PT1101", Mechanism: Baseline}}, would: would, want: "remove the baseline row for PT1101 on R, which matches no current finding"},
		{name: "file", site: []Record{{Code: "PT1602", Mechanism: Ignore}}, would: would, want: "remove the ignore entry for PT1602 on R, which matches no current finding, because PT1602 reports a file, " +
			"which no suppression can name; fix what the finding names or set the severity of PT1602 instead"},
		{name: "dependency-inline", site: []Record{{Code: "PT1701", Mechanism: Inline}, {Code: "PT1702", Mechanism: Inline}}, would: would, want: "remove the inline directive for PT1701 and PT1702 on R, which matches no current finding, " +
			"because PT1701 and PT1702 each report a dependency row, which only an ignore entry or a baseline row can name"},
		{name: "fixed", site: []Record{{Code: vocab.StaleSuppression, Mechanism: Ignore}}, would: nil, want: "remove the ignore entry for PT9003 on R, which matches no current finding, because PT9003 reports a record of potence's own configuration, " +
			"which no suppression can name; fix what the finding names instead"},
	} {
		if got := StaleMessage(c.site, "R", c.would, Decide(nil, nil, &noDials)); got != c.want {
			t.Errorf("StaleMessage(%s) = %q, want %q", c.name, got, c.want)
		}
	}
}

// A finding beside a stale site that another record matches is named withheld by
// that record's mechanism, unless a dial withholds it, which is then named.
func TestStaleMessageNamesTheRecordThatMatchesAFindingBeside(t *testing.T) {
	t.Parallel()

	const ref = "go://x#F"
	would := []Finding{
		declaration(vocab.UnusedExported, ref, 3),
		declaration(vocab.UnreachableExport, ref, 3),
		declaration(vocab.TestOnlyUse, ref, 3),
		declaration(vocab.DeprecatedUnused, ref, 3),
		declaration(vocab.WriteOnlySymbol, ref, 3),
	}
	for i := range would {
		would[i].Confidence = vocab.Certain
	}
	would[3].Withheld = WithheldBySeverity
	would[4].Confidence = vocab.Possible
	decl := would[0].Decl
	records := []Record{
		claiming(record(vocab.UnusedUnexported, ref, decl, Inline, 2), would[0]),
		claiming(record(vocab.UnusedExported, ref, decl, Inline, 2), would[0]),
		record(vocab.UnreachableExport, ref, decl, Ignore, 1),
		record(vocab.TestOnlyUse, ref, decl, Baseline, 1),
		record(vocab.DeprecatedUnused, ref, decl, Baseline, 2),
	}
	ledger := Decide(records, would, &noDials)
	if want := []Verdict{stale, effective, effective, effective, dormant}; !slices.Equal(ledger.Verdicts, want) {
		t.Fatalf("Decide = %v, want %v", ledger.Verdicts, want)
	}
	sites := staleSites(StaleRecords(records, ledger))
	want := "correct the inline directive for PT1002 on R, which matches no current finding, and its declaration reports " +
		"PT1001 at certain, withheld by an inline directive; PT1101 at certain, withheld by an ignore entry; " +
		"PT1102 at certain, withheld by a baseline row; PT1104 at certain, withheld by severity allow; and PT1301 at possible"
	if len(sites) != 1 {
		t.Fatalf("StaleSites = %+v, want the PT1002 directive alone", sites)
	}
	if got := StaleMessage(sites[0], "R", would, ledger); got != want {
		t.Errorf("StaleMessage(a site beside findings other records match) = %q, want %q", got, want)
	}
}

// Each mechanism is named as a message names one suppression of it.
func TestMechanismWritten(t *testing.T) {
	t.Parallel()

	for m, want := range map[Mechanism]string{Inline: "inline directive", Ignore: "ignore entry", Baseline: "baseline row"} {
		if got := m.Written(); got != want {
			t.Errorf("%s.Written() = %q, want %q", m, got, want)
		}
	}
}
