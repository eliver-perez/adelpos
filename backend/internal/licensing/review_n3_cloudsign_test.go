package licensing

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

// Etapa N3, revisión independiente (la firma): un barrido de SignCloud más allá de las 19 variantes de la Fase A.
// Para cada primer renglón (los cuatro de la nube y prefijos parecidos: espacios, tabulador, BOM, mayúsculas y
// minúsculas, V2, sin guion, con guion bajo, letras de ancho completo, los del servidor de licencias…) y cada número de
// renglones de 1 a 14, con el par de la identidad que firma en los renglones 6 y 7 **y** en el 9 y el 10 (para que un
// mensaje mal clasificado no se salve por ErrCloudPairMismatch), solo firman las cuatro formas del contrato. Las
// cuatro formas, con salto final, «\r\n», un renglón vacío o un renglón extra en medio, tampoco.
func TestRevisionN3SignCloudOnlyTheFourShapes(t *testing.T) {
	h := newHarness(t)
	manager := cloudSigner(t, h, "installation-fixture-a", machineOriginal)
	pair := h.fixtures.installations["installation-fixture-a"]
	valid := map[string]int{
		"ADELPOS-CLOUD-V1-LINK":           10,
		"ADELPOS-CLOUD-V1-REQ":            12,
		"ADELPOS-CLOUD-V1-AUTOLINK-CHECK": 9,
		"ADELPOS-CLOUD-V1-AUTOLINK":       9,
	}
	prefixes := []string{
		"ADELPOS-CLOUD-V1-LINK", "ADELPOS-CLOUD-V1-REQ", "ADELPOS-CLOUD-V1-AUTOLINK-CHECK", "ADELPOS-CLOUD-V1-AUTOLINK",
		"ADELPOS-CLOUD-V1-AUTOLINK-CHECK ", " ADELPOS-CLOUD-V1-AUTOLINK", "ADELPOS-CLOUD-V1-AUTOLINK\t",
		"\ufeffADELPOS-CLOUD-V1-AUTOLINK", "ADELPOS-CLOUD-V1-AUTOLINK\x00", "ADELPOS-CLOUD-V1-AUTOLINK-CHECK-V2",
		"ADELPOS-CLOUD-V1-AUTOLINKCHECK", "ADELPOS-CLOUD-V1-AUTOLINK_CHECK", "ADELPOS-CLOUD-V2-AUTOLINK-CHECK",
		"ADELPOS-CLOUD-V2-AUTOLINK", "Adelpos-Cloud-V1-Autolink", "adelpos-cloud-v1-autolink-check",
		"ADELPOS-CLOUD-V1-LINK-AUTO", "ADELPOS-CLOUD-V1-AUTO", "ADELPOS-CLOUD-V1", "ADELPOS-CLOUD-V1-",
		"\uff21DELPOS-CLOUD-V1-AUTOLINK", "ADELPOS-CLOUD-V1-AUTOLINK-CHECK-", "ADELPOS-CLOUD-V1-AUTOLINK-LINK",
		"ADELPOS-LIC-V1", "ADELPOS-LICREQ-V1", "ADELPOS-LIC-V1-AUTOLINK", "ADELPOS-CLOUD-V1-REQ-AUTOLINK",
	}
	build := func(prefix string, count int) string {
		lines := make([]string, count)
		lines[0] = prefix
		for index := 1; index < count; index++ {
			switch index + 1 {
			case 6, 9:
				lines[index] = pair.ServerID
			case 7, 10:
				lines[index] = pair.PublicKey
			default:
				lines[index] = fmt.Sprintf("renglon-%d", index+1)
			}
		}
		return strings.Join(lines, "\n")
	}
	signed := 0
	for _, prefix := range prefixes {
		for count := 1; count <= 14; count++ {
			message := build(prefix, count)
			_, err := manager.SignCloud([]byte(message))
			if valid[prefix] == count {
				signed++
				if err != nil {
					t.Errorf("%q con %d renglones debía firmarse: %v", prefix, count, err)
				}
				for name, broken := range map[string]string{
					"salto final":      message + "\n",
					"\\r\\n":           strings.ReplaceAll(message, "\n", "\r\n"),
					"renglón vacío":    strings.Replace(message, "\n", "\n\n", 1),
					"renglón de más":   strings.Replace(message, "\n", "\nextra\n", 1),
					"renglón de menos": message[strings.Index(message, "\n")+1:],
				} {
					if _, err := manager.SignCloud([]byte(broken)); !errors.Is(err, ErrNotCloudMessage) {
						t.Errorf("%q con %d renglones y %s: se esperaba ErrNotCloudMessage y resultó %v", prefix, count, name, err)
					}
				}
				continue
			}
			if !errors.Is(err, ErrNotCloudMessage) {
				t.Errorf("%q con %d renglones: se esperaba ErrNotCloudMessage y resultó %v", prefix, count, err)
			}
		}
	}
	if signed != 4 {
		t.Fatalf("se firmaron %d formas; se esperaban las 4 del contrato", signed)
	}
}
