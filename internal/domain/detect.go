package domain

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"

	"github.com/daffadon/fndn/internal/pkg"
)

// DetectProject reads a generated project's go.mod and cmd/di/container.go to
// recover its current stack so generate can rewire it.
func DetectProject(path string) (*Project, error) {
	goMod, err := os.ReadFile(filepath.Join(path, "go.mod"))
	if err != nil {
		return nil, err
	}
	module := ""
	for _, line := range strings.Split(string(goMod), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 2 && fields[0] == "module" {
			module = fields[1]
			break
		}
	}
	if module == "" {
		return nil, fmt.Errorf("could not read module name from go.mod")
	}
	containerPath := filepath.Join(path, "cmd", "di", "container.go")
	file, err := parser.ParseFile(token.NewFileSet(), containerPath, nil, 0)
	if err != nil {
		return nil, fmt.Errorf("missing or invalid cmd/di/container.go: generate expects a project created by fndn init: %w", err)
	}
	p := &Project{
		ModuleName:    module,
		Name:          pkg.ProjectName(module),
		Path:          &path,
		Framework:     None,
		Database:      None,
		MQ:            None,
		InMemory:      None,
		ObjectStorage: None,
	}
	ast.Inspect(file, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || len(call.Args) == 0 {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "Provide" {
			return true
		}
		ident, ok := sel.X.(*ast.Ident)
		if !ok || ident.Name != "container" {
			return true
		}
		arg, ok := call.Args[0].(*ast.SelectorExpr)
		if !ok {
			return true
		}
		pkgIdent, ok := arg.X.(*ast.Ident)
		if !ok {
			return true
		}
		symbol := arg.Sel.Name
		switch pkgIdent.Name {
		case "router":
			if v, ok := frameworkDetectSymbols[symbol]; ok {
				p.Framework = v
			}
		case "storage":
			if v, ok := databaseDetectSymbols[symbol]; ok {
				p.Database = v
			} else if v, ok := storageDetectSymbols[symbol]; ok {
				p.ObjectStorage = v
			}
		case "mq":
			if v, ok := mqDetectSymbols[symbol]; ok {
				p.MQ = v
			}
		case "cache":
			if v, ok := cacheDetectSymbols[symbol]; ok {
				p.InMemory = v
			}
		}
		return true
	})
	return p, nil
}
