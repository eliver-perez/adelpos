package licensing

import (
	"errors"
	"regexp"
	"strings"
)

// Formato del código comercial (contrato §8.3, B7 y C8; L1-D4 y, desde la etapa L2, la decisión D-13): 15 símbolos de
// «23456789ABCDEFGHJKMNPQRSTUVWXYZ» (31 símbolos: sin 0, 1, I, L ni O), sin dígito de control, en grupos de 3, 4, 4 y 4.
// Se acepta exactamente lo que acepta el esquema de `license_key` en contracts/licencias/v1/openapi.yaml: su `pattern`
// (LicenseKeyPattern) y su maxLength de 256. Es decir, con guiones exactamente entre los grupos o los 15 símbolos
// seguidos, en mayúsculas o minúsculas ASCII y con espacios ASCII (U+0020) al inicio o al final; nada más: ni otros
// espacios (un tabulador, un espacio de no separación), ni letras que solo serían del alfabeto al pasarlas a
// mayúsculas con las reglas de Unicode («ſ» no es «S»). Se normaliza antes de enviarlo: mayúsculas y con guiones
// («K7M-9R3X-6TVP-8CHD»).
//
// El código nunca se registra (contrato §8.7 y §12): ningún error de aquí lo incluye.

// licenseKeyAlphabet es el alfabeto del código; keyformat_test.go comprueba que es exactamente la clase de símbolos de
// LicenseKeyPattern.
const licenseKeyAlphabet = "23456789ABCDEFGHJKMNPQRSTUVWXYZ"

// licenseKeyGroups son los tamaños de los grupos del código.
var licenseKeyGroups = []int{3, 4, 4, 4}

// LicenseKeyPattern es, sin cambios, el `pattern` de `license_key` de openapi.yaml (contrato v1.1.1). keyformat_test.go
// lo compara con el del archivo del contrato.
const LicenseKeyPattern = `^ *(?:[2-9A-HJKMNP-Za-hjkmnp-z]{3}-[2-9A-HJKMNP-Za-hjkmnp-z]{4}-[2-9A-HJKMNP-Za-hjkmnp-z]{4}-[2-9A-HJKMNP-Za-hjkmnp-z]{4}|[2-9A-HJKMNP-Za-hjkmnp-z]{15}) *$`

// licenseKeyMaxLength es el maxLength de `license_key` en openapi.yaml. Un texto que cumple el pattern es ASCII, así
// que bytes y caracteres son lo mismo.
const licenseKeyMaxLength = 256

// licenseKeyFormat es LicenseKeyPattern compilado. En Go, como en el contrato, `$` es el final del texto: un salto de
// línea al final no se acepta.
var licenseKeyFormat = regexp.MustCompile(LicenseKeyPattern)

// ErrLicenseKeyFormat: el código no tiene el formato (LICENSE_KEY_INVALID_FORMAT en las rutas).
var ErrLicenseKeyFormat = errors.New("el código de la licencia no tiene el formato esperado")

// NormalizeLicenseKey valida un código comercial con el formato del contrato y lo normaliza: sin los espacios de los
// extremos, en mayúsculas y con los guiones entre los grupos.
func NormalizeLicenseKey(text string) (string, error) {
	if len(text) > licenseKeyMaxLength || !licenseKeyFormat.MatchString(text) {
		return "", ErrLicenseKeyFormat
	}
	// Lo que cumple el pattern es ASCII: strings.ToUpper solo cambia las letras a-z.
	compact := strings.ToUpper(strings.ReplaceAll(strings.Trim(text, " "), "-", ""))
	return groupLicenseKey(compact), nil
}

// groupLicenseKey pone los guiones entre los grupos de un código de 15 símbolos.
func groupLicenseKey(compact string) string {
	parts := make([]string, 0, len(licenseKeyGroups))
	start := 0
	for _, size := range licenseKeyGroups {
		parts = append(parts, compact[start:start+size])
		start += size
	}
	return strings.Join(parts, "-")
}
