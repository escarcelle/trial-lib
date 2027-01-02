package web

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// web lies above core, process, outbound and textfold, and below everything that joins an app together.
// A test may use rapid too.
func TestImportsNothingAbove(t *testing.T) {
	allowed := []string{"go.escarcelle.dev/trial-lib/core/", "go.escarcelle.dev/trial-lib/process/", "go.escarcelle.dev/trial-lib/outbound/", "go.escarcelle.dev/trial-lib/textfold", "go.escarcelle.dev/trial-lib/web/", "golang.org/x/net/", "golang.org/x/sync/"}
	files := 0
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return err
		case d.IsDir() && (d.Name() == "testdata" || d.Name() == "node_modules"):
			return filepath.SkipDir
		case d.IsDir() || filepath.Ext(path) != ".go":
			return nil
		}
		files++
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, imp := range file.Imports {
			name, err := strconv.Unquote(imp.Path.Value)
			if err != nil {
				return err
			}
			first, _, _ := strings.Cut(name, "/")
			ok := !strings.Contains(first, ".") || name == "pgregory.net/rapid" && strings.HasSuffix(path, "_test.go")
			if !ok && !slices.ContainsFunc(allowed, func(a string) bool { return name == a || strings.HasPrefix(name, a) }) {
				t.Errorf("%s imports %s", path, name)
			}
		}
		return nil
	})
	if err != nil || files < 100 {
		t.Errorf("%d files read, error %v", files, err)
	}
}
