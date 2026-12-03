package licensing

import (
	"crypto/ed25519"
	"errors"
	"time"
)

// Etapa L2, Fase R (especificación §2.2): el desbloqueo de soporte de la L1 (§6.4: código de solicitud, respuesta
// firmada con la llave de soporte y la herramienta propia que la firmaba) se retiró por decisión del propietario. Ya no
// hay llave pública de soporte embebida, ni rutas, ni forma de firmar o aceptar una respuesta: el desbloqueo de la hora
// es el archivo .unlock del panel de licencias (§9.3 del contrato, Fase B). support_retired_test.go comprueba que nada
// de eso vuelva.
//
// Este archivo solo conserva los nombres que todavía usa licensingtest (SupportKey, de la Fase A), para que compile
// mientras se quita de ahí. Nada de esto firma, verifica ni acepta: cualquier uso falla con errSupportRetired. Se borra
// junto con SupportKey/NewSupportKey/Respond de licensingtest (ver el resumen de la Fase R).

// errSupportRetired es la respuesta de todo lo que queda del desbloqueo de soporte retirado.
var errSupportRetired = errors.New("el desbloqueo de soporte de la etapa L1 se retiró")

// SupportTrust queda solo como tipo para licensingtest: nada lo consulta.
type SupportTrust struct {
	Environment string
	Keys        map[string]ed25519.PublicKey
}

// SupportCode queda solo como tipo para licensingtest.
type SupportCode struct {
	Text string
}

// EncodeSupportPublicKey es una llave pública en base64url sin relleno (licensingtest la usa para comparar la llave de
// la instalación de prueba).
func EncodeSupportPublicKey(public ed25519.PublicKey) string {
	return encodeBase64URL(public)
}

// ParseSupportCode ya no lee ningún código: siempre falla.
func ParseSupportCode(string) (SupportCode, error) {
	return SupportCode{}, errSupportRetired
}

// SignSupportResponse ya no firma nada: siempre falla.
func SignSupportResponse(ed25519.PrivateKey, string, string, SupportCode, time.Time, time.Time) (string, error) {
	return "", errSupportRetired
}
