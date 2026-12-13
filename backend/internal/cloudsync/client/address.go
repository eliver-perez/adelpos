package client

// La dirección de la nube (contrato, secciones 2.1 y 3.3; guía 1.1; especificación §8.2). La que se guarda es la
// dirección base de la API: termina en /api/v1, y de ahí cuelgan todas las rutas salvo la de salud.
//
//   - Por omisión es la de la compilación (DefaultAddress): https://cloud.sicrat.com en la de desarrollo y vacía en la
//     de producción mientras esa nube no exista (address_development.go y address_production.go, con las mismas
//     etiquetas que licensing/trust_development.go y trust_production.go; RESPUESTAS §3.6).
//   - Siempre https. La única excepción es una nube local de pruebas (http://localhost:8710), solo en una dirección de
//     loopback y solo en la compilación de desarrollo (contrato 2.1).

import (
	"errors"
	"net"
	"net/url"
	"strings"

	"local/ad-el-pos/server/internal/cloudsync/contract"
)

// Errores de NormalizeBaseURL.
var (
	// ErrAddressRequired: no se escribió una dirección y la compilación no trae una (la de producción).
	ErrAddressRequired = errors.New("falta la dirección de ADEL POS Cloud")
	// ErrAddressInvalid: la dirección no es una dirección https válida (o http de loopback en desarrollo).
	ErrAddressInvalid = errors.New("la dirección de ADEL POS Cloud no es válida")
)

// NormalizeBaseURL convierte lo que escribió el usuario (o, si viene vacío, la dirección de la compilación) en la
// dirección base de la API, terminada en /api/v1: «https://cloud.sicrat.com» y «https://cloud.sicrat.com/api/v1/» dan
// «https://cloud.sicrat.com/api/v1». Rechaza usuario y contraseña, consulta, fragmento y cualquier esquema que no sea
// https (salvo http de loopback en la compilación de desarrollo). Etapa N3 (revisión R-2): quita el puerto normal del
// esquema (:443 con https, :80 con http), como el host de los mensajes firmados (contract.HostFromBaseURL): dos formas
// de escribir la misma nube dan la misma dirección base.
func NormalizeBaseURL(input string) (string, error) {
	text := strings.TrimSpace(input)
	if text == "" {
		text = DefaultAddress
	}
	if text == "" {
		return "", ErrAddressRequired
	}
	parsed, err := url.Parse(text)
	if err != nil || parsed.Host == "" || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" ||
		parsed.Opaque != "" || strings.ContainsAny(text, " \t\r\n") {
		return "", ErrAddressInvalid
	}
	scheme := strings.ToLower(parsed.Scheme)
	switch scheme {
	case "https":
	case "http":
		if !plainLoopbackAllowed || !loopbackHost(parsed.Hostname()) {
			return "", ErrAddressInvalid
		}
	default:
		return "", ErrAddressInvalid
	}
	path := strings.TrimRight(parsed.Path, "/")
	if !strings.HasSuffix(path, contract.APIBasePathSuffix) {
		path += contract.APIBasePathSuffix
	}
	host := strings.ToLower(parsed.Host)
	if (scheme == "https" && strings.HasSuffix(host, ":443")) || (scheme == "http" && strings.HasSuffix(host, ":80")) {
		host = host[:strings.LastIndex(host, ":")]
	}
	normalized := &url.URL{Scheme: scheme, Host: host, Path: path}
	result := normalized.String()
	if _, err := contract.HostFromBaseURL(result); err != nil {
		return "", ErrAddressInvalid
	}
	if _, err := contract.HealthURL(result); err != nil {
		return "", ErrAddressInvalid
	}
	return result, nil
}

// LoopbackAddress dice si una dirección escrita es válida (NormalizeBaseURL, sin la de la compilación) y su host es de
// loopback: «localhost» o una IP de loopback. Etapa N3 (N3-D14): la única dirección que acepta ADEL_TEST_CLOUD_ADDRESS.
func LoopbackAddress(input string) bool {
	if strings.TrimSpace(input) == "" {
		return false
	}
	normalized, err := NormalizeBaseURL(input)
	if err != nil {
		return false
	}
	parsed, err := url.Parse(normalized)
	return err == nil && loopbackHost(parsed.Hostname())
}

// loopbackHost: «localhost» o una IP de loopback.
func loopbackHost(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
