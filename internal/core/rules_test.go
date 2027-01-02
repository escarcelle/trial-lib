package core

import (
	"testing"

	"go.escarcelle.dev/potence/internal/graph"
)

// rootOf reports whether the published finding of code on ref is a root of
// its component.
func rootOf(t *testing.T, r *Result, code, ref string) bool {
	t.Helper()
	for _, f := range r.Findings() {
		if f.Code == code && f.Ref.Value == ref && f.Published {
			return f.Root
		}
	}
	t.Fatalf("no published %s on %s", code, ref)
	return false
}

// A published export another production declaration names, dead or live,
// stays out of the findings: a dead chain into it is reported one link at a
// time.
func TestAPublishedExportAReferenceNamesIsHeld(t *testing.T) {
	t.Parallel()
	a := newTF("go", "example.com/m/a", "linux-amd64")
	caller := a.node(pkgA + "#Caller")
	api := a.node(pkgA + "#API")
	a.library(caller)
	a.library(api)
	a.edge(caller, api)
	a.cand(caller, "PT1001")
	a.cand(api, "PT1001")
	r := solve(t, a)
	if p, _ := published(t, r, "PT1001", pkgA+"#API"); p {
		t.Error("a published export a reference names is reported")
	}
	if p, _ := published(t, r, "PT1001", pkgA+"#Caller"); !p {
		t.Error("the published export nothing names is not reported")
	}
}

// An edges-file side no declaration carries is proven absent only where its package was
// read whole.
func TestASideInAPackageWithAnUnreadEntryIsNotAbsent(t *testing.T) {
	t.Parallel()
	for name, unread := range map[string]bool{"read whole": false, "one entry unread": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a := newTF("go", "example.com/m/a", "linux-amd64")
			a.node(pkgA + "#handler")
			b := newTF("go", "example.com/m/b", "linux-amd64")
			b.node(pkgB + "#other")
			if unread {
				b.unread = []graph.Unread{{Scope: graph.ScopePackage, Paths: []graph.Name{b.n("b/_x/x.go")}, Class: b.n("unlisted")}}
			}
			c := New()
			send(t, c, a, b)
			c.EdgesEntry("route", pkgA+"#handler", pkgB+"#missing")
			r, err := c.Solve()
			if err != nil {
				t.Fatal(err)
			}
			if got := len(r.StaleEdges()) == 1; got == unread {
				t.Errorf("the edge is reported as out of date: %v, want %v", got, !unread)
			}
			if !liveRef(r, pkgA+"#handler") {
				t.Error("the other side of the edge is dead, want it held")
			}
		})
	}
}

// A published test of dead code withholds its node's dead-code candidate:
// the test of dead code stands for it.
func TestATestOfDeadCodeWithholdsItsDeadCodeFinding(t *testing.T) {
	t.Parallel()
	a := newTF("go", "example.com/m/a", "linux-amd64")
	test := a.node(pkgA+"#TestOld", inTest)
	old := a.node(pkgA + "#Old")
	a.edge(test, old)
	a.cand(test, "PT1002")
	a.cand(test, "PT1103", "target", pkgA+"#Old")
	a.cand(old, "PT1001")
	r := solve(t, a)
	if p, _ := published(t, r, "PT1103", pkgA+"#TestOld"); !p {
		t.Fatal("the test of dead code is not reported")
	}
	if p, _ := published(t, r, "PT1002", pkgA+"#TestOld"); p {
		t.Error("the test of dead code is also reported as unused")
	}
}

// A test whose target a question holds waits on the answer: neither its
// test of dead code nor its dead-code candidate is reported.
func TestATestOfAQuestionHeldTargetIsWithheld(t *testing.T) {
	t.Parallel()
	a := newTF("go", "example.com/m/a", "linux-amd64")
	test := a.node(pkgA+"#TestOld", inTest)
	old := a.node(pkgA + "#Old")
	a.edge(test, old)
	a.question(old)
	a.cand(test, "PT1002")
	a.cand(test, "PT1103", "target", pkgA+"#Old")
	r := solve(t, a)
	for _, code := range []string{"PT1103", "PT1002"} {
		if p, m := published(t, r, code, pkgA+"#TestOld"); p || m {
			t.Errorf("%s of a test whose target a question holds is reported", code)
		}
	}
}

// A part of test code is reported while a test reaches its declaration and
// the declaration is no test of dead code; a part of production code is
// reported whatever its declaration's fate.
func TestATestCodePartNeedsItsDeclarationLive(t *testing.T) {
	t.Parallel()
	a := newTF("js", "a.ts", "default")
	old := a.node("js://a.ts#old")
	unreached := a.node("js://a.ts#unreached", inTest)
	reached := a.node("js://a.ts#reached", inTest)
	stale := a.node("js://a.ts#stale", inTest)
	a.root(reached, graph.TierCaller, graph.FactTest)
	a.root(stale, graph.TierCaller, graph.FactTest)
	a.edge(stale, old)
	part := func(n uint32, ref string) {
		i := a.cand(n, "PT1401", "ref", ref)
		a.cands[i].Subject.Part = &graph.Span{Path: a.n("a.ts"), Start: 1, End: 2, Line: n + 1, EndLine: n + 1, Column: 2}
	}
	part(old, "js://a.ts#old(x)")
	part(unreached, "js://a.ts#unreached(x)")
	part(reached, "js://a.ts#reached(x)")
	a.cand(stale, "PT1103", "target", "js://a.ts#old")
	part(stale, "js://a.ts#stale(x)")
	r := solve(t, a)
	want := map[string]bool{"js://a.ts#old": true, "js://a.ts#unreached": false, "js://a.ts#reached": true, "js://a.ts#stale": false}
	for _, f := range r.Findings() {
		if f.Code != "PT1401" {
			continue
		}
		if f.Published != want[f.Ref.Value] || f.Marked != want[f.Ref.Value] {
			t.Errorf("PT1401 on %s published %t, marked %t, want %t", f.Ref.Value, f.Published, f.Marked, want[f.Ref.Value])
		}
	}
}

// A test sharing a test-support declaration with a test of live code is no
// test of dead code.
func TestSharedSupportCountsAsALiveTarget(t *testing.T) {
	t.Parallel()
	a := newTF("go", "example.com/m/a", "linux-amd64")
	live := a.node(pkgA + "#Live")
	dead := a.node(pkgA + "#Dead")
	helper := a.node(pkgA+"#helper", inTest)
	testLive := a.node(pkgA+"#TestLive", inTest)
	testDead := a.node(pkgA+"#TestDead", inTest)
	a.root(live, graph.TierCaller, graph.FactReached)
	for _, test := range []uint32{testLive, testDead} {
		a.root(test, graph.TierCaller, graph.FactTest)
		a.edge(test, helper)
	}
	a.edge(testLive, live)
	a.edge(testDead, dead)
	a.cand(testLive, "PT1103", "target", pkgA+"#Live", "support", pkgA+"#helper")
	a.cand(testDead, "PT1103", "target", pkgA+"#Dead", "support", pkgA+"#helper")
	r := solve(t, a)
	if p, _ := published(t, r, "PT1103", pkgA+"#TestDead"); p {
		t.Error("a test sharing support with a live test is reported as a test of dead code")
	}
}

// A test naming test-support code a configured root holds tests live code:
// the root takes that code out of test-support code.
func TestRootedSupportCountsAsALiveTarget(t *testing.T) {
	t.Parallel()
	a := newTF("go", "example.com/m/a", "linux-amd64")
	dead := a.node(pkgA + "#Dead")
	helper := a.node(pkgA+"#helper", inTest)
	test := a.node(pkgA+"#TestDead", inTest)
	a.root(test, graph.TierCaller, graph.FactTest)
	a.edge(test, helper)
	a.edge(test, dead)
	a.cand(test, "PT1103", "target", pkgA+"#Dead", "support", pkgA+"#helper")
	if p, _ := published(t, solve(t, a), "PT1103", pkgA+"#TestDead"); !p {
		t.Fatal("a test of dead code naming unrooted support is not reported")
	}
	rooted := solveWith(t, func(c *Core) { c.UserRoot(pkgA+"#helper", "PT9004") }, a)
	if p, _ := published(t, rooted, "PT1103", pkgA+"#TestDead"); p {
		t.Error("a test naming support a configured root holds is reported as a test of dead code")
	}
}

// A module node no finding is about joins its declarations' component only
// while neither it nor any of them holds a fact.
func TestALiveModuleIsNoDeletionOwner(t *testing.T) {
	t.Parallel()
	for _, moduleLive := range []bool{true, false} {
		a := newTF("js", "a.ts", "default")
		module := a.node("js://a.ts#", func(n *graph.Node) { n.Reportable = false })
		used := a.node("js://a.ts#used", func(n *graph.Node) { n.Owner = &module })
		spare := a.node("js://a.ts#spare", func(n *graph.Node) { n.Owner = &module })
		if moduleLive {
			a.root(used, graph.TierCaller, graph.FactReached)
		}
		a.cand(used, "PT1001")
		a.cand(spare, "PT1001")
		r := solve(t, a)
		if got := rootOf(t, r, "PT1001", "js://a.ts#spare"); got != moduleLive {
			t.Errorf("module with a live member %v: spare is a root %v", moduleLive, got)
		}
	}
}

// A question holding a written declaration withholds PT1301: its answer
// could be the read.
func TestAQuestionWithholdsWriteOnly(t *testing.T) {
	t.Parallel()
	for _, asked := range []bool{true, false} {
		a := newTF("go", "example.com/m/a", "linux-amd64")
		main := a.node(pkgA + "#main")
		v := a.node(pkgA + "#v")
		a.root(main, graph.TierCaller, graph.FactReached)
		a.edge(main, v, use(graph.UseWrite))
		if asked {
			a.question(v)
		}
		a.cand(v, "PT1301")
		r := solve(t, a)
		if p, _ := published(t, r, "PT1301", pkgA+"#v"); p == asked {
			t.Errorf("question %v: PT1301 published %v", asked, p)
		}
	}
}

// A read only an asked declaration makes decides PT1301, and a write only it makes is no
// write, so neither is reported, and a record of either is dormant.
func TestAnAskedReaderDecidesWriteOnly(t *testing.T) {
	t.Parallel()
	for _, u := range []graph.Use{graph.UseRead, graph.UseWrite} {
		a := newTF("go", "example.com/m/a", "linux-amd64")
		main := a.node(pkgA + "#main")
		asked := a.node(pkgA + "#asked")
		v := a.node(pkgA + "#v")
		a.root(main, graph.TierCaller, graph.FactReached)
		if u == graph.UseRead {
			a.edge(main, v, use(graph.UseWrite))
		}
		a.edge(asked, v, use(u))
		a.question(asked)
		a.cand(v, "PT1301")
		r := solve(t, a)
		if p, _ := published(t, r, "PT1301", pkgA+"#v"); p {
			t.Errorf("a %s by an asked declaration: PT1301 published", u)
		}
		if !r.Held("PT1301", pkgA+"#v") {
			t.Errorf("a %s by an asked declaration: a record of PT1301 is not dormant", u)
		}
	}
}

// Under reference counting too, what only an answer could keep live is no subject: a
// write by an asked declaration leaves the variable dead where the answer is no.
func TestAnAskedWriterKeepsNoWriteOnlySubject(t *testing.T) {
	t.Parallel()
	for _, rooted := range []bool{false, true} {
		a := newTF("go", "example.com/m/a", "linux-amd64")
		writer := a.node(pkgA + "#writer")
		v := a.node(pkgA + "#v")
		a.edge(writer, v, use(graph.UseWrite))
		a.question(writer)
		if rooted {
			a.root(writer, graph.TierCaller, graph.FactReached)
		}
		i := a.cand(v, "PT1301")
		for j := range a.cands[i].Condition {
			a.cands[i].Condition[j].References = true
		}
		if p, _ := published(t, solve(t, a), "PT1301", pkgA+"#v"); p != rooted {
			t.Errorf("writer called %t: PT1301 published %t", rooted, p)
		}
	}
}

// A narrowing finding needs a use of production code: what a test reads whole may turn
// out to be used by tests alone.
func TestNoOutsideUseNeedsAProductionFact(t *testing.T) {
	t.Parallel()
	a := newTF("js", "a.ts", "default")
	exported := a.node("js://a.ts#exported")
	a.cand(exported, "PT1501")
	whole := a.node("js://a.ts#whole")
	a.root(whole, graph.TierCaller, graph.FactReached)
	a.edge(whole, exported, when(graph.FactReached), gives(graph.FactTestWhole))
	for name, gave := range map[string]graph.Fact{"tests": graph.FactTest, "code": graph.FactReached} {
		asked := a.node("js://a.ts#" + name)
		a.question(asked)
		a.edge(asked, exported, when(graph.FactReached), gives(gave))
	}
	if p, _ := published(t, solve(t, a), "PT1501", "js://a.ts#exported"); p {
		t.Error("an export one answer makes test code's alone is reported")
	}
}

// A record is dormant where answers could make its finding, even where every answer
// together does not.
func TestARecordIsDormantWhereAnswersCouldMakeItsFinding(t *testing.T) {
	t.Parallel()
	a := newTF("go", "example.com/m/a", "linux-amd64")
	v := a.node(pkgA + "#v")
	a.cand(v, "PT1102")
	byTest := a.node(pkgA+"#TestV", inTest)
	byCode := a.node(pkgA + "#code")
	a.question(byTest)
	a.question(byCode)
	a.edge(byTest, v, when(graph.FactReached), gives(graph.FactTest))
	a.edge(byCode, v)
	r := solve(t, a)
	if p, _ := published(t, r, "PT1102", pkgA+"#v"); p || !r.Held("PT1102", pkgA+"#v") {
		t.Errorf("published %t, dormant %t, want no finding and a dormant record", p, r.Held("PT1102", pkgA+"#v"))
	}
}

// A record about a test is dormant while an answer could bring what the test calls to life.
func TestARecordOfATestWaitsForItsTarget(t *testing.T) {
	t.Parallel()
	a := newTF("go", "example.com/m/a", "linux-amd64")
	old := a.node(pkgA + "#Old")
	test := a.node(pkgA+"#TestOld", inTest)
	a.root(test, graph.TierCaller, graph.FactTest)
	a.edge(test, old, when(graph.FactTest), gives(graph.FactTest))
	a.cand(test, "PT1103", "target", pkgA+"#Old")
	a.question(old)
	r := solve(t, a)
	if p, _ := published(t, r, "PT1103", pkgA+"#TestOld"); p || !r.Held("PT1103", pkgA+"#TestOld") {
		t.Errorf("published %t, dormant %t, want no finding and a dormant record", p, r.Held("PT1103", pkgA+"#TestOld"))
	}
}

// What a front end decided inside test code stands whether or not an answer reaches it.
func TestAPartOfAskedTestCodeIsReported(t *testing.T) {
	t.Parallel()
	for _, asked := range []bool{false, true} {
		a := newTF("js", "a.ts", "default")
		helper := a.node("js://a.ts#helper", inTest)
		i := a.cand(helper, "PT1401", "ref", "js://a.ts#helper.given")
		a.cands[i].Subject.Part = &graph.Span{Path: a.n("a.ts"), Start: 1, End: 2, Line: 1, EndLine: 1, Column: 2}
		if asked {
			a.question(helper)
		}
		if p, _ := published(t, solve(t, a), "PT1401", "js://a.ts#helper"); p != asked {
			t.Errorf("asked %t: PT1401 published %t", asked, p)
		}
	}
}

// PT1301 counts a call through a variable as a read, and needs a subject
// production code holds.
func TestWriteOnlyReadsEveryUseButAWrite(t *testing.T) {
	t.Parallel()
	for _, u := range []graph.Use{graph.UseCall, graph.UseWrite} {
		a := newTF("go", "example.com/m/a", "linux-amd64")
		main := a.node(pkgA + "#main")
		v := a.node(pkgA + "#v")
		a.root(main, graph.TierCaller, graph.FactReached)
		a.edge(main, v, use(graph.UseWrite))
		if u != graph.UseWrite {
			a.edge(main, v, use(u))
		}
		a.cand(v, "PT1301")
		r := solve(t, a)
		if p, _ := published(t, r, "PT1301", pkgA+"#v"); p != (u == graph.UseWrite) {
			t.Errorf("use %s besides a write: PT1301 published %v", u, p)
		}
	}
}

// An outside caller of a published API uses what it calls: an edge of the
// API's node that waits on used fires, one waiting on another fact does not.
func TestAPublishedAPIUsesWhatItReferences(t *testing.T) {
	t.Parallel()
	for _, gate := range []graph.Fact{graph.FactUsed, graph.FactWhole} {
		a := newTF("js", "src/main.ts", "tsconfig.json")
		api := a.node(pkgA + "#api")
		target := a.node(pkgA + "#target")
		a.library(api)
		a.edge(api, target, when(gate), gives(graph.FactReached))
		a.cand(target, "PT1001")
		r := solve(t, a)
		if p, _ := published(t, r, "PT1001", pkgA+"#target"); p != (gate == graph.FactWhole) {
			t.Errorf("an edge waiting on %s: PT1001 of its target published %v", gate, p)
		}
	}
}
