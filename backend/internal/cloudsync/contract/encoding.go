package contract

// Codificaciones y formatos básicos del contrato (sección 2.2): base64url canónico, hashes en hexadecimal, UUID,
// instantes, fechas y horas, y los textos JSON.

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"time"
	"unicode/utf8"
)

// EmptyBodySHA256 es el SHA-256 de cero bytes: el último renglón del mensaje de una petición sin cuerpo (sección 6.2).
const EmptyBodySHA256 = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"

// EncodeBase64URL codifica en base64url sin relleno, la única forma que admite el contrato.
func EncodeBase64URL(raw []byte) string {
	return base64.RawURLEncoding.EncodeToString(raw)
}

// DecodeBase64URL decodifica base64url sin relleno y exige que sea canónico: al volver a codificar los bytes sale
// exactamente el mismo texto. El segundo valor es falso si no lo es.
func DecodeBase64URL(text string) ([]byte, bool) {
	raw, err := base64.RawURLEncoding.DecodeString(text)
	if err != nil {
		return nil, false
	}
	if base64.RawURLEncoding.EncodeToString(raw) != text {
		return nil, false
	}
	return raw, true
}

// SHA256Hex devuelve el SHA-256 de los datos en hexadecimal en minúsculas, como pide el contrato para todo hash.
func SHA256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// IsUUID dice si un texto es un UUID en minúsculas con guiones (8-4-4-4-12), de cualquier versión.
func IsUUID(text string) bool {
	if len(text) != 36 {
		return false
	}
	for position := 0; position < len(text); position++ {
		char := text[position]
		switch position {
		case 8, 13, 18, 23:
			if char != '-' {
				return false
			}
		default:
			if !isLowerHex(char) {
				return false
			}
		}
	}
	return true
}

// IsUUIDv4 dice si un texto es un UUID versión 4 en minúsculas: el formato de «server_id».
func IsUUIDv4(text string) bool {
	if !IsUUID(text) {
		return false
	}
	variant := text[19]
	return text[14] == '4' && (variant == '8' || variant == '9' || variant == 'a' || variant == 'b')
}

func isLowerHex(char byte) bool {
	return (char >= '0' && char <= '9') || (char >= 'a' && char <= 'f')
}

// instantLayout es el formato con que AD-EL POS escribe sus instantes: UTC, seis decimales fijos (microsegundos, la
// precisión de PostgreSQL) y «Z».
const instantLayout = "2006-01-02T15:04:05.000000Z"

// FormatInstant escribe un instante como lo pide el contrato: RFC 3339 en UTC, terminado en «Z», con seis decimales
// (2026-12-01T18:00:00.000000Z). Las fracciones menores a un microsegundo se descartan, como en PostgreSQL.
func FormatInstant(instant time.Time) string {
	return instant.UTC().Format(instantLayout)
}

// ParseInstant lee un instante del contrato: RFC 3339, en UTC, terminado en «Z» mayúscula, con «T» mayúscula y de 0 a
// 9 decimales. Rechaza cualquier otro desplazamiento («-06:00», «+00:00»), las fechas que no existen y el segundo 60.
func ParseInstant(text string) (time.Time, bool) {
	if len(text) < 20 || len(text) > 30 || text[len(text)-1] != 'Z' {
		return time.Time{}, false
	}
	for position := 0; position < 19; position++ {
		char := text[position]
		switch position {
		case 4, 7:
			if char != '-' {
				return time.Time{}, false
			}
		case 10:
			if char != 'T' {
				return time.Time{}, false
			}
		case 13, 16:
			if char != ':' {
				return time.Time{}, false
			}
		default:
			if char < '0' || char > '9' {
				return time.Time{}, false
			}
		}
	}
	fraction := text[19 : len(text)-1]
	if fraction != "" {
		if fraction[0] != '.' || len(fraction) < 2 {
			return time.Time{}, false
		}
		for _, char := range fraction[1:] {
			if char < '0' || char > '9' {
				return time.Time{}, false
			}
		}
	}
	// time.Parse comprueba que la fecha y la hora existan (mes 13, 30 de febrero, hora 25, segundo 60).
	instant, err := time.Parse(time.RFC3339Nano, text)
	if err != nil {
		return time.Time{}, false
	}
	return instant.UTC(), true
}

// dateLayout es el formato de las columnas «date».
const dateLayout = "2006-01-02"

// ValidDate dice si un texto es una fecha «AAAA-MM-DD» que existe.
func ValidDate(text string) bool {
	if len(text) != 10 {
		return false
	}
	_, err := time.Parse(dateLayout, text)
	return err == nil
}

// ValidTimeOfDay dice si un texto es una hora «hh:mm:ss» de 00:00:00 a 23:59:59.
func ValidTimeOfDay(text string) bool {
	if len(text) != 8 {
		return false
	}
	_, err := time.Parse("15:04:05", text)
	return err == nil
}

// appendJSONString agrega a dst un texto como cadena JSON. Escapa solo lo que JSON exige (las comillas, la diagonal
// invertida y los caracteres de control); lo demás va tal cual, en UTF-8. Un byte que no es UTF-8 válido se escribe
// como U+FFFD, igual que encoding/json: un lote con UTF-8 inválido se rechazaría completo (sección 8.1), y así un
// texto defectuoso nunca detiene el envío.
func appendJSONString(dst []byte, text string) []byte {
	const hexDigits = "0123456789abcdef"
	dst = append(dst, '"')
	start := 0
	for position := 0; position < len(text); {
		char := text[position]
		if char < utf8.RuneSelf {
			if char >= 0x20 && char != '"' && char != '\\' {
				position++
				continue
			}
			dst = append(dst, text[start:position]...)
			switch char {
			case '"':
				dst = append(dst, '\\', '"')
			case '\\':
				dst = append(dst, '\\', '\\')
			case '\n':
				dst = append(dst, '\\', 'n')
			case '\r':
				dst = append(dst, '\\', 'r')
			case '\t':
				dst = append(dst, '\\', 't')
			default:
				dst = append(dst, '\\', 'u', '0', '0', hexDigits[char>>4], hexDigits[char&0x0f])
			}
			position++
			start = position
			continue
		}
		decoded, size := utf8.DecodeRuneInString(text[position:])
		if decoded == utf8.RuneError && size == 1 {
			dst = append(dst, text[start:position]...)
			dst = append(dst, `�`...)
			position++
			start = position
			continue
		}
		position += size
	}
	dst = append(dst, text[start:]...)
	return append(dst, '"')
}
