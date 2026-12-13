package contract

// Pruebas de vectores (guía 15.1): las secciones de contracts/nube/v1/fixtures/vectors.json que no necesitan un
// servidor, byte por byte, con el código de AD-EL POS. Las firmas con licensing.SignProof están en signing_test.go
// (otro paquete de prueba, para importar licensing).

import (
	"bytes"
	"compress/gzip"
	"crypto/ed25519"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// vectorsFile es la parte de vectors.json que usan estas pruebas.
type vectorsFile struct {
	FixtureVersion string `json:"fixture_version"`
	Environment    string `json:"environment"`
	Host           string `json:"host"`
	Installations  []struct {
		Name      string `json:"name"`
		ServerID  string `json:"server_id"`
		SeedHex   string `json:"seed_hex"`
		PublicKey string `json:"public_key"`
	} `json:"installations"`
	Licenses []struct {
		Name   string `json:"name"`
		JWS    string `json:"jws"`
		SHA256 string `json:"sha256"`
	} `json:"licenses"`
	LinkCodeNormalization []struct {
		Name       string  `json:"name"`
		Input      string  `json:"input"`
		Valid      bool    `json:"valid"`
		Normalized *string `json:"normalized"`
		Display    *string `json:"display"`
		SHA256     *string `json:"sha256"`
	} `json:"link_code_normalization"`
	LinkProofs        []vectorLinkProof     `json:"link_proofs"`
	AutoLinkProofs    []vectorAutoLinkProof `json:"auto_link_proofs"`
	RequestSignatures []struct {
		Name               string `json:"name"`
		DecompressedSHA256 string `json:"decompressed_sha256"`
		DecompressedText   string `json:"decompressed_text"`
		BodyText           string `json:"body_text"`
		Message            string `json:"message"`
		Signature          string `json:"signature"`
		Valid              bool   `json:"valid"`
		Installation       string `json:"installation"`
		vectorRequest
	} `json:"request_signatures"`
	SignatureNegative []struct {
		Name            string           `json:"name"`
		Kind            string           `json:"kind"`
		SignedMessage   string           `json:"signed_message"`
		SignerPublicKey string           `json:"signer_public_key"`
		Presented       *vectorRequest   `json:"presented"`
		PresentedLink   *vectorLinkProof `json:"presented_link"`
		Message         string           `json:"message"`
		PublicKey       string           `json:"public_key"`
		Signature       string           `json:"signature"`
		Valid           bool             `json:"valid"`
	} `json:"signature_negative"`
	DecimalCases []struct {
		Name       string          `json:"name"`
		Value      json.RawMessage `json:"value"`
		Precision  int             `json:"precision"`
		Scale      int             `json:"scale"`
		Valid      bool            `json:"valid"`
		Normalized *string         `json:"normalized"`
	} `json:"decimal_cases"`
	BatchEnvelopes []struct {
		Name             string          `json:"name"`
		Body             json.RawMessage `json:"body"`
		BodyText         string          `json:"body_text"`
		RecordsGenerated *struct {
			Count    int             `json:"count"`
			Template json.RawMessage `json:"template"`
		} `json:"records_generated"`
		Valid bool   `json:"valid"`
		Field string `json:"field"`
	} `json:"batch_envelopes"`
	RecordCases []vectorRecordCase `json:"record_cases"`
	ClockCases  []struct {
		Name             string `json:"name"`
		POSTime          string `json:"pos_time"`
		ServerTime       string `json:"server_time"`
		ThresholdSeconds int64  `json:"threshold_seconds"`
		SkewSeconds      int64  `json:"skew_seconds"`
		Warning          bool   `json:"warning"`
	} `json:"clock_cases"`
}

type vectorLinkProof struct {
	Name                  string `json:"name"`
	Environment           string `json:"environment"`
	Host                  string `json:"host"`
	ChallengeID           string `json:"challenge_id"`
	Nonce                 string `json:"nonce"`
	Installation          string `json:"installation"`
	ServerID              string `json:"server_id"`
	InstallationPublicKey string `json:"installation_public_key"`
	LinkCode              string `json:"link_code"`
	LinkCodeNormalized    string `json:"link_code_normalized"`
	LinkCodeSHA256        string `json:"link_code_sha256"`
	License               string `json:"license"`
	LicenseJWSSHA256      string `json:"license_jws_sha256"`
	POSTime               string `json:"pos_time"`
	Message               string `json:"message"`
	MessageSHA256         string `json:"message_sha256"`
	Proof                 string `json:"proof"`
	Valid                 bool   `json:"valid"`
}

// vectorAutoLinkProof es un caso de «auto_link_proofs» (versión 1.1.0): la prueba de posesión de la consulta
// (route «check») o de la vinculación automática (route «link»), con el mensaje que la nube arma con lo que recibe.
type vectorAutoLinkProof struct {
	Name                  string `json:"name"`
	Route                 string `json:"route"`
	Environment           string `json:"environment"`
	Host                  string `json:"host"`
	ChallengeID           string `json:"challenge_id"`
	Nonce                 string `json:"nonce"`
	Installation          string `json:"installation"`
	ServerID              string `json:"server_id"`
	InstallationPublicKey string `json:"installation_public_key"`
	License               string `json:"license"`
	LicenseJWSSHA256      string `json:"license_jws_sha256"`
	POSTime               string `json:"pos_time"`
	Message               string `json:"message"`
	MessageSHA256         string `json:"message_sha256"`
	Proof                 string `json:"proof"`
	Valid                 bool   `json:"valid"`
}

// message arma, con los armadores de AD-EL POS, el mensaje de la ruta del caso con los datos que se presentan.
func (proof vectorAutoLinkProof) message(t *testing.T, licenses map[string]string) []byte {
	t.Helper()
	jws, found := licenses[proof.License]
	if !found {
		t.Fatalf("%s: falta la licencia %s", proof.Name, proof.License)
	}
	fields := AutoLinkProof{
		Environment:           proof.Environment,
		Host:                  proof.Host,
		ChallengeID:           proof.ChallengeID,
		Nonce:                 proof.Nonce,
		ServerID:              proof.ServerID,
		InstallationPublicKey: proof.InstallationPublicKey,
		LicenseJWS:            jws,
		POSTime:               proof.POSTime,
	}
	var message []byte
	var err error
	switch proof.Route {
	case "check":
		message, err = AutoLinkCheckMessage(fields)
	case "link":
		message, err = AutoLinkMessage(fields)
	default:
		t.Fatalf("%s: ruta desconocida %q", proof.Name, proof.Route)
	}
	if err != nil {
		t.Fatalf("%s: %v", proof.Name, err)
	}
	return message
}

// vectorRequest es una petición firmada tal como viaja.
type vectorRequest struct {
	Environment           string  `json:"environment"`
	Host                  string  `json:"host"`
	Method                string  `json:"method"`
	Path                  string  `json:"path"`
	ContentEncoding       *string `json:"content_encoding"`
	ChallengeID           string  `json:"challenge_id"`
	Nonce                 string  `json:"nonce"`
	ServerID              string  `json:"server_id"`
	InstallationPublicKey string  `json:"installation_public_key"`
	POSTime               string  `json:"pos_time"`
	BodyBase64URL         string  `json:"body_base64url"`
	BodySHA256            string  `json:"body_sha256"`
}

type vectorRecordCase struct {
	Name            string          `json:"name"`
	Record          json.RawMessage `json:"record"`
	KnownType       bool            `json:"known_type"`
	Result          string          `json:"result"`
	Problem         *string         `json:"problem"`
	Column          *string         `json:"column"`
	CanonicalSHA256 string          `json:"canonical_sha256"`
	Canonical       string          `json:"canonical"`
	DroppedColumns  []string        `json:"dropped_columns"`
}

// signed convierte la petición de un vector en los datos del mensaje de AD-EL POS.
func (request vectorRequest) signed(t *testing.T) SignedRequest {
	t.Helper()
	body, ok := DecodeBase64URL(request.BodyBase64URL)
	if !ok {
		t.Fatal("body_base64url no es base64url canónico")
	}
	encoding := ""
	if request.ContentEncoding != nil {
		encoding = *request.ContentEncoding
	}
	return SignedRequest{
		Environment:           request.Environment,
		Host:                  request.Host,
		Method:                request.Method,
		Path:                  request.Path,
		ContentEncoding:       encoding,
		ChallengeID:           request.ChallengeID,
		Nonce:                 request.Nonce,
		ServerID:              request.ServerID,
		InstallationPublicKey: request.InstallationPublicKey,
		POSTime:               request.POSTime,
		Body:                  body,
	}
}

func (proof vectorLinkProof) proof(t *testing.T, licenses map[string]string) LinkProof {
	t.Helper()
	normalized, ok := NormalizeLinkCode(proof.LinkCode)
	if !ok {
		t.Fatalf("%s: la clave no se normaliza", proof.Name)
	}
	jws, found := licenses[proof.License]
	if !found {
		t.Fatalf("%s: falta la licencia %s", proof.Name, proof.License)
	}
	return LinkProof{
		Environment:           proof.Environment,
		Host:                  proof.Host,
		ChallengeID:           proof.ChallengeID,
		Nonce:                 proof.Nonce,
		ServerID:              proof.ServerID,
		InstallationPublicKey: proof.InstallationPublicKey,
		LinkCode:              normalized,
		LicenseJWS:            jws,
		POSTime:               proof.POSTime,
	}
}

func loadVectors(t *testing.T) *vectorsFile {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(contractDirectory, "fixtures", "vectors.json"))
	if err != nil {
		t.Fatalf("no se pudo leer vectors.json: %v", err)
	}
	var vectors vectorsFile
	if err := json.Unmarshal(raw, &vectors); err != nil {
		t.Fatalf("vectors.json no es JSON válido: %v", err)
	}
	if vectors.FixtureVersion != ContractVersion {
		t.Fatalf("vectors.json es de la versión %q y el paquete implementa la %q", vectors.FixtureVersion, ContractVersion)
	}
	return &vectors
}

func (vectors *vectorsFile) licenseMap(t *testing.T) map[string]string {
	t.Helper()
	licenses := map[string]string{}
	for _, license := range vectors.Licenses {
		if SHA256Hex([]byte(license.JWS)) != license.SHA256 {
			t.Errorf("licencia %s: el SHA-256 no coincide", license.Name)
		}
		licenses[license.Name] = license.JWS
	}
	return licenses
}

func verify(publicKey string, signature string, message []byte) bool {
	key, okKey := DecodeBase64URL(publicKey)
	raw, okSignature := DecodeBase64URL(signature)
	if !okKey || !okSignature || len(key) != ed25519.PublicKeySize || len(raw) != ed25519.SignatureSize {
		return false
	}
	return ed25519.Verify(ed25519.PublicKey(key), message, raw)
}

// Sección 1: la clave de conexión, escrita de varias formas.
func TestVectorsLinkCodeNormalization(t *testing.T) {
	vectors := loadVectors(t)
	if len(vectors.LinkCodeNormalization) == 0 {
		t.Fatal("la sección está vacía")
	}
	for _, current := range vectors.LinkCodeNormalization {
		normalized, valid := NormalizeLinkCode(current.Input)
		if valid != current.Valid {
			t.Errorf("%s: válida=%t, esperado %t", current.Name, valid, current.Valid)
			continue
		}
		if !valid {
			continue
		}
		if normalized != *current.Normalized || FormatLinkCode(normalized) != *current.Display || LinkCodeHash(normalized) != *current.SHA256 {
			t.Errorf("%s: %q %q %q", current.Name, normalized, FormatLinkCode(normalized), LinkCodeHash(normalized))
		}
		if again, ok := NormalizeLinkCode(*current.Display); !ok || again != normalized {
			t.Errorf("%s: la forma mostrada no se normaliza a la misma clave", current.Name)
		}
	}
}

// Sección 2: el mensaje de vinculación que arma AD-EL POS es el del vector, byte por byte, y la prueba verifica solo
// en los casos válidos.
func TestVectorsLinkProofs(t *testing.T) {
	vectors := loadVectors(t)
	licenses := vectors.licenseMap(t)
	valid := 0
	for _, current := range vectors.LinkProofs {
		proof := current.proof(t, licenses)
		if proof.LinkCode != current.LinkCodeNormalized || LinkCodeHash(proof.LinkCode) != current.LinkCodeSHA256 {
			t.Errorf("%s: la clave normalizada o su SHA-256 no coinciden", current.Name)
		}
		if SHA256Hex([]byte(proof.LicenseJWS)) != current.LicenseJWSSHA256 {
			t.Errorf("%s: el SHA-256 de la licencia no coincide", current.Name)
		}
		message, err := LinkMessage(proof)
		if err != nil {
			t.Fatalf("%s: %v", current.Name, err)
		}
		if string(message) != current.Message || SHA256Hex(message) != current.MessageSHA256 {
			t.Errorf("%s: el mensaje no coincide:\n%s\nesperado:\n%s", current.Name, message, current.Message)
		}
		if len(strings.Split(string(message), "\n")) != LinkMessageLines || !strings.HasPrefix(string(message), LinkMessagePrefix+"\n") {
			t.Errorf("%s: el mensaje no tiene sus diez renglones", current.Name)
		}
		if verify(current.InstallationPublicKey, current.Proof, message) != current.Valid {
			t.Errorf("%s: la verificación debía dar %t", current.Name, current.Valid)
		}
		if current.Valid {
			valid++
		}
	}
	if valid != 3 || len(vectors.LinkProofs) != 6 {
		t.Errorf("se esperaban 3 pruebas válidas de 6 (válidas: %d de %d)", valid, len(vectors.LinkProofs))
	}
}

// Sección «auto_link_proofs» (versión 1.1.0, contrato 5 bis.4): los mensajes de la consulta y de la vinculación
// automática que arma AD-EL POS son los del vector, byte por byte (con su SHA-256), con nueve renglones y el prefijo de
// su ruta, y la prueba verifica solo en los 3 casos válidos. Los 5 inválidos son firmas auténticas hechas para otra
// cosa (la otra ruta, la vinculación con clave, otra llave u otra licencia): contra el mensaje que se presenta, fallan.
func TestVectorsAutoLinkProofs(t *testing.T) {
	vectors := loadVectors(t)
	licenses := vectors.licenseMap(t)
	expected := map[string]bool{
		"check_installation_a":         true,
		"link_installation_a":          true,
		"link_installation_b":          true,
		"check_signature_used_to_link": false,
		"link_signature_used_to_check": false,
		"manual_link_signature_used":   false,
		"signed_by_another_key":        false,
		"signed_for_another_license":   false,
	}
	if len(vectors.AutoLinkProofs) != len(expected) {
		t.Fatalf("auto_link_proofs trae %d casos y se esperaban %d", len(vectors.AutoLinkProofs), len(expected))
	}
	valid := 0
	for _, current := range vectors.AutoLinkProofs {
		want, known := expected[current.Name]
		if !known {
			t.Errorf("%s: caso desconocido", current.Name)
			continue
		}
		if current.Valid != want {
			t.Errorf("%s: el vector dice valid=%t y se esperaba %t", current.Name, current.Valid, want)
		}
		if current.Environment != vectors.Environment || current.Host != vectors.Host {
			t.Errorf("%s: el entorno o el host no son los de los vectores", current.Name)
		}
		if SHA256Hex([]byte(licenses[current.License])) != current.LicenseJWSSHA256 {
			t.Errorf("%s: el SHA-256 de la licencia no coincide", current.Name)
		}
		message := current.message(t, licenses)
		if string(message) != current.Message || SHA256Hex(message) != current.MessageSHA256 {
			t.Errorf("%s: el mensaje no coincide:\n%s\nesperado:\n%s", current.Name, message, current.Message)
		}
		lines := strings.Split(string(message), "\n")
		prefix := AutoLinkMessagePrefix
		if current.Route == "check" {
			prefix = AutoLinkCheckMessagePrefix
		}
		if len(lines) != AutoLinkMessageLines || lines[0] != prefix {
			t.Errorf("%s: el mensaje no tiene sus nueve renglones con %s", current.Name, prefix)
		}
		if lines[5] != current.ServerID || lines[6] != current.InstallationPublicKey {
			t.Errorf("%s: el par no está en los renglones 6 y 7", current.Name)
		}
		if verify(current.InstallationPublicKey, current.Proof, message) != current.Valid {
			t.Errorf("%s: la verificación debía dar %t", current.Name, current.Valid)
		}
		if current.Valid {
			valid++
		}
	}
	if valid != 3 {
		t.Errorf("se esperaban 3 pruebas válidas (válidas: %d)", valid)
	}
	// Con los mismos datos, la consulta y la vinculación solo difieren en el primer renglón, y ninguna es el mensaje de
	// vincular con clave.
	fields := AutoLinkProof{
		Environment: EnvironmentTest, Host: "cloud.sicrat.com", ChallengeID: "c28a0539-49a9-4984-a874-2d0110ac6f0e",
		Nonce: "ms5cGMRlnO4k5Q7pxka-soStXFwoSlWKH0oSzlVRdsc", ServerID: "22222222-2222-4222-8222-222222222222",
		InstallationPublicKey: "QBDclj1ZjqhgQl7bGqAcZppsXkiD6Da4oeGCVepMWYw", LicenseJWS: "x", POSTime: "2026-12-01T18:00:00.000000Z",
	}
	check, errCheck := AutoLinkCheckMessage(fields)
	link, errLink := AutoLinkMessage(fields)
	if errCheck != nil || errLink != nil {
		t.Fatal(errCheck, errLink)
	}
	if strings.SplitN(string(check), "\n", 2)[1] != strings.SplitN(string(link), "\n", 2)[1] || string(check) == string(link) {
		t.Error("la consulta y la vinculación deben diferir solo en el primer renglón")
	}
}

// Sección 3: las peticiones firmadas (estado, lote sin y con gzip, licencia y desvinculación).
func TestVectorsRequestSignatures(t *testing.T) {
	vectors := loadVectors(t)
	seen := map[string]bool{}
	for _, current := range vectors.RequestSignatures {
		request := current.signed(t)
		if SHA256Hex(request.Body) != current.BodySHA256 {
			t.Errorf("%s: el SHA-256 del cuerpo no coincide", current.Name)
		}
		message, err := RequestMessage(request)
		if err != nil {
			t.Fatalf("%s: %v", current.Name, err)
		}
		if string(message) != current.Message {
			t.Errorf("%s: el mensaje no coincide:\n%s\nesperado:\n%s", current.Name, message, current.Message)
		}
		if len(strings.Split(string(message), "\n")) != RequestMessageLines {
			t.Errorf("%s: el mensaje no tiene sus doce renglones", current.Name)
		}
		if !current.Valid || !verify(current.InstallationPublicKey, current.Signature, message) {
			t.Errorf("%s: la firma debía ser válida", current.Name)
		}
		seen[current.Method+" "+current.Path+" "+request.ContentEncoding] = true
		if len(request.Body) == 0 && !strings.HasSuffix(string(message), "\n"+EmptyBodySHA256) {
			t.Errorf("%s: sin cuerpo, el último renglón es el SHA-256 de cero bytes", current.Name)
		}
		if request.ContentEncoding == GzipContentEncoding {
			reader, err := gzip.NewReader(bytes.NewReader(request.Body))
			if err != nil {
				t.Fatalf("%s: el cuerpo no es gzip: %v", current.Name, err)
			}
			plain, err := io.ReadAll(reader)
			if err != nil {
				t.Fatal(err)
			}
			if string(plain) != current.DecompressedText || SHA256Hex(plain) != current.DecompressedSHA256 {
				t.Errorf("%s: el contenido descomprimido no coincide", current.Name)
			}
			if _, problem := ParseBatch(plain); problem != nil {
				t.Errorf("%s: el lote descomprimido no es válido: %v", current.Name, problem)
			}
		}
	}
	for _, expected := range []string{
		"GET /api/v1/status ", "POST /api/v1/batches ", "POST /api/v1/batches gzip", "PUT /api/v1/license ", "POST /api/v1/unlink ",
	} {
		if !seen[expected] {
			t.Errorf("falta el caso %q", expected)
		}
	}
}

// Sección 4: firmas auténticas presentadas en otro contexto. El mensaje que arma AD-EL POS con los datos que llegan
// cambia con cada campo alterado (cuerpo, ruta, método, compresión, entorno, host, par, desafío u hora), así que la
// firma no verifica. Las de otro contrato (ADELPOS-LIC-V1) tampoco: además, licensing.SignCloud nunca las firma
// (cloudsign_test.go).
func TestVectorsSignatureNegative(t *testing.T) {
	vectors := loadVectors(t)
	if len(vectors.SignatureNegative) < 10 {
		t.Fatalf("signature_negative trae %d casos", len(vectors.SignatureNegative))
	}
	for _, current := range vectors.SignatureNegative {
		if current.Valid {
			t.Errorf("%s: el caso dice valid=true", current.Name)
		}
		if !verify(current.SignerPublicKey, current.Signature, []byte(current.SignedMessage)) {
			t.Errorf("%s: la firma no corresponde al mensaje firmado", current.Name)
		}
		if verify(current.PublicKey, current.Signature, []byte(current.Message)) {
			t.Errorf("%s: la firma verificó y debía fallar", current.Name)
		}
		switch current.Kind {
		case "request":
			if current.Presented == nil {
				t.Fatalf("%s: falta «presented»", current.Name)
			}
			message, err := RequestMessage(current.Presented.signed(t))
			if err != nil {
				t.Fatalf("%s: %v", current.Name, err)
			}
			if string(message) != current.Message {
				t.Errorf("%s: el mensaje presentado no coincide:\n%s\nesperado:\n%s", current.Name, message, current.Message)
			}
			// O cambió el mensaje, o lo firmó otra llave (signed_by_another_installation: el mismo mensaje, firmado por
			// installation-fixture-b y presentado con el par de installation-fixture-a).
			if string(message) == current.SignedMessage && current.SignerPublicKey == current.PublicKey {
				t.Errorf("%s: el mensaje alterado debía cambiar", current.Name)
			}
		case "link":
			if current.PresentedLink == nil {
				t.Fatalf("%s: falta «presented_link»", current.Name)
			}
			message, err := LinkMessage(current.PresentedLink.proof(t, vectors.licenseMap(t)))
			if err != nil {
				t.Fatalf("%s: %v", current.Name, err)
			}
			if string(message) != current.Message {
				t.Errorf("%s: la prueba presentada no coincide:\n%s\nesperado:\n%s", current.Name, message, current.Message)
			}
		case "license_proof":
			if strings.HasPrefix(current.Message, LinkMessagePrefix) || strings.HasPrefix(current.Message, RequestMessagePrefix) {
				t.Errorf("%s: el mensaje de licencias no lleva un prefijo de la nube", current.Name)
			}
		default:
			t.Errorf("%s: tipo de caso desconocido %q", current.Name, current.Kind)
		}
	}
}

// Los mensajes nunca llevan un renglón vacío ni un salto de línea dentro de un valor (sección 3.4).
func TestMessagesRejectLineBreaksAndEmptyValues(t *testing.T) {
	base := SignedRequest{
		Environment: EnvironmentTest, Host: "cloud.sicrat.com", Method: "GET", Path: "/api/v1/status",
		ChallengeID: "6c064bce-cf94-45d0-a3d6-2da7e6130b72", Nonce: "oFlyewOvtcAUXE1Sss2p-IvEsH0zI4hY_ONiVxF8_XQ",
		ServerID: "22222222-2222-4222-8222-222222222222", InstallationPublicKey: "QBDclj1ZjqhgQl7bGqAcZppsXkiD6Da4oeGCVepMWYw",
		POSTime: "2026-12-01T18:00:00.000000Z",
	}
	if _, err := RequestMessage(base); err != nil {
		t.Fatal(err)
	}
	injected := base
	injected.Nonce = "abc\nPOST"
	if _, err := RequestMessage(injected); err == nil {
		t.Error("un valor con salto de línea debía rechazarse")
	}
	empty := base
	empty.Host = ""
	if _, err := RequestMessage(empty); err == nil {
		t.Error("un renglón vacío debía rechazarse")
	}
	if _, err := LinkMessage(LinkProof{Environment: "test"}); err == nil {
		t.Error("una prueba sin clave ni licencia debía rechazarse")
	}
	// Los dos mensajes de la conexión automática (etapa N3): sin licencia, con un renglón vacío o con un salto de línea
	// dentro de un valor, no se arman.
	auto := AutoLinkProof{
		Environment: EnvironmentTest, Host: "cloud.sicrat.com", ChallengeID: "c28a0539-49a9-4984-a874-2d0110ac6f0e",
		Nonce: "ms5cGMRlnO4k5Q7pxka-soStXFwoSlWKH0oSzlVRdsc", ServerID: "22222222-2222-4222-8222-222222222222",
		InstallationPublicKey: "QBDclj1ZjqhgQl7bGqAcZppsXkiD6Da4oeGCVepMWYw", LicenseJWS: "jws", POSTime: "2026-12-01T18:00:00.000000Z",
	}
	for _, build := range []func(AutoLinkProof) ([]byte, error){AutoLinkCheckMessage, AutoLinkMessage} {
		if _, err := build(auto); err != nil {
			t.Fatal(err)
		}
		withoutLicense, emptyHost, injectedNonce := auto, auto, auto
		withoutLicense.LicenseJWS = ""
		emptyHost.Host = ""
		injectedNonce.Nonce = "abc\nx"
		for name, proof := range map[string]AutoLinkProof{"sin licencia": withoutLicense, "renglón vacío": emptyHost, "salto de línea": injectedNonce} {
			if _, err := build(proof); err == nil {
				t.Errorf("conexión automática %s: debía rechazarse", name)
			}
		}
	}
	if !ValidNonce(base.Nonce) || ValidNonce("abc") {
		t.Error("ValidNonce")
	}
}

// Sección 5: los decimales. El serializador escribe un importe solo como texto, con todos los decimales de su columna:
// un número JSON (lo que escriben to_jsonb y row_to_json) no se puede producir.
func TestVectorsDecimalCases(t *testing.T) {
	vectors := loadVectors(t)
	for _, current := range vectors.DecimalCases {
		text, isText := rawString(current.Value)
		valid := isText && ValidDecimal(text, current.Precision, current.Scale)
		if valid != current.Valid {
			t.Errorf("%s: válido=%t, esperado %t", current.Name, valid, current.Valid)
			continue
		}
		column := &Column{Name: "amount", Kind: KindNumeric, Precision: current.Precision, Scale: current.Scale}
		if _, problem := checkValue(nil, column, current.Value, "", 1); (problem == nil) != current.Valid {
			t.Errorf("%s: la revisión de la columna no coincide", current.Name)
		}
		if !valid {
			if !isText {
				// Un número JSON no es un valor que el serializador acepte para un importe.
				var number float64
				if err := json.Unmarshal(current.Value, &number); err == nil {
					if _, err := appendValue(nil, column, number); err == nil {
						t.Errorf("%s: el serializador no debe escribir un importe desde un número", current.Name)
					}
				}
			}
			continue
		}
		if NormalizeDecimal(text, current.Scale) != *current.Normalized {
			t.Errorf("%s: normalizado %q, esperado %q", current.Name, NormalizeDecimal(text, current.Scale), *current.Normalized)
		}
		// Lo que escribe el serializador para ese texto (leído con ::text) es la forma completa, entre comillas.
		written, err := appendValue(nil, column, text)
		if err != nil || string(written) != `"`+*current.Normalized+`"` {
			t.Errorf("%s: el serializador escribió %s (%v)", current.Name, written, err)
		}
	}
}

// Los instantes: UTC, seis decimales y «Z», venga de la zona que venga el valor de pgx.
func TestInstantsAndDates(t *testing.T) {
	mexico := time.FixedZone("CST", -6*3600)
	instant := time.Date(2026, 12, 1, 12, 0, 0, 120000000, mexico)
	if FormatInstant(instant) != "2026-12-01T18:00:00.120000Z" {
		t.Fatalf("FormatInstant dio %q", FormatInstant(instant))
	}
	column := &Column{Name: "created_at", Kind: KindTimestamp}
	written, err := appendValue(nil, column, instant)
	if err != nil || string(written) != `"2026-12-01T18:00:00.120000Z"` {
		t.Fatalf("instante: %s %v", written, err)
	}
	if parsed, ok := ParseInstant(FormatInstant(instant)); !ok || !parsed.Equal(instant) {
		t.Error("el instante escrito se vuelve a leer igual")
	}
	for _, text := range []string{"2026-12-01T18:00:00+00:00", "2026-12-01 18:00:00Z", "2026-02-30T18:00:00Z", ""} {
		if _, ok := ParseInstant(text); ok {
			t.Errorf("%q no es un instante del contrato", text)
		}
	}
	if !ValidDate("2026-12-01") || ValidDate("2026-02-30") || !ValidTimeOfDay("23:59:59") || ValidTimeOfDay("24:00:00") {
		t.Error("fechas y horas")
	}
	holder := &timeHolder{}
	holder.field.Valid = true
	holder.field.Microseconds = (5*3600+30*60+7)*1000000 + 999999
	if holder.value() != "05:30:07" {
		t.Errorf("la hora se escribe hh:mm:ss sin fracción: %v", holder.value())
	}
}

// Sección 6: los sobres. ParseBatch revisa como la nube (mismo resultado y mismo campo). Lo que arma AD-EL POS:
//
//   - cada sobre válido, leído y vuelto a armar con EncodeBatch, sigue siendo válido, con los mismos registros, y
//     EncodeBatch es determinista;
//   - cada sobre inválido que se puede expresar con Batch (una secuencia 0, un UUID en mayúsculas, una época con
//     espacio, 5001 registros…) hace fallar EncodeBatch con el mismo campo que respondería la nube: AD-EL POS no lo
//     guarda ni lo envía;
//   - los que no se pueden expresar con los tipos de Go de Batch (un texto donde va un número, un registro que no es
//     un objeto, un cuerpo que no es JSON…) nunca salen de EncodeBatch: la lista de abajo dice por qué.
func TestVectorsBatchEnvelopes(t *testing.T) {
	vectors := loadVectors(t)
	notExpressible := map[string]string{
		"missing_schema_version":   "EncodeBatch siempre escribe schema_version (1.0)",
		"history_without_complete": "History.Complete es un bool: siempre se escribe",
		"sequence_as_text":         "Sequence es int64",
		"sequence_with_decimals":   "Sequence es int64",
		"created_at_with_offset":   "CreatedAt es time.Time y se escribe siempre en UTC con «Z»",
		"records_not_a_list":       "Records es una lista",
		"version_with_decimals":    "Record.Version es int64",
		"version_as_text":          "Record.Version es int64",
		"deleted_as_text":          "Record.Deleted es un bool",
		"data_as_text":             "EncodeBatch exige que Data sea un objeto JSON",
		"record_not_an_object":     "cada Record se escribe como objeto",
		"body_is_a_list":           "EncodeBatch escribe siempre un objeto",
		"body_is_not_json":         "EncodeBatch escribe siempre JSON",
	}
	valid := 0
	rejected := 0
	for _, current := range vectors.BatchEnvelopes {
		body := []byte(current.BodyText)
		if current.BodyText == "" {
			body = current.Body
		}
		if current.RecordsGenerated != nil {
			body = expandGeneratedRecords(t, current.Body, current.RecordsGenerated.Count, current.RecordsGenerated.Template)
		}
		parsed, problem := ParseBatch(body)
		if (problem == nil) != current.Valid {
			t.Errorf("%s: válido=%t, esperado %t (%v)", current.Name, problem == nil, current.Valid, problem)
			continue
		}
		if problem != nil && problem.Field != current.Field {
			t.Errorf("%s: falló en %q, esperado %q", current.Name, problem.Field, current.Field)
		}
		if current.Valid {
			valid++
			encoded, err := EncodeBatch(*parsed)
			if err != nil {
				t.Errorf("%s: EncodeBatch rechazó un lote válido: %v", current.Name, err)
				continue
			}
			again, err := EncodeBatch(*parsed)
			if err != nil || !bytes.Equal(encoded, again) {
				t.Errorf("%s: EncodeBatch no es determinista", current.Name)
			}
			reparsed, problem := ParseBatch(encoded)
			if problem != nil {
				t.Errorf("%s: lo que arma AD-EL POS no es válido: %v", current.Name, problem)
				continue
			}
			if !sameBatch(parsed, reparsed) {
				t.Errorf("%s: el lote vuelto a armar no es el mismo", current.Name)
			}
			continue
		}
		if reason, skip := notExpressible[current.Name]; skip {
			if _, ok := lenientBatch(body); ok && current.Name != "missing_schema_version" && current.Name != "history_without_complete" {
				t.Errorf("%s: se dijo que no se puede expresar (%s) y sí se pudo", current.Name, reason)
			}
			continue
		}
		batch, ok := lenientBatch(body)
		if !ok {
			t.Errorf("%s: no se pudo expresar con Batch y no está en la lista", current.Name)
			continue
		}
		_, err := EncodeBatch(batch)
		envelope, isEnvelope := err.(*EnvelopeError)
		if err == nil || !isEnvelope || envelope.Field != current.Field {
			t.Errorf("%s: EncodeBatch debía fallar en %q: %v", current.Name, current.Field, err)
			continue
		}
		rejected++
	}
	if valid != 7 || rejected != len(vectors.BatchEnvelopes)-7-len(notExpressible) || rejected < 20 {
		t.Errorf("sobres válidos: %d (se esperaban 7); inválidos que EncodeBatch rechaza: %d", valid, rejected)
	}
}

// sameBatch compara dos lotes leídos: el sobre y cada registro (con «data» compactado).
func sameBatch(left *Batch, right *Batch) bool {
	if left.BatchID != right.BatchID || left.DataEpoch != right.DataEpoch || left.Stream != right.Stream ||
		left.Sequence != right.Sequence || !left.CreatedAt.Equal(right.CreatedAt) || left.AppVersion != right.AppVersion ||
		left.POSSchemaVersion != right.POSSchemaVersion || len(left.Records) != len(right.Records) {
		return false
	}
	if (left.History == nil) != (right.History == nil) || (left.History != nil && *left.History != *right.History) {
		return false
	}
	for position := range left.Records {
		a, b := left.Records[position], right.Records[position]
		if a.Type != b.Type || a.ID != b.ID || a.Version != b.Version || a.Deleted != b.Deleted {
			return false
		}
		var compactA, compactB bytes.Buffer
		if a.Data != nil {
			_ = json.Compact(&compactA, a.Data)
		}
		if b.Data != nil {
			_ = json.Compact(&compactB, b.Data)
		}
		if compactA.String() != compactB.String() {
			return false
		}
	}
	return true
}

// lenientBatch pasa el cuerpo de un vector a Batch sin revisar las reglas del contrato, solo los tipos de Go: así se
// prueba qué hace EncodeBatch con un sobre inválido. Falso si algún valor no cabe en el tipo de Go de su campo.
func lenientBatch(body []byte) (Batch, bool) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(body, &fields); err != nil || fields == nil {
		return Batch{}, false
	}
	var batch Batch
	text := func(name string, target *string) bool {
		raw, present := fields[name]
		if !present {
			return true
		}
		return json.Unmarshal(raw, target) == nil
	}
	integer := func(raw json.RawMessage, target *int64) bool {
		if raw == nil {
			return true
		}
		if bytes.ContainsAny(raw, ".eE\"") {
			return false
		}
		return json.Unmarshal(raw, target) == nil
	}
	var createdAt string
	if !text("schema_version", &batch.SchemaVersion) || !text("batch_id", &batch.BatchID) || !text("data_epoch", &batch.DataEpoch) ||
		!text("stream", &batch.Stream) || !text("created_at", &createdAt) || !text("app_version", &batch.AppVersion) ||
		!integer(fields["sequence"], &batch.Sequence) || !integer(fields["pos_schema_version"], &batch.POSSchemaVersion) {
		return Batch{}, false
	}
	if _, present := fields["schema_version"]; !present {
		return Batch{}, false
	}
	instant, ok := ParseInstant(createdAt)
	if !ok {
		return Batch{}, false
	}
	batch.CreatedAt = instant
	if raw, present := fields["history"]; present && !isJSONNull(raw) {
		var history map[string]json.RawMessage
		if err := json.Unmarshal(raw, &history); err != nil {
			return Batch{}, false
		}
		if _, present := history["complete"]; !present {
			return Batch{}, false
		}
		batch.History = &History{}
		if !integer(history["total_records"], &batch.History.TotalRecords) || !integer(history["sent_records"], &batch.History.SentRecords) ||
			json.Unmarshal(history["complete"], &batch.History.Complete) != nil {
			return Batch{}, false
		}
	}
	var records []map[string]json.RawMessage
	if err := json.Unmarshal(fields["records"], &records); err != nil {
		return Batch{}, false
	}
	for _, item := range records {
		if item == nil {
			return Batch{}, false
		}
		var record Record
		if raw, present := item["type"]; present && json.Unmarshal(raw, &record.Type) != nil {
			return Batch{}, false
		}
		if raw, present := item["id"]; present && json.Unmarshal(raw, &record.ID) != nil {
			return Batch{}, false
		}
		if !integer(item["version"], &record.Version) {
			return Batch{}, false
		}
		if raw, present := item["deleted"]; present && json.Unmarshal(raw, &record.Deleted) != nil {
			return Batch{}, false
		}
		if raw, present := item["data"]; present && !isJSONNull(raw) {
			if !isJSONObject(raw) {
				return Batch{}, false
			}
			record.Data = raw
		}
		batch.Records = append(batch.Records, record)
	}
	return batch, true
}

// expandGeneratedRecords arma el cuerpo de un caso «records_generated»: el sobre con count copias de la plantilla,
// con los id «row-1», «row-2»…
func expandGeneratedRecords(t *testing.T, body json.RawMessage, count int, template json.RawMessage) []byte {
	t.Helper()
	var envelope map[string]json.RawMessage
	if err := json.Unmarshal(body, &envelope); err != nil {
		t.Fatal(err)
	}
	var record map[string]json.RawMessage
	if err := json.Unmarshal(template, &record); err != nil {
		t.Fatal(err)
	}
	records := make([]map[string]json.RawMessage, count)
	for position := range records {
		copied := map[string]json.RawMessage{}
		for key, value := range record {
			copied[key] = value
		}
		copied["id"] = json.RawMessage(fmt.Sprintf("%q", fmt.Sprintf("row-%d", position+1)))
		records[position] = copied
	}
	encoded, err := json.Marshal(records)
	if err != nil {
		t.Fatal(err)
	}
	envelope["records"] = encoded
	result, err := json.Marshal(envelope)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

// EncodeBatch escribe exactamente lo del contrato: el ejemplo de §8.1 (un registro de un tipo que cambia y uno que
// solo se agrega), un borrado sin data y el avance de la carga inicial.
func TestEncodeBatchShape(t *testing.T) {
	createdAt := time.Date(2026, 12, 1, 19, 31, 0, 0, time.UTC)
	batch := Batch{
		BatchID: "8eeaef12-f83e-40ea-9f84-704cd015ae54", DataEpoch: "5f2b0f7c9a3d4e1b8c6a7d2e9f0a1b3c", Stream: StreamLive,
		Sequence: 42, CreatedAt: createdAt, AppVersion: "0.20.0", POSSchemaVersion: 33,
		Records: []Record{
			{Type: "roles", ID: "14380181-0886-441e-8d21-344b8a41b1f4", Version: 1205,
				Data: json.RawMessage(`{"id":"14380181-0886-441e-8d21-344b8a41b1f4","code":"waiter","name":"Mesero"}`)},
			{Type: "catalog_variants", ID: "0f6db504-f645-4dbf-a345-0fe235322d5d", Version: 1206, Deleted: true},
		},
	}
	encoded, err := EncodeBatch(batch)
	if err != nil {
		t.Fatal(err)
	}
	expected := `{"schema_version":"1.0","batch_id":"8eeaef12-f83e-40ea-9f84-704cd015ae54","data_epoch":"5f2b0f7c9a3d4e1b8c6a7d2e9f0a1b3c",` +
		`"stream":"live","sequence":42,"created_at":"2026-12-01T19:31:00.000000Z","app_version":"0.20.0","pos_schema_version":33,` +
		`"history":null,"records":[{"type":"roles","id":"14380181-0886-441e-8d21-344b8a41b1f4","version":1205,` +
		`"data":{"id":"14380181-0886-441e-8d21-344b8a41b1f4","code":"waiter","name":"Mesero"}},` +
		`{"type":"catalog_variants","id":"0f6db504-f645-4dbf-a345-0fe235322d5d","version":1206,"deleted":true}]}`
	if string(encoded) != expected {
		t.Fatalf("lote:\n%s\nesperado:\n%s", encoded, expected)
	}
	history := batch
	history.Stream = StreamHistory
	history.History = &History{TotalRecords: 10, SentRecords: 2, Complete: false}
	history.Records = batch.Records[:1]
	encoded, err = EncodeBatch(history)
	if err != nil || !strings.Contains(string(encoded), `"history":{"total_records":10,"sent_records":2,"complete":false}`) {
		t.Fatalf("avance de la carga: %s %v", encoded, err)
	}
	// Errores del programa: un borrado con data, un registro sin data, data que no es un objeto.
	for name, record := range map[string]Record{
		"borrado con data": {Type: "roles", ID: "14380181-0886-441e-8d21-344b8a41b1f4", Version: 2, Deleted: true, Data: json.RawMessage(`{}`)},
		"sin data":         {Type: "roles", ID: "14380181-0886-441e-8d21-344b8a41b1f4", Version: 2},
		"data no objeto":   {Type: "roles", ID: "14380181-0886-441e-8d21-344b8a41b1f4", Version: 2, Data: json.RawMessage(`[1]`)},
		"data no JSON":     {Type: "roles", ID: "14380181-0886-441e-8d21-344b8a41b1f4", Version: 2, Data: json.RawMessage(`{"a":`)},
	} {
		broken := batch
		broken.Records = []Record{record}
		if _, err := EncodeBatch(broken); err == nil {
			t.Errorf("%s: EncodeBatch debía fallar", name)
		}
	}
}

// Sección 7, primera parte: la revisión de AD-EL POS (CheckRecord) da lo mismo que la nube en cada caso: resultado,
// motivo, columna, columnas descartadas y forma canónica.
func TestVectorsRecordCasesCheck(t *testing.T) {
	vectors := loadVectors(t)
	validByType := map[string]bool{}
	for _, current := range vectors.RecordCases {
		record := &Record{}
		if problem := parseRecord(current.Record, record); problem != nil {
			t.Errorf("%s: la envoltura no es válida: %v", current.Name, problem)
			continue
		}
		checked := CheckRecord(record)
		if (checked.Type != nil) != current.KnownType {
			t.Errorf("%s: tipo conocido=%t, esperado %t", current.Name, checked.Type != nil, current.KnownType)
		}
		if strings.Join(checked.Dropped, ",") != strings.Join(current.DroppedColumns, ",") {
			t.Errorf("%s: descartadas %v, esperadas %v", current.Name, checked.Dropped, current.DroppedColumns)
		}
		switch current.Result {
		case "valid":
			if checked.Problem != nil {
				t.Errorf("%s: debía ser válido: %s", current.Name, checked.Problem.Message)
				continue
			}
			if checked.Canonical != nil && SHA256Hex(checked.Canonical) != current.CanonicalSHA256 {
				t.Errorf("%s: la forma canónica no coincide: %s", current.Name, checked.Canonical)
			}
			if current.Canonical != "" && string(checked.Canonical) != current.Canonical {
				t.Errorf("%s: canónico %s, esperado %s", current.Name, checked.Canonical, current.Canonical)
			}
			if checked.Type != nil && !record.Deleted {
				validByType[record.Type] = true
			}
		case "quarantine":
			if checked.Problem == nil || current.Problem == nil || checked.Problem.Code != *current.Problem {
				t.Errorf("%s: problema %+v, esperado %v", current.Name, checked.Problem, current.Problem)
				continue
			}
			if current.Column != nil && checked.Problem.Column != *current.Column {
				t.Errorf("%s: columna %q, esperada %q", current.Name, checked.Problem.Column, *current.Column)
			}
		default:
			t.Errorf("%s: resultado desconocido %q", current.Name, current.Result)
		}
	}
	for _, recordType := range RecordTypes() {
		if !validByType[recordType.Name] {
			t.Errorf("falta un ejemplo válido del tipo %s", recordType.Name)
		}
	}
}

// Sección 7, segunda parte: el serializador de AD-EL POS. Cada registro válido de un tipo conocido se vuelve a armar
// con el serializador, como si sus valores vinieran de la base (o, en los tres tipos propios, de quien los arma), y:
//
//   - el «id» es el del vector;
//   - las claves de «data» son exactamente las columnas del tipo, en su orden;
//   - la nube lo acepta sin descartar nada (CheckRecord: válido, Dropped vacío);
//   - su forma canónica es la del vector sin las columnas que no viajan (excluidas o desconocidas: AD-EL POS no las
//     lee nunca). En los seis casos de columnas excluidas, eso es exactamente la forma del registro sin ellas.
func TestVectorsRecordCasesSerializer(t *testing.T) {
	vectors := loadVectors(t)
	canonicalByName := map[string]string{}
	for _, current := range vectors.RecordCases {
		canonicalByName[current.Name] = current.CanonicalSHA256
	}
	// Los casos de columnas excluidas y lo que el serializador debe producir con ellos.
	excludedCases := map[string]string{
		"excluded_column_request_is_dropped":      "valid_restaurant_item_versions",
		"excluded_column_snapshot_is_dropped":     "valid_cash_shift_reports",
		"unknown_column_next_to_an_excluded_one":  "valid_roles",
		"same_record_with_an_excluded_column":     "valid_roles",
		"forbidden_column_wins_over_excluded":     "",
		"excluded_name_inside_quote_line_is_kept": "excluded_name_inside_quote_line_is_kept",
	}
	checkedExcluded := 0
	serialized := 0
	for _, current := range vectors.RecordCases {
		record := &Record{}
		if problem := parseRecord(current.Record, record); problem != nil {
			t.Fatal(problem)
		}
		recordType := LookupRecordType(record.Type)
		_, isExcludedCase := excludedCases[current.Name]
		if recordType == nil || record.Deleted || record.Data == nil || (current.Result != "valid" && !isExcludedCase) {
			continue
		}
		var data map[string]json.RawMessage
		if err := json.Unmarshal(record.Data, &data); err != nil {
			t.Fatal(err)
		}
		values := vectorValues(t, recordType.Columns, data)
		var row Row
		var err error
		if recordType.CopiesTable() {
			// Como el serializador de las tablas: de la fila solo se leen las columnas del tipo.
			row, err = recordType.rowFromValues(values)
		} else {
			row.Type = recordType.Name
			row.ID = record.ID
			if recordType.ID.Kind != IDUUID {
				row.ID, err = recordType.RecordID(onlyColumns(recordType, values))
			}
			if err == nil {
				row.Data, err = recordType.EncodeData(onlyColumns(recordType, values))
			}
		}
		if err != nil {
			t.Errorf("%s: el serializador falló: %v", current.Name, err)
			continue
		}
		serialized++
		if row.ID != record.ID {
			t.Errorf("%s: id %q, esperado %q", current.Name, row.ID, record.ID)
		}
		if keys := dataKeys(t, row.Data); strings.Join(keys, ",") != strings.Join(recordType.ColumnNames(), ",") {
			t.Errorf("%s: las claves de data son %v y debían ser las columnas %v", current.Name, keys, recordType.ColumnNames())
		}
		checked := CheckRecord(&Record{Type: row.Type, ID: row.ID, Version: 1, Data: row.Data})
		if checked.Problem != nil || len(checked.Dropped) != 0 {
			t.Errorf("%s: lo que arma AD-EL POS iría a cuarentena o con columnas descartadas: %+v %v", current.Name, checked.Problem, checked.Dropped)
			continue
		}
		// La forma esperada: el vector con solo las columnas del tipo.
		filtered := map[string]json.RawMessage{}
		for name, raw := range data {
			if recordType.Column(name) != nil {
				filtered[name] = raw
			}
		}
		filteredData, _ := json.Marshal(filtered)
		expected := CheckRecord(&Record{Type: record.Type, ID: record.ID, Version: 1, Data: filteredData})
		got := string(checked.Canonical)
		want := string(expected.Canonical)
		if current.Name == "valid_instant_nine_decimals" {
			// PostgreSQL guarda microsegundos: FormatInstant escribe seis decimales, nunca nueve.
			want = strings.Replace(want, ".123456789Z", ".123456Z", 1)
		}
		if got != want {
			t.Errorf("%s: forma canónica\n%s\nesperada\n%s", current.Name, got, want)
		}
		if same, found := excludedCases[current.Name]; found {
			checkedExcluded++
			if same != "" && SHA256Hex(checked.Canonical) != canonicalByName[same] {
				t.Errorf("%s: debía dar la forma de %s", current.Name, same)
			}
			for name := range data {
				if recordType.IsExcluded(name) || ForbiddenColumn(name) {
					if bytes.Contains(row.Data, []byte(`"`+name+`":`)) {
						t.Errorf("%s: data trae la columna %s", current.Name, name)
					}
				}
			}
		}
	}
	if checkedExcluded != len(excludedCases) {
		t.Errorf("casos de columnas excluidas probados: %d de %d", checkedExcluded, len(excludedCases))
	}
	if serialized < len(RecordTypes()) {
		t.Errorf("registros serializados: %d; debía haber al menos uno por tipo", serialized)
	}
}

// onlyColumns deja de values solo las columnas del tipo (EncodeData exige exactamente esas).
func onlyColumns(recordType *RecordType, values map[string]any) map[string]any {
	result := make(map[string]any, len(recordType.Columns))
	for _, name := range recordType.ColumnNames() {
		result[name] = values[name]
	}
	return result
}

// dataKeys devuelve las claves de primer nivel de un objeto JSON, en el orden en que vienen.
func dataKeys(t *testing.T, data json.RawMessage) []string {
	t.Helper()
	decoder := json.NewDecoder(bytes.NewReader(data))
	token, err := decoder.Token()
	if err != nil || token != json.Delim('{') {
		t.Fatalf("data no es un objeto: %s", data)
	}
	var keys []string
	for decoder.More() {
		token, err := decoder.Token()
		if err != nil {
			t.Fatal(err)
		}
		keys = append(keys, token.(string))
		var skip json.RawMessage
		if err := decoder.Decode(&skip); err != nil {
			t.Fatal(err)
		}
	}
	return keys
}

// vectorValues convierte el «data» de un vector en los valores de Go que entrega la base (o que arma el envío): el
// mismo tipo de valor que producen los lectores de serializer.go. Las columnas que admiten null y no vienen quedan en
// nil; las que no son columnas del tipo (excluidas, prohibidas o desconocidas) se conservan para comprobar que el
// serializador no las lee.
func vectorValues(t *testing.T, columns []Column, data map[string]json.RawMessage) map[string]any {
	t.Helper()
	values := map[string]any{}
	for name, raw := range data {
		values[name] = raw
	}
	for position := range columns {
		column := &columns[position]
		raw, present := data[column.Name]
		if !present || isJSONNull(raw) {
			values[column.Name] = nil
			continue
		}
		values[column.Name] = vectorValue(t, column, raw)
	}
	return values
}

func vectorValue(t *testing.T, column *Column, raw json.RawMessage) any {
	t.Helper()
	switch column.Kind {
	case KindUUID, KindText, KindTime, KindDate, KindNumeric:
		text, ok := rawString(raw)
		if !ok {
			t.Fatalf("%s: no es un texto", column.Name)
		}
		return text
	case KindInteger, KindSmallint, KindBigint:
		number, ok := rawInteger(raw)
		if !ok {
			t.Fatalf("%s: no es un entero", column.Name)
		}
		return number
	case KindBoolean:
		return string(raw) == "true"
	case KindTimestamp:
		text, _ := rawString(raw)
		instant, ok := ParseInstant(text)
		if !ok {
			t.Fatalf("%s: no es un instante", column.Name)
		}
		return instant
	case KindJSON:
		return json.RawMessage(raw)
	case KindTextArray:
		var items []string
		if err := json.Unmarshal(raw, &items); err != nil {
			t.Fatal(err)
		}
		return items
	case KindObjectList:
		var items []map[string]json.RawMessage
		if err := json.Unmarshal(raw, &items); err != nil {
			t.Fatal(err)
		}
		objects := make([]map[string]any, len(items))
		for position, item := range items {
			objects[position] = vectorValues(t, column.Fields, item)
		}
		return objects
	case KindDecimalMap:
		var sums map[string]string
		if err := json.Unmarshal(raw, &sums); err != nil {
			t.Fatal(err)
		}
		return sums
	}
	t.Fatalf("%s: tipo %s", column.Name, column.Kind)
	return nil
}

// Sección 13: la diferencia de hora.
func TestVectorsClockCases(t *testing.T) {
	vectors := loadVectors(t)
	warnings := 0
	for _, current := range vectors.ClockCases {
		posTime, okPOS := ParseInstant(current.POSTime)
		serverTime, okServer := ParseInstant(current.ServerTime)
		if !okPOS || !okServer {
			t.Fatalf("%s: instantes inválidos", current.Name)
		}
		skew, warning := ClockSkew(posTime, serverTime, current.ThresholdSeconds)
		if skew != current.SkewSeconds || warning != current.Warning {
			t.Errorf("%s: skew=%d warning=%t; esperado %d %t", current.Name, skew, warning, current.SkewSeconds, current.Warning)
		}
		if warning {
			warnings++
		}
	}
	if warnings == 0 || warnings == len(vectors.ClockCases) {
		t.Error("clock_cases trae casos con aviso y sin aviso")
	}
	if DefaultClockWarningSeconds != 86400 {
		t.Error("el umbral por omisión es de 24 horas")
	}
}

// El host de los mensajes y la dirección de salud (secciones 3.3 y 6.4).
func TestHostAndHealthURL(t *testing.T) {
	cases := map[string]string{
		"https://cloud.sicrat.com/api/v1":     "cloud.sicrat.com",
		"https://Cloud.Sicrat.com:443/api/v1": "cloud.sicrat.com",
		"http://localhost:8710/api/v1":        "localhost:8710",
		"http://127.0.0.1:80/api/v1":          "127.0.0.1",
		"https://cloud.sicrat.com:8443":       "cloud.sicrat.com:8443",
	}
	for input, expected := range cases {
		if host, err := HostFromBaseURL(input); err != nil || host != expected {
			t.Errorf("%s: %q %v", input, host, err)
		}
	}
	for _, input := range []string{"cloud.sicrat.com", "ftp://cloud.sicrat.com/api/v1", ""} {
		if _, err := HostFromBaseURL(input); err == nil {
			t.Errorf("%q debía fallar", input)
		}
	}
	if health, err := HealthURL("https://cloud.sicrat.com/api/v1"); err != nil || health != "https://cloud.sicrat.com/api/health" {
		t.Errorf("salud: %q %v", health, err)
	}
	if _, err := HealthURL("https://cloud.sicrat.com/otra"); err == nil {
		t.Error("una dirección sin /api/v1 debía fallar")
	}
}
