package cloudsync

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// Revisión N2, R-4: ninguna prueba automática ni guion del repositorio activa la excepción de la guarda de red de la nube
// (N2-D4) contra una nube real. Como TestNoAutomatedTestCallsTheRealLicenseServer de la licencia, pero la nube no puede
// buscar el nombre del servidor real: las pruebas de direcciones lo nombran sin llamarlo. Se revisa lo que activa la
// excepción:
//
//  1. ningún guion ni prueba pone la variable de la excepción en «1» (Setenv, una entrada «NOMBRE=1» de un entorno, un
//     diccionario o un objeto, export…), salvo la prueba que comprueba que el arnés de Go la quita;
//  2. en Go, una función de prueba que pone AllowRemote (con cualquier valor que no sea false) toma la dirección de la
//     nube simulada (cloudtest: AnyAddressURL), no escribe ninguna dirección que no sea de loopback y no usa la de la
//     compilación (DefaultAddress, o la dirección vacía en BaseURL, Link, clientFor o NormalizeBaseURL, que es la
//     misma: en desarrollo, la nube real; revisión N2, R-5).
//
// Además, client.New niega con AllowRemote, dentro de una prueba de Go, todo lo que no sea loopback o 0.0.0.0 (R-5): esta
// revisión es la segunda línea.
//
// El nombre de la variable se arma por partes para que este archivo no la contenga.
var cloudRemoteVariable = "ADEL_CLOUD_" + "ALLOW_REMOTE"

// cloudRemoteAllowedTests son las funciones que sí ponen la variable o AllowRemote con otra dirección, con su motivo.
var cloudRemoteAllowedTests = map[string]string{
	"backend/cmd/ad-el-pos-server/host_unix_integration_test.go:TestServerCommandDropsTheRemoteExceptions": "comprueba que el servidor de la prueba no la hereda",
	"backend/internal/cloudsync/client/guard_internal_test.go:TestAllowRemoteInsideGoTests":                "solo arma clientes, sin ninguna petición, para comprobar la guarda de client.New (R-5)",
}

func TestNoAutomatedTestEnablesTheRealCloud(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	assignment := regexp.MustCompile(regexp.QuoteMeta(cloudRemoteVariable) + `["'\]]*\s*[=:,]\s*["']?1(?:[^0-9A-Za-z]|$)`)
	skipped := map[string]bool{"node_modules": true, ".git": true, ".gradle": true, "build": true, "target": true, "dist": true,
		".tools": true, ".cache": true, ".local": true}
	checked, goChecked := 0, 0
	err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		relative, _ := filepath.Rel(root, path)
		relative = filepath.ToSlash(relative)
		if entry.IsDir() {
			if skipped[entry.Name()] || strings.HasPrefix(relative, "contracts/") || relative == "docs" {
				return filepath.SkipDir
			}
			return nil
		}
		if entry.Type()&fs.ModeSymlink != 0 || !automatedTestOrScript(relative) {
			return nil
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		checked++
		if strings.HasSuffix(relative, ".go") {
			goChecked++
			for _, problem := range goCloudRemoteProblems(relative, raw) {
				t.Error(problem)
			}
			return nil
		}
		for number, line := range strings.Split(string(raw), "\n") {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, "//") || strings.HasPrefix(trimmed, "*") {
				continue
			}
			if assignment.MatchString(line) {
				t.Errorf("%s:%d pone %s en 1: ningún guion ni prueba puede activar la excepción contra una nube real",
					relative, number+1, cloudRemoteVariable)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	// Si el recorrido no encontrara las pruebas (otra carpeta de trabajo), no probaría nada.
	if checked < 200 || goChecked < 100 {
		t.Fatalf("solo se revisaron %d archivos (%d de Go) en %s", checked, goChecked, root)
	}
}

// automatedTestOrScript: las pruebas de Go (y los paquetes de ayudas de prueba), del escritorio, de Android y de Rust,
// los guiones del repositorio (scripts/, ops/) y las configuraciones con que corren las pruebas.
func automatedTestOrScript(relative string) bool {
	name := filepath.Base(relative)
	directory := filepath.Base(filepath.Dir(relative))
	switch {
	case strings.HasSuffix(name, "_test.go"):
		return true
	case strings.HasSuffix(name, ".go") && strings.HasPrefix(relative, "backend/") && strings.HasSuffix(directory, "test"):
		// cloudtest, cloudsynctest, licensingtest…: solo las importan las pruebas.
		return true
	case strings.HasSuffix(name, ".test.ts"), strings.HasSuffix(name, ".test.tsx"), strings.HasSuffix(name, ".spec.ts"):
		return true
	case strings.HasPrefix(relative, "desktop/e2e"), strings.HasPrefix(relative, "tests/"), strings.HasPrefix(relative, "desktop/playwright"):
		return true
	case (strings.HasPrefix(relative, "android/") || strings.HasPrefix(relative, "cocina/") || strings.HasPrefix(relative, "android-core/")) &&
		(strings.Contains(relative, "/src/test/") || strings.Contains(relative, "/src/androidTest/")):
		return true
	case strings.HasPrefix(relative, "desktop/src-tauri/") && strings.Contains(relative, "/tests/"):
		return true
	case strings.HasPrefix(relative, "scripts/"), strings.HasPrefix(relative, "ops/"):
		return true
	case strings.HasPrefix(relative, "config/") && strings.HasSuffix(name, ".json"):
		return true
	}
	return false
}

// goCloudRemoteProblems revisa un archivo de Go con su árbol de sintaxis (los comentarios no cuentan).
func goCloudRemoteProblems(relative string, raw []byte) []string {
	files := token.NewFileSet()
	file, err := parser.ParseFile(files, relative, raw, parser.SkipObjectResolution)
	if err != nil {
		return []string{relative + ": no se pudo leer: " + err.Error()}
	}
	problems := []string{}
	for _, declaration := range file.Decls {
		function, ok := declaration.(*ast.FuncDecl)
		if !ok {
			// Una variable global con la variable de la excepción o AllowRemote también cuenta.
			problems = append(problems, goNodeProblems(files, relative, "", declaration)...)
			continue
		}
		problems = append(problems, goNodeProblems(files, relative, function.Name.Name, function)...)
	}
	return problems
}

// goNodeProblems revisa una función (o una declaración global, con name vacío).
func goNodeProblems(files *token.FileSet, relative, name string, node ast.Node) []string {
	problems := []string{}
	allowed := cloudRemoteAllowedTests[relative+":"+name] != ""
	enables, simulated := false, false
	addresses := []string{}
	// compiled son los usos de la dirección de la compilación (DefaultAddress o la dirección vacía).
	compiled := []string{}
	emptyString := func(expression ast.Expr) bool {
		basic, ok := expression.(*ast.BasicLit)
		return ok && basic.Kind == token.STRING && (basic.Value == `""` || basic.Value == "``")
	}
	literal := func(expression ast.Expr) (string, bool) {
		basic, ok := expression.(*ast.BasicLit)
		if !ok || basic.Kind != token.STRING {
			return "", false
		}
		value, err := strconv.Unquote(basic.Value)
		return value, err == nil
	}
	isFalse := func(expression ast.Expr) bool {
		identifier, ok := expression.(*ast.Ident)
		return ok && identifier.Name == "false"
	}
	where := func(position token.Pos) string {
		return files.Position(position).String()
	}
	ast.Inspect(node, func(current ast.Node) bool {
		switch value := current.(type) {
		case *ast.CallExpr:
			// t.Setenv / os.Setenv con la variable de la excepción y un valor que no es "" ni "0".
			if selector, ok := value.Fun.(*ast.SelectorExpr); ok && selector.Sel.Name == "Setenv" && len(value.Args) == 2 {
				if key, ok := literal(value.Args[0]); ok && key == cloudRemoteVariable {
					if setting, ok := literal(value.Args[1]); !ok || (setting != "" && setting != "0") {
						if !allowed {
							problems = append(problems, where(value.Pos())+": pone "+cloudRemoteVariable)
						}
					}
				}
			}
			if selector, ok := value.Fun.(*ast.SelectorExpr); ok && selector.Sel.Name == "AnyAddressURL" {
				simulated = true
			}
			// Link(ctx, "", …), clientFor(""), NormalizeBaseURL(""): la dirección de la compilación.
			callee := ""
			switch function := value.Fun.(type) {
			case *ast.SelectorExpr:
				callee = function.Sel.Name
			case *ast.Ident:
				callee = function.Name
			}
			if callee == "Link" || callee == "clientFor" || callee == "NormalizeBaseURL" || callee == "CheckLinkInput" {
				for _, argument := range value.Args {
					if emptyString(argument) {
						compiled = append(compiled, where(argument.Pos())+": "+callee+" con la dirección vacía")
					}
				}
			}
		case *ast.Ident:
			// También el nombre de client.DefaultAddress (ast.Inspect visita el Sel de cada selector).
			if value.Name == "DefaultAddress" || value.Name == "DefaultAddressValue" {
				compiled = append(compiled, where(value.Pos())+": "+value.Name)
			}
		case *ast.BasicLit:
			text, ok := literal(value)
			if !ok {
				break
			}
			if strings.HasPrefix(text, cloudRemoteVariable+"=") && strings.TrimPrefix(text, cloudRemoteVariable+"=") != "" &&
				strings.TrimPrefix(text, cloudRemoteVariable+"=") != "0" && !allowed {
				problems = append(problems, where(value.Pos())+": un entorno con "+text)
			}
			if strings.HasPrefix(text, "http://") || strings.HasPrefix(text, "https://") {
				addresses = append(addresses, text)
			}
		case *ast.KeyValueExpr:
			if identifier, ok := value.Key.(*ast.Ident); ok && identifier.Name == "AllowRemote" && !isFalse(value.Value) {
				enables = true
			}
			if identifier, ok := value.Key.(*ast.Ident); ok && identifier.Name == "BaseURL" && emptyString(value.Value) {
				compiled = append(compiled, where(value.Pos())+": BaseURL vacía")
			}
			if key, ok := literal(value.Key); ok && key == cloudRemoteVariable && !allowed {
				if setting, ok := literal(value.Value); !ok || (setting != "" && setting != "0") {
					problems = append(problems, where(value.Pos())+": un entorno con "+cloudRemoteVariable)
				}
			}
		case *ast.AssignStmt:
			for index, target := range value.Lhs {
				selector, ok := target.(*ast.SelectorExpr)
				if !ok || index >= len(value.Rhs) {
					continue
				}
				if selector.Sel.Name == "BaseURL" && emptyString(value.Rhs[index]) {
					compiled = append(compiled, where(value.Pos())+": BaseURL vacía")
				}
				if selector.Sel.Name != "AllowRemote" || isFalse(value.Rhs[index]) {
					continue
				}
				enables = true
			}
		}
		return true
	})
	if !enables || allowed {
		return problems
	}
	label := name
	if label == "" {
		label = "una declaración global"
	}
	if !simulated {
		problems = append(problems, relative+": "+label+" pone AllowRemote sin la dirección de la nube simulada (AnyAddressURL)")
	}
	for _, use := range compiled {
		problems = append(problems, use+": "+label+" pone AllowRemote y usa la dirección de la compilación (la nube real en desarrollo)")
	}
	for _, address := range addresses {
		parsed, err := url.Parse(address)
		if err != nil || parsed.Hostname() == "" {
			continue
		}
		switch parsed.Hostname() {
		case "127.0.0.1", "localhost", "::1", "0.0.0.0":
			continue
		}
		problems = append(problems, relative+": "+label+" pone AllowRemote y escribe la dirección "+address)
	}
	return problems
}

// La revisión de un archivo de Go detecta lo que debe (para que la prueba de arriba no pase sin revisar nada).
func TestCloudRemoteDetector(t *testing.T) {
	bad := map[string]string{
		"setenv": `package x
func TestA(t *testing.T) { t.Setenv("` + cloudRemoteVariable + `", "1") }`,
		"entorno": `package x
func TestB(t *testing.T) { cmd.Env = append(os.Environ(), "` + cloudRemoteVariable + `=1") }`,
		"real": `package x
func TestC(t *testing.T) { client.New(client.Options{BaseURL: "https://nube.example", TestMode: true, AllowRemote: true}) }`,
		"asignada": `package x
func TestD(t *testing.T) { options.AllowRemote = true; options.BaseURL = cloud.AnyAddressURL(); _ = "https://nube.example/api/v1" }`,
		"sin la simulada": `package x
func TestE(t *testing.T) { options := client.Options{BaseURL: address, AllowRemote: allow} }`,
		// Los tres casos de la segunda revisión (R-5, TestRevisorDetectorMissesTheDefaultAddress de etapa-n2-rev).
		"dirección vacía": `package x
func TestI(t *testing.T) {
	cloud := cloudtest.New(t, cloudtest.Options{AnyAddress: true}); _ = cloud.AnyAddressURL()
	client.New(client.Options{BaseURL: "", TestMode: true, AllowRemote: true}).Health(ctx)
}`,
		"la de la compilación": `package x
func TestJ(t *testing.T) {
	options := client.Options{BaseURL: cloud.AnyAddressURL(), TestMode: true, AllowRemote: true}
	options.BaseURL = client.DefaultAddress
	client.New(options).Health(ctx)
}`,
		"vincular sin dirección": `package x
func TestK(t *testing.T) {
	_ = cloud.AnyAddressURL()
	service := New(Options{TestMode: true, AllowRemote: true})
	service.Link(ctx, "", "CLD-7K9M-2XQ4-HT6B")
}`,
	}
	for label, source := range bad {
		if problems := goCloudRemoteProblems("x_test.go", []byte(source)); len(problems) == 0 {
			t.Errorf("%s: no se detectó", label)
		}
	}
	good := map[string]string{
		"simulada": `package x
func TestF(t *testing.T) { options := client.Options{BaseURL: cloud.AnyAddressURL(), AllowRemote: true}; _ = "https://" }`,
		"apagada": `package x
func TestG(t *testing.T) { t.Setenv("` + cloudRemoteVariable + `", ""); _ = client.Options{BaseURL: "https://nube.example", AllowRemote: false} }`,
		"comentario": `package x
// ` + cloudRemoteVariable + `=1 solo en un comentario.
func TestH(t *testing.T) {}`,
		// Sin AllowRemote, la dirección de la compilación no importa (la guarda de test_mode la niega).
		"sin AllowRemote": `package x
func TestL(t *testing.T) { client.New(client.Options{BaseURL: client.DefaultAddress, TestMode: true}); service.Link(ctx, "", code) }`,
	}
	for label, source := range good {
		if problems := goCloudRemoteProblems("x_test.go", []byte(source)); len(problems) != 0 {
			t.Errorf("%s: %v", label, problems)
		}
	}
	assignment := regexp.MustCompile(regexp.QuoteMeta(cloudRemoteVariable) + `["'\]]*\s*[=:,]\s*["']?1(?:[^0-9A-Za-z]|$)`)
	for _, line := range []string{
		"export " + cloudRemoteVariable + "=1",
		"environment = dict(os.environ, " + cloudRemoteVariable + "=\"1\")",
		"environment[\"" + cloudRemoteVariable + "\"] = \"1\"",
		"  " + cloudRemoteVariable + ": '1',",
		"process.env." + cloudRemoteVariable + " = '1';",
	} {
		if !assignment.MatchString(line) {
			t.Errorf("no se detectó: %s", line)
		}
	}
	for _, line := range []string{
		"environment.pop(\"" + cloudRemoteVariable + "\", None)",
		"delete result." + cloudRemoteVariable + ";",
		cloudRemoteVariable + "=10",
	} {
		if assignment.MatchString(line) {
			t.Errorf("se detectó sin activar: %s", line)
		}
	}
}
