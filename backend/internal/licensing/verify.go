package licensing

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"regexp"
	"strings"
	"time"
)

// Verificación de la licencia firmada (contrato §10), adaptada del verificador de referencia
// `contracts/licencias/v1/verify/license.go` (etiqueta v1.1.1). Conserva su orden de comprobaciones y sus
// códigos de rechazo, que los archivos de prueba usan como resultado esperado (vectors_test.go). Lo que
// cambia respecto de la referencia:
//
//   - los cupos se entregan como int (los valores van de 0 a 999);
//   - la regla de la revisión se separa en checkRevision para usarla con el historial guardado (store.go);
//   - openJWS también devuelve el kid, para que quien acepta un desbloqueo de hora pueda registrarlo.
//
// Las condiciones de las funciones (§4.1) están en features.go y el desbloqueo de hora (§9.3), en unlockverify.go.

// Valor de «typ» en el encabezado de la licencia firmada (contrato, sección 3).
const jwsType = "adelpos-lic+jws"

// ProductID es el producto de la licencia. Es fijo (contrato, sección 2).
const ProductID = "adel_pos"

// Motivos por los que se rechaza una licencia. El texto es estable: los archivos de prueba lo usan como
// resultado esperado, y las rutas de la licencia lo devuelven en `details.reason` (LICENSE_FILE_INVALID).
const (
	ErrMalformed          = "malformed_jws"
	ErrInvalidHeader      = "invalid_header"
	ErrUnknownKid         = "unknown_kid"
	ErrInvalidSignature   = "invalid_signature"
	ErrIncompatibleSchema = "incompatible_schema"
	ErrInvalidContent     = "invalid_content"
	ErrOtherProduct       = "other_product"
	ErrEnvironment        = "environment_mismatch"
	ErrOtherInstallation  = "other_installation"
	ErrStaleRevision      = "stale_revision"
)

// VerifyError dice por qué se rechazó una licencia. Code es uno de los motivos de arriba; Detail es
// técnico (para la bitácora), nunca contiene la licencia completa.
type VerifyError struct {
	Code   string
	Detail string
}

func (e *VerifyError) Error() string {
	if e.Detail == "" {
		return e.Code
	}
	return e.Code + ": " + e.Detail
}

func reject(code, detail string) error {
	return &VerifyError{Code: code, Detail: detail}
}

// Accepted es la revisión más alta que la instalación ya aceptó para una licencia.
type Accepted struct {
	LicenseID string
	Revision  int64
	SHA256    string
}

// Verifier reúne lo que hace falta para verificar una licencia sin internet.
//
// Keys contiene solo las llaves del entorno de esta versión: una versión de producción no incluye ninguna
// llave de pruebas, y al revés. Aunque las incluyera por error, el paso 3 exige además que la llave sea del
// entorno de la versión.
type Verifier struct {
	Environment  string
	Keys         map[string]TrustedKey
	Installation Installation
}

// License es el contenido de una licencia ya verificada (contrato, sección 4).
type License struct {
	SchemaVersion         string
	ProductID             string
	Environment           string
	LicenseID             string
	ActivationID          string
	ServerID              string
	InstallationPublicKey string
	LicenseeName          string
	LicenseType           string
	BillingPeriod         *string
	LicenseStatus         string
	StatusReason          *string
	LicenseRevision       int64
	IssuedAt              time.Time
	PeriodStartsAt        time.Time
	ExpiresAt             *time.Time
	GraceDays             int64
	UpdatesUntil          time.Time
	Plan                  Plan
	Limits                Limits
	Features              map[string]bool
	// FeatureTerms son las condiciones de las funciones (§4.1). En una licencia 1.0 está vacío aunque el
	// contenido traiga «feature_terms». Solo EvaluateFeature decide si una función está activa.
	FeatureTerms map[string]FeatureTerm

	// SHA256 del JWS completo, en hexadecimal: es lo que se guarda como revisión aceptada.
	SHA256 string
}

var (
	uuidPattern    = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
	uuidV4Pattern  = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	keyPattern     = regexp.MustCompile(`^[a-z][a-z0-9_]{1,63}$`)
	instantPattern = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(\.\d{1,9})?Z$`)
	controlPattern = regexp.MustCompile(`[\x00-\x1f\x7f]`)
)

// decodeBase64URL acepta solo base64url sin relleno y en su forma canónica.
func decodeBase64URL(text string) ([]byte, bool) {
	raw, err := base64.RawURLEncoding.Strict().DecodeString(text)
	if err != nil || base64.RawURLEncoding.EncodeToString(raw) != text {
		return nil, false
	}
	return raw, true
}

// encodeBase64URL es base64url sin relleno (contrato §3).
func encodeBase64URL(raw []byte) string {
	return base64.RawURLEncoding.EncodeToString(raw)
}

// openJWS aplica a un JWS Compact del contrato los pasos que no dependen de su contenido: tres segmentos en
// base64url, el encabezado exacto con el «typ» esperado, una llave de confianza para el entorno de esta
// versión y la firma Ed25519. Devuelve el kid, la llave que firmó y el contenido, que todavía hay que revisar.
//
// El «typ» separa las licencias de los desbloqueos de hora (§3): quien espera una licencia rechaza un
// desbloqueo, y al revés.
func (v Verifier) openJWS(jws, typ string) (string, TrustedKey, []byte, error) {
	// 1. Tres segmentos en base64url.
	segments := strings.Split(jws, ".")
	if len(segments) != 3 {
		return "", TrustedKey{}, nil, reject(ErrMalformed, "se esperaban tres segmentos")
	}
	headerJSON, okHeader := decodeBase64URL(segments[0])
	contentJSON, okContent := decodeBase64URL(segments[1])
	signature, okSignature := decodeBase64URL(segments[2])
	if !okHeader || !okContent || !okSignature || len(signature) != ed25519.SignatureSize {
		return "", TrustedKey{}, nil, reject(ErrMalformed, "base64url inválido")
	}

	// 2. Encabezado exacto: los mismos tres campos, en el mismo orden y nada más.
	var header struct {
		Kid string `json:"kid"`
	}
	if err := json.Unmarshal(headerJSON, &header); err != nil || header.Kid == "" {
		return "", TrustedKey{}, nil, reject(ErrInvalidHeader, "no se pudo leer el encabezado")
	}
	kidJSON, _ := json.Marshal(header.Kid)
	exact := `{"alg":"EdDSA","kid":` + string(kidJSON) + `,"typ":"` + typ + `"}`
	if string(headerJSON) != exact {
		return "", TrustedKey{}, nil, reject(ErrInvalidHeader, "el encabezado no es el del contrato")
	}

	// 3. La llave debe ser de confianza para el entorno de esta versión.
	key, known := v.Keys[header.Kid]
	if !known || key.Environment != v.Environment {
		return "", TrustedKey{}, nil, reject(ErrUnknownKid, header.Kid)
	}

	// 4. Firma Ed25519 sobre «encabezado.contenido», tal como llegaron.
	if !ed25519.Verify(key.PublicKey, []byte(segments[0]+"."+segments[1]), signature) {
		return "", TrustedKey{}, nil, reject(ErrInvalidSignature, "")
	}
	return header.Kid, key, contentJSON, nil
}

// Verify aplica, en orden, las comprobaciones de la sección 10 del contrato. Devuelve la licencia solo si
// todas pasan; quien llama la guarda junto con su revisión aceptada.
//
// accepted es la revisión aceptada antes para esa misma licencia, o nil si no hay ninguna. Si pertenece a
// otra licencia no se toma en cuenta.
func (v Verifier) Verify(jws string, accepted *Accepted) (*License, error) {
	license, err := v.verifyContent(jws)
	if err != nil {
		return nil, err
	}
	if err := checkRevision(license, accepted); err != nil {
		return nil, err
	}
	return license, nil
}

// verifyContent son los pasos 1 a 7: todo salvo la regla de la revisión.
func (v Verifier) verifyContent(jws string) (*License, error) {
	// 1 a 4. Encabezado exacto de una licencia, llave de confianza y firma.
	_, key, contentJSON, err := v.openJWS(jws, jwsType)
	if err != nil {
		return nil, err
	}

	// 5. Contenido de la sección 4.
	license, err := parseContent(contentJSON)
	if err != nil {
		return nil, err
	}
	license.SHA256 = licenseSHA256(jws)

	// 6. El entorno del contenido es el de la llave que firmó.
	if license.Environment != key.Environment {
		return nil, reject(ErrEnvironment, license.Environment)
	}

	// 7. La licencia es de esta computadora: misma identidad y misma llave.
	if license.ServerID != v.Installation.ServerID || license.InstallationPublicKey != v.Installation.PublicKey {
		return nil, reject(ErrOtherInstallation, "")
	}
	return license, nil
}

// checkRevision es el paso 8: la revisión nunca retrocede. Una revisión igual solo vale si es idéntica
// byte por byte. Esta regla rechaza los retrocesos también entre activaciones distintas; después de una
// transferencia, la computadora nueva acepta su primera revisión aunque tenga un número alto.
func checkRevision(license *License, accepted *Accepted) error {
	if accepted == nil || accepted.LicenseID != license.LicenseID {
		return nil
	}
	if license.LicenseRevision < accepted.Revision {
		return reject(ErrStaleRevision, "revisión menor que la aceptada")
	}
	if license.LicenseRevision == accepted.Revision && license.SHA256 != accepted.SHA256 {
		return reject(ErrStaleRevision, "misma revisión con otro contenido")
	}
	return nil
}

// licenseSHA256 es el SHA-256 del JWS completo, en hexadecimal.
func licenseSHA256(jws string) string {
	sum := sha256.Sum256([]byte(jws))
	return hex.EncodeToString(sum[:])
}

// parseContent comprueba que el contenido cumpla la sección 4: todos los campos obligatorios, con su tipo
// y su formato. Los campos adicionales desconocidos se ignoran. Acepta la 1.0 y la 1.1 (cualquier versión que
// empiece con «1.»): una licencia ya activada con la 1.0 sigue valiendo al actualizar AD-EL POS.
func parseContent(contentJSON []byte) (*License, error) {
	var fields map[string]json.RawMessage
	decoder := json.NewDecoder(bytes.NewReader(contentJSON))
	if err := decoder.Decode(&fields); err != nil || fields == nil {
		return nil, reject(ErrInvalidContent, "el contenido no es un objeto JSON")
	}
	reader := contentReader{fields: fields}
	license := &License{}

	// Una versión que no empieza con «1.» es incompatible, antes de mirar lo demás.
	license.SchemaVersion = reader.text("schema_version")
	if reader.err == nil && !strings.HasPrefix(license.SchemaVersion, "1.") {
		return nil, reject(ErrIncompatibleSchema, license.SchemaVersion)
	}
	license.ProductID = reader.text("product_id")
	if reader.err == nil && license.ProductID != ProductID {
		return nil, reject(ErrOtherProduct, license.ProductID)
	}

	license.Environment = reader.oneOf("environment", "test", "production")
	license.LicenseID = reader.matching("license_id", uuidPattern)
	license.ActivationID = reader.matching("activation_id", uuidPattern)
	license.ServerID = reader.matching("server_id", uuidV4Pattern)
	license.InstallationPublicKey = reader.publicKey("installation_public_key")
	license.LicenseeName = reader.name("licensee_name")
	license.LicenseType = reader.oneOf("license_type", "perpetual", "subscription", "trial")
	license.BillingPeriod = reader.optionalOneOf("billing_period", "monthly", "quarterly", "semiannual", "annual")
	license.LicenseStatus = reader.oneOf("license_status", "active", "revoked")
	license.StatusReason = reader.optionalOneOf("status_reason", ReasonTransferred, ReasonDeactivated, ReasonRevoked)
	license.LicenseRevision = reader.integer("license_revision", 1, 1<<53)
	license.IssuedAt = reader.instant("issued_at")
	license.PeriodStartsAt = reader.instant("period_starts_at")
	license.ExpiresAt = reader.optionalInstant("expires_at")
	license.GraceDays = reader.integer("grace_days", 0, 5)
	license.UpdatesUntil = reader.instant("updates_until")
	license.Plan = reader.plan("plan")
	license.Limits = reader.limits("limits")
	license.Features = reader.features("features")
	// Condiciones de las funciones (§4.1). En la 1.0 no existen: «feature_terms» se trata como vacío aunque
	// llegue. Desde la 1.1 es obligatorio y debe ser un objeto (si falta, es null o es una lista, la licencia se
	// rechaza), pero lo que tenga adentro no la rechaza: una condición con problemas solo deja inactiva su
	// función. La comparación es exacta, como en la referencia: «1.10» o «1.2» ya exigen el campo.
	if license.SchemaVersion == "1.0" {
		license.FeatureTerms = map[string]FeatureTerm{}
	} else {
		license.FeatureTerms = reader.featureTerms("feature_terms")
	}
	if reader.err != nil {
		return nil, reader.err
	}

	// Reglas que dependen del tipo y del estado.
	switch license.LicenseType {
	case "perpetual":
		if license.BillingPeriod != nil || license.ExpiresAt != nil || license.GraceDays != 0 {
			return nil, reject(ErrInvalidContent, "una perpetua no vence ni tiene periodo de cobro ni tolerancia")
		}
	case "subscription":
		if license.BillingPeriod == nil || license.ExpiresAt == nil || license.GraceDays != 5 {
			return nil, reject(ErrInvalidContent, "una suscripción lleva periodo, vencimiento y 5 días de tolerancia")
		}
	case "trial":
		if license.BillingPeriod != nil || license.ExpiresAt == nil || license.GraceDays != 0 {
			return nil, reject(ErrInvalidContent, "una prueba vence, sin periodo de cobro y sin tolerancia")
		}
	}
	if (license.LicenseStatus == "active") != (license.StatusReason == nil) {
		return nil, reject(ErrInvalidContent, "el motivo va solo en las licencias revocadas")
	}
	return license, nil
}

// contentReader lee los campos uno por uno y conserva el primer error.
type contentReader struct {
	fields map[string]json.RawMessage
	err    error
}

func (r *contentReader) fail(field string) {
	if r.err == nil {
		r.err = reject(ErrInvalidContent, field)
	}
}

// raw devuelve el valor de un campo obligatorio.
func (r *contentReader) raw(field string) (json.RawMessage, bool) {
	value, present := r.fields[field]
	if !present {
		r.fail(field)
		return nil, false
	}
	return value, true
}

func isNull(value json.RawMessage) bool {
	return string(bytes.TrimSpace(value)) == "null"
}

func (r *contentReader) text(field string) string {
	value, present := r.raw(field)
	if !present {
		return ""
	}
	var text string
	if isNull(value) || json.Unmarshal(value, &text) != nil {
		r.fail(field)
		return ""
	}
	return text
}

func (r *contentReader) oneOf(field string, allowed ...string) string {
	text := r.text(field)
	for _, candidate := range allowed {
		if text == candidate {
			return text
		}
	}
	r.fail(field)
	return ""
}

// optionalOneOf admite null además de los valores indicados.
func (r *contentReader) optionalOneOf(field string, allowed ...string) *string {
	value, present := r.raw(field)
	if !present || isNull(value) {
		return nil
	}
	text := r.oneOf(field, allowed...)
	if text == "" {
		return nil
	}
	return &text
}

func (r *contentReader) matching(field string, pattern *regexp.Regexp) string {
	text := r.text(field)
	if !pattern.MatchString(text) {
		r.fail(field)
		return ""
	}
	return text
}

func (r *contentReader) publicKey(field string) string {
	text := r.text(field)
	raw, canonical := decodeBase64URL(text)
	if !canonical || len(raw) != ed25519.PublicKeySize {
		r.fail(field)
		return ""
	}
	return text
}

// name es un texto de 1 a 190 caracteres, sin caracteres de control y que no esté en blanco.
func (r *contentReader) name(field string) string {
	text := r.text(field)
	if strings.TrimSpace(text) == "" || len([]rune(text)) > 190 || controlPattern.MatchString(text) {
		r.fail(field)
		return ""
	}
	return text
}

// integer exige un número JSON entero dentro del rango. Un texto como "3" no vale.
func (r *contentReader) integer(field string, minimum, maximum int64) int64 {
	value, present := r.raw(field)
	if !present {
		return 0
	}
	var number json.Number
	decoder := json.NewDecoder(bytes.NewReader(value))
	decoder.UseNumber()
	if isNull(value) || bytes.HasPrefix(bytes.TrimSpace(value), []byte(`"`)) || decoder.Decode(&number) != nil {
		r.fail(field)
		return 0
	}
	integer, err := number.Int64()
	if err != nil || integer < minimum || integer > maximum {
		r.fail(field)
		return 0
	}
	return integer
}

// instant acepta solo UTC terminado en «Z», con 0 a 9 decimales. Nunca una hora con desfase.
func (r *contentReader) instant(field string) time.Time {
	text := r.text(field)
	if !instantPattern.MatchString(text) {
		r.fail(field)
		return time.Time{}
	}
	instant, err := time.Parse(time.RFC3339Nano, text)
	if err != nil {
		r.fail(field)
		return time.Time{}
	}
	return instant.UTC()
}

func (r *contentReader) optionalInstant(field string) *time.Time {
	value, present := r.raw(field)
	if !present || isNull(value) {
		return nil
	}
	instant := r.instant(field)
	return &instant
}

// object devuelve un lector de los campos de un objeto anidado.
func (r *contentReader) object(field string) (*contentReader, bool) {
	value, present := r.raw(field)
	if !present {
		return nil, false
	}
	var fields map[string]json.RawMessage
	if isNull(value) || json.Unmarshal(value, &fields) != nil || fields == nil {
		r.fail(field)
		return nil, false
	}
	return &contentReader{fields: fields}, true
}

func (r *contentReader) plan(field string) Plan {
	inner, ok := r.object(field)
	if !ok {
		return Plan{}
	}
	plan := Plan{PlanID: inner.matching("plan_id", keyPattern), Name: inner.name("name")}
	custom, present := inner.raw("custom")
	if !present || json.Unmarshal(custom, &plan.Custom) != nil || isNull(custom) {
		inner.fail("custom")
	}
	if inner.err != nil {
		r.fail(field)
	}
	return plan
}

// limits: enteros de 0 a 999. En V1 no existe «sin límite».
func (r *contentReader) limits(field string) Limits {
	inner, ok := r.object(field)
	if !ok {
		return Limits{}
	}
	limits := Limits{
		CashRegisters:   int(inner.integer("cash_registers", 0, 999)),
		OrderTakers:     int(inner.integer("order_takers", 0, 999)),
		KitchenDisplays: int(inner.integer("kitchen_displays", 0, 999)),
	}
	if inner.err != nil {
		r.fail(field)
	}
	return limits
}

// features: objeto «clave → true». Un valor distinto de true rechaza la licencia, también en la 1.1. El cliente
// conserva las claves, conozca o no la función; quien las usa ignora las que no conoce, sin habilitarlas para
// nada (en AD-EL POS solo cuenta lo que diga EvaluateFeature).
func (r *contentReader) features(field string) map[string]bool {
	inner, ok := r.object(field)
	if !ok {
		return nil
	}
	features := make(map[string]bool, len(inner.fields))
	for key, value := range inner.fields {
		if !keyPattern.MatchString(key) || string(bytes.TrimSpace(value)) != "true" {
			r.fail(field)
			return nil
		}
		features[key] = true
	}
	return features
}
