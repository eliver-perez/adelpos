package cloudsync

// La parte remota de GET cloud/status (GET /api/v1/status de la nube) se reutiliza unos segundos (etapa N1, ajuste
// posterior a la Fase F; decisión N1-Y-D1). Cada consulta gasta un desafío, y la nube admite 60 desafíos por minuto por
// dirección (contrato 16.2) que también necesitan los lotes del envío: en la Fase F, una pantalla que consultaba el
// estado cada segundo bajó la carga inicial a 5–12 lotes por minuto por respuestas 429. Con esto, por muchas veces que
// se pida el estado, la nube recibe a lo más una consulta cada RemoteStatusReuse (o cada remoteErrorReuse si falló).
//
//   - Se guarda en la memoria del proceso, con la hora de la consulta (StatusView.RemoteCheckedAt), por vinculación y
//     época: con otra dirección, otro link_id u otra época (la empiece quien la empiece) no se reutiliza.
//   - Lo local (el motor y el estado propio) se lee siempre en cada llamada: nunca se guarda.
//   - Una sola consulta a la vez: las llamadas que llegan mientras otra consulta esperan esa misma respuesta. La consulta
//     tiene su propio plazo (remoteTimeout) y no depende de la petición que la empezó: si esa se cancela, la respuesta
//     sirve a las demás y queda guardada.
//   - Vincular, desconectar y la época nueva por indicación de soporte la olvidan (forgetRemoteStatus), y una consulta
//     que estaba en curso entonces ya no se guarda.

import (
	"context"
	"sync"
	"time"

	"local/ad-el-pos/server/internal/cloudsync/client"
	"local/ad-el-pos/server/internal/cloudsync/contract"
)

const (
	// RemoteStatusReuse es lo que se reutiliza una respuesta 200 de GET /status: a lo más dos desafíos por minuto por
	// la pantalla, de los 60 de la nube.
	RemoteStatusReuse = 30 * time.Second
	// remoteErrorReuse es lo que se reutiliza un error (la nube caída, un rechazo, el plazo agotado): menos que una
	// respuesta, para que la pantalla vea pronto que volvió, pero sin consultar en cada llamada a una nube que falla.
	remoteErrorReuse = 10 * time.Second
	// remoteRetryAfterMax es lo más que se reutiliza un error con Retry-After (rate_limited, unavailable): se respeta
	// la espera que pide la nube, hasta un minuto.
	remoteRetryAfterMax = time.Minute
)

// remoteAnswer es una consulta de GET /status para la pantalla: la respuesta o su error y cuándo se hizo.
type remoteAnswer struct {
	response  *client.StatusResponse
	problem   *ErrorView
	checkedAt time.Time
	// until es hasta cuándo se reutiliza (sin incluirlo).
	until time.Time
	// fresh: se consultó durante esta llamada (no es una guardada de antes).
	fresh bool
}

// remoteFlight es la consulta en curso, que comparten las llamadas que llegan mientras dura.
type remoteFlight struct {
	key        string
	generation uint64
	done       chan struct{}
	// answer se escribe antes de cerrar done y solo se lee después.
	answer remoteAnswer
}

// remoteCache es lo guardado de GET /status (la memoria del proceso).
type remoteCache struct {
	mutex sync.Mutex
	// generation sube con vincular, desconectar y la época nueva: una consulta de otra generación no se guarda.
	generation uint64
	key        string
	answer     *remoteAnswer
	flight     *remoteFlight
}

// remoteKey es la vinculación y la época de una consulta: la dirección, el link_id y la época.
func remoteKey(state EngineState) string {
	return state.CloudURL + "\n" + state.Link.LinkID + "\n" + state.Epoch
}

// remoteGeneration es la generación vigente de lo guardado. Status la lee antes de leer lo local.
func (service *Service) remoteGeneration() uint64 {
	service.remote.mutex.Lock()
	defer service.remote.mutex.Unlock()
	return service.remote.generation
}

// forgetRemoteStatus olvida lo guardado (vincular, desconectar, la época nueva): la siguiente llamada consulta a la
// nube, y una consulta que esté en curso ya no se guarda.
func (service *Service) forgetRemoteStatus() {
	service.remote.mutex.Lock()
	defer service.remote.mutex.Unlock()
	service.remote.generation++
	service.remote.key, service.remote.answer, service.remote.flight = "", nil, nil
}

// remoteStatus es GET /status para la pantalla: la respuesta guardada si sigue vigente para esta vinculación y época, o
// una consulta (la que esté en curso, o una nueva). generation es la que se leyó antes de leer lo local. Solo devuelve
// un error si el contexto de la llamada termina mientras espera.
func (service *Service) remoteStatus(ctx context.Context, generation uint64, state EngineState) (remoteAnswer, error) {
	cache := &service.remote
	key := remoteKey(state)
	cache.mutex.Lock()
	if generation != cache.generation {
		cache.mutex.Unlock()
		// Vincular, desconectar o una época nueva pasaron mientras se leía lo local: una consulta solo para esta
		// llamada, que no se guarda.
		queryCtx, cancel := context.WithTimeout(ctx, remoteTimeout)
		defer cancel()
		answer := service.queryRemote(queryCtx, state.CloudURL)
		if err := ctx.Err(); err != nil {
			return remoteAnswer{}, err
		}
		answer.fresh = true
		return answer, nil
	}
	if cache.answer != nil && cache.key == key && service.now().Before(cache.answer.until) {
		answer := *cache.answer
		cache.mutex.Unlock()
		return answer, nil
	}
	flight := cache.flight
	if flight == nil || flight.key != key {
		flight = &remoteFlight{key: key, generation: generation, done: make(chan struct{})}
		cache.flight = flight
		go service.flyRemote(context.WithoutCancel(ctx), flight, state.CloudURL)
	}
	cache.mutex.Unlock()
	select {
	case <-flight.done:
		answer := flight.answer
		answer.fresh = true
		return answer, nil
	case <-ctx.Done():
		return remoteAnswer{}, ctx.Err()
	}
}

// flyRemote hace la consulta compartida con su propio plazo y la guarda si nada la invalidó mientras tanto.
func (service *Service) flyRemote(ctx context.Context, flight *remoteFlight, baseURL string) {
	queryCtx, cancel := context.WithTimeout(ctx, remoteTimeout)
	defer cancel()
	answer := service.queryRemote(queryCtx, baseURL)
	cache := &service.remote
	cache.mutex.Lock()
	if cache.flight == flight {
		cache.flight = nil
	}
	if cache.generation == flight.generation {
		stored := answer
		cache.key, cache.answer = flight.key, &stored
	}
	flight.answer = answer
	cache.mutex.Unlock()
	close(flight.done)
}

// queryRemote consulta GET /status y anota cuándo y hasta cuándo se reutiliza.
func (service *Service) queryRemote(ctx context.Context, baseURL string) remoteAnswer {
	response, err := service.clientFor(baseURL).Status(ctx)
	checkedAt := service.now()
	if err != nil {
		problem := errorView(err)
		at := contract.FormatInstant(checkedAt)
		problem.At = &at
		return remoteAnswer{problem: problem, checkedAt: checkedAt, until: checkedAt.Add(remoteErrorWait(err))}
	}
	return remoteAnswer{response: response, checkedAt: checkedAt, until: checkedAt.Add(RemoteStatusReuse)}
}

// remoteErrorWait es lo que se reutiliza un error: remoteErrorReuse, o el Retry-After de la nube si es mayor (hasta
// remoteRetryAfterMax).
func remoteErrorWait(err error) time.Duration {
	wait := remoteErrorReuse
	if apiError := client.AsAPIError(err); apiError != nil && apiError.RetryAfter > wait {
		wait = min(apiError.RetryAfter, remoteRetryAfterMax)
	}
	return wait
}
