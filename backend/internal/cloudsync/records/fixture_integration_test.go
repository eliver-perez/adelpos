//go:build integration

package records_test

// Fixture propio del paquete (como el de reports): una base temporal exclusiva, migrada desde cero, y la API real
// (administration.Service por HTTP, como la terminal) para abrir cuentas, cancelar por los tres caminos, unir mesas,
// cobrar y consultar los reportes. Los registros se arman después en una transacción REPEATABLE READ READ ONLY, como
// el envío.

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"local/ad-el-pos/server/internal/administration"
	"local/ad-el-pos/server/internal/catalog"
	"local/ad-el-pos/server/internal/database"
	"local/ad-el-pos/server/internal/licenseseats/seatstest"
	"local/ad-el-pos/server/internal/operations"
	"local/ad-el-pos/server/internal/payments"
)

type terminal struct {
	deviceID     string
	deviceToken  string
	sessionToken string
}

type recordsFixture struct {
	ctx          context.Context
	pool         *pgxpool.Pool
	service      *administration.Service
	provisioning string
	admin        terminal
	methods      map[string]string
	burger       catalog.Product
	double       catalog.Variant
	soda         catalog.Product
	meals        catalog.Category
	drinks       catalog.Category
	area         operations.Area
	tables       map[string]operations.Table
}

func randomID() string {
	var raw [16]byte
	_, _ = rand.Read(raw[:])
	raw[6] = (raw[6] & 0x0f) | 0x40
	raw[8] = (raw[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", raw[:4], raw[4:6], raw[6:8], raw[8:10], raw[10:])
}

func decode[T any](t *testing.T, body []byte) T {
	t.Helper()
	var result T
	if err := json.Unmarshal(body, &result); err != nil {
		t.Fatalf("La respuesta no cumple el contrato: %v: %s", err, body)
	}
	return result
}

// resetSchema deja la base temporal vacía (exige un nombre adel_pos_test_*).
func resetSchema(ctx context.Context, pool *pgxpool.Pool) error {
	_, err := pool.Exec(ctx, "DROP SCHEMA IF EXISTS app CASCADE; DROP TABLE IF EXISTS public.schema_migrations")
	return err
}

// newRecordsFixture migra una base desde cero, configura el restaurante y crea el catálogo, las mesas y el turno.
func newRecordsFixture(t *testing.T) *recordsFixture {
	t.Helper()
	dsn := os.Getenv("ADEL_TEST_DATABASE_URL")
	parsed, err := url.Parse(dsn)
	if err != nil || !strings.HasPrefix(parsed.Path, "/adel_pos_test_") {
		t.Fatal("Se requiere una base temporal exclusiva")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 600*time.Second)
	t.Cleanup(cancel)
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal("No se pudo abrir el pool temporal")
	}
	t.Cleanup(pool.Close)
	if err := resetSchema(ctx, pool); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := resetSchema(context.Background(), pool); err != nil {
			t.Error(err)
		}
	})
	if _, err := database.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	token := administration.NewToken()
	filename := filepath.Join(t.TempDir(), "provisioning")
	if err := os.WriteFile(filename, []byte(token), 0600); err != nil {
		t.Fatal(err)
	}
	fixture := &recordsFixture{ctx: ctx, pool: pool, provisioning: token, methods: map[string]string{},
		service: &administration.Service{Pool: pool, ProvisioningFile: filename, Seats: seatstest.Roomy()},
		tables:  map[string]operations.Table{}}
	setup := decode[map[string]any](t, fixture.call(t, terminal{}, "POST", "setup", map[string]string{
		"name": "Restaurante de la nube", "timezone": "America/Monterrey", "currency": "MXN", "theme": "light",
		"terminal_name": "Caja principal",
	}, 200))
	fixture.admin.deviceID = setup["device_id"].(string)
	fixture.admin.deviceToken = setup["device_token"].(string)
	login := decode[map[string]any](t, fixture.call(t, fixture.admin, "POST", "auth/login",
		map[string]string{"username": "admin", "password": "admin"}, 200))
	fixture.admin.sessionToken = login["session_token"].(string)
	for _, method := range decode[[]payments.Method](t, fixture.call(t, fixture.admin, "GET", "payments/methods", nil, 200)) {
		if method.Code != nil {
			fixture.methods[*method.Code] = method.ID
		}
	}
	fixture.seed(t)
	return fixture
}

// request ejecuta una petición HTTP real contra el servicio y devuelve código y cuerpo.
func (fixture *recordsFixture) request(terminal terminal, method, route string, body any) (int, []byte) {
	var reader *bytes.Reader
	if body == nil {
		reader = bytes.NewReader(nil)
	} else {
		encoded, _ := json.Marshal(body)
		reader = bytes.NewReader(encoded)
	}
	request := httptest.NewRequest(method, "/api/v1/"+route, reader)
	request.RemoteAddr = "127.0.0.1:52000"
	request.Header.Set("X-Provisioning-Token", fixture.provisioning)
	request.Header.Set("X-Device-ID", terminal.deviceID)
	request.Header.Set("X-Device-Token", terminal.deviceToken)
	request.Header.Set("Authorization", "Bearer "+terminal.sessionToken)
	response := httptest.NewRecorder()
	fixture.service.ServeHTTP(response, request)
	return response.Code, append([]byte{}, response.Body.Bytes()...)
}

func (fixture *recordsFixture) call(t *testing.T, terminal terminal, method, route string, body any, status int) []byte {
	t.Helper()
	code, response := fixture.request(terminal, method, route, body)
	if code != status {
		t.Fatalf("%s %s: esperado %d recibido %d: %s", method, route, status, code, response)
	}
	return response
}

func (fixture *recordsFixture) get(t *testing.T, route string) []byte {
	t.Helper()
	return fixture.call(t, fixture.admin, "GET", route, nil, 200)
}

// mutate agrega un operation_id nuevo al cuerpo de una escritura.
func (fixture *recordsFixture) mutate(t *testing.T, method, route string, body map[string]any) []byte {
	t.Helper()
	if body == nil {
		body = map[string]any{}
	}
	if identifier, _ := body["operation_id"].(string); identifier == "" {
		body["operation_id"] = randomID()
	}
	return fixture.call(t, fixture.admin, method, route, body, 200)
}

func structToMap(value any) map[string]any {
	encoded, _ := json.Marshal(value)
	result := map[string]any{}
	_ = json.Unmarshal(encoded, &result)
	return result
}

// seed crea dos categorías, una hamburguesa con la variante «Doble», un refresco, el salón con doce mesas y el turno.
func (fixture *recordsFixture) seed(t *testing.T) {
	t.Helper()
	create := func(route string, value any) []byte {
		return fixture.call(t, fixture.admin, "POST", route, value, 200)
	}
	fixture.meals = decode[catalog.Category](t, create("catalog/categories",
		catalog.Category{Metadata: catalog.Metadata{Name: "Platillos N1", Active: true}}))
	fixture.drinks = decode[catalog.Category](t, create("catalog/categories",
		catalog.Category{Metadata: catalog.Metadata{Name: "Bebidas N1", Active: true}}))
	fixture.burger = decode[catalog.Product](t, create("catalog/products", catalog.Product{
		Metadata: catalog.Metadata{Name: "Hamburguesa N1", Active: true}, CategoryID: fixture.meals.ID, Code: "HAMB-N1",
		Kind: "product", BasePrice: "120", Variants: []catalog.Variant{{Name: "Doble", Code: "HAMB-N1-D", Price: "150", Active: true}},
	}))
	fixture.double = fixture.burger.Variants[0]
	fixture.soda = decode[catalog.Product](t, create("catalog/products", catalog.Product{
		Metadata: catalog.Metadata{Name: "Refresco N1", Active: true}, CategoryID: fixture.drinks.ID, Code: "REFR-N1",
		Kind: "product", BasePrice: "35",
	}))
	fixture.area = decode[operations.Area](t, fixture.mutate(t, "POST", "restaurant/areas",
		structToMap(operations.Area{Name: "Salón N1", Active: true})))
	for index := 1; index <= 12; index++ {
		name := fmt.Sprintf("Mesa %d", index)
		fixture.tables[name] = decode[operations.Table](t, fixture.mutate(t, "POST", "restaurant/tables", structToMap(operations.Table{
			AreaID: fixture.area.ID, Name: name, Shape: "rectangle", X: 10 + (index%6)*120, Y: 10 + (index/6)*90, Width: 100,
			Height: 72, Seats: 4, Active: true,
		})))
	}
	fixture.mutate(t, "POST", "payments/shifts", map[string]any{"opening_float": "500"})
}

func line(product catalog.Product, quantity int) catalog.LineRequest {
	return catalog.LineRequest{ProductID: product.ID, Quantity: quantity}
}

func (fixture *recordsFixture) doubleBurgers(quantity int) catalog.LineRequest {
	variant := fixture.double.ID
	return catalog.LineRequest{ProductID: fixture.burger.ID, VariantID: &variant, Quantity: quantity}
}

// account abre una cuenta (en una mesa por su nombre, o para llevar si table es "") y confirma sus partidas.
func (fixture *recordsFixture) account(t *testing.T, name, table string, extra map[string]any, lines ...catalog.LineRequest) operations.Bill {
	t.Helper()
	body := map[string]any{"name": name, "mode": "dine_in"}
	if table == "" {
		body["mode"] = "takeaway"
		body["origin"] = "Ventanilla"
	} else {
		body["table_id"] = fixture.tables[table].ID
	}
	for key, value := range extra {
		body[key] = value
	}
	bill := decode[operations.Bill](t, fixture.mutate(t, "POST", "restaurant/accounts", body))
	draft := make([]operations.DraftItem, 0, len(lines))
	for _, item := range lines {
		draft = append(draft, operations.DraftItem{ID: randomID(), LineRequest: item})
	}
	route := "restaurant/accounts/" + bill.Account.ID
	bill = decode[operations.Bill](t, fixture.mutate(t, "PUT", route+"/draft", map[string]any{
		"revision": bill.Account.Revision, "items": draft,
	}))
	preview := decode[operations.QuoteResult](t, fixture.get(t, route+"/preview"))
	return decode[operations.Bill](t, fixture.mutate(t, "POST", route+"/confirm", map[string]any{
		"revision": bill.Account.Revision, "expected_fingerprint": preview.Fingerprint,
	}))
}

func (fixture *recordsFixture) refresh(t *testing.T, accountID string) operations.Bill {
	t.Helper()
	return decode[operations.Bill](t, fixture.get(t, "restaurant/accounts/"+accountID))
}

func (fixture *recordsFixture) finance(t *testing.T, accountID string) payments.Finance {
	t.Helper()
	return decode[payments.Finance](t, fixture.get(t, "payments/accounts/"+accountID))
}

// activeLine es el renglón activo de una versión de partida.
func activeLine(t *testing.T, bill operations.Bill, productID string) operations.ConfirmedLine {
	t.Helper()
	for _, item := range bill.Lines {
		if item.State == "active" && item.Request.ProductID == productID {
			return item
		}
	}
	t.Fatalf("La cuenta %d no tiene un renglón activo de %s", bill.Account.Folio, productID)
	return operations.ConfirmedLine{}
}

// cancelUnits cancela unidades de una versión («Cancelar», item.cancelled).
func (fixture *recordsFixture) cancelUnits(t *testing.T, accountID, versionID string, quantity int, reason string) {
	t.Helper()
	fixture.mutate(t, "POST", "restaurant/accounts/"+accountID+"/cancel", map[string]any{
		"revision": fixture.refresh(t, accountID).Account.Revision, "version_id": versionID, "quantity": quantity, "reason": reason,
	})
}

// edit modifica una partida enviada («Modificar», item.modified), con la vista previa y su huella.
func (fixture *recordsFixture) edit(t *testing.T, accountID, versionID string, request catalog.LineRequest, reason string) {
	t.Helper()
	body := map[string]any{"revision": fixture.refresh(t, accountID).Account.Revision, "version_id": versionID,
		"line": request, "reason": reason}
	path := "restaurant/accounts/" + accountID
	body["expected_fingerprint"] = decode[operations.QuoteResult](t,
		fixture.call(t, fixture.admin, "POST", path+"/edit-preview", body, 200)).Fingerprint
	fixture.mutate(t, "POST", path+"/edit", body)
}

// join une mesas desde una mesa ocupada.
func (fixture *recordsFixture) join(t *testing.T, start string, others ...string) operations.TableUnion {
	t.Helper()
	ids := []string{}
	for _, name := range others {
		ids = append(ids, fixture.tables[name].ID)
	}
	return decode[struct {
		Union operations.TableUnion `json:"union"`
	}](t, fixture.mutate(t, "POST", "restaurant/table-unions", map[string]any{
		"start_table_id": fixture.tables[start].ID, "table_ids": ids,
	})).Union
}

// removeFromUnion quita una mesa de una unión (con dos mesas, la unión se deshace).
func (fixture *recordsFixture) removeFromUnion(t *testing.T, union operations.TableUnion, table string) {
	t.Helper()
	revision := fixture.scalar(t, "SELECT revision::text FROM app.table_unions WHERE id=$1", union.ID)
	fixture.mutate(t, "POST", "restaurant/table-unions/"+union.ID+"/tables/"+fixture.tables[table].ID+"/remove",
		map[string]any{"revision": json.Number(revision)})
}

// move cambia la cuenta de mesa.
func (fixture *recordsFixture) move(t *testing.T, accountID, table string) {
	t.Helper()
	fixture.mutate(t, "POST", "restaurant/accounts/"+accountID+"/move", map[string]any{
		"revision": fixture.refresh(t, accountID).Account.Revision, "table_id": fixture.tables[table].ID,
	})
}

// pay registra un pago en efectivo («total» o «partial» con su importe) y devuelve el pago.
func (fixture *recordsFixture) pay(t *testing.T, accountID, mode, amount string) payments.PaymentRecord {
	t.Helper()
	body := map[string]any{"method_id": fixture.methods["cash"], "mode": mode,
		"expected_balance": fixture.finance(t, accountID).Balance}
	if amount != "" {
		body["amount"] = amount
	}
	return decode[struct {
		Payment payments.PaymentRecord `json:"payment"`
	}](t, fixture.call(t, fixture.admin, "POST", "payments/accounts/"+accountID+"/payments",
		withOperation(body), 200)).Payment
}

func withOperation(body map[string]any) map[string]any {
	body["operation_id"] = randomID()
	return body
}

// refund devuelve parte de un pago.
func (fixture *recordsFixture) refund(t *testing.T, accountID string, payment payments.PaymentRecord, amount string) {
	t.Helper()
	fixture.call(t, fixture.admin, "POST", "payments/accounts/"+accountID+"/refunds", withOperation(map[string]any{
		"mode": "payment", "payment_id": payment.ID, "amount": amount, "method_id": fixture.methods["cash"],
		"reason": "Devolución de prueba N1",
	}), 200)
}

// reportRows corre un reporte por HTTP y devuelve sus renglones.
func (fixture *recordsFixture) reportRows(t *testing.T, id, query string) []map[string]any {
	t.Helper()
	route := "reports/run/" + id
	if query != "" {
		route += "?" + query
	}
	return decode[struct {
		Rows []map[string]any `json:"rows"`
	}](t, fixture.get(t, route)).Rows
}

// readOnly corre fn en una transacción REPEATABLE READ READ ONLY, como el envío, y comprueba que no tomó candados
// consultivos.
func (fixture *recordsFixture) readOnly(t *testing.T, fn func(tx pgx.Tx)) {
	t.Helper()
	tx, err := fixture.pool.BeginTx(fixture.ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(context.Background())
	fn(tx)
	var locks int
	if err := tx.QueryRow(fixture.ctx, `SELECT count(*) FROM pg_locks WHERE locktype='advisory' AND pid=pg_backend_pid()`).
		Scan(&locks); err != nil {
		t.Fatal(err)
	}
	if locks != 0 {
		t.Fatalf("el armado de registros tomó %d candados consultivos", locks)
	}
}

func (fixture *recordsFixture) scalar(t *testing.T, query string, args ...any) string {
	t.Helper()
	var value string
	if err := fixture.pool.QueryRow(fixture.ctx, query, args...).Scan(&value); err != nil {
		t.Fatal(err)
	}
	return value
}

func text(value any) string {
	if value == nil {
		return "<nil>"
	}
	return fmt.Sprint(value)
}
