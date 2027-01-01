package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// This file reads the few forms of C# that the manifest imports, by search
// patterns. It knows no other C#: a declaration that is not found once, or in
// none of these forms, is refused, and so is every line that marks a test case
// and gives no row. A changed form upstream stops the import, never a rule or a
// row in silence.

// csSymbol is one C# declaration's imported content.
type csSymbol struct {
	pattern     string
	options     []string
	replacement string
	values      []string
	members     []enumMember
}

type enumMember struct {
	name  string
	value int
}

// The manifest's symbol kinds.
const (
	kindRegex   = "regex"
	kindReplace = "replace"
	kindList    = "list"
	kindEnum    = "enum"
)

const (
	csString  = `(?:@"(?:[^"]|"")*"|"(?:[^"\\\n]|\\.)*")`
	csOptions = `(?:,\s*(RegexOptions\.\w+(?:\s*\|\s*RegexOptions\.\w+)*)\s*)?`
	csSet     = `(?:HashSet<string>|Dictionary<string,\s*\w+>)`
	csEntry   = `(?:` + csString + `|\{\s*` + csString + `\s*,\s*[\w.]+\s*\})`
)

// declForms is each kind's one form of a declaration, %s its name.
var declForms = map[string]string{
	kindRegex:   `\bRegex\s+%s\s*=\s*new(?:\s+Regex)?\s*\(\s*(` + csString + `)\s*` + csOptions + `\)\s*;`,
	kindReplace: `\bRegexReplace\s+%s\s*=\s*new(?:\s+RegexReplace)?\s*\(\s*(` + csString + `)\s*,\s*(` + csString + `|string\.Empty)\s*` + csOptions + `\)\s*;`,
	kindList: `\b` + csSet + `\s+%s\s*=\s*new(?:\s+` + csSet + `)?\s*(?:\(\s*(?:StringComparer\.Ordinal(?:IgnoreCase)?)?\s*\)\s*)?` +
		`\{(\s*(?:` + csEntry + `\s*,\s*)*(?:` + csEntry + `\s*)?)\}\s*;`,
	kindEnum: `\benum\s+%s\s*\{(\s*(?:\w+\s*(?:=\s*\d+\s*)?,\s*)*(?:\w+\s*(?:=\s*\d+\s*)?)?)\}\s*;?`,
}

var (
	// literalOrComment takes a literal first, so "http://" in one is no comment.
	literalOrComment = regexp.MustCompile(csString + `|'(?:[^'\\\n]|\\.)*'|//[^\r\n]*|/\*(?s:.*?)\*/`)
	stringLiteral    = regexp.MustCompile(csString)
	// plainString holds only the escapes that mean the same in C# and Go.
	plainString = regexp.MustCompile(`^"(?:[^"\\]|\\(?:[\\"nrt]|u[0-9A-Fa-f]{4}))*"$`)
	optionName  = regexp.MustCompile(`RegexOptions\.(\w+)`)
	enumEntry   = regexp.MustCompile(`(\w+)\s*(?:=\s*(\d+))?`)
	listEntry   = regexp.MustCompile(`\{\s*(` + csString + `)[^}]*\}|(` + csString + `)`)
)

var (
	errRenamed = errors.New("renamed or removed")
	errNotUTF8 = errors.New("the file is not UTF-8")
)

// uncommented is src with spaces over its comments, so each other byte keeps its
// place and its line. A file with a raw string (three quotes) keeps them, since
// literalOrComment does not know where one ends.
func uncommented(src []byte) string {
	code := string(src)
	if strings.Contains(code, rawString) {
		return code
	}
	b := []byte(code)
	for _, m := range literalOrComment.FindAllStringIndex(code, -1) {
		if code[m[0]] == '/' {
			blankSpan(b, m)
		}
	}
	return string(b)
}

const rawString = `"""`

// bare is code, a text without comments, with spaces over its literals too.
func bare(code string) string {
	b := []byte(code)
	for _, m := range literalOrComment.FindAllStringIndex(code, -1) {
		blankSpan(b, m)
	}
	return string(b)
}

// blankSpan writes spaces over b[span[0]:span[1]] and keeps its line ends.
func blankSpan(b []byte, span []int) {
	for i := span[0]; i < span[1]; i++ {
		if b[i] != '\n' && b[i] != '\r' {
			b[i] = ' '
		}
	}
}

// lineOf is the line of code that holds byte at, for an error.
func lineOf(code string, at int) int { return strings.Count(code[:at], "\n") + 1 }

// literal is a C# string literal's value.
func literal(s string) (string, error) {
	if body, ok := strings.CutPrefix(s, `@"`); ok {
		return strings.ReplaceAll(strings.TrimSuffix(body, `"`), `""`, `"`), nil
	}
	v, err := strconv.Unquote(s)
	if err != nil || !plainString.MatchString(s) {
		return "", fmt.Errorf("the string %s is not read", s)
	}
	return v, nil
}

// extractSymbol reads s's declaration from a C# file.
func extractSymbol(src []byte, s *symbolDecl) (csSymbol, error) {
	if !utf8.Valid(src) {
		return csSymbol{}, errNotUTF8
	}
	sym, _, err := readDecl(uncommented(src), s)
	return sym, err
}

// readDecl reads s's one declaration in code, a file without its comments, and
// where in it that stands.
func readDecl(code string, s *symbolDecl) (sym csSymbol, span []int, err error) {
	if strings.Contains(code, rawString) {
		return csSymbol{}, nil, errors.New("a file with a raw string is not read")
	}
	name := regexp.QuoteMeta(s.Symbol)
	declared := regexp.MustCompile(`\b` + name + `\s*=[^=]`)
	if s.Kind == kindEnum {
		declared = regexp.MustCompile(`\benum\s+` + name + `\b`)
	}
	text := bare(code)
	switch found := declared.FindAllStringIndex(text, -1); {
	case len(found) == 0:
		return csSymbol{}, nil, errRenamed
	case len(found) > 1:
		return csSymbol{}, nil, fmt.Errorf("line %d: declared more than once", lineOf(code, found[1][0]))
	default:
		span = found[0]
	}
	m := regexp.MustCompile(fmt.Sprintf(declForms[s.Kind], name)).FindStringSubmatchIndex(code)
	if len(m) < 2 || m[0] > span[0] || m[1] < span[1] {
		return csSymbol{}, nil, fmt.Errorf("line %d: a %s in a form that is not read", lineOf(code, span[0]), s.Kind)
	}
	if at := regexp.MustCompile(`\b` + name + `\s*(?:\.\s*(?:Add|AddRange|TryAdd|Remove|Clear|UnionWith|ExceptWith|IntersectWith)\b|\[[^\]]*\]\s*=[^=])`).FindStringIndex(text); at != nil {
		return csSymbol{}, nil, fmt.Errorf("line %d: changed after its declaration", lineOf(code, at[0]))
	}
	part := func(i int) string {
		if m[2*i] < 0 {
			return ""
		}
		return code[m[2*i]:m[2*i+1]]
	}
	switch s.Kind {
	case kindList:
		sym.values, err = listValues(part(1))
	case kindEnum:
		sym.members, err = enumMembers(part(1))
	default:
		sym, err = regexSymbol(s.Kind, part)
	}
	if err != nil {
		return csSymbol{}, nil, fmt.Errorf("line %d: %w", lineOf(code, m[0]), err)
	}
	return sym, m[:2], nil
}

func regexSymbol(kind string, part func(int) string) (sym csSymbol, err error) {
	options := 2
	if kind == kindReplace {
		options = 3
		if r := part(2); r != "string.Empty" {
			if sym.replacement, err = literal(r); err != nil {
				return csSymbol{}, err
			}
		}
	}
	for _, o := range optionName.FindAllStringSubmatch(part(options), -1) {
		sym.options = append(sym.options, o[1])
	}
	sym.pattern, err = literal(part(1))
	return sym, err
}

// listValues reads a set's strings or a dictionary's keys. The parser looks a
// lowered extension up, so an entry has to be lower case.
func listValues(body string) ([]string, error) {
	var values []string
	for _, e := range listEntry.FindAllStringSubmatch(body, -1) {
		v, err := literal(e[1] + e[2])
		if err != nil {
			return nil, err
		}
		if strings.ToLower(v) != v {
			return nil, fmt.Errorf("the entry %q is not lower case", v)
		}
		values = append(values, v)
	}
	return values, nil
}

func enumMembers(body string) ([]enumMember, error) {
	var members []enumMember
	next := 0
	for _, e := range enumEntry.FindAllStringSubmatch(body, -1) {
		if e[2] != "" {
			n, err := strconv.Atoi(e[2])
			if err != nil {
				return nil, fmt.Errorf("the value of %s is not read", e[1])
			}
			next = n
		}
		members = append(members, enumMember{name: e[1], value: next})
		next++
	}
	return members, nil
}

var (
	caseLine   = regexp.MustCompile(`^\[TestCase\((.*)\)\]$`)
	sourceLine = regexp.MustCompile(`^\[TestCaseSource\((?:nameof\((\w+)\)|"(\w+)")\)\]$`)
	methodLine = regexp.MustCompile(`^public void (\w+)\(([^()]*)\)$`)
	argument   = regexp.MustCompile(`^\s*(` + csString + `|[^\s,"()={}][^,"()={}]*?)\s*(?:,|$)`)
	objectRow  = regexp.MustCompile(`new object\[\]\s*\{((?:[^{}"]|` + csString + `)*)\}\s*,?`)
	assigned   = regexp.MustCompile(`[(,]\s*\w+\s*=[^=>]`)
	codeName   = regexp.MustCompile(`\.?\b[A-Za-z_]\w*(?:\.[A-Za-z_]\w*)*`)
)

// plainMarks are the attributes beside a test case's that change no row.
var plainMarks = []string{"[Test]", "[TestFixture]", "[SetUp]"}

// fixtureReader reads a test file line by line. rows and sources are what the
// marks above the next method hold.
type fixtureReader struct {
	code          string
	lines         []string
	rows, sources []string
	out           []fixtureMethod
}

// extractFixture reads every test method with cases of its own or of an array
// in the file. A case is one line, and its method follows its last mark.
func extractFixture(src []byte) ([]fixtureMethod, error) {
	if !utf8.Valid(src) {
		return nil, errNotUTF8
	}
	code := uncommented(src)
	for _, form := range []string{`$"`, `$@"`, `@$"`, rawString} {
		if strings.Contains(code, form) {
			return nil, errors.New("a fixture file with a string that is not read: " + form)
		}
	}
	f := &fixtureReader{code: code, lines: strings.Split(strings.ReplaceAll(code, "\r\n", "\n"), "\n")}
	for i := range f.lines {
		if err := f.line(i); err != nil {
			return nil, fmt.Errorf("line %d: %w", i+1, err)
		}
	}
	if len(f.rows)+len(f.sources) > 0 {
		return nil, errors.New("the file ends after a test case")
	}
	return f.out, nil
}

func (f *fixtureReader) line(i int) error {
	t := strings.TrimSpace(f.lines[i])
	if m := caseLine.FindStringSubmatch(t); m != nil {
		f.rows = append(f.rows, m[1])
		return nil
	}
	if m := sourceLine.FindStringSubmatch(t); m != nil {
		f.sources = append(f.sources, m[1]+m[2])
		return nil
	}
	switch {
	case t == "" || slices.Contains(plainMarks, t):
		return nil
	case strings.Contains(t, "TestCase") || strings.HasPrefix(t, "[") || strings.HasPrefix(t, "public void ") && strings.Contains(t, "["):
		return errors.New("a mark that is not read: " + t)
	case len(f.rows)+len(f.sources) == 0:
		return nil
	}
	return f.method(i, t)
}

// method reads the test method whose first line is lines[i], with the rows above
// it, then those of its arrays.
func (f *fixtureReader) method(i int, head string) error {
	m := methodLine.FindStringSubmatch(head)
	if m == nil {
		return errors.New("the line after a test case is no test method")
	}
	rows := f.rows
	for _, s := range f.sources {
		more, err := sourceRows(f.code, s)
		if err != nil {
			return err
		}
		rows = append(rows, more...)
	}
	method, err := testMethod(m[1], strings.Split(m[2], ","), rows)
	if err != nil {
		return err
	}
	if method.Body, err = bodyNames(f.lines[i:]); err != nil {
		return err
	}
	f.out, f.rows, f.sources = append(f.out, method), nil, nil
	return nil
}

// sourceRows are the rows of the array name declares. Nothing but a test case
// source may name it: another use could change a row.
func sourceRows(code, name string) ([]string, error) {
	re := regexp.MustCompile(`\bobject\[\]\s+` + name + `\s*=\s*\{(\s*(?:` + objectRow.String() + `\s*)*)\}\s*;`)
	m := re.FindAllStringSubmatch(code, -1)
	uses := regexp.MustCompile(`\b`+name+`\b`).FindAllString(code, -1)
	marks := regexp.MustCompile(`TestCaseSource\((?:nameof\(|")`+name+`\b`).FindAllString(code, -1)
	if len(m) != 1 || len(uses) != len(marks)+1 {
		return nil, fmt.Errorf("the test case source %s is not read", name)
	}
	var rows []string
	for _, r := range objectRow.FindAllStringSubmatch(m[0][1], -1) {
		rows = append(rows, r[1])
	}
	return rows, nil
}

// testMethod is a method of these parameters with rows. A row of another length
// would hold a value that only the compiler or NUnit fills in, and a name for a
// string one that stands elsewhere.
func testMethod(name string, params, rows []string) (fixtureMethod, error) {
	m := fixtureMethod{Name: name, Cases: make([][]json.RawMessage, 0, len(rows))}
	for _, row := range rows {
		var args []json.RawMessage
		for rest := row; strings.TrimSpace(rest) != ""; {
			a := argument.FindStringSubmatch(rest)
			if a == nil {
				return fixtureMethod{}, fmt.Errorf("a test case argument is not read: %s", rest)
			}
			v, err := argumentJSON(a[1])
			if err != nil {
				return fixtureMethod{}, err
			}
			if i := len(args); v[0] == '{' && i < len(params) && strings.HasPrefix(strings.TrimSpace(params[i]), "string ") {
				return fixtureMethod{}, fmt.Errorf("a test case argument is no string: %s", a[1])
			}
			args, rest = append(args, v), rest[len(a[0]):]
		}
		if len(args) != len(params) {
			return fixtureMethod{}, fmt.Errorf("a test case of %s has %d arguments, not %d: %s", name, len(args), len(params), row)
		}
		m.Cases = append(m.Cases, args)
	}
	return m, nil
}

// argumentJSON is a string literal as a JSON string, null as null and any other
// argument as {"code": its text}.
func argumentJSON(a string) (json.RawMessage, error) {
	if a == "null" {
		return json.RawMessage("null"), nil
	}
	if !stringLiteral.MatchString(a) {
		return compactJSON(map[string]string{"code": a})
	}
	v, err := literal(a)
	if err != nil {
		return nil, err
	}
	return compactJSON(v)
}

// bodyNames are the names in the block that follows a method's first line, up to
// the brace under that line's own first letter; a member of a call's result keeps
// its dot.
func bodyNames(lines []string) ([]string, error) {
	indent := lines[0][:len(lines[0])-len(strings.TrimLeft(lines[0], " \t"))]
	is := func(brace string) func(string) bool {
		return func(line string) bool { return strings.TrimRight(line, " \t") == indent+brace }
	}
	end := slices.IndexFunc(lines, is("}"))
	if end < 2 || !is("{")(lines[1]) {
		return nil, errors.New("the block of a test method is not read")
	}
	body := bare(strings.Join(lines[2:end], "\n"))
	if assigned.MatchString(body) {
		return nil, errors.New("an assignment inside an argument list is not read")
	}
	return codeName.FindAllString(body, -1), nil
}
