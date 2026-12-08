package engine

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"local/ad-el-pos/server/internal/cloudsync/contract"
)

// Las fuentes de la carga inicial: cada tipo que copia una tabla una vez, más unit_cancellation; los once legacy_* que
// solo se agregan marcados; los libros por sequence y todo lo demás por su llave primaria (nunca ctid); y al final las
// tablas de una fila, con payment_settings (que siempre existe) como la última.
func TestHistorySources(t *testing.T) {
	sources := historySources()
	seen := map[string]int{}
	legacy := 0
	for _, src := range sources {
		seen[src.name]++
		if src.legacy {
			legacy++
			if src.rt == nil || src.rt.Group != groupLegacy || src.rt.Mutable {
				t.Errorf("%s no es un legacy_* que solo se agrega", src.name)
			}
		}
		switch src.name {
		case "sales_recognitions", "legacy_sales_recognitions":
			if src.order != contract.OrderSequence {
				t.Errorf("%s se lee por sequence", src.name)
			}
		default:
			if src.order != contract.OrderPrimaryKey {
				t.Errorf("%s se lee por su llave primaria", src.name)
			}
		}
	}
	if legacy != 11 {
		t.Fatalf("legacy_* que solo se agregan: %d", legacy)
	}
	for _, rt := range contract.TableRecordTypes() {
		if seen[rt.Name] != 1 {
			t.Errorf("%s aparece %d veces en la carga", rt.Name, seen[rt.Name])
		}
	}
	if seen[contract.TypeUnitCancellation] != 1 || len(sources) != len(contract.TableRecordTypes())+1 {
		t.Fatalf("fuentes: %d", len(sources))
	}
	if last := sources[len(sources)-1]; last.name != "payment_settings" {
		t.Fatalf("la última fuente es %s", last.name)
	}
	mutable := 0
	for _, src := range sources {
		if src.rt != nil && src.rt.Mutable {
			mutable++
		}
	}
	if mutable != 27 {
		t.Fatalf("tipos que cambian: %d", mutable)
	}
}

// El tamaño calculado de un registro nunca es menor que lo que ocupa en el cuerpo, y partition respeta los dos límites
// y el orden (el último registro, donde va el corte, queda al final del último lote).
func TestPartition(t *testing.T) {
	e := &Engine{limits: defaultLimits(), appVersion: "0.20.0", schemaVersion: 33}
	e.limits.maxRecords = 7
	e.limits.maxBytes = 4000
	var records []contract.Record
	for index := range 40 {
		data := fmt.Sprintf(`{"id":"%s","name":"%s"}`, newUUID(), strings.Repeat("x", index*13))
		records = append(records, contract.Record{Type: "catalog_categories", ID: newUUID(), Version: int64(index + 2),
			Data: json.RawMessage(data)})
	}
	records = append(records, contract.Record{Type: "catalog_categories", ID: newUUID(), Version: 9, Deleted: true})
	chunks := e.partition(records)
	total := 0
	for index, chunk := range chunks {
		if len(chunk) == 0 || len(chunk) > 7 {
			t.Fatalf("lote %d con %d registros", index, len(chunk))
		}
		_, body, err := e.encodeBatch(contract.StreamLive, int64(index+1), "epoca-de-prueba", time.Now(), nil, chunk)
		if err != nil {
			t.Fatal(err)
		}
		estimated := envelopeReserve
		for position := range chunk {
			estimated += recordSize(&chunk[position])
		}
		if len(body) > estimated {
			t.Fatalf("lote %d: el cuerpo mide %d y el cálculo %d", index, len(body), estimated)
		}
		for position := range chunk {
			if chunk[position].ID != records[total+position].ID {
				t.Fatal("partition cambió el orden")
			}
		}
		total += len(chunk)
	}
	if total != len(records) || chunks[len(chunks)-1][len(chunks[len(chunks)-1])-1].ID != records[len(records)-1].ID {
		t.Fatal("partition perdió registros o el último no quedó al final")
	}
	// Un registro más grande que el límite va solo en su lote.
	big := contract.Record{Type: "catalog_categories", ID: newUUID(), Version: 2,
		Data: json.RawMessage(`{"name":"` + strings.Repeat("y", 5000) + `"}`)}
	chunks = e.partition([]contract.Record{records[0], big, records[1]})
	if len(chunks) != 3 || len(chunks[1]) != 1 {
		t.Fatalf("el registro grande: %d lotes", len(chunks))
	}
}

func TestNewUUID(t *testing.T) {
	seen := map[string]bool{}
	for range 100 {
		id := newUUID()
		if !contract.IsUUIDv4(id) || seen[id] {
			t.Fatalf("uuid %q", id)
		}
		seen[id] = true
	}
}

func TestSameJSON(t *testing.T) {
	if !sameJSON(nil, nil) || sameJSON(nil, []byte(`["a"]`)) || !sameJSON([]byte(`["a", "b"]`), []byte(`["a","b"]`)) ||
		sameJSON([]byte(`["a"]`), []byte(`["b"]`)) {
		t.Fatal("sameJSON")
	}
}
