package contract

// La clave de conexión (contrato, sección 5.1): el texto que el dueño captura una sola vez para vincular la
// instalación con una sucursal. AD-EL POS no genera claves: solo las normaliza antes de firmarlas.

import "strings"

// LinkCodePrefix es el prefijo fijo de toda clave de conexión.
const LinkCodePrefix = "CLD"

// linkCodeAlphabet es el alfabeto base32 de Crockford: los dígitos y las mayúsculas sin I, L, O ni U.
const linkCodeAlphabet = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"

// linkCodeLength es el número de caracteres de azar de la clave (12 × 5 = 60 bits).
const linkCodeLength = 12

// NormalizeLinkCode lleva una clave, tal como la escribió una persona, a su forma normalizada: «CLD» y 12
// caracteres, sin guiones (15 en total). Es la forma que se firma (su SHA-256) y la que compara la nube.
//
// Pasos, en el orden del contrato:
//
//  1. las letras a–z pasan a mayúsculas;
//  2. se quitan los espacios, los tabuladores, los saltos de línea y los guiones;
//  3. el texto debe empezar con «CLD» y medir 15 caracteres;
//  4. en los 12 que siguen al prefijo, «O» pasa a «0», e «I» y «L» a «1» (el prefijo no se transforma);
//  5. esos 12 deben ser del alfabeto de Crockford.
//
// El segundo valor es falso si la clave no es válida: el punto de venta lo puede decir sin llamar a la nube.
func NormalizeLinkCode(input string) (string, bool) {
	var cleaned strings.Builder
	for position := 0; position < len(input); position++ {
		char := input[position]
		switch {
		case char == ' ' || char == '\t' || char == '\n' || char == '\r' || char == '-':
			continue
		case char >= 'a' && char <= 'z':
			cleaned.WriteByte(char - 'a' + 'A')
		default:
			cleaned.WriteByte(char)
		}
	}
	text := cleaned.String()
	if len(text) != len(LinkCodePrefix)+linkCodeLength || !strings.HasPrefix(text, LinkCodePrefix) {
		return "", false
	}
	body := []byte(text[len(LinkCodePrefix):])
	for position, char := range body {
		switch char {
		case 'O':
			char = '0'
		case 'I', 'L':
			char = '1'
		}
		if strings.IndexByte(linkCodeAlphabet, char) < 0 {
			return "", false
		}
		body[position] = char
	}
	return LinkCodePrefix + string(body), true
}

// FormatLinkCode escribe una clave normalizada como se le muestra a una persona: «CLD-XXXX-XXXX-XXXX». Si la clave
// no está normalizada la devuelve sin cambios.
func FormatLinkCode(normalized string) string {
	if len(normalized) != len(LinkCodePrefix)+linkCodeLength || !strings.HasPrefix(normalized, LinkCodePrefix) {
		return normalized
	}
	body := normalized[len(LinkCodePrefix):]
	return LinkCodePrefix + "-" + body[0:4] + "-" + body[4:8] + "-" + body[8:12]
}

// LinkCodeHash es el SHA-256, en hexadecimal, de una clave normalizada: lo que va en el mensaje de vinculación.
func LinkCodeHash(normalized string) string {
	return SHA256Hex([]byte(normalized))
}
