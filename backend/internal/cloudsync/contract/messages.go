package contract

// Los mensajes que firma la instalación para la nube (contrato, secciones 3.4, 5.3, 5 bis.4 y 6.2), el host que va
// dentro de ellos (sección 3.3) y la dirección de salud (sección 6.4). La firma la hace
// licensing.(*Manager).SignCloud, que solo acepta estos cuatro mensajes: vincular con clave, las dos rutas de la
// conexión automática (desde la versión 1.1.0, etapa N3) y las peticiones firmadas.

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// Primeros renglones de los mensajes firmados. Son distintos de los del contrato de licencias (ADELPOS-LIC-V1,
// ADELPOS-LICREQ-V1): una firma para la nube nunca sirve ante el servidor de licencias, ni al revés.
const (
	// LinkMessagePrefix es el primer renglón de la prueba de posesión al vincular (sección 5.3).
	LinkMessagePrefix = "ADELPOS-CLOUD-V1-LINK"
	// RequestMessagePrefix es el primer renglón de toda petición firmada (sección 6.2).
	RequestMessagePrefix = "ADELPOS-CLOUD-V1-REQ"
	// AutoLinkCheckMessagePrefix es el primer renglón de la prueba de posesión de la consulta de la conexión
	// automática, POST /api/v1/links/auto/check (sección 5 bis.4; desde la versión 1.1.0).
	AutoLinkCheckMessagePrefix = "ADELPOS-CLOUD-V1-AUTOLINK-CHECK"
	// AutoLinkMessagePrefix es el primer renglón de la prueba de posesión de la conexión automática,
	// POST /api/v1/links/auto (sección 5 bis.4; desde la versión 1.1.0).
	AutoLinkMessagePrefix = "ADELPOS-CLOUD-V1-AUTOLINK"
)

// Número de renglones de cada mensaje firmado. Se unen con «\n», sin «\n» al final.
const (
	LinkMessageLines    = 10
	RequestMessageLines = 12
	// AutoLinkMessageLines vale para los dos mensajes de la conexión automática (la consulta y la vinculación): los
	// de LinkMessage sin el renglón de la clave.
	AutoLinkMessageLines = 9
)

// Entornos de la nube (sección 3.2). El entorno va dentro de cada mensaje firmado, y es el de la licencia.
const (
	EnvironmentTest       = "test"
	EnvironmentProduction = "production"
)

// NoContentEncoding es el renglón de «Content-Encoding» cuando la petición no lo lleva.
const NoContentEncoding = "-"

// GzipContentEncoding es la única compresión del contrato, y solo en los lotes (sección 6.4).
const GzipContentEncoding = "gzip"

// LinkProof reúne los datos del mensaje que se firma al vincular (sección 5.3).
type LinkProof struct {
	// Environment es el de la licencia: EnvironmentTest o EnvironmentProduction.
	Environment string
	// Host es el de la dirección base (HostFromBaseURL).
	Host string
	// ChallengeID y Nonce son los del desafío con propósito «link».
	ChallengeID string
	Nonce       string
	// ServerID e InstallationPublicKey son el par de la instalación (licensing.(*Manager).CloudIdentity).
	ServerID              string
	InstallationPublicKey string
	// LinkCode es la clave ya normalizada (NormalizeLinkCode): en el mensaje va su SHA-256.
	LinkCode string
	// LicenseJWS es la licencia tal como viaja en «license_jws»: en el mensaje va su SHA-256.
	LicenseJWS string
	// POSTime es la hora del punto de venta tal como viaja en «pos_time» (FormatInstant).
	POSTime string
}

// LinkMessage arma el mensaje exacto de la prueba de posesión: diez renglones unidos con «\n», sin «\n» al final.
// Devuelve un error si algún valor está vacío o trae un salto de línea (sección 3.4).
func LinkMessage(proof LinkProof) ([]byte, error) {
	if proof.LinkCode == "" || proof.LicenseJWS == "" {
		return nil, errors.New("faltan la clave de conexión o la licencia del mensaje de vinculación")
	}
	return joinMessageLines([]string{
		LinkMessagePrefix,
		proof.Environment,
		proof.Host,
		proof.ChallengeID,
		proof.Nonce,
		proof.ServerID,
		proof.InstallationPublicKey,
		LinkCodeHash(proof.LinkCode),
		SHA256Hex([]byte(proof.LicenseJWS)),
		proof.POSTime,
	})
}

// AutoLinkProof reúne los datos del mensaje que se firma en las dos rutas de la conexión automática (sección 5 bis.4):
// los de LinkProof sin la clave de conexión. Cada ruta usa su propio desafío con propósito «link».
type AutoLinkProof struct {
	// Environment es el de la licencia: EnvironmentTest o EnvironmentProduction.
	Environment string
	// Host es el de la dirección base (HostFromBaseURL).
	Host string
	// ChallengeID y Nonce son los del desafío con propósito «link» que se pidió para esa ruta.
	ChallengeID string
	Nonce       string
	// ServerID e InstallationPublicKey son el par de la instalación (licensing.(*Manager).CloudIdentity).
	ServerID              string
	InstallationPublicKey string
	// LicenseJWS es la licencia tal como viaja en «license_jws»: en el mensaje va su SHA-256.
	LicenseJWS string
	// POSTime es la hora del punto de venta tal como viaja en «pos_time» (FormatInstant).
	POSTime string
}

// AutoLinkCheckMessage arma el mensaje exacto de la consulta de la conexión automática: nueve renglones unidos con
// «\n», sin «\n» al final, con AutoLinkCheckMessagePrefix en el primero. Una firma de la consulta nunca sirve para
// vincular, ni al revés. Devuelve un error si algún valor está vacío o trae un salto de línea.
func AutoLinkCheckMessage(proof AutoLinkProof) ([]byte, error) {
	return autoLinkMessage(AutoLinkCheckMessagePrefix, proof)
}

// AutoLinkMessage arma el mensaje exacto de la vinculación automática: como AutoLinkCheckMessage, con
// AutoLinkMessagePrefix en el primer renglón.
func AutoLinkMessage(proof AutoLinkProof) ([]byte, error) {
	return autoLinkMessage(AutoLinkMessagePrefix, proof)
}

// autoLinkMessage arma el mensaje de una de las dos rutas de la conexión automática: el de LinkMessage sin el renglón
// de la clave y con el prefijo de la ruta.
func autoLinkMessage(prefix string, proof AutoLinkProof) ([]byte, error) {
	if proof.LicenseJWS == "" {
		return nil, errors.New("falta la licencia del mensaje de la conexión automática")
	}
	return joinMessageLines([]string{
		prefix,
		proof.Environment,
		proof.Host,
		proof.ChallengeID,
		proof.Nonce,
		proof.ServerID,
		proof.InstallationPublicKey,
		SHA256Hex([]byte(proof.LicenseJWS)),
		proof.POSTime,
	})
}

// SignedRequest reúne los datos del mensaje que se firma en cada petición de una instalación vinculada (sección 6.2).
type SignedRequest struct {
	// Environment y Host: como en LinkProof.
	Environment string
	Host        string
	// Method es el método HTTP en mayúsculas: GET, POST o PUT.
	Method string
	// Path es la ruta exacta como se envía, con su consulta si la lleva: «/api/v1/batches».
	Path string
	// ContentEncoding es el encabezado «Content-Encoding» («gzip»), o vacío si la petición no lo lleva.
	ContentEncoding string
	// ChallengeID y Nonce son los del desafío con propósito «request».
	ChallengeID string
	Nonce       string
	// ServerID e InstallationPublicKey son el par de la instalación.
	ServerID              string
	InstallationPublicKey string
	// POSTime es la hora del punto de venta al firmar, tal como viaja en «X-AdelPOS-POS-Time».
	POSTime string
	// Body es el cuerpo tal como viaja: ya comprimido, si se comprime. Vacío si no hay cuerpo.
	Body []byte
}

// RequestMessage arma el mensaje exacto de una petición firmada: doce renglones unidos con «\n», sin «\n» al final.
// El último es el SHA-256 del cuerpo tal como viaja (sin cuerpo, EmptyBodySHA256). La firma se hace al enviar, no al
// armar el lote: cada intento lleva su desafío y su hora. Devuelve un error si algún valor está vacío o trae un salto
// de línea.
func RequestMessage(request SignedRequest) ([]byte, error) {
	encoding := request.ContentEncoding
	if encoding == "" {
		encoding = NoContentEncoding
	}
	return joinMessageLines([]string{
		RequestMessagePrefix,
		request.Environment,
		request.Host,
		request.Method,
		request.Path,
		encoding,
		request.ChallengeID,
		request.Nonce,
		request.ServerID,
		request.InstallationPublicKey,
		request.POSTime,
		SHA256Hex(request.Body),
	})
}

// joinMessageLines une los renglones con «\n». Ningún renglón puede estar vacío ni traer un salto de línea: así el
// mensaje siempre tiene exactamente sus renglones y nadie puede colar uno de más dentro de un valor.
func joinMessageLines(lines []string) ([]byte, error) {
	for position, line := range lines {
		if line == "" {
			return nil, fmt.Errorf("el renglón %d del mensaje firmado está vacío", position+1)
		}
		if strings.ContainsAny(line, "\r\n") {
			return nil, fmt.Errorf("el renglón %d del mensaje firmado trae un salto de línea", position+1)
		}
	}
	return []byte(strings.Join(lines, "\n")), nil
}

// NonceSize es el tamaño en bytes del «nonce» de un desafío.
const NonceSize = 32

// ValidNonce dice si un texto es un «nonce» del contrato: base64url canónico de 32 bytes (43 caracteres).
func ValidNonce(text string) bool {
	raw, ok := DecodeBase64URL(text)
	return ok && len(raw) == NonceSize
}

// HostFromBaseURL obtiene el host de los mensajes firmados a partir de la dirección base configurada (sección 3.3):
// el nombre en minúsculas, con el puerto solo si la dirección lo trae y no es el normal del esquema (443 en https,
// 80 en http).
//
//	https://cloud.sicrat.com/api/v1      →  cloud.sicrat.com
//	https://cloud.sicrat.com:443/api/v1  →  cloud.sicrat.com
//	http://localhost:8710/api/v1         →  localhost:8710
func HostFromBaseURL(baseURL string) (string, error) {
	parsed, err := url.Parse(baseURL)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "https" && parsed.Scheme != "http") {
		return "", errors.New("la dirección de la nube no es válida")
	}
	host := strings.ToLower(parsed.Host)
	if parsed.Scheme == "https" {
		host = strings.TrimSuffix(host, ":443")
	}
	if parsed.Scheme == "http" {
		host = strings.TrimSuffix(host, ":80")
	}
	return host, nil
}

// APIBasePathSuffix es el final de toda dirección base de la nube: de ahí cuelgan las rutas firmadas.
const APIBasePathSuffix = "/api/v1"

// HealthURL devuelve la dirección de GET /api/health, que está fuera de /api/v1 (sección 6.4):
//
//	https://cloud.sicrat.com/api/v1  →  https://cloud.sicrat.com/api/health
func HealthURL(baseURL string) (string, error) {
	parsed, err := url.Parse(strings.TrimSuffix(baseURL, "/"))
	if err != nil || parsed.Host == "" || (parsed.Scheme != "https" && parsed.Scheme != "http") {
		return "", errors.New("la dirección de la nube no es válida")
	}
	if !strings.HasSuffix(parsed.Path, APIBasePathSuffix) {
		return "", errors.New("la dirección base de la nube debe terminar en /api/v1")
	}
	parsed.Path = strings.TrimSuffix(parsed.Path, APIBasePathSuffix) + "/api/health"
	parsed.RawPath = ""
	parsed.RawQuery = ""
	parsed.Fragment = ""
	return parsed.String(), nil
}
