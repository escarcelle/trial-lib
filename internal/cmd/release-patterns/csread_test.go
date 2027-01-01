package main

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
)

func extract(src, symbol, kind string) (csSymbol, error) {
	return extractSymbol([]byte("class P\n{\n"+src+"\n}\n"), &symbolDecl{Symbol: symbol, Kind: kind})
}

func TestExtractSymbol(t *testing.T) {
	for _, c := range []struct {
		name, kind, src string
		want            csSymbol
	}{
		{"a verbatim pattern", kindRegex, `static readonly Regex X = new Regex(@"a""b\d", RegexOptions.IgnoreCase | RegexOptions.Compiled);`, csSymbol{pattern: `a"b\d`, options: []string{"IgnoreCase", "Compiled"}}},
		{"a pattern with escapes", kindRegex, `static readonly Regex X = new("a\\d\"\u00EB\t");`, csSymbol{pattern: "a\\d\"\u00EB\t"}},
		{"a pattern over lines", kindRegex, "static readonly Regex X = new Regex(@\"a\n  b\",\n      RegexOptions.IgnorePatternWhitespace);", csSymbol{pattern: "a\n  b", options: []string{"IgnorePatternWhitespace"}}},
		{"a comment beside it", kindRegex, "// static Regex X = new Regex(\"old\");\n/* X = 1 */ static Regex X = new Regex(\"http://a\"); // X = \"b\"", csSymbol{pattern: "http://a"}},
		{"another name that ends in it", kindRegex, `static Regex OldX = new Regex("a"); static Regex X = new Regex("b");`, csSymbol{pattern: "b"}},
		{"a use of it", kindRegex, `static Regex X = new Regex("b"); bool M(string s) => X == null || X.IsMatch(s);`, csSymbol{pattern: "b"}},
		{"a cleanup", kindReplace, `static readonly RegexReplace X = new RegexReplace(@"a", "b", RegexOptions.IgnoreCase);`, csSymbol{pattern: "a", replacement: "b", options: []string{"IgnoreCase"}}},
		{"a cleanup to nothing", kindReplace, `static readonly RegexReplace X = new RegexReplace(@"a", string.Empty);`, csSymbol{pattern: "a"}},
		{"a set", kindList, `static HashSet<string> X = new HashSet<string>(StringComparer.OrdinalIgnoreCase) { ".a", ".b", };`, csSymbol{values: []string{".a", ".b"}}},
		{"a set of no given type", kindList, `static HashSet<string> X = new() { ".a" };`, csSymbol{values: []string{".a"}}},
		{"a dictionary", kindList, `static Dictionary<string, Quality> X = new Dictionary<string, Quality> { { ".a", Quality.Unknown }, { ".b", Quality.SDTV } };`, csSymbol{values: []string{".a", ".b"}}},
		{"an enum", kindEnum, `public enum X { A, B = 5, C }`, csSymbol{members: []enumMember{{"A", 0}, {"B", 5}, {"C", 6}}}},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got, err := extract(c.src, "X", c.kind); err != nil || !reflect.DeepEqual(got, c.want) {
				t.Errorf("read %+v (%v), want %+v", got, err, c.want)
			}
		})
	}
}

// TestExtractSymbolRefuses: a form that is not read stops the import.
func TestExtractSymbolRefuses(t *testing.T) {
	const form = "in a form that is not read"
	for _, c := range []struct{ name, kind, src, want string }{
		{"gone", kindRegex, `static Regex Y = new Regex("a");`, "renamed or removed"},
		{"only in a comment", kindRegex, `// static Regex X = new Regex("a");`, "renamed or removed"},
		{"twice", kindRegex, "static Regex X = new Regex(\"a\");\nstatic Regex X = new Regex(\"b\");", "line 4: declared more than once"},
		{"a property", kindRegex, `static Regex X => new Regex("a");`, form},
		{"a property, and the old form in a string", kindRegex, `static string Y = @"Regex X = new Regex(""a"");"; static Regex X => new Regex("b");`, form},
		{"a field, and another in a class within", kindRegex, `static Regex X => new Regex("b"); class Old { static Regex X = new Regex("a"); }`, "declared more than once"},
		{"a raw string in the file", kindRegex, `static string Y = """a"""; static Regex X = new Regex("a");`, "raw string"},
		{"a function named like a constructor", kindRegex, `static Regex X = newRegex("a");`, form},
		{"a joined pattern", kindRegex, `static Regex X = new Regex("a" + B);`, form},
		{"an interpolated pattern", kindRegex, `static Regex X = new Regex($"a{B}");`, form},
		{"a time limit", kindRegex, `static Regex X = new Regex("a", RegexOptions.None, TimeSpan.FromSeconds(1));`, form},
		{"another type", kindRegex, `static string X = "a";`, form},
		{"options of its own", kindRegex, `static Regex X = new Regex("a", Options);`, form},
		{"an escape that Go reads otherwise", kindRegex, `static Regex X = new Regex("a\x41B");`, "is not read"},
		{"half a character", kindRegex, `static Regex X = new Regex("\uD83D");`, "is not read"},
		{"a cleanup by a function", kindReplace, `static RegexReplace X = new RegexReplace("a", m => "b");`, form},
		{"a set from another", kindList, `static HashSet<string> X = new HashSet<string>(Y) { "a" };`, form},
		{"a set with a name in it", kindList, `static HashSet<string> X = new HashSet<string> { "a", B };`, form},
		{"a set that grows later", kindList, "static HashSet<string> X = new HashSet<string> { \"a\" };\nstatic P() { X.Add(\"b\"); }", "line 4: changed after its declaration"},
		{"a set that takes a list later", kindList, "static HashSet<string> X = new HashSet<string> { \"a\" };\nstatic P() { X.AddRange(Y); }", "line 4: changed after its declaration"},
		{"a dictionary that changes later", kindList, "static Dictionary<string, Q> X = new Dictionary<string, Q> { { \"a\", Q.A } };\nstatic P() { X[\"b\"] = Q.B; }", "line 4: changed after its declaration"},
		{"a file that is not UTF-8", kindRegex, "static Regex X = new Regex(\"\xe9\");", "not UTF-8"},
		{"a set in capitals", kindList, `static HashSet<string> X = new HashSet<string> { ".A" };`, "not lower case"},
		{"an enum by an expression", kindEnum, `enum X { A = 1 << 2 }`, form},
		{"an enum with marks", kindEnum, `enum X { [Obsolete] A }`, form},
		{"an enum twice", kindEnum, `enum X { A } enum X { B }`, "declared more than once"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got, err := extract(c.src, "X", c.kind); err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("read %+v (%v), want a refusal with %q", got, err, c.want)
			}
		})
	}
	if _, err := extract("", "X", kindRegex); !errors.Is(err, errRenamed) {
		t.Errorf("an empty class: %v, want errRenamed", err)
	}
}

const testFileHead = `using NUnit.Framework;

[TestFixture]
public class F
{
    public static object[] Cases =
    {
        new object[] { "SD, TV", Quality.SDTV },
        new object[] { @"a""b",  Quality.DVD }
    };

`

func TestExtractFixture(t *testing.T) {
	src := testFileHead + `    [SetUp]
    public void Setup()
    {
        Mocker.Use("x");
    }

    [TestCase("Movie (2020) [Group]", "Group")]
    // [TestCase("off", "off")]
    [TestCase(@"C:\Movies\Movie ""Cut"".mkv", null)] // a note
    [TestCase("Movie \u00EB", ")]")]
    public void should_parse_group(string title, string expected)
    {
        // Other.Name
        Parser.ParseReleaseGroup(title).Should().Be(expected, "Not.A.Name");
    } // end

    [Test]
    public void no_cases()
    {
        Parser.ParseReleaseGroup("x").Should().BeNull();
    } 

    [Test]
    [TestCaseSource(nameof(Cases))]
    [TestCase("c", 2)]
    public void from_an_array(string name, Quality quality = Quality.DVD)
    {
        if (name == "x")
        {
            Verify(name, quality);
        }
    }

    /*[Test, TestCaseSource("Gone")]
    public void switched_off(string a)
    {
    }*/

    private void Verify(string name, Quality quality)
    {
    }
}
`
	want := []fixtureMethod{
		{Name: "should_parse_group", Body: []string{"Parser.ParseReleaseGroup", "title", ".Should", ".Be", "expected"}, Cases: raw(
			[]string{`"Movie (2020) [Group]"`, `"Group"`}, []string{`"C:\\Movies\\Movie \"Cut\".mkv"`, `null`}, []string{`"Movie ë"`, `")]"`},
		)},
		{Name: "from_an_array", Body: []string{"if", "name", "Verify", "name", "quality"}, Cases: raw(
			[]string{`"c"`, `{"code":"2"}`}, []string{`"SD, TV"`, `{"code":"Quality.SDTV"}`}, []string{`"a\"b"`, `{"code":"Quality.DVD"}`},
		)},
	}
	for _, src := range []string{src, strings.ReplaceAll(src, "\n", "\r\n")} {
		if got, err := extractFixture([]byte(src)); err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("read %s (%v), want %s", got, err, want)
		}
	}
}

func raw(rows ...[]string) [][]json.RawMessage {
	var out [][]json.RawMessage
	for _, r := range rows {
		row := make([]json.RawMessage, len(r))
		for i, v := range r {
			row[i] = json.RawMessage(v)
		}
		out = append(out, row)
	}
	return out
}

// TestExtractFixtureRefuses: a line that marks a case and is not read stops the
// import, so no case is lost in silence.
func TestExtractFixtureRefuses(t *testing.T) {
	const method = "    public void m(string a)\n    {\n        P(a);\n    }\n}\n"
	for _, c := range []struct{ name, src, want string }{
		{"a case over two lines", "    [TestCase(\"a\",\n        \"b\")]\n" + method, "a mark that is not read"},
		{"two marks in one", "    [Test, TestCase(\"a\")]\n" + method, "a mark that is not read"},
		{"a mark that skips the test", "    [TestCase(\"a\")]\n    [Ignore(\"later\")]\n" + method, "a mark that is not read"},
		{"a case with a name", "    [TestCase(\"a\", TestName = \"b\")]\n" + method, "a test case argument is not read"},
		{"a joined string", "    [TestCase(\"a\" + \"b\")]\n" + method, "a test case argument is not read"},
		{"too many arguments", "    [TestCase(\"a\", \"b\")]\n" + method, "has 2 arguments, not 1"},
		{"a name for a string", "    [TestCase(Title)]\n" + method, "a test case argument is no string: Title"},
		{"values beside the parameter", strings.Replace("    [Test]\n"+method, "(string a)", "([Values(\"a\", \"b\")] string a)", 1), "a mark that is not read"},
		{"an array that changes", "    [TestCaseSource(\"Cases\")]\n" + strings.Replace(strings.Replace(method, "(string a)", "(string a, Quality b)", 1), "P(a)", "Cases[0] = a", 1), "the test case source Cases is not read"},
		{"an argument that is written", "    [TestCase(\"a\")]\n" + strings.Replace(method, "P(a)", "P(a = \"b\")", 1), "an assignment inside an argument list"},
		{"a file that is not UTF-8", "    [TestCase(\"Transistri\xeb\")]\n" + method, "not UTF-8"},
		{"a file that ends early", "    [TestCase(\"a\")]\n", "the file ends after a test case"},
		{"no method after it", "    [TestCase(\"a\")]\n    public string P { get; set; }\n" + method, "no test method"},
		{"an array of another file", "    [TestCaseSource(\"Other\")]\n" + method, "the test case source Other is not read"},
		{"an array of another class", "    [TestCaseSource(typeof(G), \"Cases\")]\n" + method, "a mark that is not read"},
		{"a method in one line", "    [TestCase(\"a\")]\n    public void m(string a)\n        => P(a);\n}\n", "the block of a test method is not read"},
		{"an interpolated string", "    [TestCase(\"a\")]\n" + strings.Replace(method, "P(a)", "P($\"{a}\")", 1), "a string that is not read"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got, err := extractFixture([]byte(testFileHead + c.src)); err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("read %s (%v), want a refusal with %q", got, err, c.want)
			}
		})
	}
}

// TestUncommentedKeepsPlaces: a comment is blanked where it stands, and a string
// that looks like one stays.
func TestUncommentedKeepsPlaces(t *testing.T) {
	src := "a /* b\nc */ \"// d\" '\"' // \"e\"\r\nf @\"\\\" // g"
	got := uncommented([]byte(src))
	if want := "a     \n     \"// d\" '\"'       \r\nf @\"\\\"     "; got != want {
		t.Errorf("uncommented = %q, want %q", got, want)
	}
}
