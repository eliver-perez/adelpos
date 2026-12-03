package licensing

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// Revisión independiente de la etapa L2, hallazgo REV-2 (parche en $SP/l2/revisor/REV-2-replace-trusted-time.patch).

// Hallazgo REV-2: además del desbloqueo (AcceptUnlock), el gestor conserva un método exportado que baja la última hora
// confiable a cualquier instante sin ningún archivo firmado ni las comprobaciones de la instalación (D-14):
// Manager.ReplaceTrustedTime, el que usaban la §6.3 y el desbloqueo de soporte de la L1. Ya no lo llama nadie fuera de las
// pruebas, pero es un camino para bajar la hora sin un .unlock válido. Esta guardia revisa el código que se compila (sin
// las pruebas): solo AcceptUnlock baja la hora (replaceTrustedTimeLocked y, con ella, ReplaceTrustedTimeCopy).
func TestReviewL2OnlyTheUnlockLowersTrustedTime(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	callers := map[string]map[string]bool{"replaceTrustedTimeLocked": {}, "ReplaceTrustedTimeCopy": {}}
	fileSet := token.NewFileSet()
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		parsed, err := parser.ParseFile(fileSet, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, declaration := range parsed.Decls {
			function, ok := declaration.(*ast.FuncDecl)
			if !ok || function.Body == nil {
				continue
			}
			ast.Inspect(function.Body, func(node ast.Node) bool {
				call, ok := node.(*ast.CallExpr)
				if !ok {
					return true
				}
				if selector, ok := call.Fun.(*ast.SelectorExpr); ok {
					if found, watched := callers[selector.Sel.Name]; watched {
						found[function.Name.Name] = true
					}
				}
				return true
			})
		}
	}
	list := func(set map[string]bool) []string {
		names := []string{}
		for name := range set {
			names = append(names, name)
		}
		sort.Strings(names)
		return names
	}
	if got := list(callers["replaceTrustedTimeLocked"]); strings.Join(got, ",") != "AcceptUnlock" {
		t.Fatalf("solo el desbloqueo baja la última hora confiable; la bajan: %v", got)
	}
	if got := list(callers["ReplaceTrustedTimeCopy"]); strings.Join(got, ",") != "replaceTrustedTimeLocked" {
		t.Fatalf("solo replaceTrustedTimeLocked baja la copia de la base; la bajan: %v", got)
	}
}
