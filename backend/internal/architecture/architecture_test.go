// Package architecture enforces the dependency rules between layers, so the structure
// described in the README can't erode unnoticed. It parses import declarations only; it
// has no runtime role.
package architecture

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

const modulePrefix = "food-recipe/internal/"

// allowed lists, per package prefix, the internal packages (by prefix) its non-test
// code may import. Anything not listed is forbidden. Packages not matched by any rule
// (app, testutil, architecture) are unrestricted.
var allowed = map[string][]string{
	"domain":         {},
	"pkg":            {},
	"config":         {},
	"service":        {"domain", "pkg"},
	"infrastructure": {"domain", "pkg"},
	"transport/rest": {"domain", "pkg", "service", "transport/rest"},
}

func TestDependencyRules(t *testing.T) {
	root := ".." // internal/
	var violations []string

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		pkg := filepath.ToSlash(filepath.Dir(path))
		pkg = strings.TrimPrefix(pkg, "../")

		rule, restricted := ruleFor(pkg)
		if !restricted {
			return nil
		}
		f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, imp := range f.Imports {
			p := strings.Trim(imp.Path.Value, `"`)
			dep, internal := strings.CutPrefix(p, modulePrefix)
			if !internal {
				continue
			}
			if !permitted(dep, rule, pkg) {
				violations = append(violations, pkg+" must not import internal/"+dep+" ("+filepath.Base(path)+")")
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(violations)
	for _, v := range violations {
		t.Error(v)
	}
}

func ruleFor(pkg string) ([]string, bool) {
	for prefix, rule := range allowed {
		if pkg == prefix || strings.HasPrefix(pkg, prefix+"/") {
			return rule, true
		}
	}
	return nil, false
}

func permitted(dep string, rule []string, self string) bool {
	if dep == self {
		return true
	}
	for _, ok := range rule {
		if dep == ok || strings.HasPrefix(dep, ok+"/") {
			return true
		}
	}
	return false
}
