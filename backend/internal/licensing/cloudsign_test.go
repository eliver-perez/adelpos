package licensing

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Etapa N1 (Fase A): los vectores del contrato de la nube (copia sin cambios en contracts/nube/v1). Usan las mismas
// instalaciones de prueba que el contrato de licencias (installation-fixture-a y -b).
const cloudVectorsFile = "../../../contracts/nube/v1/fixtures/vectors.json"

type cloudVectors struct {
	Installations []struct {
		Name      string `json:"name"`
		ServerID  string `json:"server_id"`
		PublicKey string `json:"public_key"`
	} `json:"installations"`
	LinkProofs []struct {
		Name                  string `json:"name"`
		Installation          string `json:"installation"`
		InstallationPublicKey string `json:"installation_public_key"`
		Message               string `json:"message"`
		Proof                 string `json:"proof"`
		Valid                 bool   `json:"valid"`
	} `json:"link_proofs"`
	AutoLinkProofs []struct {
		Name                  string `json:"name"`
		Route                 string `json:"route"`
		Installation          string `json:"installation"`
		InstallationPublicKey string `json:"installation_public_key"`
		Message               string `json:"message"`
		Proof                 string `json:"proof"`
		Valid                 bool   `json:"valid"`
	} `json:"auto_link_proofs"`
	RequestSignatures []struct {
		Name         string `json:"name"`
		Installation string `json:"installation"`
		Message      string `json:"message"`
		Signature    string `json:"signature"`
	} `json:"request_signatures"`
	SignatureNegative []struct {
		Name          string `json:"name"`
		Kind          string `json:"kind"`
		SignedMessage string `json:"signed_message"`
		Message       string `json:"message"`
	} `json:"signature_negative"`
}

func loadCloudVectors(t *testing.T) cloudVectors {
	t.Helper()
	raw, err := os.ReadFile(cloudVectorsFile)
	if err != nil {
		t.Fatalf("no se pudieron leer los vectores de la nube: %v", err)
	}
	var vectors cloudVectors
	if err := json.Unmarshal(raw, &vectors); err != nil {
		t.Fatal(err)
	}
	return vectors
}

// cloudSigner arma un gestor con la identidad de prueba indicada, su llave privada y el registro de la huella de este
// equipo simulado, como una instalación real después de Load.
func cloudSigner(t *testing.T, h *harness, installationName string, machine string) *Manager {
	t.Helper()
	directory := filepath.Join(t.TempDir(), "identity", "licencia")
	writeTestMachineRecord(t, h.fixtures, filepath.Dir(directory), installationName, machineOriginal)
	installation := h.fixtures.installations[installationName]
	manager := NewManager(Options{
		Directory:         directory,
		Installation:      &installation,
		PrivateKey:        h.fixtures.privateKeys[installationName],
		Trust:             h.fixtures.testTrust(),
		Now:               h.clock.now,
		MachineRetryDelay: time.Millisecond,
		MachineID: func() (string, error) {
			if machine == "" {
				return "", errors.New("sin huella")
			}
			return machine, nil
		},
	})
	if err := manager.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	return manager
}

// SignCloud firma los mensajes de los vectores de la nube y da, byte por byte, las firmas publicadas: 3 pruebas de
// vinculación y 5 peticiones. Devuelve el par de la identidad que firmó, y la firma verifica con su llave pública.
func TestSignCloudReproducesTheContractVectors(t *testing.T) {
	h := newHarness(t)
	vectors := loadCloudVectors(t)
	signers := map[string]*Manager{
		"installation-fixture-a": cloudSigner(t, h, "installation-fixture-a", machineOriginal),
		"installation-fixture-b": cloudSigner(t, h, "installation-fixture-b", machineOriginal),
	}
	signed := 0
	check := func(name, installationName, message, expected string) {
		t.Helper()
		signature, err := signers[installationName].SignCloud([]byte(message))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		pair := h.fixtures.installations[installationName]
		if signature.Signature != expected {
			t.Errorf("%s: la firma no es la del vector", name)
		}
		if signature.ServerID != pair.ServerID || signature.PublicKey != pair.PublicKey {
			t.Errorf("%s: el par devuelto %s/%s no es el de la identidad que firmó", name, signature.ServerID, signature.PublicKey)
		}
		if !VerifyProof(message, signature.Signature, signature.PublicKey) {
			t.Errorf("%s: la firma no verifica con la llave pública devuelta", name)
		}
		signed++
	}
	for _, proof := range vectors.LinkProofs {
		if proof.Valid {
			check(proof.Name, proof.Installation, proof.Message, proof.Proof)
		}
	}
	for _, request := range vectors.RequestSignatures {
		check(request.Name, request.Installation, request.Message, request.Signature)
	}
	if signed != 8 {
		t.Fatalf("firmas comprobadas: %d de 8", signed)
	}
	// El par de CloudIdentity es el mismo con que firma.
	if pair, err := signers["installation-fixture-a"].CloudIdentity(); err != nil || pair != h.fixtures.installations["installation-fixture-a"] {
		t.Fatalf("CloudIdentity: %+v %v", pair, err)
	}
}

// Solo se firman los mensajes de la nube, con su primer renglón exacto y su número de renglones, sin salto final ni
// renglones vacíos. Nunca un mensaje del contrato de licencias. (Los de la conexión automática, etapa N3, en
// TestSignCloudRejectsTheAutoLinkVariants.)
func TestSignCloudRejectsAnythingElse(t *testing.T) {
	h := newHarness(t)
	vectors := loadCloudVectors(t)
	manager := cloudSigner(t, h, "installation-fixture-a", machineOriginal)
	var link, request string
	for _, proof := range vectors.LinkProofs {
		if proof.Name == "installation_a" {
			link = proof.Message
		}
	}
	for _, signature := range vectors.RequestSignatures {
		if signature.Name == "status_without_body" {
			request = signature.Message
		}
	}
	if link == "" || request == "" {
		t.Fatal("faltan los mensajes de los vectores")
	}
	activation := "30000000-0000-4000-8000-000000000101"
	rejected := map[string]string{
		"vacío":                          "",
		"prueba de licencias":            ProofMessage("activate", "e7282b1d-5d6b-4773-9054-7f844b0f03a2", "nonce", ProductID, "22222222-2222-4222-8222-222222222222", nil),
		"prueba de licencias (renew)":    ProofMessage("renew", "e7282b1d-5d6b-4773-9054-7f844b0f03a2", "nonce", ProductID, "22222222-2222-4222-8222-222222222222", &activation),
		"solicitud .licreq":              "ADELPOS-LICREQ-V1\n" + strings.Repeat("x\n", 10) + "x",
		"licencias con 10 renglones":     "ADELPOS-LIC-V1" + strings.Repeat("\nx", 9),
		"vinculación con salto final":    link + "\n",
		"petición con salto final":       request + "\n",
		"vinculación con 9 renglones":    link[:strings.LastIndex(link, "\n")],
		"vinculación con 11 renglones":   link + "\nx",
		"petición con 11 renglones":      request[:strings.LastIndex(request, "\n")],
		"petición con 13 renglones":      request + "\nx",
		"petición con 10 renglones":      strings.Replace(link, "ADELPOS-CLOUD-V1-LINK", "ADELPOS-CLOUD-V1-REQ", 1),
		"vinculación con 12 renglones":   strings.Replace(request, "ADELPOS-CLOUD-V1-REQ", "ADELPOS-CLOUD-V1-LINK", 1),
		"prefijo con algo más":           strings.Replace(request, "ADELPOS-CLOUD-V1-REQ", "ADELPOS-CLOUD-V1-REQX", 1),
		"prefijo en minúsculas":          strings.Replace(request, "ADELPOS-CLOUD-V1-REQ", "adelpos-cloud-v1-req", 1),
		"prefijo con espacio":            " " + request,
		"solo el inicio del prefijo":     strings.Replace(request, "ADELPOS-CLOUD-V1-REQ", "ADELPOS-CLOUD-V1-", 1),
		"otra versión del contrato":      strings.Replace(request, "ADELPOS-CLOUD-V1-REQ", "ADELPOS-CLOUD-V2-REQ", 1),
		"renglón vacío":                  strings.Replace(request, "\nGET\n", "\n\n", 1) + "\nx",
		"retorno de carro":               strings.Replace(request, "\nGET\n", "\nGET\r\n", 1),
		"vinculación de 9 con salto":     link[:strings.LastIndex(link, "\n")] + "\n",
		"petición de 11 con salto final": request[:strings.LastIndex(request, "\n")] + "\n",
	}
	// Los mensajes del contrato de licencias que traen los vectores negativos (una prueba de licencias presentada como
	// firma de la nube, y el mensaje de licencias contra el que se presenta una firma de la nube).
	licenseMessages := 0
	for _, negative := range vectors.SignatureNegative {
		for position, message := range []string{negative.SignedMessage, negative.Message} {
			if strings.HasPrefix(message, "ADELPOS-LIC") {
				rejected["vector "+negative.Name+string(rune('0'+position))] = message
				licenseMessages++
			}
		}
	}
	if licenseMessages < 2 {
		t.Fatalf("los vectores negativos traen %d mensajes de licencias", licenseMessages)
	}
	for name, message := range rejected {
		if _, err := manager.SignCloud([]byte(message)); !errors.Is(err, ErrNotCloudMessage) {
			t.Errorf("%s: se esperaba ErrNotCloudMessage y resultó %v", name, err)
		}
	}
	// Los válidos sí se firman con el mismo gestor.
	for _, message := range []string{link, request} {
		if _, err := manager.SignCloud([]byte(message)); err != nil {
			t.Fatalf("un mensaje válido no se firmó: %v", err)
		}
	}
	// Un mensaje de la nube con el par de otra instalación no se firma.
	other := strings.Replace(request, "22222222-2222-4222-8222-222222222222", h.fixtures.installations["installation-fixture-b"].ServerID, 1)
	if _, err := manager.SignCloud([]byte(other)); !errors.Is(err, ErrCloudPairMismatch) {
		t.Errorf("par de otra instalación: %v", err)
	}
	otherKey := strings.Replace(link, h.fixtures.installations["installation-fixture-a"].PublicKey, h.fixtures.installations["installation-fixture-b"].PublicKey, 1)
	if _, err := manager.SignCloud([]byte(otherKey)); !errors.Is(err, ErrCloudPairMismatch) {
		t.Errorf("llave de otra instalación: %v", err)
	}
}

// Etapa N3 (contrato 1.1.0, sección 5 bis.4): SignCloud firma los mensajes de la conexión automática de los vectores
// (auto_link_proofs) y da, byte por byte, las 3 firmas válidas (la consulta y la vinculación de installation-fixture-a
// y la vinculación de installation-fixture-b), con el par de la identidad que firmó. Una identidad no firma el mensaje
// de la otra (ErrCloudPairMismatch), y sin la huella comprobada no firma (ErrMachineUnverified). Las 5 firmas inválidas
// del vector no salen de SignCloud: lo que SignCloud firma para el mensaje presentado es otra firma, la que sí verifica.
func TestSignCloudSignsTheAutoLinkVectors(t *testing.T) {
	h := newHarness(t)
	vectors := loadCloudVectors(t)
	signers := map[string]*Manager{
		"installation-fixture-a": cloudSigner(t, h, "installation-fixture-a", machineOriginal),
		"installation-fixture-b": cloudSigner(t, h, "installation-fixture-b", machineOriginal),
	}
	other := map[string]string{"installation-fixture-a": "installation-fixture-b", "installation-fixture-b": "installation-fixture-a"}
	unverified := cloudSigner(t, h, "installation-fixture-a", "")
	valid, invalid := 0, 0
	for _, proof := range vectors.AutoLinkProofs {
		signer := signers[proof.Installation]
		if signer == nil {
			t.Fatalf("%s: instalación desconocida %s", proof.Name, proof.Installation)
		}
		signature, err := signer.SignCloud([]byte(proof.Message))
		if err != nil {
			t.Fatalf("%s: %v", proof.Name, err)
		}
		pair := h.fixtures.installations[proof.Installation]
		if signature.ServerID != pair.ServerID || signature.PublicKey != pair.PublicKey {
			t.Errorf("%s: el par devuelto no es el de la identidad que firmó", proof.Name)
		}
		if !VerifyProof(proof.Message, signature.Signature, signature.PublicKey) {
			t.Errorf("%s: la firma no verifica con la llave pública devuelta", proof.Name)
		}
		if (signature.Signature == proof.Proof) != proof.Valid {
			t.Errorf("%s: firma igual al vector=%t; el vector dice valid=%t", proof.Name, signature.Signature == proof.Proof, proof.Valid)
		}
		if proof.Valid {
			valid++
		} else {
			invalid++
		}
		if _, err := signers[other[proof.Installation]].SignCloud([]byte(proof.Message)); !errors.Is(err, ErrCloudPairMismatch) {
			t.Errorf("%s: la otra identidad debía negarse con ErrCloudPairMismatch y resultó %v", proof.Name, err)
		}
		if proof.Installation == "installation-fixture-a" {
			if _, err := unverified.SignCloud([]byte(proof.Message)); !errors.Is(err, ErrMachineUnverified) {
				t.Errorf("%s: sin la huella debía negarse y resultó %v", proof.Name, err)
			}
		}
	}
	if valid != 3 || invalid != 5 {
		t.Fatalf("auto_link_proofs: %d válidas y %d inválidas; se esperaban 3 y 5", valid, invalid)
	}
}

// Etapa N3: las 19 variantes de los mensajes de la conexión automática que deben rechazarse (las de la revisión de la
// candidata, docs/ETAPA_N3_AVANCE.md, Fase 0 §3), armadas sobre la consulta (checkMessage) y la vinculación
// (linkMessage) de installation-fixture-a de los vectores. Todas dan ErrNotCloudMessage: los prefijos se comparan
// completos y cada uno con su número exacto de renglones, sin salto final, sin renglones vacíos y sin «\r».
func TestSignCloudRejectsTheAutoLinkVariants(t *testing.T) {
	h := newHarness(t)
	vectors := loadCloudVectors(t)
	manager := cloudSigner(t, h, "installation-fixture-a", machineOriginal)
	var checkMessage, linkMessage string
	for _, proof := range vectors.AutoLinkProofs {
		switch proof.Name {
		case "check_installation_a":
			checkMessage = proof.Message
		case "link_installation_a":
			linkMessage = proof.Message
		}
	}
	if checkMessage == "" || linkMessage == "" || !strings.Contains(linkMessage, "\ntest\n") {
		t.Fatal("faltan los mensajes de la conexión automática de los vectores")
	}
	withoutLast := func(message string) string { return message[:strings.LastIndex(message, "\n")] }
	variants := []struct {
		name    string
		message string
	}{
		{"1 autolink con 8 renglones", withoutLast(linkMessage)},
		{"2 autolink con 10 renglones", linkMessage + "\nx"},
		{"3 check con 8 renglones", withoutLast(checkMessage)},
		{"4 check con 10 renglones", checkMessage + "\nx"},
		{"5 autolink con salto final", linkMessage + "\n"},
		{"6 check con salto final", checkMessage + "\n"},
		{"7 ADELPOS-CLOUD-V1-AUTOLINK-CHECKX", strings.Replace(checkMessage, "ADELPOS-CLOUD-V1-AUTOLINK-CHECK", "ADELPOS-CLOUD-V1-AUTOLINK-CHECKX", 1)},
		{"8 ADELPOS-CLOUD-V1-AUTOLINKX", strings.Replace(linkMessage, "ADELPOS-CLOUD-V1-AUTOLINK", "ADELPOS-CLOUD-V1-AUTOLINKX", 1)},
		{"9 ADELPOS-CLOUD-V1-AUTO", strings.Replace(linkMessage, "ADELPOS-CLOUD-V1-AUTOLINK", "ADELPOS-CLOUD-V1-AUTO", 1)},
		{"10 adelpos-cloud-v1-autolink (minúsculas)", strings.Replace(linkMessage, "ADELPOS-CLOUD-V1-AUTOLINK", "adelpos-cloud-v1-autolink", 1)},
		{"11 ADELPOS-CLOUD-V2-AUTOLINK", strings.Replace(linkMessage, "ADELPOS-CLOUD-V1-AUTOLINK", "ADELPOS-CLOUD-V2-AUTOLINK", 1)},
		{"12 ADELPOS-CLOUD-V1-LINK con 9 renglones (sin la clave)", strings.Replace(linkMessage, "ADELPOS-CLOUD-V1-AUTOLINK", "ADELPOS-CLOUD-V1-LINK", 1)},
		{"13 ADELPOS-CLOUD-V1-REQ con 9 renglones", strings.Replace(linkMessage, "ADELPOS-CLOUD-V1-AUTOLINK", "ADELPOS-CLOUD-V1-REQ", 1)},
		{"14 ADELPOS-LIC-V1 con 9 renglones", strings.Replace(linkMessage, "ADELPOS-CLOUD-V1-AUTOLINK", "ADELPOS-LIC-V1", 1)},
		{"15 ADELPOS-LICREQ-V1 con 9 renglones", strings.Replace(linkMessage, "ADELPOS-CLOUD-V1-AUTOLINK", "ADELPOS-LICREQ-V1", 1)},
		{"16 autolink con un renglón vacío", strings.Replace(linkMessage, "\ntest\n", "\n\n", 1)},
		{"17 autolink con retorno de carro", strings.Replace(linkMessage, "\ntest\n", "\ntest\r\n", 1)},
		{"18 autolink con un espacio antes del prefijo", " " + linkMessage},
		{"19 check con ADELPOS-CLOUD-V1-AUTOLINK- (guion final)", strings.Replace(checkMessage, "ADELPOS-CLOUD-V1-AUTOLINK-CHECK", "ADELPOS-CLOUD-V1-AUTOLINK-", 1)},
	}
	if len(variants) != 19 {
		t.Fatalf("se esperaban 19 variantes y hay %d", len(variants))
	}
	seen := map[string]bool{checkMessage: true, linkMessage: true}
	for _, variant := range variants {
		if seen[variant.message] {
			t.Fatalf("%s: la variante no cambió el mensaje o repite otra", variant.name)
		}
		seen[variant.message] = true
		if _, err := manager.SignCloud([]byte(variant.message)); !errors.Is(err, ErrNotCloudMessage) {
			t.Errorf("%s: se esperaba ErrNotCloudMessage y resultó %v", variant.name, err)
		}
	}
	// Los dos mensajes sin alterar sí se firman con el mismo gestor.
	for _, message := range []string{checkMessage, linkMessage} {
		if _, err := manager.SignCloud([]byte(message)); err != nil {
			t.Fatalf("un mensaje válido de la conexión automática no se firmó: %v", err)
		}
	}
}

// Una instalación copiada, sin la huella comprobada o sin identidad no firma para la nube: signingIdentity() se
// niega, y CloudIdentity también.
func TestSignCloudRefusesWithoutAValidIdentity(t *testing.T) {
	h := newHarness(t)
	vectors := loadCloudVectors(t)
	message := []byte(vectors.RequestSignatures[0].Message)

	copied := cloudSigner(t, h, "installation-fixture-a", machineOther)
	if !copied.Status().Copied {
		t.Fatal("la instalación debía verse copiada")
	}
	if _, err := copied.SignCloud(message); !errors.Is(err, ErrCopiedInstallation) {
		t.Errorf("instalación copiada: %v", err)
	}
	if _, err := copied.CloudIdentity(); !errors.Is(err, ErrCopiedInstallation) {
		t.Errorf("CloudIdentity copiada: %v", err)
	}

	unverified := cloudSigner(t, h, "installation-fixture-a", "")
	if _, err := unverified.SignCloud(message); !errors.Is(err, ErrMachineUnverified) {
		t.Errorf("sin huella: %v", err)
	}

	installation := h.fixtures.installations["installation-fixture-a"]
	withoutKey := NewManager(Options{Directory: filepath.Join(t.TempDir(), "identity", "licencia"), Installation: &installation, Trust: h.fixtures.testTrust(), Now: h.clock.now})
	_ = withoutKey.Load(context.Background())
	if _, err := withoutKey.SignCloud(message); !errors.Is(err, ErrIdentityUnavailable) {
		t.Errorf("sin llave: %v", err)
	}
	withoutIdentity := NewManager(Options{Directory: filepath.Join(t.TempDir(), "identity", "licencia"), Trust: h.fixtures.testTrust(), Now: h.clock.now})
	_ = withoutIdentity.Load(context.Background())
	if _, err := withoutIdentity.SignCloud(message); !errors.Is(err, ErrIdentityUnavailable) {
		t.Errorf("sin identidad: %v", err)
	}
	if _, err := withoutIdentity.CloudIdentity(); !errors.Is(err, ErrIdentityUnavailable) {
		t.Errorf("CloudIdentity sin identidad: %v", err)
	}
}

// Etapa N1, revisión G2-O1: antes de Load la huella no se comprobó y copied/machineUnverified siguen en falso, así que
// signingIdentity() falla cerrada con ErrMachineUnverified, aunque la carpeta sea de este equipo o sea una copia. Vale
// para todo lo que firma la llave: la nube (SignCloud, CloudIdentity), los .licreq (OfflineRequest) y las rutas que lo
// preguntan antes de ir a la red (SigningProblem). Después de Load, la carpeta de este equipo firma y la copia se niega
// con ErrCopiedInstallation.
func TestSigningRefusedBeforeLoad(t *testing.T) {
	h := newHarness(t)
	vectors := loadCloudVectors(t)
	request := vectors.RequestSignatures[0]
	unloaded := func(machine string) *Manager {
		directory := filepath.Join(t.TempDir(), "identity", "licencia")
		writeTestMachineRecord(t, h.fixtures, filepath.Dir(directory), request.Installation, machineOriginal)
		installation := h.fixtures.installations[request.Installation]
		return NewManager(Options{
			Directory:         directory,
			Installation:      &installation,
			PrivateKey:        h.fixtures.privateKeys[request.Installation],
			Trust:             h.fixtures.testTrust(),
			Now:               h.clock.now,
			MachineRetryDelay: time.Millisecond,
			MachineID:         func() (string, error) { return machine, nil },
		})
	}
	refused := func(name string, manager *Manager, expected error) {
		t.Helper()
		if _, err := manager.SignCloud([]byte(request.Message)); !errors.Is(err, expected) {
			t.Errorf("%s: SignCloud dio %v y se esperaba %v", name, err, expected)
		}
		if _, err := manager.CloudIdentity(); !errors.Is(err, expected) {
			t.Errorf("%s: CloudIdentity dio %v y se esperaba %v", name, err, expected)
		}
		if err := manager.SigningProblem(); !errors.Is(err, expected) {
			t.Errorf("%s: SigningProblem dio %v y se esperaba %v", name, err, expected)
		}
		if _, err := manager.OfflineRequest(OfflineActivate, "", "0.0.0-test"); !errors.Is(err, expected) {
			t.Errorf("%s: OfflineRequest dio %v y se esperaba %v", name, err, expected)
		}
	}

	copied := unloaded(machineOther)
	refused("copia antes de Load", copied, ErrMachineUnverified)
	if err := copied.Load(context.Background()); err != nil {
		t.Fatalf("Load de la copia: %v", err)
	}
	refused("copia después de Load", copied, ErrCopiedInstallation)

	original := unloaded(machineOriginal)
	refused("carpeta de este equipo antes de Load", original, ErrMachineUnverified)
	if err := original.Load(context.Background()); err != nil {
		t.Fatalf("Load de la carpeta de este equipo: %v", err)
	}
	signature, err := original.SignCloud([]byte(request.Message))
	if err != nil {
		t.Fatalf("después de Load la carpeta de este equipo debía firmar: %v", err)
	}
	if signature.Signature != request.Signature {
		t.Error("después de Load la firma no es la del vector")
	}
	if _, err := original.CloudIdentity(); err != nil {
		t.Errorf("CloudIdentity después de Load: %v", err)
	}
	if err := original.SigningProblem(); err != nil {
		t.Errorf("SigningProblem después de Load: %v", err)
	}
	if _, err := original.OfflineRequest(OfflineActivate, "", "0.0.0-test"); err != nil {
		t.Errorf("OfflineRequest después de Load: %v", err)
	}
}

// Con una identidad nueva (license/identity/regenerate, SwitchInstallation) el mensaje armado con el par anterior ya
// no se firma: la firma y el par devuelto son siempre de la identidad vigente.
func TestSignCloudFollowsTheCurrentIdentity(t *testing.T) {
	h := newHarness(t)
	vectors := loadCloudVectors(t)
	manager := cloudSigner(t, h, "installation-fixture-a", machineOriginal)
	var messageA, messageB, expectedB string
	for _, proof := range vectors.LinkProofs {
		switch proof.Name {
		case "installation_a":
			messageA = proof.Message
		case "installation_b":
			messageB, expectedB = proof.Message, proof.Proof
		}
	}
	if _, err := manager.SignCloud([]byte(messageB)); !errors.Is(err, ErrCloudPairMismatch) {
		t.Fatalf("antes del cambio, el mensaje de la otra identidad no se firma: %v", err)
	}
	directory := filepath.Join(t.TempDir(), "identity", "licencia")
	writeTestMachineRecord(t, h.fixtures, filepath.Dir(directory), "installation-fixture-b", machineOriginal)
	if err := manager.SwitchInstallation(directory, h.fixtures.installations["installation-fixture-b"], h.fixtures.privateKeys["installation-fixture-b"]); err != nil {
		t.Fatal(err)
	}
	if _, err := manager.SignCloud([]byte(messageA)); !errors.Is(err, ErrCloudPairMismatch) {
		t.Errorf("después del cambio, el mensaje de la identidad anterior no se firma: %v", err)
	}
	signature, err := manager.SignCloud([]byte(messageB))
	if err != nil || signature.Signature != expectedB || signature.ServerID != h.fixtures.installations["installation-fixture-b"].ServerID {
		t.Errorf("la identidad nueva firma con su llave y devuelve su par: %+v %v", signature, err)
	}
}
