package app

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const root = "../.."

func TestDomainLayout(t *testing.T) {
	required := []string{"AGENTS.md", "internal/domains/core/AGENTS.md"}
	domains, err := os.ReadDir(filepath.Join(root, "internal/domains"))
	if err != nil {
		t.Fatal(err)
	}
	for _, domain := range domains {
		if !domain.IsDir() || domain.Name() == "core" || strings.HasPrefix(domain.Name(), ".") {
			continue
		}
		for _, name := range []string{"AGENTS.md", "controller.go", "service.go"} {
			required = append(required, filepath.Join("internal/domains", domain.Name(), name))
		}
	}
	for _, name := range required {
		if info, err := os.Stat(filepath.Join(root, name)); err != nil || info.IsDir() {
			t.Errorf("missing architecture file %s", name)
		}
	}
}

func TestDomainImportBoundaries(t *testing.T) {
	domainsRoot := filepath.Join(root, "internal/domains")
	moduleFile, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	moduleLine, _, _ := strings.Cut(string(moduleFile), "\n")
	module, ok := strings.CutPrefix(strings.TrimSpace(moduleLine), "module ")
	if !ok {
		t.Fatal("expected module directive at start of go.mod")
	}
	prefix := module + "/internal/"
	fileSet := token.NewFileSet()
	err = filepath.WalkDir(domainsRoot, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || filepath.Ext(path) != ".go" || strings.HasSuffix(path, "_test.go") {
			return err
		}
		relative, err := filepath.Rel(domainsRoot, path)
		if err != nil {
			return err
		}
		domain, _, _ := strings.Cut(relative, string(filepath.Separator))
		file, err := parser.ParseFile(fileSet, path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, imported := range file.Imports {
			target, err := strconv.Unquote(imported.Path.Value)
			if err != nil {
				return err
			}
			if suffix, ok := strings.CutPrefix(target, prefix); ok {
				importedDomain, _, _ := strings.Cut(strings.TrimPrefix(suffix, "domains/"), "/")
				if !strings.HasPrefix(suffix, "domains/") || (importedDomain != domain && importedDomain != "core") {
					t.Errorf("%s: forbidden domain dependency %s", fileSet.Position(imported.Pos()), target)
				}
			}
			nonHTTP := domain == "core" || entry.Name() != "controller.go"
			if nonHTTP && (target == "net/http" || strings.HasPrefix(target, "net/http/")) {
				t.Errorf("%s: HTTP import outside a controller", fileSet.Position(imported.Pos()))
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
