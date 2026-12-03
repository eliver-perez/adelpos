package licensing

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Etapa L2, Fase D (contrato §8.3, B7 y C8; decisión D-13): el código comercial se valida exactamente con el esquema de
// `license_key` de contracts/licencias/v1/openapi.yaml (su pattern y su maxLength), y se sigue enviando normalizado.

// contractLicenseKeyPatternV111 es el `pattern` de `license_key` del contrato v1.1.1 (contracts/v1/openapi.yaml de la
// etiqueta v1.1.1, esquema ActivationRequest).
const contractLicenseKeyPatternV111 = `^ *(?:[2-9A-HJKMNP-Za-hjkmnp-z]{3}-[2-9A-HJKMNP-Za-hjkmnp-z]{4}-[2-9A-HJKMNP-Za-hjkmnp-z]{4}-[2-9A-HJKMNP-Za-hjkmnp-z]{4}|[2-9A-HJKMNP-Za-hjkmnp-z]{15}) *$`

// contractLicenseKeySchema lee la versión de la API de licencias copiada en el repositorio y el `pattern` de
// `license_key`, si lo tiene (la copia de la v1.0 no lo tenía; la Fase A de la L2 trae la v1.1.1).
func contractLicenseKeySchema(t *testing.T) (version, pattern string, found bool) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "contracts", "licencias", "v1", "openapi.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	if match := regexp.MustCompile(`(?m)^info:\n(?: {2}.*\n)*? {2}version: '([^']+)'`).FindStringSubmatch(text); match != nil {
		version = match[1]
	}
	property := regexp.MustCompile(`(?m)^ {8}license_key:\n((?: {10}.*\n| *\n)+)`).FindStringSubmatch(text)
	if property == nil {
		t.Fatal("openapi.yaml no tiene la propiedad license_key")
	}
	if match := regexp.MustCompile(`(?m)^ {10}pattern: '([^']*)'$`).FindStringSubmatch(property[1]); match != nil {
		return version, match[1], true
	}
	return version, "", false
}

// El formato de Go es el pattern del contrato, y su alfabeto es exactamente la clase de símbolos del pattern.
func TestLicenseKeyPatternIsTheContracts(t *testing.T) {
	if LicenseKeyPattern != contractLicenseKeyPatternV111 {
		t.Fatalf("LicenseKeyPattern no es el del contrato v1.1.1: %s", LicenseKeyPattern)
	}
	version, pattern, found := contractLicenseKeySchema(t)
	switch {
	case !found && version != "1.0":
		// Solo la copia de la API v1.0 (antes de la Fase A de la L2) no traía el formato.
		t.Fatalf("openapi.yaml %q sin el pattern de license_key", version)
	case found && pattern != LicenseKeyPattern:
		t.Fatalf("el pattern de openapi.yaml %q cambió: %s", version, pattern)
	}
	symbol := regexp.MustCompile(`^[2-9A-HJKMNP-Za-hjkmnp-z]$`)
	for code := rune(0x20); code < 0x7f; code++ {
		upper := code
		if code >= 'a' && code <= 'z' {
			upper = code - 'a' + 'A'
		}
		if symbol.MatchString(string(code)) != strings.ContainsRune(licenseKeyAlphabet, upper) {
			t.Errorf("%q: la clase del pattern y el alfabeto %s no coinciden", code, licenseKeyAlphabet)
		}
	}
	if len(licenseKeyAlphabet) != 31 || strings.ContainsAny(licenseKeyAlphabet, "01ILO") || !strings.Contains(licenseKeyAlphabet, "U") {
		t.Fatalf("alfabeto: %s", licenseKeyAlphabet)
	}
}

// NormalizeLicenseKey acepta exactamente lo que acepta el esquema del contrato (pattern y maxLength) y lo envía
// normalizado. Antes de la L2 aceptaba también otros espacios en los extremos (strings.TrimSpace) y mayúsculas de
// Unicode (strings.ToUpper: «ſ» → «S»).
func TestNormalizeLicenseKeyFollowsTheContract(t *testing.T) {
	contract := regexp.MustCompile(contractLicenseKeyPatternV111)
	normalized := regexp.MustCompile(`^[2-9A-HJKMNP-Z]{3}(-[2-9A-HJKMNP-Z]{4}){3}$`)
	samples := []string{
		"K7M-9R3X-6TVP-8CHD", "k7m-9r3x-6tvp-8chd", "K7M9R3X6TVP8CHD", " k7m9r3x6tvp8chd ", "   K7M-9R3X-6TVP-8CHD",
		"K7M-9R3X-6TVP-8CHD   ", "UUU-UUUU-UUUU-UUUU", strings.Repeat(" ", 238) + "K7M-9R3X-6TVP-8CHD",
		strings.Repeat(" ", 239) + "K7M-9R3X-6TVP-8CHD", "", " ", "K7M-9R3X-6TVP", "K7M-9R3X-6TVP-8CHDX",
		"K7M9-R3X6-TVP8-CHD", "K7M--9R3X6TVP8CHD", "K7M-9R3X6TVP8CHD", "K7M 9R3X 6TVP 8CHD", "K7M-9R3X-6TVP-8CH0",
		"K7M-9R3X-6TVP-8CH1", "K7M-9R3X-6TVP-8CHI", "K7M-9R3X-6TVP-8CHL", "K7M-9R3X-6TVP-8CHO", "ſ7M-9R3X-6TVP-8CHD",
		"k7m-9r3x-6tvp-8chſ", "K7M-9R3X-6TVP-8CHD\t", "\tK7M-9R3X-6TVP-8CHD", "K7M-9R3X-6TVP-8CHD ",
		"　K7M-9R3X-6TVP-8CHD", "K7M-9R3X-6TVP-8CHD\n", "K7M-9R3X-6TVP-8CHD\r\n", "K7M-9R3X-6TVP-8CHD\x00",
		"Ｋ7M-9R3X-6TVP-8CHD", "K7M–9R3X–6TVP–8CHD", "K7M-9R3X-6TVP-8CHD",
	}
	for _, sample := range samples {
		result, err := NormalizeLicenseKey(sample)
		expected := contract.MatchString(sample) && len(sample) <= 256
		if (err == nil) != expected {
			t.Errorf("%q: aceptado %v, el contrato %v", sample, err == nil, expected)
			continue
		}
		if err != nil {
			if !errors.Is(err, ErrLicenseKeyFormat) || result != "" {
				t.Errorf("%q: %q %v", sample, result, err)
			}
			continue
		}
		compact := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(sample), "-", ""))
		if !normalized.MatchString(result) || strings.ReplaceAll(result, "-", "") != compact {
			t.Errorf("%q se envía como %q", sample, result)
		}
	}
}
