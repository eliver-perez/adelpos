package administration

import (
	"context"
	"errors"
	"testing"
)

// Etapa N3, revisión independiente (R-5 de $SP/doc-rev.md; falla con 858717a8): cloud/auto-link acepta cualquier
// notice_version bien formada, también «1», el aviso de la N2, que no dice a qué cuenta ni a qué sucursal se conecta.
// Los tres botones automáticos solo existen en un escritorio que muestra la versión 2 con el destino (N3-D11): una
// aceptación de otra versión no es la del aviso con destino y debería responder CLOUD_NOTICE_REQUIRED sin mirar nada
// más. (cloud/link sigue aceptando «1»: un escritorio 0.21.0 con un servidor 0.22.0 la manda con la clave.)
func TestRevisionN3R5AutoLinkNeedsTheNoticeWithTheTarget(t *testing.T) {
	service := &Service{}
	principal := Principal{Permissions: []string{cloudManagePermission}}
	body := []byte(`{"intent":"connect","notice_accepted":true,"notice_version":"1",` +
		`"target":{"account_name":"Cuenta","branch_name":"Sucursal"}}`)
	_, err := service.cloudRoutes(context.Background(), nil, Request{Method: "POST", Body: body}, principal, "cloud/auto-link")
	var fault *Fault
	if !errors.As(err, &fault) || fault.Code != "CLOUD_NOTICE_REQUIRED" {
		t.Fatalf("R-5: cloud/auto-link con notice_version «1» pasó la comprobación del aviso (respondió %v); se "+
			"esperaba CLOUD_NOTICE_REQUIRED", err)
	}
}
