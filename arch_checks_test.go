package main

import (
	"go/ast"
	"go/token"
	"path/filepath"
	"strings"
	"testing"
)

func checkDeclarations(t *testing.T, path string, file *ast.File) {
	name := filepath.Base(path)

	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)

		switch {
		case !ok:
		case gen.Tok == token.CONST && name != "constants.go":
			t.Errorf("%s: константы лежат в constants.go", path)
		case gen.Tok == token.TYPE && name != "types.go" && !storeFile.MatchString(name):
			t.Errorf("%s: типы лежат в types.go, тип стора — в файле стора", path)
		}
	}
}

func checkHandler(t *testing.T, path string, storeVars map[string]bool) {
	ast.Inspect(parse(t, path), func(node ast.Node) bool {
		if name, ok := selectorBase(node); ok && storeVars[name] {
			t.Errorf("%s: хендлер не вызывает методы стора %s — передай стор таске", path, name)
		}

		if callsPackage(node, externalAPI) {
			t.Errorf("%s: хендлер не вызывает %s — передай функцию таске", path, externalAPI)
		}

		return true
	})
}

func checkTask(t *testing.T, path, module string, storeVars map[string]bool) {
	file := parse(t, path)

	for _, imported := range importPaths(file) {
		if imported == "net/http" || imported == module+"/web" {
			t.Errorf("%s: таска не зависит от HTTP, убери импорт %s", path, imported)
		}
	}

	funcs := topLevelFuncs(file)
	want := strings.ReplaceAll(strings.TrimSuffix(filepath.Base(path), ".go"), "_", "")

	if len(funcs) != 1 || !strings.EqualFold(funcs[0], want) {
		t.Errorf("%s: в файле таски одна функция с именем файла, найдено %v", path, funcs)
	}

	ast.Inspect(file, func(node ast.Node) bool {
		if ident, ok := node.(*ast.Ident); ok && storeVars[ident.Name] {
			t.Errorf("%s: таска получает стор %s параметром, а не берёт сама", path, ident.Name)
		}

		if callsPackage(node, externalAPI) {
			t.Errorf("%s: таска получает функцию %s параметром, а не вызывает сама", path, externalAPI)
		}

		return true
	})
}
