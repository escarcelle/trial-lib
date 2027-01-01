package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
)

// fixtureDecl is one upstream parser test file whose test cases join
// upstream's corpus; TestFixtureAssertions reads their asserted
// labels.
type fixtureDecl struct {
	ID       string `json:"id"`
	Upstream string `json:"upstream"`
	Path     string `json:"path"`
}

// fixtureFile is one fixture as testdata/golden/fixtures.json holds it.
type fixtureFile struct {
	Upstream string
	Path     string
	Methods  []fixtureMethod
}

// fixtureMethod is one test method with test case rows: its TestCase
// attributes' in order, then its TestCaseSource arrays'. Body is the
// identifiers its body names, from which the reader tells what it asserts;
// each case is its arguments as JSON: a string, null, or {"code": text}.
type fixtureMethod struct {
	Name  string
	Body  []string
	Cases [][]json.RawMessage
}

func (g *generator) fixture(ctx context.Context, f *fixtureDecl) {
	repo, commit := g.ref(f.Upstream)
	src, err := g.up.file(ctx, repo, commit, f.Path)
	if err != nil {
		g.refuse(&refusal{id: f.ID, reason: err.Error()})
		return
	}
	methods, err := extractFixture(src)
	if err == nil && len(methods) == 0 {
		err = errors.New("no test case method: renamed or removed")
	}
	if err != nil {
		g.refuse(&refusal{id: f.ID, reason: fmt.Sprintf("%s: %v", f.Path, err)})
		return
	}
	g.fixtures[f.ID] = fixtureFile{Upstream: f.Upstream, Path: f.Path, Methods: methods}
}

func fixturesJSON(files map[string]fixtureFile) ([]byte, error) {
	var b bytes.Buffer
	b.WriteString("{")
	for i, id := range slices.Sorted(maps.Keys(files)) {
		if i > 0 {
			b.WriteString(",")
		}
		if err := writeFixture(&b, id, files[id]); err != nil {
			return nil, err
		}
	}
	b.WriteString("\n}\n")
	if !json.Valid(b.Bytes()) {
		return nil, errors.New("fixtures.json: invalid JSON")
	}
	return b.Bytes(), nil
}

func writeFixture(b *bytes.Buffer, id string, f fixtureFile) error {
	head, err := compactJSON(map[string]string{"upstream": f.Upstream, "path": f.Path})
	if err != nil {
		return err
	}
	fmt.Fprintf(b, "\n  %q: {%s, \"methods\": [", id, head[1:len(head)-1])
	for j := range f.Methods {
		if j > 0 {
			b.WriteString(",")
		}
		if err := writeMethod(b, &f.Methods[j]); err != nil {
			return err
		}
	}
	b.WriteString("\n  ]}")
	return nil
}

func writeMethod(b *bytes.Buffer, m *fixtureMethod) error {
	name, err := compactJSON(m.Name)
	if err != nil {
		return err
	}
	body, err := compactJSON(m.Body)
	if err != nil {
		return err
	}
	fmt.Fprintf(b, "\n    {\"name\": %s, \"body\": %s, \"cases\": [", name, body)
	for k, c := range m.Cases {
		row, err := compactJSON(c)
		if err != nil {
			return err
		}
		if k > 0 {
			b.WriteString(",")
		}
		b.WriteString("\n      ")
		b.Write(row)
	}
	b.WriteString("\n    ]}")
	return nil
}

// compactJSON is json.Marshal without HTML escaping, as indentJSON writes.
func compactJSON(v any) ([]byte, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	err := enc.Encode(v)
	return bytes.TrimSuffix(b.Bytes(), []byte("\n")), err
}
