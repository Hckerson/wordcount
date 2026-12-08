package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
)

const moduleFile = "go.mod"

var (
	directive   = regexp.MustCompile(`^//(go:|nolint|line |extern |export |[a-z0-9]+:[a-z0-9])`)
	skippedDirs = []string{".git", "node_modules", "vendor", "generated"}
)

type finding struct {
	position token.Position
	message  string
}

func main() {
	root := "."
	if len(os.Args) > 1 {
		root = os.Args[1]
	}
	findings, err := lint(root)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	for _, f := range findings {
		fmt.Printf("%s: %s\n", f.position, f.message)
	}
	if len(findings) > 0 {
		os.Exit(1)
	}
}

func lint(root string) ([]finding, error) {
	var findings []finding
	fset := token.NewFileSet()
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if path != root && (slices.Contains(skippedDirs, entry.Name()) || isModule(path)) {
				return filepath.SkipDir
			}
			return nil
		}
		if filepath.Ext(path) != ".go" {
			return nil
		}
		file, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
		if err != nil {
			return err
		}
		if ast.IsGenerated(file) {
			return nil
		}
		findings = append(findings, comments(fset, file)...)
		findings = append(findings, emptyInterfaces(fset, file)...)
		return nil
	})
	return findings, err
}

func isModule(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, moduleFile))
	return err == nil
}

func comments(fset *token.FileSet, file *ast.File) []finding {
	var findings []finding
	for _, group := range file.Comments {
		for _, comment := range group.List {
			if !directive.MatchString(comment.Text) {
				findings = append(findings, finding{fset.Position(comment.Pos()), "comment: name or restructure the code instead"})
			}
		}
	}
	return findings
}

func emptyInterfaces(fset *token.FileSet, file *ast.File) []finding {
	constraints := map[ast.Expr]bool{}
	ast.Inspect(file, func(node ast.Node) bool {
		var params *ast.FieldList
		switch typed := node.(type) {
		case *ast.FuncType:
			params = typed.TypeParams
		case *ast.TypeSpec:
			params = typed.TypeParams
		}
		if params != nil {
			for _, field := range params.List {
				constraints[field.Type] = true
			}
		}
		return true
	})

	var findings []finding
	ast.Inspect(file, func(node ast.Node) bool {
		expr, ok := node.(ast.Expr)
		if !ok || constraints[expr] {
			return true
		}
		switch typed := expr.(type) {
		case *ast.Ident:
			if typed.Name == "any" {
				findings = append(findings, finding{fset.Position(typed.Pos()), "any: use a precise type"})
			}
		case *ast.InterfaceType:
			if typed.Methods == nil || len(typed.Methods.List) == 0 {
				findings = append(findings, finding{fset.Position(typed.Pos()), "interface{}: use a precise type"})
			}
		}
		return true
	})
	return findings
}
