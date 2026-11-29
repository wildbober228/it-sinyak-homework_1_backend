package main

import (
	"go/ast"
	"go/token"
	"strconv"
)

const externalAPI = "tvmaze"

func importPaths(file *ast.File) []string {
	paths := make([]string, 0, len(file.Imports))

	for _, spec := range file.Imports {
		path, _ := strconv.Unquote(spec.Path.Value)
		paths = append(paths, path)
	}

	return paths
}

func topLevelFuncs(file *ast.File) []string {
	var names []string

	for _, decl := range file.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv == nil {
			names = append(names, fn.Name.Name)
		}
	}

	return names
}

func topLevelVars(file *ast.File) []string {
	var names []string

	for _, decl := range file.Decls {
		if gen, ok := decl.(*ast.GenDecl); ok && gen.Tok == token.VAR {
			for _, spec := range gen.Specs {
				for _, name := range spec.(*ast.ValueSpec).Names {
					names = append(names, name.Name)
				}
			}
		}
	}

	return names
}

func selectorBase(node ast.Node) (string, bool) {
	selector, ok := node.(*ast.SelectorExpr)
	if !ok {
		return "", false
	}

	base, ok := selector.X.(*ast.Ident)
	if !ok {
		return "", false
	}

	return base.Name, true
}

func callsPackage(node ast.Node, pkg string) bool {
	call, ok := node.(*ast.CallExpr)
	if !ok {
		return false
	}

	name, ok := selectorBase(call.Fun)

	return ok && name == pkg
}
