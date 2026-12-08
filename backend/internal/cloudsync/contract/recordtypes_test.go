package contract

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// contractDirectory es la copia del contrato de la nube (contracts/nube/ORIGEN.md), sin cambios. Si un caso no
// coincide, el error está en la integración: esos archivos no se editan.
const contractDirectory = "../../../../contracts/nube/v1"

// La copia embebida de record-types.json es byte por byte la del contrato (la escribe scripts/sync-metadata.mjs).
func TestEmbeddedRecordTypesIsTheContractCopy(t *testing.T) {
	original, err := os.ReadFile(filepath.Join(contractDirectory, "schemas", "record-types.json"))
	if err != nil {
		t.Fatalf("no se pudo leer record-types.json del contrato: %v", err)
	}
	if !bytes.Equal(original, recordTypesJSON) {
		t.Fatal("la copia embebida de record-types.json no es la del contrato: ejecuta ./scripts/dev.sh sync")
	}
	onDisk, err := os.ReadFile("record-types.json")
	if err != nil || !bytes.Equal(onDisk, original) {
		t.Fatal("backend/internal/cloudsync/contract/record-types.json no es la del contrato")
	}
}

// Los 55 tipos del contrato: 52 copian una tabla (27 cambian, salvo legacy_import_batches que es uno de ellos) y 3 los
// arma el punto de venta.
func TestRecordTypesFromTheContract(t *testing.T) {
	all := RecordTypes()
	if len(all) != 55 || len(TableRecordTypes()) != 52 {
		t.Fatalf("tipos: %d (con tabla: %d); se esperaban 55 y 52", len(all), len(TableRecordTypes()))
	}
	mutableTables := 0
	for _, recordType := range TableRecordTypes() {
		if recordType.Mutable {
			mutableTables++
		}
		if recordType.Table != recordType.Name {
			t.Errorf("%s: el tipo se llama como su tabla (%s)", recordType.Name, recordType.Table)
		}
		if recordType.query == nil || recordType.query.selectList == "" {
			t.Errorf("%s: no tiene consultas", recordType.Name)
		}
	}
	if mutableTables != 27 {
		t.Errorf("tablas de tipos que cambian: %d; se esperaban 27", mutableTables)
	}
	for _, name := range []string{TypeUnitCancellation, TypeOpenAccounts, TypeLedgerCheckpoint} {
		recordType := LookupRecordType(name)
		if recordType == nil || recordType.CopiesTable() || recordType.ColumnsRule != ColumnsContract {
			t.Errorf("%s: debe ser un tipo propio del punto de venta", name)
		}
	}
	if LookupRecordType(TypeOpenAccounts).ID.Value != OpenAccountsID || !LookupRecordType(TypeOpenAccounts).Mutable {
		t.Error("open_accounts cambia y su id es siempre «current»")
	}
	if LookupRecordType(TypeLedgerCheckpoint).ID.Kind != IDUUID || LookupRecordType(TypeUnitCancellation).Mutable {
		t.Error("ledger_checkpoint tiene un UUID propio y unit_cancellation solo se agrega")
	}
	if LookupRecordType("restaurant_items") != nil || LookupRecordType("sessions") != nil {
		t.Error("lo que nunca se envía (contrato §9.8) no es un tipo")
	}
	// Las prohibidas de §9.2 nunca viajan.
	for _, name := range []string{"password_hash", "PIN_HASH", "secret_hash", "api_token", "old_password", "private_key_pem"} {
		if !ForbiddenColumn(name) {
			t.Errorf("%s debía estar prohibida", name)
		}
	}
	if ForbiddenColumn("display_name") {
		t.Error("display_name no está prohibida")
	}
	users := LookupRecordType("users")
	if !users.IsExcluded("password_hash") || !users.IsExcluded("support") || users.Column("password_hash") != nil {
		t.Error("users excluye password_hash y support")
	}
}
