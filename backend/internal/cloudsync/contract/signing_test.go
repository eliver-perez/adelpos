package contract_test

// Las firmas de los vectores (secciones link_proofs y request_signatures) con el código de AD-EL POS: el mensaje lo
// arma cloudsync/contract y lo firma licensing.SignProof, la misma función que usa licensing.(*Manager).SignCloud,
// con las llaves públicas de prueba de los vectores (installation-fixture-a y -b, las del contrato de licencias).
// Ed25519 es determinista: la firma debe ser la del vector, byte por byte.

import (
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"local/ad-el-pos/server/internal/cloudsync/contract"
	"local/ad-el-pos/server/internal/licensing"
)

type signingVectors struct {
	Installations []struct {
		Name      string `json:"name"`
		ServerID  string `json:"server_id"`
		SeedHex   string `json:"seed_hex"`
		PublicKey string `json:"public_key"`
	} `json:"installations"`
	Licenses []struct {
		Name string `json:"name"`
		JWS  string `json:"jws"`
	} `json:"licenses"`
	LinkProofs []struct {
		Name                  string `json:"name"`
		Environment           string `json:"environment"`
		Host                  string `json:"host"`
		ChallengeID           string `json:"challenge_id"`
		Nonce                 string `json:"nonce"`
		Installation          string `json:"installation"`
		ServerID              string `json:"server_id"`
		InstallationPublicKey string `json:"installation_public_key"`
		LinkCode              string `json:"link_code"`
		License               string `json:"license"`
		POSTime               string `json:"pos_time"`
		Proof                 string `json:"proof"`
		Valid                 bool   `json:"valid"`
	} `json:"link_proofs"`
	RequestSignatures []struct {
		Name                  string  `json:"name"`
		Environment           string  `json:"environment"`
		Host                  string  `json:"host"`
		Method                string  `json:"method"`
		Path                  string  `json:"path"`
		ContentEncoding       *string `json:"content_encoding"`
		ChallengeID           string  `json:"challenge_id"`
		Nonce                 string  `json:"nonce"`
		Installation          string  `json:"installation"`
		ServerID              string  `json:"server_id"`
		InstallationPublicKey string  `json:"installation_public_key"`
		POSTime               string  `json:"pos_time"`
		BodyBase64URL         string  `json:"body_base64url"`
		Signature             string  `json:"signature"`
	} `json:"request_signatures"`
}

func loadSigningVectors(t *testing.T) (signingVectors, map[string]ed25519.PrivateKey, map[string]string) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("../../../../contracts/nube/v1/fixtures", "vectors.json"))
	if err != nil {
		t.Fatal(err)
	}
	var vectors signingVectors
	if err := json.Unmarshal(raw, &vectors); err != nil {
		t.Fatal(err)
	}
	keys := map[string]ed25519.PrivateKey{}
	for _, installation := range vectors.Installations {
		seed, err := hex.DecodeString(installation.SeedHex)
		if err != nil || len(seed) != ed25519.SeedSize {
			t.Fatalf("%s: semilla inválida", installation.Name)
		}
		private := ed25519.NewKeyFromSeed(seed)
		if contract.EncodeBase64URL(private.Public().(ed25519.PublicKey)) != installation.PublicKey {
			t.Fatalf("%s: la semilla no da su llave pública", installation.Name)
		}
		keys[installation.Name] = private
	}
	licenses := map[string]string{}
	for _, license := range vectors.Licenses {
		licenses[license.Name] = license.JWS
	}
	return vectors, keys, licenses
}

// Las pruebas de vinculación válidas, firmadas por AD-EL POS, son las del vector byte por byte; las inválidas (otra
// llave, otra clave, otra licencia) no coinciden, como debe ser.
func TestVectorsLinkProofsSignedWithLicensing(t *testing.T) {
	vectors, keys, licenses := loadSigningVectors(t)
	equal := 0
	for _, current := range vectors.LinkProofs {
		normalized, ok := contract.NormalizeLinkCode(current.LinkCode)
		if !ok {
			t.Fatalf("%s: clave inválida", current.Name)
		}
		message, err := contract.LinkMessage(contract.LinkProof{
			Environment: current.Environment, Host: current.Host, ChallengeID: current.ChallengeID, Nonce: current.Nonce,
			ServerID: current.ServerID, InstallationPublicKey: current.InstallationPublicKey, LinkCode: normalized,
			LicenseJWS: licenses[current.License], POSTime: current.POSTime,
		})
		if err != nil {
			t.Fatal(err)
		}
		private, found := keys[current.Installation]
		if !found {
			t.Fatalf("%s: falta la instalación %s", current.Name, current.Installation)
		}
		proof := licensing.SignProof(private, string(message))
		if (proof == current.Proof) != current.Valid {
			t.Errorf("%s: la firma de AD-EL POS coincide=%t; válida=%t", current.Name, proof == current.Proof, current.Valid)
		}
		if !licensing.VerifyProof(string(message), proof, current.InstallationPublicKey) && current.Valid {
			t.Errorf("%s: la firma de AD-EL POS no verifica con la llave pública", current.Name)
		}
		if proof == current.Proof {
			equal++
		}
	}
	if equal != 3 {
		t.Errorf("pruebas de vinculación iguales byte por byte: %d de 3", equal)
	}
}

// Las cinco peticiones firmadas (estado, lote sin y con gzip, licencia y desvinculación), firmadas por AD-EL POS, son
// las del vector byte por byte.
func TestVectorsRequestSignaturesSignedWithLicensing(t *testing.T) {
	vectors, keys, _ := loadSigningVectors(t)
	if len(vectors.RequestSignatures) != 5 {
		t.Fatalf("request_signatures trae %d casos", len(vectors.RequestSignatures))
	}
	for _, current := range vectors.RequestSignatures {
		body, ok := contract.DecodeBase64URL(current.BodyBase64URL)
		if !ok {
			t.Fatal("cuerpo inválido")
		}
		encoding := ""
		if current.ContentEncoding != nil {
			encoding = *current.ContentEncoding
		}
		message, err := contract.RequestMessage(contract.SignedRequest{
			Environment: current.Environment, Host: current.Host, Method: current.Method, Path: current.Path,
			ContentEncoding: encoding, ChallengeID: current.ChallengeID, Nonce: current.Nonce, ServerID: current.ServerID,
			InstallationPublicKey: current.InstallationPublicKey, POSTime: current.POSTime, Body: body,
		})
		if err != nil {
			t.Fatal(err)
		}
		if signature := licensing.SignProof(keys[current.Installation], string(message)); signature != current.Signature {
			t.Errorf("%s: la firma de AD-EL POS no es la del vector", current.Name)
		}
	}
}
