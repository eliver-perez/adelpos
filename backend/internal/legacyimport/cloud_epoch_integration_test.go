//go:build integration

package legacyimport

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"local/ad-el-pos/server/internal/cloudsync/epoch"
)

// Etapa N1 (sugerencia 5): la importación del historial cambia la semilla de la época del envío a la nube en su misma
// transacción, esté o no vinculada la instalación. Importar y reemplazar el historial cambian la época; una importación
// que falla (antes o después de escribir lo vivo) la deja igual. La época del catálogo de las terminales no cambia por
// la semilla.
func TestLegacyImportRenewsCloudEpoch(t *testing.T) {
	pool := testDatabase(t)
	admin, device := installation(t, pool)
	ctx := context.Background()
	compute := func() string {
		t.Helper()
		value, err := epoch.Compute(ctx, pool)
		if err != nil {
			t.Fatal(err)
		}
		return value
	}
	seed := func() string {
		return queryText(t, pool, "SELECT seed::text FROM app.cloud_state")
	}
	initial := compute()
	catalogEpoch := queryText(t, pool, "SELECT epoch::text FROM app.catalog_epoch")
	first, err := importSynthetic(t, pool, standardSynthetic(), admin, device, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	imported := compute()
	if imported == initial {
		t.Fatal("importar el historial no cambió la época")
	}
	// Una importación que falla, con el historial escrito o con lo vivo ya reemplazado, no cambia la semilla.
	failing := errors.New("falla provocada")
	for name, hooks := range map[string]*Hooks{
		"después del historial": {AfterHistory: func(context.Context, pgx.Tx) error { return failing }},
		"después de lo vivo":    {AfterLive: func(context.Context, pgx.Tx) error { return failing }},
	} {
		before := seed()
		if _, err := importSynthetic(t, pool, standardSynthetic(), admin, device, first.BatchID, hooks); !errors.Is(err, failing) {
			t.Fatalf("%s: %v", name, err)
		}
		if seed() != before || compute() != imported {
			t.Fatalf("una importación que falló (%s) cambió la época", name)
		}
	}
	// Dentro de la transacción de la importación ya se ve la época nueva (el historial nuevo y la época nueva juntos).
	var inside string
	_, err = importSynthetic(t, pool, standardSynthetic(), admin, device, first.BatchID, &Hooks{
		AfterLive: func(ctx context.Context, tx pgx.Tx) error {
			var err error
			inside, err = epoch.Compute(ctx, tx)
			return err
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	replaced := compute()
	if replaced == imported || inside != replaced {
		t.Fatalf("el reemplazo del historial: antes %s, dentro %s, después %s", imported, inside, replaced)
	}
	if after := queryText(t, pool, "SELECT epoch::text FROM app.catalog_epoch"); after != catalogEpoch {
		t.Fatalf("la importación cambió catalog_epoch: %s %s", catalogEpoch, after)
	}
}
