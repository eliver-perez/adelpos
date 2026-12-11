package cloudsync

import (
	"context"
	"crypto/x509"
	"encoding/json"
	"errors"
	"net"
	"os"
	"strings"
	"testing"
	"time"

	"local/ad-el-pos/server/internal/cloudsync/client"
	"local/ad-el-pos/server/internal/cloudsync/cloudtest"
	"local/ad-el-pos/server/internal/cloudsync/contract"
	"local/ad-el-pos/server/internal/licensing/licensingtest"
)

// Etapa N1, Fase E: vincular, desconectar, el estado y la recuperación de la vinculación, con el motor simulado.

func TestLinkChecksTheEnvironmentFirst(t *testing.T) {
	h := newHarness(t, 0)
	// La clave inválida se dice sin llamar a la nube; la dirección también.
	if _, err := h.service.Link(context.Background(), h.cloud.Address(), "CLD-7K9M-2XQ4-HT6U"); !errors.Is(err, ErrLinkCodeInvalid) {
		t.Fatalf("clave inválida: %v", err)
	}
	if _, err := h.service.Link(context.Background(), "ftp://nube", "CLD-7K9M-2XQ4-HT6B"); !errors.Is(err, client.ErrAddressInvalid) {
		t.Fatalf("dirección inválida: %v", err)
	}
	if len(h.cloud.Requests()) != 0 {
		t.Fatal("una clave o dirección inválida llamó a la nube")
	}
	// Una nube de otro entorno: «Esta dirección es de otro entorno», sin presentar la clave (C10).
	other := cloudtest.New(t, cloudtest.Options{Environment: contract.EnvironmentProduction})
	_, err := h.service.Link(context.Background(), other.Address(), "CLD-7K9M-2XQ4-HT6B")
	var environment *OtherEnvironmentError
	if !errors.As(err, &environment) || environment.Cloud != "production" || environment.License != "test" {
		t.Fatalf("otro entorno: %v", err)
	}
	if other.Count(cloudtest.RouteHealth) != 1 || other.Count(cloudtest.RouteLinks) != 0 {
		t.Fatal("contra otro entorno se presentó la clave")
	}
	if h.engine.Count("Link") != 0 {
		t.Fatal("se guardó una vinculación que no ocurrió")
	}
	// Sin licencia vigente no hay nada que presentar.
	fresh := licensingtest.New(t, nil)
	h.service = New(Options{Engine: h.engine, License: fresh.Start(), TestMode: true, store: h.store, locker: h.locker})
	if _, err := h.service.Link(context.Background(), h.cloud.Address(), "CLD-7K9M-2XQ4-HT6B"); !errors.Is(err, ErrLicenseRequired) {
		t.Fatalf("sin licencia: %v", err)
	}
}

func TestLinkSavesItAndTheAddressOutsideTheDatabase(t *testing.T) {
	h := newHarness(t, 0)
	h.cloud.SetLegacyComplete([]string{"11111111-1111-4111-8111-111111111111"})
	result := h.link()
	if result.BaseURL != h.cloud.BaseURL() || result.NewEpoch || result.Response.Link.BranchName != "Centro" {
		t.Fatalf("resultado: %+v", result)
	}
	state, _ := h.engine.State(context.Background())
	if !state.Linked || state.CloudURL != h.cloud.BaseURL() || state.Link.LinkID != result.Response.Link.LinkID ||
		len(h.engine.Legacy()) != 1 {
		t.Fatalf("vinculación en el motor: %+v %v", state, h.engine.Legacy())
	}
	record, found := readLinkFile(h.linkFile)
	if !found || record.CloudURL != h.cloud.BaseURL() || record.LinkID != result.Response.Link.LinkID ||
		record.ServerID != h.manager.ServerID() {
		t.Fatalf("archivo de fuera de la base: %+v %v", record, found)
	}
	if info, err := os.Stat(h.linkFile); err != nil || (info.Mode().Perm()&0077) != 0 {
		t.Fatalf("permisos del archivo: %v", err)
	}
	current, _ := h.manager.CloudLicense()
	if stored := h.store.get(); stored.LicenseDeliveredSHA256 != current.SHA256 || stored.LastContactAt == nil {
		t.Fatalf("estado después de vincular: %+v", stored)
	}
	// Ya conectada, otra vinculación se rechaza: primero se desconecta.
	if _, err := h.service.Link(context.Background(), h.cloud.Address(), "CLD-7K9M-2XQ4-HT6B"); !errors.Is(err, ErrAlreadyLinked) {
		t.Fatalf("vincular dos veces: %v", err)
	}
	h.noFailures()
}

// Si la nube ya tiene datos de esta misma época (el mismo par vuelve a la misma sucursal, que conserva su época y sus
// secuencias), se empieza una época nueva: la salida segura del contrato 5.7.
func TestRelinkSameEpochStartsANewOne(t *testing.T) {
	h := newHarness(t, 0)
	h.link()
	h.engine.SetLiveToBuild(1)
	h.service.Cycle(context.Background())
	h.cloud.Unlink(h.manager.ServerID(), "by_owner")
	h.engine.SetLiveToBuild(1)
	h.service.Cycle(context.Background())
	if h.store.get().StoppedCode != client.CodeInstallationUnlinked {
		t.Fatal("la vinculación cerrada en la nube no detuvo el envío")
	}
	// La nube (simulada) recuerda la época de este par: data.epoch es la de la base. Un fallo del motor al guardar no
	// deja nada a medias (R1): la vinculación no se guarda y se puede intentar otra vez.
	h.engine.ReuseEpoch()
	h.engine.SetLinkError(errors.New("lock_timeout provocado"))
	var local *LocalSaveError
	if _, err := h.service.Link(context.Background(), h.cloud.Address(), "CLD-7K9M-2XQ4-HT6B"); !errors.As(err, &local) {
		t.Fatalf("el fallo del motor al vincular: %v", err)
	}
	h.engine.SetLinkError(nil)
	batches := h.cloud.Batches()
	if len(batches) == 0 {
		t.Fatal("la nube no recibió lotes")
	}
	cloudEpoch := batches[len(batches)-1].DataEpoch
	result := h.link()
	// La época nueva la decide Engine.Link en la misma operación que empieza la de la vinculación, no un NewEpoch
	// aparte (R1 del revisor 1).
	state, _ := h.engine.State(context.Background())
	if !result.NewEpoch || h.engine.Count("NewEpoch:relink_same_epoch") != 0 || state.EpochReason != "relink_same_epoch" ||
		state.Epoch == cloudEpoch || state.LiveNextSequence != 1 {
		t.Fatalf("vincular con la misma época: %+v %+v %v", result, state, h.engine.Calls())
	}
	if stored := h.store.get(); stored.StoppedCode != "" {
		t.Fatalf("vincular otra vez no quitó la parada: %+v", stored)
	}
}

// Restaurar un respaldo anterior a la vinculación: la base no sabe que estaba vinculada, pero el par sí lo está; con
// la dirección del archivo de fuera de la base, GET /status la recupera sin otra clave.
func TestLinkRecoveredAfterRestoringAnOlderBackup(t *testing.T) {
	h := newHarness(t, 0)
	h.link()
	// La base «restaurada»: sin vinculación. El archivo sigue.
	h.engine.Restore()
	h.store.state = syncState{}
	h.service = h.newService()
	h.service.Cycle(context.Background())
	state, _ := h.engine.State(context.Background())
	if !state.Linked || state.CloudURL != h.cloud.BaseURL() || h.engine.Count("Link") != 2 || h.cloud.Count(cloudtest.RouteStatus) != 1 {
		t.Fatalf("no se recuperó la vinculación: %+v %v", state, h.engine.Calls())
	}
	// Recuperada, la licencia se entrega otra vez (la base no sabía cuál tenía la nube).
	if h.cloud.Count(cloudtest.RouteLicense) != 1 {
		t.Fatalf("licencia después de recuperar: %d", h.cloud.Count(cloudtest.RouteLicense))
	}

	// Si la nube ya cerró la vinculación, el archivo se borra y se sigue sin vincular (vaciando la salida).
	h.cloud.Unlink(h.manager.ServerID(), "by_admin")
	h.engine.Restore()
	h.service = h.newService()
	h.service.Cycle(context.Background())
	if _, err := os.Stat(h.linkFile); !os.IsNotExist(err) || h.engine.Count("Link") != 2 || h.engine.Count("PurgeUnlinked") != 1 {
		t.Fatalf("vinculación cerrada en la nube: %v %v", err, h.engine.Calls())
	}

	// Un archivo de otra identidad de esta computadora no sirve: se borra sin llamar a la nube.
	if err := writeLinkFile(h.linkFile, linkRecord{CloudURL: h.cloud.BaseURL(), LinkID: "x", ServerID: "33333333-3333-4333-8333-333333333333"}); err != nil {
		t.Fatal(err)
	}
	requests := len(h.cloud.Requests())
	h.service.Cycle(context.Background())
	if _, err := os.Stat(h.linkFile); !os.IsNotExist(err) || len(h.cloud.Requests()) != requests {
		t.Fatal("un archivo de otra identidad se usó")
	}
	h.noFailures()
}

func TestUnlink(t *testing.T) {
	h := newHarness(t, 0)
	if _, err := h.service.Unlink(context.Background(), false); !errors.Is(err, ErrNotLinked) {
		t.Fatalf("desconectar sin vincular: %v", err)
	}
	h.link()
	h.engine.SetLiveToBuild(1)
	// La nube no responde: no se desconecta (salvo force) y los lotes siguen.
	h.cloud.SetHook(func(request cloudtest.Request) *cloudtest.Reply {
		if request.Route == cloudtest.RouteUnlink {
			return cloudtest.ErrorReply(503, "unavailable", true, nil)
		}
		return nil
	})
	if _, err := h.service.Unlink(context.Background(), false); client.AsAPIError(err) == nil {
		t.Fatalf("desconectar con la nube caída: %v", err)
	}
	if state, _ := h.engine.State(context.Background()); !state.Linked || h.engine.Count("Unlink") != 0 {
		t.Fatal("se desconectó sin la nube")
	}
	forced, err := h.service.Unlink(context.Background(), true)
	if err != nil || forced.CloudUnlinked || forced.CloudError == nil || h.engine.Count("Unlink") != 1 {
		t.Fatalf("desconectar solo aquí: %+v %v", forced, err)
	}
	if _, err := os.Stat(h.linkFile); !os.IsNotExist(err) {
		t.Fatal("el archivo de la vinculación sigue")
	}
	// Otra vez vinculada, desconectar normal: la nube la cierra (by_installation) y se borra lo local.
	h.cloud.SetHook(nil)
	h.link()
	result, err := h.service.Unlink(context.Background(), false)
	if err != nil || !result.CloudUnlinked || result.AlreadyUnlinked || h.cloud.Linked(h.manager.ServerID()) {
		t.Fatalf("desconectar: %+v %v", result, err)
	}
	if stored := h.store.get(); stored.LicenseDeliveredSHA256 != "" || stored.LastContactAt != nil {
		t.Fatalf("el estado propio no se limpió: %+v", stored)
	}
	// Si la nube ya la había cerrada (el dueño desde el portal), desconectar solo borra lo local.
	h.link()
	h.cloud.Unlink(h.manager.ServerID(), "by_owner")
	result, err = h.service.Unlink(context.Background(), false)
	if err != nil || !result.CloudUnlinked || !result.AlreadyUnlinked {
		t.Fatalf("desconectar una vinculación ya cerrada: %+v %v", result, err)
	}
	h.noFailures()
}

func TestStatusView(t *testing.T) {
	h := newHarness(t, 4)
	view, err := h.service.Status(context.Background(), true)
	if err != nil || !view.Available || view.State != StateNotLinked || view.Linked || view.DefaultAddress == nil ||
		*view.DefaultAddress != "https://cloud.sicrat.com" {
		t.Fatalf("sin vincular: %+v %v", view, err)
	}
	h.link()
	h.engine.SetLiveToBuild(1)
	h.cloud.SetHook(func(request cloudtest.Request) *cloudtest.Reply {
		if request.Route == cloudtest.RouteBatches && request.Batch.Stream == "history" && request.Batch.Sequence == 3 {
			return cloudtest.ErrorReply(503, "unavailable", true, nil)
		}
		return nil
	})
	h.service.Cycle(context.Background())
	view, err = h.service.Status(context.Background(), true)
	if err != nil || view.State != StatePaused || view.Pause == nil || view.Pause.Reason != "unavailable" ||
		view.LastError == nil || view.LastError.Code != "unavailable" || view.LastAcceptedAt == nil {
		t.Fatalf("en pausa: %+v %v", view, err)
	}
	if view.History.SentRecords != 3 || view.History.TotalRecords != 4 || view.History.Percent != 75 || view.History.Complete ||
		view.PendingBatches.History != 1 {
		t.Fatalf("avance de la carga: %+v %+v", view.History, view.PendingBatches)
	}
	if view.Link == nil || view.Link.BranchName != "Centro" || view.CloudURL == nil || *view.CloudURL != h.cloud.BaseURL() {
		t.Fatalf("vinculación: %+v", view.Link)
	}
	if view.Remote == nil || view.Remote.Link.LinkID != view.Link.LinkID || view.RemoteError != nil || !view.License.Delivered {
		t.Fatalf("estado de la nube: %+v %+v", view.Remote, view.RemoteError)
	}
	var cloud map[string]any
	if err := json.Unmarshal(view.Cloud, &cloud); err != nil || cloud["active"] != true {
		t.Fatalf("objeto cloud: %s", view.Cloud)
	}
	// Una transacción abierta hace más de 10 minutos: «envío retrasado».
	h.engine.SetOldestTransaction(h.clock.Now().Add(-11 * time.Minute))
	if view, _ := h.service.Status(context.Background(), false); !view.Delayed || view.DelayedSince == nil || view.Remote != nil {
		t.Fatalf("transacción larga: %+v", view)
	}
	// La nube caída al consultar (ya vencida la respuesta guardada): se responde lo local con el error y su hora.
	h.cloud.SetHook(func(request cloudtest.Request) *cloudtest.Reply {
		if request.Route == cloudtest.RouteStatus {
			return cloudtest.ErrorReply(500, "internal_error", true, nil)
		}
		return nil
	})
	h.clock.Advance(RemoteStatusReuse)
	if view, err := h.service.Status(context.Background(), true); err != nil || view.Remote != nil || view.RemoteError == nil ||
		view.RemoteError.Code != "internal_error" || view.RemoteError.At == nil || view.RemoteCheckedAt == nil ||
		*view.RemoteError.At != *view.RemoteCheckedAt {
		t.Fatalf("estado con la nube caída: %+v %v", view, err)
	}
	// Dejó de enviar: la nube cerró la vinculación.
	h.cloud.SetHook(nil)
	h.clock.Advance(time.Hour)
	h.cloud.Unlink(h.manager.ServerID(), "by_owner")
	h.service.Cycle(context.Background())
	view, _ = h.service.Status(context.Background(), true)
	if view.State != StateStopped || view.Stopped == nil || view.Stopped.Message != MessageNotLinked || view.Remote != nil {
		t.Fatalf("vinculación cerrada: %+v", view)
	}
	// Sin motor: no disponible.
	if view, err := New(Options{}).Status(context.Background(), true); err != nil || view.Available || view.State != StateUnavailable {
		t.Fatalf("sin motor: %+v %v", view, err)
	}
}

// La época nueva por indicación de soporte (POST cloud/new-epoch), con el motor simulado: sin vinculación no hace nada;
// quita la parada de un flujo por sequence_conflict (y la de todo por epoch_superseded) y se vuelve a enviar desde 1
// con la época nueva; con la vinculación cerrada en la nube no hace nada.
func TestNewEpochBySupport(t *testing.T) {
	h := newHarness(t, 1)
	ctx := context.Background()
	if _, err := h.service.NewEpoch(ctx); !errors.Is(err, ErrNotLinked) || len(h.engine.Calls()) != 0 {
		t.Fatalf("sin vincular: %v %v", err, h.engine.Calls())
	}
	if _, err := New(Options{}).NewEpoch(ctx); !errors.Is(err, ErrDisabled) {
		t.Fatalf("sin motor: %v", err)
	}
	h.link()
	h.service.Cycle(ctx)
	lastAccepted, _ := h.engine.State(ctx)
	if lastAccepted.LastAcceptedAt.IsZero() || !lastAccepted.HistoryComplete {
		t.Fatalf("la carga inicial: %+v", lastAccepted)
	}

	// sequence_conflict detiene live (por ejemplo, se restauró la carpeta de datos completa: la época no cambió).
	conflict := true
	h.cloud.SetHook(func(request cloudtest.Request) *cloudtest.Reply {
		if request.Route == cloudtest.RouteBatches && request.Batch.Stream == contract.StreamLive && conflict {
			return cloudtest.ErrorReply(409, "sequence_conflict", false, map[string]any{"stream": "live"})
		}
		return nil
	})
	h.engine.SetLiveToBuild(1)
	h.service.Cycle(ctx)
	if view, _ := h.service.Status(ctx, false); view.Stopped == nil || view.Stopped.Scope != "live" ||
		view.Stopped.Code != "sequence_conflict" {
		t.Fatalf("live detenido: %+v", view.Stopped)
	}
	previous, _ := h.engine.State(ctx)
	conflict = false
	result, err := h.service.NewEpoch(ctx)
	if err != nil || len(result.Released) != 1 || result.Released[0] != (ReleasedStop{Scope: "live", Code: "sequence_conflict"}) ||
		result.PreviousEpoch != previous.Epoch || result.Epoch == previous.Epoch || h.engine.Count("NewEpoch:"+EpochReasonSupport) != 1 {
		t.Fatalf("época nueva: %+v %v", result, err)
	}
	if stored := h.store.get(); stored.LiveStoppedCode != "" || stored.StoppedEpoch != "" {
		t.Fatalf("la parada siguió: %+v", stored)
	}
	view, _ := h.service.Status(ctx, false)
	if view.Stopped != nil || view.State != StateSending || view.LastAcceptedAt == nil {
		t.Fatalf("estado después de la época nueva: %+v", view)
	}
	if state, _ := h.engine.State(ctx); state.EpochReason != EpochReasonSupport || state.Epoch != result.Epoch {
		t.Fatalf("motivo de la época: %+v", state)
	}
	before := len(h.cloud.Batches())
	h.engine.SetLiveToBuild(1)
	h.service.Cycle(ctx)
	first := map[string]int64{}
	for _, batch := range h.cloud.Batches()[before:] {
		if batch.DataEpoch != result.Epoch {
			t.Fatalf("un lote con otra época: %s", batch.DataEpoch)
		}
		if _, seen := first[batch.Stream]; !seen {
			first[batch.Stream] = batch.Sequence
		}
	}
	if first[contract.StreamLive] != 1 || first[contract.StreamHistory] != 1 || h.engine.PendingCount("live") != 0 {
		t.Fatalf("con la época nueva no se envió desde 1: %v %v", first, h.sent())
	}

	// epoch_superseded deja de enviar del todo; la época nueva también la quita.
	h.cloud.SetHook(func(request cloudtest.Request) *cloudtest.Reply {
		if request.Route == cloudtest.RouteBatches {
			return cloudtest.ErrorReply(409, "epoch_superseded", false, map[string]any{"current_epoch": "otra"})
		}
		return nil
	})
	h.engine.SetLiveToBuild(1)
	h.service.Cycle(ctx)
	if stored := h.store.get(); stored.StoppedCode != "epoch_superseded" {
		t.Fatalf("epoch_superseded: %+v", stored)
	}
	h.cloud.SetHook(nil)
	result, err = h.service.NewEpoch(ctx)
	if err != nil || len(result.Released) != 1 || result.Released[0] != (ReleasedStop{Scope: "all", Code: "epoch_superseded"}) {
		t.Fatalf("época nueva con epoch_superseded: %+v %v", result, err)
	}
	h.engine.SetLiveToBuild(1)
	h.service.Cycle(ctx)
	if view, _ := h.service.Status(ctx, false); h.store.get().StoppedCode != "" || view.State != StateUpToDate {
		t.Fatalf("después de quitar epoch_superseded: %+v", view)
	}

	// La nube cerró la vinculación: una época nueva no serviría (hace falta otra clave) y no se empieza.
	h.cloud.Unlink(h.manager.ServerID(), "by_owner")
	h.engine.SetLiveToBuild(1)
	h.service.Cycle(ctx)
	if _, err := h.service.NewEpoch(ctx); !errors.Is(err, ErrNotLinked) || h.engine.Count("NewEpoch:"+EpochReasonSupport) != 2 {
		t.Fatalf("con la vinculación cerrada en la nube: %v", err)
	}
	h.noFailures()
}

// Etapa N2 (N2-D4): Options.AllowRemote (ADEL_CLOUD_ALLOW_REMOTE=1 con test_mode) llega al cliente de cada dirección; sin
// él, una dirección que no es de loopback se niega sin conectarse. La dirección «remota» es https://0.0.0.0, que llega a
// la nube simulada sin salir de la computadora (en Windows la prueba se omite).
func TestAllowRemoteReachesTheClient(t *testing.T) {
	cloud := cloudtest.New(t, cloudtest.Options{AnyAddress: true})
	address := cloud.AnyAddressURL()
	connection, err := net.DialTimeout("tcp", strings.TrimPrefix(address, "https://"), 2*time.Second)
	if err != nil {
		t.Skipf("este sistema no conecta 0.0.0.0 con loopback: %v", err)
	}
	_ = connection.Close()
	roots := x509.NewCertPool()
	roots.AddCert(cloud.HTTPServer().Certificate())
	h := newHarness(t, 0)
	baseURL, err := client.NormalizeBaseURL(address)
	if err != nil {
		t.Fatal(err)
	}
	for _, allow := range []bool{false, true} {
		service := New(Options{Engine: h.engine, License: h.manager, TestMode: true, AllowRemote: allow, RootCAs: roots,
			Now: h.clock.Now, RequestTimeout: 5 * time.Second, store: h.store, locker: h.locker})
		_, err := service.clientFor(baseURL).Health(context.Background())
		var transport *client.TransportError
		switch {
		case allow && err != nil:
			t.Fatalf("con AllowRemote: %v", err)
		case !allow && (!errors.As(err, &transport) || transport.Reason != client.ReasonRemoteNotAllowed):
			t.Fatalf("sin AllowRemote: %v", err)
		}
	}
	if cloud.Count(cloudtest.RouteHealth) != 1 {
		t.Fatalf("consultas de salud: %d", cloud.Count(cloudtest.RouteHealth))
	}
}
