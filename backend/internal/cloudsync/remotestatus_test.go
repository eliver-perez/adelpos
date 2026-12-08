package cloudsync

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"time"

	"local/ad-el-pos/server/internal/cloudsync/cloudtest"
)

// Etapa N1, N1-Y-D1: la parte remota de GET cloud/status se reutiliza unos segundos para no gastar el límite de
// desafíos de la nube (contrato 16.2), que también necesitan los lotes. Con el motor simulado y la nube simulada.

// statusQueries son las consultas de GET /status que recibió la nube simulada.
func (h *harness) statusQueries() int {
	return h.cloud.Count(cloudtest.RouteStatus)
}

// remoteView pide el estado con la parte remota y exige que no falle.
func (h *harness) remoteView() StatusView {
	h.t.Helper()
	view, err := h.service.Status(context.Background(), true)
	if err != nil || view.RemoteCheckedAt == nil {
		h.t.Fatalf("estado: %+v %v", view, err)
	}
	return view
}

// cachedRemote dice si hay una respuesta guardada y la generación de lo guardado.
func (service *Service) cachedRemote() (bool, uint64) {
	service.remote.mutex.Lock()
	defer service.remote.mutex.Unlock()
	return service.remote.answer != nil, service.remote.generation
}

func cloudActive(t *testing.T, raw json.RawMessage) bool {
	t.Helper()
	var cloud struct {
		Active bool `json:"active"`
	}
	if err := json.Unmarshal(raw, &cloud); err != nil {
		t.Fatalf("objeto cloud: %s %v", raw, err)
	}
	return cloud.Active
}

// Muchas llamadas seguidas (también a la vez) hacen una sola consulta por intervalo; al vencer, otra. Lo local siempre
// es el del momento.
func TestStatusReusesTheRemoteQuery(t *testing.T) {
	h := newHarness(t, 1)
	h.link()
	h.service.Cycle(context.Background())
	before := h.statusQueries()
	first := h.remoteView()
	if first.State != StateUpToDate || first.Remote == nil || first.RemoteError != nil || first.LastAcceptedAt == nil ||
		h.statusQueries() != before+1 {
		t.Fatalf("primera consulta: %+v", first)
	}

	// Un lote nuevo después de la consulta: lo local cambia y la respuesta guardada sigue.
	h.engine.SetLiveToBuild(1)
	h.clock.Advance(time.Second)
	h.service.Cycle(context.Background())
	for range 20 {
		view := h.remoteView()
		if view.Remote == nil || *view.RemoteCheckedAt != *first.RemoteCheckedAt {
			t.Fatalf("no se reutilizó la consulta: %v", *view.RemoteCheckedAt)
		}
		if view.LastAcceptedAt == nil || *view.LastAcceptedAt == *first.LastAcceptedAt || view.State != StateUpToDate {
			t.Fatalf("lo local no es el del momento: %+v", view)
		}
	}
	if h.statusQueries() != before+1 {
		t.Fatalf("consultas a la nube: %d", h.statusQueries()-before)
	}

	// Justo antes de vencer, la misma; al vencer, a la vez desde 16 llamadas: una sola consulta para todas, que tarda.
	h.clock.Advance(RemoteStatusReuse - 2*time.Second)
	if view := h.remoteView(); *view.RemoteCheckedAt != *first.RemoteCheckedAt || h.statusQueries() != before+1 {
		t.Fatal("se consultó antes de vencer")
	}
	h.clock.Advance(time.Second)
	h.cloud.SetHook(func(request cloudtest.Request) *cloudtest.Reply {
		if request.Route == cloudtest.RouteStatus {
			time.Sleep(200 * time.Millisecond)
		}
		return nil
	})
	views := make([]StatusView, 16)
	problems := make([]error, len(views))
	var group sync.WaitGroup
	for index := range views {
		group.Go(func() {
			views[index], problems[index] = h.service.Status(context.Background(), true)
		})
	}
	group.Wait()
	h.cloud.SetHook(nil)
	for index, view := range views {
		if problems[index] != nil || view.Remote == nil || view.RemoteCheckedAt == nil ||
			*view.RemoteCheckedAt != *views[0].RemoteCheckedAt || *view.RemoteCheckedAt == *first.RemoteCheckedAt {
			t.Fatalf("llamada %d a la vez: %+v %v", index, view, problems[index])
		}
	}
	if h.statusQueries() != before+2 {
		t.Fatalf("16 llamadas a la vez hicieron %d consultas", h.statusQueries()-before-1)
	}

	// Un error de la nube se reutiliza menos (remoteErrorReuse), con su hora.
	h.cloud.SetHook(func(request cloudtest.Request) *cloudtest.Reply {
		if request.Route == cloudtest.RouteStatus {
			return cloudtest.ErrorReply(500, "internal_error", true, nil)
		}
		return nil
	})
	h.clock.Advance(RemoteStatusReuse)
	failed := h.remoteView()
	if failed.Remote != nil || failed.RemoteError == nil || failed.RemoteError.Code != "internal_error" ||
		failed.RemoteError.At == nil || *failed.RemoteError.At != *failed.RemoteCheckedAt || h.statusQueries() != before+3 {
		t.Fatalf("nube caída: %+v", failed)
	}
	h.cloud.SetHook(nil)
	h.clock.Advance(remoteErrorReuse - time.Second)
	if view := h.remoteView(); view.RemoteError == nil || *view.RemoteCheckedAt != *failed.RemoteCheckedAt ||
		h.statusQueries() != before+3 {
		t.Fatal("el error no se reutilizó")
	}
	h.clock.Advance(time.Second)
	if view := h.remoteView(); view.Remote == nil || view.RemoteError != nil || h.statusQueries() != before+4 {
		t.Fatalf("el error se quedó guardado: %+v", view)
	}

	// rate_limited: lo que pide Retry-After (45 s), y nunca más de un minuto (300 s).
	for _, retry := range []struct{ header, wait int }{{45, 45}, {300, 60}} {
		h.cloud.SetHook(func(request cloudtest.Request) *cloudtest.Reply {
			if request.Route == cloudtest.RouteStatus {
				reply := cloudtest.ErrorReply(429, "rate_limited", true, nil)
				reply.Header = cloudtest.RetryAfter(retry.header)
				return reply
			}
			return nil
		})
		h.clock.Advance(RemoteStatusReuse)
		queries := h.statusQueries()
		if view := h.remoteView(); view.RemoteError == nil || view.RemoteError.Code != "rate_limited" || h.statusQueries() != queries+1 {
			t.Fatalf("rate_limited: %+v", view)
		}
		h.cloud.SetHook(nil)
		h.clock.Advance(time.Duration(retry.wait-1) * time.Second)
		if view := h.remoteView(); view.RemoteError == nil || h.statusQueries() != queries+1 {
			t.Fatalf("Retry-After %d: se consultó antes de %d s", retry.header, retry.wait)
		}
		h.clock.Advance(time.Second)
		if view := h.remoteView(); view.Remote == nil || h.statusQueries() != queries+2 {
			t.Fatalf("Retry-After %d: no se consultó a los %d s", retry.header, retry.wait)
		}
	}

	// Sin la parte remota no se consulta nunca.
	queries := h.statusQueries()
	h.clock.Advance(time.Hour)
	if view, err := h.service.Status(context.Background(), false); err != nil || view.Remote != nil ||
		view.RemoteCheckedAt != nil || h.statusQueries() != queries {
		t.Fatalf("sin la parte remota: %+v %v", view, err)
	}
	h.noFailures()
}

// El objeto «cloud» es el de la respuesta más reciente: una respuesta guardada no tapa lo que la nube dijo después en
// un lote.
func TestStatusShowsTheNewestCloudObject(t *testing.T) {
	h := newHarness(t, 1)
	h.link()
	h.service.Cycle(context.Background())
	h.clock.Advance(time.Second)
	h.cloud.SetCloudActive(false)
	inactive := h.remoteView()
	if inactive.Remote == nil || inactive.Remote.Cloud.Active || cloudActive(t, inactive.Cloud) {
		t.Fatalf("consulta con la función inactiva: %+v", inactive)
	}
	// La nube la activa y un lote recibe 200 después de la consulta.
	h.cloud.SetCloudActive(true)
	h.clock.Advance(time.Second)
	h.engine.SetLiveToBuild(1)
	h.service.Cycle(context.Background())
	queries := h.statusQueries()
	view := h.remoteView()
	if h.statusQueries() != queries || *view.RemoteCheckedAt != *inactive.RemoteCheckedAt || view.Remote.Cloud.Active {
		t.Fatalf("no se reutilizó la consulta: %+v", view)
	}
	if !cloudActive(t, view.Cloud) {
		t.Fatalf("la respuesta guardada tapó la más reciente del lote: %s", view.Cloud)
	}
	// Al vencer, la consulta nueva es la más reciente.
	h.clock.Advance(RemoteStatusReuse)
	if view := h.remoteView(); !view.Remote.Cloud.Active || !cloudActive(t, view.Cloud) || h.statusQueries() != queries+1 {
		t.Fatalf("consulta nueva: %+v", view)
	}
	h.noFailures()
}

// Vincular, desconectar y la época nueva olvidan lo guardado; una consulta en curso cuando se olvida no se guarda; y la
// llamada que se cancela mientras espera no deja la consulta a medias.
func TestStatusForgetsTheRemoteQuery(t *testing.T) {
	h := newHarness(t, 1)
	h.link()
	h.service.Cycle(context.Background())
	queries := h.statusQueries()
	h.remoteView()
	h.remoteView()
	if h.statusQueries() != queries+1 {
		t.Fatal("no se reutilizó")
	}
	// La época nueva por indicación de soporte.
	_, generation := h.service.cachedRemote()
	if _, err := h.service.NewEpoch(context.Background()); err != nil {
		t.Fatal(err)
	}
	if cached, after := h.service.cachedRemote(); cached || after != generation+1 {
		t.Fatal("la época nueva no olvidó la consulta")
	}
	h.remoteView()
	h.remoteView()
	if h.statusQueries() != queries+2 {
		t.Fatalf("después de la época nueva: %d consultas", h.statusQueries()-queries)
	}
	// Desconectar: sin vinculación no se consulta; vincular otra vez consulta aunque no haya vencido.
	if _, err := h.service.Unlink(context.Background(), false); err != nil {
		t.Fatal(err)
	}
	if cached, _ := h.service.cachedRemote(); cached {
		t.Fatal("desconectar no olvidó la consulta")
	}
	if view, err := h.service.Status(context.Background(), true); err != nil || view.Linked || view.RemoteCheckedAt != nil {
		t.Fatalf("sin vinculación: %+v %v", view, err)
	}
	_, generation = h.service.cachedRemote()
	h.link()
	if cached, after := h.service.cachedRemote(); cached || after != generation+1 {
		t.Fatal("vincular no olvidó la consulta")
	}
	h.remoteView()
	h.remoteView()
	if h.statusQueries() != queries+3 {
		t.Fatalf("después de vincular otra vez: %d consultas", h.statusQueries()-queries)
	}

	// Una consulta en curso cuando se olvida lo guardado: responde a quien la pidió, pero no se guarda.
	release := make(chan struct{})
	h.cloud.SetHook(func(request cloudtest.Request) *cloudtest.Reply {
		if request.Route == cloudtest.RouteStatus {
			<-release
		}
		return nil
	})
	h.clock.Advance(RemoteStatusReuse)
	started := h.statusQueries()
	result := make(chan error, 1)
	go func() {
		_, err := h.service.Status(context.Background(), true)
		result <- err
	}()
	h.waitForQueries(started + 1)
	h.service.forgetRemoteStatus()
	close(release)
	if err := <-result; err != nil {
		t.Fatal(err)
	}
	if cached, _ := h.service.cachedRemote(); cached {
		t.Fatal("se guardó una consulta empezada antes de olvidar")
	}

	// La llamada que se cancela mientras espera responde enseguida; la consulta termina y sirve a la siguiente.
	block := make(chan struct{})
	h.cloud.SetHook(func(request cloudtest.Request) *cloudtest.Reply {
		if request.Route == cloudtest.RouteStatus {
			<-block
		}
		return nil
	})
	started = h.statusQueries()
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		_, err := h.service.Status(ctx, true)
		result <- err
	}()
	h.waitForQueries(started + 1)
	cancel()
	if err := <-result; !errors.Is(err, context.Canceled) {
		t.Fatalf("la llamada cancelada: %v", err)
	}
	close(block)
	if view := h.remoteView(); view.Remote == nil || h.statusQueries() != started+1 {
		t.Fatalf("la consulta de la llamada cancelada no sirvió a la siguiente: %d", h.statusQueries()-started)
	}
	h.cloud.SetHook(nil)
	h.noFailures()
}

// waitForQueries espera a que la nube simulada reciba ese número de consultas de GET /status.
func (h *harness) waitForQueries(count int) {
	h.t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for h.statusQueries() < count {
		if time.Now().After(deadline) {
			h.t.Fatalf("la nube simulada no recibió la consulta (%d de %d)", h.statusQueries(), count)
		}
		time.Sleep(5 * time.Millisecond)
	}
}
