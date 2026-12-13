package cloudsync

import (
	"context"
	"sync"
	"testing"
	"time"

	"local/ad-el-pos/server/internal/cloudsync/client"
	"local/ad-el-pos/server/internal/cloudsync/cloudtest"
)

// Etapa N3, segunda revisión independiente (de las correcciones de 5b2bf79c): $SP/doc-rev.md, «Segunda revisión».

// R-10 (aviso; falla con 26e08f98): «una a la vez por host» se rompe cuando algo olvida lo consultado mientras una
// consulta está en curso. forgetAutoCheck vacía el mapa de vuelos, así que la siguiente llamada empieza otra consulta
// contra la misma nube sin esperar a la que sigue en curso. Olvidan: la respuesta de la nube a vincular (con clave o
// sin ella), desconectar y desconectar en otra sucursal. Aquí, una clave rechazada en otra terminal.
func TestRevisionN3R10ForgetDuringAFlightAllowsTwoChecksPerHost(t *testing.T) {
	h := newAutoHarness(t)
	h.cloud.SetAutoBranch(autoAccount, autoBranch)
	var mutex sync.Mutex
	inFlight, most := 0, 0
	release := make(chan struct{})
	h.cloud.SetHook(func(request cloudtest.Request) *cloudtest.Reply {
		switch request.Route {
		case cloudtest.RouteAutoCheck:
			mutex.Lock()
			inFlight++
			most = max(most, inFlight)
			mutex.Unlock()
			<-release
			mutex.Lock()
			inFlight--
			mutex.Unlock()
		case cloudtest.RouteLinks:
			return cloudtest.ErrorReply(409, client.CodeLinkCodeInvalid, false, nil)
		}
		return nil
	})
	var group sync.WaitGroup
	group.Go(func() { _, _ = h.service.AutoCheck(context.Background(), "") })
	deadline := time.Now().Add(10 * time.Second)
	for h.cloud.Count(cloudtest.RouteAutoCheck) == 0 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	// Otra terminal vincula con una clave que la nube rechaza (olvida lo consultado), y una tercera abre la pantalla.
	if _, err := h.service.Link(context.Background(), h.cloud.Address(), "CLD-7K9M-2XQ4-HT6B"); client.AsAPIError(err) == nil {
		t.Fatalf("la clave debía rechazarse: %v", err)
	}
	group.Go(func() { _, _ = h.service.AutoCheck(context.Background(), "") })
	time.Sleep(300 * time.Millisecond)
	close(release)
	group.Wait()
	h.cloud.SetHook(nil)
	if most != 1 {
		t.Fatalf("R-10: con una consulta en curso, olvidar lo consultado dejó %d consultas a la vez contra la misma nube; "+
			"se esperaba una", most)
	}
}

// R-7 (pasa): el turno de las vinculaciones es solo memoria y nunca lo espera el ciclo. Con la nube colgada en
// POST /links/auto, la vinculación termina con el plazo de su petición y suelta el turno; mientras tanto el ciclo
// corre sin esperarla; y en cuanto termina, otra vinculación lo toma enseguida.
func TestRevisionN3R7LinkingTurnIsReleasedAndNeverBlocksTheCycle(t *testing.T) {
	h := newAutoHarness(t)
	h.cloud.SetAutoBranch(autoAccount, autoBranch)
	h.autoCheck()
	h.cloud.SetHook(func(request cloudtest.Request) *cloudtest.Reply {
		if request.Route == cloudtest.RouteAutoLink {
			return &cloudtest.Reply{Status: 200, Body: "{}", Delay: time.Minute}
		}
		return nil
	})
	input := AutoLinkInput{Intent: AutoIntentConnect, AccountName: autoAccount, BranchName: autoBranch}
	hung := make(chan error, 1)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_, _, err := h.service.AutoLink(ctx, input)
		hung <- err
	}()
	deadline := time.Now().Add(10 * time.Second)
	for h.cloud.Count(cloudtest.RouteAutoLink) == 0 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if len(h.service.linking) != 1 {
		t.Fatal("la vinculación colgada debía tener el turno de las vinculaciones")
	}
	// El ciclo no espera el turno de las vinculaciones.
	started := time.Now()
	h.service.Cycle(context.Background())
	if elapsed := time.Since(started); elapsed > time.Second {
		t.Fatalf("el ciclo esperó a la vinculación colgada: %v", elapsed)
	}
	select {
	case err := <-hung:
		if err == nil {
			t.Fatal("la vinculación colgada no debía vincular")
		}
	case <-time.After(10 * time.Second):
		t.Fatal("la vinculación colgada no terminó con el plazo de su petición")
	}
	if len(h.service.linking) != 0 {
		t.Fatal("el turno de las vinculaciones quedó tomado")
	}
	if state, _ := h.engine.State(context.Background()); state.Linked {
		t.Fatal("se vinculó sin respuesta de la nube")
	}
	h.cloud.SetHook(nil)
	release, err := h.service.acquireLinking(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	release()
}
