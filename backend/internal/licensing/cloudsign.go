package licensing

// Etapa N1 (Fase A): la firma para ADEL POS Cloud (contracts/nube/v1, secciones 3.4, 5.3 y 6.2; guía de integración,
// sección 3, cambio C15). La nube no tiene llaves ni secretos propios: la instalación firma con su misma llave de
// licencias. Por eso la firma vive aquí, donde vive la llave, y solo firma los cuatro mensajes de la nube:
//
//   - pide la llave a signingIdentity(), que se niega sin identidad, con la instalación copiada o sin la huella del
//     equipo comprobada, también antes de Load (ErrIdentityUnavailable, ErrCopiedInstallation, ErrMachineUnverified):
//     una copia de la carpeta de datos no puede enviar a la nube con la identidad de la original;
//   - solo firma un mensaje cuyo primer renglón es exactamente ADELPOS-CLOUD-V1-LINK con 10 renglones,
//     ADELPOS-CLOUD-V1-REQ con 12, o (etapa N3, contrato 1.1.0, sección 5 bis.4) ADELPOS-CLOUD-V1-AUTOLINK-CHECK o
//     ADELPOS-CLOUD-V1-AUTOLINK con 9, sin salto final, sin «\r» ni renglones vacíos. El primer renglón se compara
//     completo, nunca por prefijo. Nada más pasa: tampoco los mensajes del servidor de licencias (ADELPOS-LIC-V1,
//     ADELPOS-LICREQ-V1), así que esta función no sirve para firmar ante él;
//   - el par que va dentro del mensaje debe ser el de la identidad que firma (N1-A-D1): si la identidad cambió entre
//     pedir el desafío y firmar (license/identity/regenerate), se niega en lugar de firmar con otra llave;
//   - devuelve la firma y el par de esa misma identidad, para los encabezados de la petición. La llave privada nunca
//     sale de este paquete.
//
// Los prefijos se repiten aquí a propósito (también están en cloudsync/contract): este paquete decide solo qué firma,
// sin depender del código del envío.

import (
	"bytes"
	"errors"
)

// Primeros renglones y número de renglones de los cuatro mensajes de la nube. Los dos de la conexión automática
// (la consulta y la vinculación) tienen los mismos renglones y el par en el mismo lugar que el de vincular con clave,
// sin el renglón de la clave.
const (
	cloudLinkPrefix          = "ADELPOS-CLOUD-V1-LINK"
	cloudLinkLines           = 10
	cloudRequestPrefix       = "ADELPOS-CLOUD-V1-REQ"
	cloudRequestLines        = 12
	cloudAutoLinkCheckPrefix = "ADELPOS-CLOUD-V1-AUTOLINK-CHECK"
	cloudAutoLinkPrefix      = "ADELPOS-CLOUD-V1-AUTOLINK"
	cloudAutoLinkLines       = 9
)

// ErrNotCloudMessage: SignCloud solo firma los cuatro mensajes del contrato de la nube.
var ErrNotCloudMessage = errors.New("solo se firman los mensajes de ADEL POS Cloud (ADELPOS-CLOUD-V1-LINK, ADELPOS-CLOUD-V1-AUTOLINK-CHECK, ADELPOS-CLOUD-V1-AUTOLINK y ADELPOS-CLOUD-V1-REQ)")

// ErrCloudPairMismatch: el par dentro del mensaje no es el de la identidad que firmaría (cambió entre pedir el desafío
// y firmar). Se vuelve a empezar con CloudIdentity.
var ErrCloudPairMismatch = errors.New("el mensaje es de otra identidad de esta instalación")

// CloudSignature es una firma para la nube y el par de la identidad que la hizo.
type CloudSignature struct {
	// Signature es la firma Ed25519 del mensaje, en base64url sin relleno (86 caracteres): «proof» al vincular,
	// X-AdelPOS-Signature en las peticiones.
	Signature string
	// ServerID y PublicKey son el par de la identidad que firmó (X-AdelPOS-Server-Id y X-AdelPOS-Public-Key).
	ServerID  string
	PublicKey string
}

// CloudIdentity es el par con que firmaría SignCloud ahora (server_id e installation_public_key), para pedir el
// desafío y armar el mensaje. Se niega igual que SignCloud: sin identidad, copiada o sin la huella comprobada.
func (manager *Manager) CloudIdentity() (Installation, error) {
	installation, _, err := manager.signingIdentity()
	if err != nil {
		return Installation{}, err
	}
	return installation, nil
}

// SignCloud firma un mensaje de ADEL POS Cloud (cloudsync/contract.LinkMessage, AutoLinkCheckMessage, AutoLinkMessage o
// RequestMessage) con la llave de licencias de la instalación y devuelve la firma con el par que la hizo. Se niega con
// ErrNotCloudMessage si no es uno de los cuatro mensajes de la nube, con ErrCloudPairMismatch si el par del mensaje no
// es el de la identidad vigente, y con ErrIdentityUnavailable, ErrCopiedInstallation o ErrMachineUnverified si la
// identidad no puede firmar.
func (manager *Manager) SignCloud(message []byte) (CloudSignature, error) {
	serverID, publicKey, err := cloudMessagePair(message)
	if err != nil {
		return CloudSignature{}, err
	}
	installation, private, err := manager.signingIdentity()
	if err != nil {
		return CloudSignature{}, err
	}
	if serverID != installation.ServerID || publicKey != installation.PublicKey {
		return CloudSignature{}, ErrCloudPairMismatch
	}
	return CloudSignature{
		Signature: SignProof(private, string(message)),
		ServerID:  installation.ServerID,
		PublicKey: installation.PublicKey,
	}, nil
}

// cloudMessagePair comprueba que el mensaje sea uno de los cuatro de la nube y devuelve el par que trae: renglones 6 y
// 7 en ADELPOS-CLOUD-V1-LINK, ADELPOS-CLOUD-V1-AUTOLINK-CHECK y ADELPOS-CLOUD-V1-AUTOLINK; 9 y 10 en
// ADELPOS-CLOUD-V1-REQ (secciones 5.3, 5 bis.4 y 6.2).
func cloudMessagePair(message []byte) (string, string, error) {
	if bytes.HasSuffix(message, []byte("\n")) || bytes.IndexByte(message, '\r') >= 0 {
		return "", "", ErrNotCloudMessage
	}
	lines := bytes.Split(message, []byte("\n"))
	for _, line := range lines {
		if len(line) == 0 {
			return "", "", ErrNotCloudMessage
		}
	}
	switch {
	case string(lines[0]) == cloudLinkPrefix && len(lines) == cloudLinkLines:
		return string(lines[5]), string(lines[6]), nil
	case string(lines[0]) == cloudRequestPrefix && len(lines) == cloudRequestLines:
		return string(lines[8]), string(lines[9]), nil
	case (string(lines[0]) == cloudAutoLinkCheckPrefix || string(lines[0]) == cloudAutoLinkPrefix) &&
		len(lines) == cloudAutoLinkLines:
		return string(lines[5]), string(lines[6]), nil
	}
	return "", "", ErrNotCloudMessage
}
