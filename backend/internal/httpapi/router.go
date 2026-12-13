package httpapi

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"net/http"
	"slices"
	"time"

	"local/ad-el-pos/server/internal/apicontract"
	"local/ad-el-pos/server/internal/database"
	"local/ad-el-pos/server/internal/product"
)

type Probe func(context.Context) database.Health

// capabilities son las funciones que anuncia /api/v1/version. Un cliente comprueba las que necesita en lugar de
// suponerlas por la versión; desde la etapa 9G se agregan las de la API para Android.
var capabilities = []string{
	"technical-health",
	"identity-administration",
	"catalog-administration",
	"exact-price-preview",
	"restaurant-operations",
	"kitchen-preparation",
	"persistent-print-queue",
	"authenticated-sse-v1",
	"client-version-check",
	"openapi-v1",
	"catalog-sync-v1",
	"catalog-image-content",
	"catalog-sold-out",
	"offline-orders-v1",
	"state-recovery-v1",
	// Etapa A1 (fase B): versión mínima por tipo de cliente (min_client_versions), entrada con PIN en los teléfonos y
	// tabletas de meseros con su credencial de envío de pedidos sin conexión, y su administración (PIN, nombre corto,
	// color, desbloqueo y bloqueo por inactividad de cada dispositivo). El escritorio 0.12.0 muestra lo del PIN solo
	// si el servidor anuncia waiter-pin-v1, así que sigue funcionando con un servidor 0.11.0 sin esas pantallas.
	"client-versions-by-kind",
	"waiter-pin-v1",
	// Etapa A1 (fase E, servidor): lo que el modo Mesero usa de la API v1 además de lo anterior: el contrato de mesas,
	// cancelar y modificar unidades, restaurant.account.preparation_changed, error.details.reason en una cuenta que ya
	// no está abierta, replaces_draft_items en el pedido sin conexión y event_cursor en restaurant/state.
	"waiter-mode-v1",
	// Etapa A2 (parte B, servidor 0.13.0): Para llevar en la aplicación de meseros: el destino takeaway del pedido sin
	// conexión, el nombre del cliente y el teléfono (POST restaurant/accounts/{id}/customer), «Entregado» de un pedido
	// pagado (deliverTakeaway) y takeaway.read, takeaway.manage y takeaway.deliver en los permisos de mesero.
	"takeaway-v1",
	// Etapa A2 (parte C, esquema 26): impresora de precuentas por dispositivo (precheck_printer_id en PATCH devices/{id},
	// la configuración y la terminal de auth/me y restaurant/state), un android imprime solo en ella (A2-D3), la
	// respuesta de la impresión con problem, printer_name y terminal_name, GET payments/accounts/{id}/documents/status y
	// payments.tickets.print en los permisos de mesero. El escritorio muestra «Impresora de precuentas» solo con ella.
	"device-precheck-printer-v1",
	// Etapa A2 (parte D): registro y canal de platillos listos (GET ready-alerts y ready-alerts/stream con la credencial
	// del dispositivo, filtrados por destinatario en Go) y «Avisar platillos listos», «Sonido» y «Vibración» de cada
	// teléfono o tableta (PATCH devices/{id}, su configuración y la terminal de auth/me y restaurant/state).
	"ready-alerts-v1",
	// Etapa A3 (§3, servidor 0.14.0): permisos agrupados y roles de fábrica del escritorio: GET permissions/catalog
	// (grupos, descripciones, dependencias, capacidades de la vista sencilla y roles de fábrica) y GET y POST
	// roles/{id}/defaults («Restablecer permisos predeterminados»). El escritorio muestra la pantalla agrupada solo con
	// ella; con un servidor anterior, la lista de siempre (A3-D9).
	"permission-groups-v1",
	// Etapa L1 (fase B, servidor 0.15.0; L1-D22): la licencia del servidor principal: GET license/status (también con
	// solo la credencial del dispositivo) y, con license.manage, activar, transferir, buscar actualización, liberar, la
	// solicitud sin internet (.licreq), importar un .lic y crear una identidad nueva para una instalación copiada. El
	// escritorio muestra la pantalla de la licencia solo con ella.
	"license-v1",
	// Etapa L2 (Fase B, esquema 32; D-11): el desbloqueo de la hora con el archivo .unlock del panel de licencias (POST
	// license/time-unlock, contrato de licencias §9.3), solo en la computadora principal. El escritorio muestra
	// «Importar archivo de desbloqueo» solo con ella.
	"license-unlock-v1",
	// Etapa K1 (Fase A, servidor 0.16.0; K1-D3): la pantalla de cocina para Android: emparejar con device_kind kitchen y
	// X-Client-Kind kitchen, las rutas kitchen-display/* con solo la credencial del dispositivo (conectar y ocupar el cupo
	// de cocina, tarjetas de pedido con su cursor, marcar platillos y pedidos, recientes, recuperar, acuse de recepción
	// y la contraseña del administrador para los ajustes), su canal de eventos filtrado por estación y la configuración
	// de la pantalla en PATCH devices/{id} y PUT kitchen/timing. El escritorio muestra lo de las pantallas solo con ella.
	"kitchen-display-v1",
	// Etapa K1.1 (Fase A, servidor 0.17.0; K11-D3 a K11-D5): la configuración guiada de cocina: GET kitchen/coverage (lo
	// que llega a cada estación y pantalla, lo sin ruta y sus avisos, resuelto en Go), PUT kitchen/unrouted («Productos
	// sin ruta»), el 409 KITCHEN_RELEASE_NOT_PENDING de «Enviar a cocina ahora» y el 409 KITCHEN_CHANGE_NOT_PENDING de
	// «Volver a avisar». El escritorio muestra el asistente, el diagnóstico y «Productos sin ruta» solo con ella.
	"kitchen-coverage-v1",
	// Etapa M1 (Fase A, servidor 0.18.0; M1-D12): uniones de mesas y mesas divisibles: POST restaurant/table-unions
	// (/preview, unir, agregar y quitar mesas), GET restaurant/table-unions/{id}, POST y PATCH restaurant/table-groups,
	// union_table_ids, union_group_id y seen_union_id en openAccount, seen_union_id en el destino de la cola sin
	// conexión, unions y groups en overview y restaurant/state, union_id y group_id en cada mesa, table_union en cada
	// cuenta y el permiso «Unir mesas». El escritorio y Android esconden «Unir con…», el contorno, el marco y el atajo
	// del grupo sin ella. preparation_required (§5.2) no depende de la capacidad.
	"table-unions-v1",
	// Etapa L2 (Fase E, servidor 0.19.0; D-11 de la Fase 0): «Reportes en línea», la función cloud del contrato de
	// licencias v1.1.1 (§4.1), en license.cloud de GET license/status (y de las respuestas de la licencia que devuelven
	// el estado). El escritorio muestra la línea «Reportes en línea» de Configuración › Licencia solo con ella.
	"license-cloud-v1",
	// Etapa N1 (Fase E, servidor 0.20.0; N1-E-D5): «Reportes en línea» del servidor principal: GET cloud/status (el estado
	// del envío a ADEL POS Cloud y lo que responde la nube), POST cloud/link (vincular con la clave de conexión, después
	// de comprobar el entorno), POST cloud/unlink (desconectar) y POST cloud/new-epoch (época nueva por indicación de
	// soporte), con «Administrar Reportes en línea» (cloud.manage). El escritorio (N2) muestra Configuración › Reportes en
	// línea solo con ella.
	"cloud-link-v1",
	// Etapa N3 (Fase B, servidor 0.22.0; N3-D10): la conexión automática con ADEL POS Cloud (contrato 1.1.0): GET y POST
	// cloud/auto-check (lo guardado y la consulta), POST cloud/auto-link (vincular sin clave, con el aviso aceptado y su
	// versión, la intención y el destino que vio la persona) y «elsewhere» en POST cloud/unlink, con «Administrar
	// Reportes en línea». Sin ella, el escritorio muestra solo la clave de conexión, como la N2.
	"cloud-auto-link-v1",
}

type ErrorBody struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	RequestID string `json:"request_id"`
}
type contextKey struct{}

// Options son los ajustes del servidor que informan las rutas técnicas.
type Options struct {
	// TestMode lo informa /api/v1/version (etapa 9F): los clientes de las pruebas automáticas se niegan a
	// correr contra un servidor que no lo declare.
	TestMode bool
}

func New(probe Probe, origins []string, logger *slog.Logger, application ...http.Handler) http.Handler {
	return NewWithOptions(Options{}, probe, origins, logger, application...)
}

func NewWithOptions(options Options, probe Probe, origins []string, logger *slog.Logger, application ...http.Handler) http.Handler {
	metadata := product.Read()
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/health/live", func(w http.ResponseWriter, r *http.Request) {
		respond(w, 200, map[string]string{"status": "alive"})
	})
	mux.HandleFunc("/api/v1/health/ready", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		h := probe(ctx)
		status, code := "ready", http.StatusOK
		if h.Postgres != "available" || h.Schema != "compatible" {
			status, code = "not_ready", http.StatusServiceUnavailable
		}
		respond(w, code, struct {
			Status string          `json:"status"`
			Checks database.Health `json:"checks"`
		}{status, h})
	})
	mux.HandleFunc("/api/v1/version", func(w http.ResponseWriter, r *http.Request) {
		respond(w, 200, map[string]any{
			"product":                metadata.TechnicalID,
			"server_version":         metadata.Version,
			"api_version":            metadata.APIVersion,
			"schema_version":         metadata.SchemaVersion,
			"supported_api_versions": []string{metadata.APIVersion},
			"capabilities":           capabilities,
			"events_available":       len(application) > 0,
			"test_mode":              options.TestMode,
			// Etapa 9G (§5.1): la versión más antigua de la aplicación que acepta este servidor, los tipos de
			// cliente que conoce y dónde está el contrato OpenAPI de la API v1.
			"min_client_version": metadata.MinClientVersion,
			"client_kinds":       ClientKinds,
			"openapi_path":       "/api/v1/openapi.json",
			// Etapa A1 (A1-D4): la mínima de cada tipo de cliente; min_client_version sigue siendo la del escritorio.
			"min_client_versions": clientMinimums(metadata),
		})
	})
	// Contrato OpenAPI 3.1 de la API v1 para los clientes (etapa 9G, §5.1): el mismo documento que comprueban las
	// pruebas de contrato y que usará la etapa de Android.
	mux.HandleFunc("/api/v1/openapi.json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(apicontract.Document())
	})
	mux.HandleFunc("/api/v1/events", func(w http.ResponseWriter, r *http.Request) {
		if len(application) > 0 {
			application[0].ServeHTTP(w, r)
			return
		}
		fail(w, r, 501, "EVENTS_NOT_AVAILABLE", "Los avisos al momento no están disponibles en este servidor.")
	})
	if len(application) > 0 {
		mux.Handle("/api/v1/", application[0])
	}
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fail(w, r, 404, "NOT_FOUND", "Ruta no disponible.")
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		var token [16]byte
		_, _ = rand.Read(token[:])
		id := hex.EncodeToString(token[:])
		r = r.WithContext(context.WithValue(r.Context(), contextKey{}, id))
		w.Header().Set("X-Request-ID", id)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-store")
		tracked := &responseWriter{ResponseWriter: w, status: 200}
		defer func() {
			if recover() != nil {
				fail(tracked, r, 500, "INTERNAL_ERROR", "No fue posible completar la solicitud.")
				logger.Error("http_panic", "request_id", id)
			}
			// No registrar query strings, cabeceras, cuerpos ni direcciones con credenciales.
			logger.Info("http_request", "method", r.Method, "status", tracked.status, "request_id", id, "duration_ms", time.Since(start).Milliseconds())
		}()
		origin := r.Header.Get("Origin")
		w.Header().Add("Vary", "Origin")
		if origin != "" {
			if !slices.Contains(origins, origin) {
				fail(tracked, r, 403, "ORIGIN_NOT_ALLOWED", "Origen no permitido.")
				return
			}
			w.Header().Set("Access-Control-Allow-Origin", origin)
		}
		if r.Method == http.MethodOptions {
			if origin == "" || r.Header.Get("Access-Control-Request-Method") != "GET" || r.Header.Get("Access-Control-Request-Headers") != "" {
				fail(tracked, r, 403, "PREFLIGHT_REJECTED", "Solicitud de origen no permitida.")
				return
			}
			w.Header().Set("Access-Control-Allow-Methods", "GET")
			tracked.WriteHeader(204)
			return
		}
		// La credencial de envío del mesero solo vale en POST restaurant/offline-orders (etapa A1; revisión R3, B1):
		// en cualquier otra ruta, también la versión, la salud y el contrato, se rechaza antes de atenderla.
		if offlineCredentialMisplaced(r) {
			fail(tracked, r, 401, "OFFLINE_CREDENTIAL_NOT_ALLOWED", "La autorización de envío solo sirve para entregar pedidos capturados sin conexión.")
			return
		}
		technicalRoute := slices.Contains([]string{"/api/v1/health/live", "/api/v1/health/ready", "/api/v1/version", "/api/v1/events", "/api/v1/openapi.json"}, r.URL.Path)
		if r.Method != http.MethodGet && (technicalRoute || len(application) == 0) {
			w.Header().Set("Allow", "GET, OPTIONS")
			fail(tracked, r, 405, "METHOD_NOT_ALLOWED", "Método no permitido.")
			return
		}
		// Un cliente que se identifica con una versión anterior a la mínima recibe «Actualiza esta terminal»
		// antes de llegar a la aplicación (etapa 9G, §5.1; clientversion.go).
		if problem := checkClient(r, metadata.MinimumFor, metadata.Version); problem != nil {
			failWithDetails(tracked, r, problem.status, problem.code, problem.message, problem.details)
			return
		}
		mux.ServeHTTP(tracked, r)
	})
}

// clientMinimums es la versión mínima de cada tipo de cliente que conoce la API v1 (todos presentes: un tipo sin
// mínima propia en product.json usa la general).
func clientMinimums(metadata product.Metadata) map[string]string {
	minimums := map[string]string{}
	for _, kind := range ClientKinds {
		minimums[kind] = metadata.MinimumFor(kind)
	}
	return minimums
}

type responseWriter struct {
	http.ResponseWriter
	status int
}

func (w *responseWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

func (w *responseWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

func respond(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
func fail(w http.ResponseWriter, r *http.Request, status int, code, message string) {
	id, _ := r.Context().Value(contextKey{}).(string)
	respond(w, status, map[string]any{"error": ErrorBody{code, message, id}})
}

// failWithDetails es fail con datos públicos del rechazo en error.details (versión del cliente y la mínima).
func failWithDetails(w http.ResponseWriter, r *http.Request, status int, code, message string, details map[string]any) {
	if details == nil {
		fail(w, r, status, code, message)
		return
	}
	id, _ := r.Context().Value(contextKey{}).(string)
	respond(w, status, map[string]any{"error": map[string]any{
		"code":       code,
		"message":    message,
		"request_id": id,
		"details":    details,
	}})
}
