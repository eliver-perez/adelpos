package licensing

import (
	"context"
	"errors"
	"sort"
	"strings"
	"time"
)

// Etapa L2, Fase B: aceptar un desbloqueo de hora (archivo .unlock; contrato v1.1.1 §9.3, §5.6 y §6; decisiones D-3,
// D-4, D-14 y L2-D8). La verificación pura es VerifyUnlock (unlockverify.go, Fase A); aquí el gestor la aplica a esta
// instalación:
//
//   - La licencia aceptada más reciente es la vigente del gestor (manager.license). Sin licencia, en una instalación
//     copiada de otra computadora, sin la huella del equipo comprobada o sin identidad no se acepta ninguno (D-14).
//   - La hora local es el reloj del gestor (el simulado en las pruebas), no el ahora_efectivo: la última hora confiable
//     es justamente lo que el desbloqueo corrige. Primero se corrige el reloj y después se importa el archivo.
//   - Los «unlock_id» usados tienen dos copias: estado.json (storedState.UsedUnlocks) y app.license_used_unlocks (0032).
//     Vale la unión (D-4): borrar o editar estado.json, o restaurar un respaldo viejo de la base, no vuelve a habilitar
//     un archivo ya usado. La copia de la base se lee en cada importación: si no responde, no se acepta nada.
//   - Al aceptarlo, la última hora confiable pasa a ser su issued_at aunque sea menor (§5.6: la única excepción a «el
//     más reciente»), en sus dos copias, con la fuente support_unlock (D-3); el unlock_id queda usado para siempre. El
//     bloqueo por la hora se vuelve a calcular en cada consulta (Clock y Status): si el reloj ya está bien, se quita. Un
//     desbloqueo no cambia la licencia ni prolonga ninguna función.
//
// Orden de las escrituras. Como vale el máximo de las dos copias de la hora y la unión de las dos copias de los usados,
// el punto de confirmación es la escritura de estado.json, que lleva **a la vez** la hora nueva y el unlock_id usado:
//
//  1. La copia de la hora en la base baja (ReplaceTrustedTimeCopy). Si falla, no cambió nada.
//  2. estado.json se reemplaza completo y de forma atómica, con la hora nueva y el unlock_id usado. Si falla, la copia
//     de la base vuelve a subir (replaceTrustedTimeLocked) y, como vale la mayor, la hora no cambió y el archivo no se
//     gastó: se puede volver a importar.
//  3. La segunda copia del unlock_id (app.license_used_unlocks). Si falla, el desbloqueo ya quedó aplicado y gastado
//     (estado.json lo tiene): la copia queda pendiente y Flush la vuelve a intentar cada minuto (y Load al arrancar).
//
// Un corte de luz entre 1 y 2 deja la base con la hora baja y estado.json con la anterior: vale la mayor, nada cambió y
// la copia de la base vuelve a subir al arrancar. Entre 2 y 3 queda aplicado y gastado, con una sola copia del unlock_id
// hasta que Load copie la que falta. Nunca queda la hora baja sin el archivo gastado ni el archivo gastado sin la hora
// baja.
//
// Concurrencia: CheckUnlock y AcceptUnlock toman timeMutex durante toda la importación (lectura de la base incluida),
// así que dos importaciones del mismo archivo no se cruzan: la segunda ve el unlock_id que dejó la primera. Flush y la
// semilla de la hora también toman timeMutex, así que ninguna subida de la copia de la base se cuela en medio.

// maxUnlockFile limita el texto de un archivo .unlock (el contrato limita todos los cuerpos a 16 KiB; un desbloqueo
// firmado mide menos de 1 KiB).
const maxUnlockFile = 16 << 10

// Motivos agrupados de un desbloqueo rechazado (details.reason de LICENSE_UNLOCK_INVALID; L2-D8). Un archivo editado a
// mano casi siempre falla la firma, así que «alterado» cubre la firma inválida y los rechazos de formato o contenido.
const (
	// UnlockReasonAltered: firma inválida, no es un JWS de desbloqueo o su contenido no es el de la §9.3.
	UnlockReasonAltered = "altered"
	// UnlockReasonUntrustedKey: firmado con una llave que esta versión no reconoce (o de otro entorno).
	UnlockReasonUntrustedKey = "untrusted_key"
	// UnlockReasonOtherInstallation: es para otra computadora (otro server_id o su llave).
	UnlockReasonOtherInstallation = "other_installation"
	// UnlockReasonOtherLicense: es de otra licencia o de otra activación que la aceptada más reciente.
	UnlockReasonOtherLicense = "other_license"
	// UnlockReasonNotActivated: la instalación no tiene ninguna licencia aceptada.
	UnlockReasonNotActivated = "not_activated"
	// UnlockReasonNotYetValid: la hora local va antes de issued_at − 10 minutos: primero se corrige el reloj.
	UnlockReasonNotYetValid = "not_yet_valid"
	// UnlockReasonExpired: la hora local llegó a expires_at (vale 24 horas).
	UnlockReasonExpired = "expired"
	// UnlockReasonUsed: su unlock_id ya se usó en esta instalación.
	UnlockReasonUsed = "used"
)

// UnlockError es un desbloqueo rechazado. Code es el motivo exacto del verificador (para la auditoría y la bitácora) y
// Reason el grupo que ve la persona. Unlock trae el contenido del archivo cuando su firma y su contenido son válidos
// (rechazado por destinatario, por fecha o por repetido), para la auditoría; si no, nil.
type UnlockError struct {
	Code   string
	Reason string
	Unlock *Unlock
}

func (err *UnlockError) Error() string {
	return "desbloqueo de hora rechazado: " + err.Code
}

// UnlockResult es un desbloqueo comprobado o aceptado: su contenido, la última hora confiable que había (cero si no
// había ninguna), la nueva (su issued_at) y la hora local con que se comprobó.
type UnlockResult struct {
	Unlock              Unlock
	PreviousTrustedTime time.Time
	NewTrustedTime      time.Time
	LocalTime           time.Time
}

// UsedUnlock es un desbloqueo aceptado, como se guarda en la copia de la base (app.license_used_unlocks) y, sin el
// unlock_id, en estado.json. PreviousTrustedTime es la última hora confiable que reemplazó (cero si no había).
type UsedUnlock struct {
	UnlockID            string
	LicenseID           string
	ActivationID        string
	IssuedAt            time.Time
	ExpiresAt           time.Time
	AcceptedAt          time.Time
	PreviousTrustedTime time.Time
}

// usedUnlockRecord es un desbloqueo aceptado en estado.json (la clave es su unlock_id).
type usedUnlockRecord struct {
	LicenseID           string     `json:"license_id"`
	ActivationID        string     `json:"activation_id"`
	IssuedAt            time.Time  `json:"issued_at"`
	ExpiresAt           time.Time  `json:"expires_at"`
	AcceptedAt          time.Time  `json:"accepted_at"`
	PreviousTrustedTime *time.Time `json:"previous_trusted_time,omitempty"`
}

// usedUnlocks son los desbloqueos aceptados de estado.json, por unlock_id.
type usedUnlocks map[string]usedUnlockRecord

func newUsedUnlockRecord(unlock UsedUnlock) usedUnlockRecord {
	record := usedUnlockRecord{
		LicenseID:    unlock.LicenseID,
		ActivationID: unlock.ActivationID,
		IssuedAt:     unlock.IssuedAt.UTC(),
		ExpiresAt:    unlock.ExpiresAt.UTC(),
		AcceptedAt:   unlock.AcceptedAt.UTC(),
	}
	if !unlock.PreviousTrustedTime.IsZero() {
		previous := unlock.PreviousTrustedTime.UTC()
		record.PreviousTrustedTime = &previous
	}
	return record
}

func (record usedUnlockRecord) usedUnlock(unlockID string) UsedUnlock {
	unlock := UsedUnlock{
		UnlockID:     unlockID,
		LicenseID:    record.LicenseID,
		ActivationID: record.ActivationID,
		IssuedAt:     record.IssuedAt,
		ExpiresAt:    record.ExpiresAt,
		AcceptedAt:   record.AcceptedAt,
	}
	if record.PreviousTrustedTime != nil {
		unlock.PreviousTrustedTime = *record.PreviousTrustedTime
	}
	return unlock
}

// clone copia los desbloqueos usados para preparar una escritura sin tocar los que están en memoria.
func (used usedUnlocks) clone() usedUnlocks {
	if used == nil {
		return nil
	}
	copied := make(usedUnlocks, len(used))
	for unlockID, record := range used {
		if record.PreviousTrustedTime != nil {
			previous := *record.PreviousTrustedTime
			record.PreviousTrustedTime = &previous
		}
		copied[unlockID] = record
	}
	return copied
}

// validate comprueba los desbloqueos usados leídos de estado.json. Uno inválido (editado a mano) hace que el estado se
// aparte como dañado, como cualquier otro campo inválido: la copia de la base sigue valiendo y Load la vuelve a copiar.
func (used usedUnlocks) validate() error {
	for unlockID, record := range used {
		if !uuidPattern.MatchString(unlockID) || !uuidPattern.MatchString(record.LicenseID) ||
			!uuidPattern.MatchString(record.ActivationID) {
			return errors.New("desbloqueo usado inválido")
		}
		if record.IssuedAt.IsZero() || record.ExpiresAt.IsZero() || record.AcceptedAt.IsZero() {
			return errors.New("desbloqueo usado sin sus fechas")
		}
	}
	return nil
}

// unlockReason es el grupo que ve la persona para un motivo del verificador (L2-D8). hasLicense distingue «de otra
// licencia» de «sin licencia» cuando el verificador no encontró la licencia aceptada (VerifyUnlock con latest nil).
func unlockReason(code string, hasLicense bool) string {
	switch code {
	case ErrUnknownKid, ErrEnvironment:
		return UnlockReasonUntrustedKey
	case ErrOtherInstallation:
		return UnlockReasonOtherInstallation
	case ErrOtherActivation:
		if !hasLicense {
			return UnlockReasonNotActivated
		}
		return UnlockReasonOtherLicense
	case ErrUnlockReused:
		return UnlockReasonUsed
	case ErrUnlockNotYetValid:
		return UnlockReasonNotYetValid
	case ErrUnlockExpired:
		return UnlockReasonExpired
	}
	// invalid_signature, malformed_jws, invalid_header, invalid_content, incompatible_schema y other_product.
	return UnlockReasonAltered
}

// unlockFileContent es el JWS del texto de un archivo .unlock: sin la marca de orden de bytes ni los espacios y saltos de
// línea de los extremos (como un .lic, ImportLicense). Uno demasiado grande o vacío es un archivo alterado.
func unlockFileContent(content string) (string, error) {
	if len(content) > maxUnlockFile {
		return "", &UnlockError{Code: ErrMalformed, Reason: UnlockReasonAltered}
	}
	jws := strings.TrimSpace(strings.TrimPrefix(content, "\ufeff"))
	if jws == "" {
		return "", &UnlockError{Code: ErrMalformed, Reason: UnlockReasonAltered}
	}
	return jws, nil
}

// readSignedUnlock es el contenido de un desbloqueo cuya firma (con una llave de confianza) y cuyo contenido son
// válidos, sin comprobar el destinatario, la fecha ni si ya se usó; nil si no. Solo sirve para la auditoría de un
// rechazo: nunca para aceptarlo.
func (v Verifier) readSignedUnlock(jws string) *Unlock {
	kid, _, contentJSON, err := v.openJWS(jws, UnlockJWSType)
	if err != nil {
		return nil
	}
	unlock, err := parseUnlock(contentJSON)
	if err != nil {
		return nil
	}
	unlock.Kid = kid
	unlock.SHA256 = licenseSHA256(jws)
	return unlock
}

// CheckUnlock comprueba un archivo de desbloqueo igual que AcceptUnlock, sin cambiar nada: la ruta lo audita antes de
// aplicarlo, para que el desbloqueo y su auditoría pasen juntos (patrón de la revisión R2 de la L1, hallazgo R2-1). Un
// rechazo es un *UnlockError o uno de los errores de la instalación (ErrIdentityUnavailable, ErrCopiedInstallation,
// ErrMachineUnverified y ErrStateNotSaved si no se pudo leer el estado o la copia de la base).
func (manager *Manager) CheckUnlock(content string) (UnlockResult, error) {
	manager.timeMutex.Lock()
	defer manager.timeMutex.Unlock()
	databaseUsed, databaseErr := manager.readDatabaseUnlocks()
	manager.mutex.Lock()
	defer manager.mutex.Unlock()
	result, _, _, err := manager.prepareUnlockLocked(content, databaseUsed, databaseErr)
	return result, err
}

// AcceptUnlock acepta un archivo de desbloqueo (§9.3): lo vuelve a comprobar todo y, si vale, reemplaza la última hora
// confiable por su issued_at en sus dos copias y deja su unlock_id usado en las dos (ver el orden arriba). Un rechazo no
// cambia nada. Si no se puede guardar, ErrStateNotSaved: tampoco cambió nada y el archivo sigue sin usar.
func (manager *Manager) AcceptUnlock(content string) (UnlockResult, error) {
	manager.timeMutex.Lock()
	defer manager.timeMutex.Unlock()
	databaseUsed, databaseErr := manager.readDatabaseUnlocks()
	manager.mutex.Lock()
	defer manager.mutex.Unlock()
	result, next, record, err := manager.prepareUnlockLocked(content, databaseUsed, databaseErr)
	if err != nil {
		return result, err
	}
	// 1 y 2: la copia de la hora en la base y después estado.json, que lleva el unlock_id usado.
	if err := manager.replaceTrustedTimeLocked(next); err != nil {
		manager.logger.Error("license_unlock_not_saved", "unlock_id", record.UnlockID, "reason", err.Error())
		return result, err
	}
	// 3: la segunda copia del unlock_id.
	manager.copyUsedUnlockLocked(record)
	manager.logger.Info("license_trusted_time_replaced", "reason", string(ReplaceBySupportUnlock),
		"unlock_id", record.UnlockID, "previous", result.PreviousTrustedTime, "replaced", result.NewTrustedTime)
	return result, nil
}

// unlockInstallationProblemLocked dice por qué esta instalación no puede aceptar un desbloqueo, o nil (D-14, como el
// desbloqueo de soporte de la L1 tras la revisión R2, hallazgo R2-5): sin identidad, en una carpeta de datos copiada de
// otra computadora (tendría la misma identidad y la misma licencia que la original) o sin la huella comprobada. Como toda
// escritura del estado, tampoco sin el estado del disco (R1-1).
func (manager *Manager) unlockInstallationProblemLocked() error {
	switch {
	case manager.options.Installation == nil:
		return ErrIdentityUnavailable
	case manager.copied:
		return ErrCopiedInstallation
	case manager.machineUnverified:
		return ErrMachineUnverified
	}
	return manager.ensureStateLocked()
}

// prepareUnlockLocked comprueba un desbloqueo contra esta instalación y prepara el estado que lo aplica, sin guardar
// nada. databaseUsed es la copia de la base de los usados, leída en esta misma importación (databaseErr si no
// respondió: entonces no se acepta, porque no se sabría si el archivo ya se usó).
func (manager *Manager) prepareUnlockLocked(content string, databaseUsed []UsedUnlock,
	databaseErr error) (UnlockResult, storedState, UsedUnlock, error) {
	localClock := manager.now().UTC()
	result := UnlockResult{LocalTime: localClock}
	if err := manager.unlockInstallationProblemLocked(); err != nil {
		return result, storedState{}, UsedUnlock{}, err
	}
	if databaseErr != nil {
		manager.logger.Error("license_unlocks_unavailable", "reason", databaseErr.Error())
		return result, storedState{}, UsedUnlock{}, ErrStateNotSaved
	}
	jws, err := unlockFileContent(content)
	if err != nil {
		manager.logger.Warn("license_unlock_rejected", "code", ErrMalformed)
		return result, storedState{}, UsedUnlock{}, err
	}

	// La unión de las dos copias de los usados (D-4).
	used := make(map[string]bool, len(manager.state.UsedUnlocks)+len(databaseUsed))
	for unlockID := range manager.state.UsedUnlocks {
		used[unlockID] = true
	}
	for _, item := range databaseUsed {
		used[item.UnlockID] = true
	}
	verifier := manager.verifier()
	unlock, err := verifier.VerifyUnlock(jws, manager.license, used, localClock)
	if err != nil {
		code := rejectionCode(err, ErrMalformed)
		rejected := &UnlockError{Code: code, Reason: unlockReason(code, manager.license != nil),
			Unlock: verifier.readSignedUnlock(jws)}
		manager.logger.Warn("license_unlock_rejected", "code", code)
		return result, storedState{}, UsedUnlock{}, rejected
	}

	result.Unlock = *unlock
	if manager.state.TrustedTime != nil {
		result.PreviousTrustedTime = *manager.state.TrustedTime
	}
	result.NewTrustedTime = TrustedTimeAfterUnlock(unlock).UTC()
	record := UsedUnlock{
		UnlockID:            unlock.UnlockID,
		LicenseID:           unlock.LicenseID,
		ActivationID:        unlock.ActivationID,
		IssuedAt:            unlock.IssuedAt.UTC(),
		ExpiresAt:           unlock.ExpiresAt.UTC(),
		AcceptedAt:          localClock,
		PreviousTrustedTime: result.PreviousTrustedTime,
	}
	next := manager.state.clone()
	replaced := result.NewTrustedTime
	next.TrustedTime = &replaced
	next.TrustedSource = string(ReplaceBySupportUnlock)
	if next.UsedUnlocks == nil {
		next.UsedUnlocks = usedUnlocks{}
	}
	// estado.json queda con la unión: también los usados que solo tenía la base.
	for _, item := range databaseUsed {
		if _, exists := next.UsedUnlocks[item.UnlockID]; !exists {
			next.UsedUnlocks[item.UnlockID] = newUsedUnlockRecord(item)
		}
	}
	next.UsedUnlocks[record.UnlockID] = newUsedUnlockRecord(record)
	return result, next, record, nil
}

// --- La copia de la base de los desbloqueos usados (app.license_used_unlocks, 0032) --------------------------------

// readDatabaseUnlocks lee la copia de la base, sin el mutex (Status nunca espera a la base). Sin base (pruebas), vacía.
func (manager *Manager) readDatabaseUnlocks() ([]UsedUnlock, error) {
	if manager.options.Database == nil {
		return nil, nil
	}
	queryCtx, cancel := context.WithTimeout(context.Background(), databaseTimeout)
	defer cancel()
	return manager.options.Database.UsedUnlocks(queryCtx)
}

// copyUsedUnlockLocked guarda la segunda copia del unlock_id (paso 3). Si falla, queda pendiente: Flush la vuelve a
// intentar cada minuto y Load al arrancar. El desbloqueo ya quedó aplicado y gastado en estado.json.
func (manager *Manager) copyUsedUnlockLocked(record UsedUnlock) {
	if manager.options.Database == nil {
		return
	}
	writeCtx, cancel := context.WithTimeout(context.Background(), databaseTimeout)
	err := manager.options.Database.RecordUsedUnlock(writeCtx, record)
	cancel()
	if err != nil {
		manager.unlockCopyPending = true
		manager.logger.Error("license_unlock_copy_not_saved", "unlock_id", record.UnlockID, "reason", err.Error())
		return
	}
	if manager.databaseUnlocks == nil {
		manager.databaseUnlocks = map[string]bool{}
	}
	manager.databaseUnlocks[record.UnlockID] = true
}

// loadDatabaseUnlocksLocked es la lectura de Load. Devuelve si estado.json cambió. Si la base no responde, queda
// pendiente y Flush la reintenta: no es un error del arranque (cada importación vuelve a leer la base y, sin ella, no
// acepta nada).
func (manager *Manager) loadDatabaseUnlocksLocked(ctx context.Context) bool {
	if manager.options.Database == nil {
		return false
	}
	queryCtx, cancel := context.WithTimeout(ctx, databaseTimeout)
	defer cancel()
	list, err := manager.options.Database.UsedUnlocks(queryCtx)
	if err != nil {
		manager.logger.Warn("license_unlocks_unavailable", "reason", err.Error())
		return false
	}
	return manager.applyDatabaseUnlocksLocked(list)
}

// applyDatabaseUnlocksLocked anota lo que tiene la copia de la base y completa estado.json con lo que le falte (la
// unión, D-4): así, si después se restaura un respaldo viejo de la base, estado.json todavía los tiene. Lo que solo está
// en estado.json queda pendiente de copiar a la base. Devuelve si estado.json cambió (con el mutex tomado).
func (manager *Manager) applyDatabaseUnlocksLocked(list []UsedUnlock) bool {
	changed := false
	manager.databaseUnlocks = make(map[string]bool, len(list))
	for _, item := range list {
		manager.databaseUnlocks[item.UnlockID] = true
		if !manager.stateLoaded {
			continue
		}
		if _, exists := manager.state.UsedUnlocks[item.UnlockID]; exists {
			continue
		}
		if manager.state.UsedUnlocks == nil {
			manager.state.UsedUnlocks = usedUnlocks{}
		}
		manager.state.UsedUnlocks[item.UnlockID] = newUsedUnlockRecord(item)
		changed = true
	}
	// Sin el estado del disco (R1-1) no se pudo completar: se vuelve a leer en el siguiente minuto. Sin identidad no hay
	// estado que completar.
	manager.databaseUnlocksLoaded = manager.stateLoaded || manager.options.Installation == nil
	manager.unlockCopyPending = len(manager.missingUnlockCopiesLocked()) > 0
	return changed
}

// missingUnlockCopiesLocked son los desbloqueos de estado.json que la copia de la base no tiene, en orden.
func (manager *Manager) missingUnlockCopiesLocked() []UsedUnlock {
	missing := []UsedUnlock{}
	for unlockID, record := range manager.state.UsedUnlocks {
		if !manager.databaseUnlocks[unlockID] {
			missing = append(missing, record.usedUnlock(unlockID))
		}
	}
	sort.Slice(missing, func(i, j int) bool {
		return missing[i].UnlockID < missing[j].UnlockID
	})
	return missing
}

// syncUnlockCopies completa las dos copias de los desbloqueos usados si quedó algo pendiente: la lectura de la base (si
// no respondió al arrancar) y las filas que le faltan (si falló el paso 3). Lo llama Flush, con timeMutex tomado; la base
// se consulta sin el mutex. Un fallo solo queda en la bitácora: se reintenta en el siguiente minuto.
func (manager *Manager) syncUnlockCopies(ctx context.Context) {
	if manager.options.Database == nil {
		return
	}
	manager.mutex.Lock()
	loaded := manager.databaseUnlocksLoaded
	manager.mutex.Unlock()
	if !loaded {
		queryCtx, cancel := context.WithTimeout(ctx, databaseTimeout)
		list, err := manager.options.Database.UsedUnlocks(queryCtx)
		cancel()
		if err != nil {
			manager.logger.Warn("license_unlocks_unavailable", "reason", err.Error())
			return
		}
		manager.mutex.Lock()
		if manager.applyDatabaseUnlocksLocked(list) {
			manager.dirty = true
			_ = manager.persist()
		}
		manager.mutex.Unlock()
	}
	manager.mutex.Lock()
	missing := []UsedUnlock{}
	if manager.unlockCopyPending {
		missing = manager.missingUnlockCopiesLocked()
	}
	manager.mutex.Unlock()
	for _, record := range missing {
		writeCtx, cancel := context.WithTimeout(ctx, databaseTimeout)
		err := manager.options.Database.RecordUsedUnlock(writeCtx, record)
		cancel()
		if err != nil {
			manager.logger.Warn("license_unlock_copy_not_saved", "unlock_id", record.UnlockID, "reason", err.Error())
			return
		}
		manager.mutex.Lock()
		if manager.databaseUnlocks == nil {
			manager.databaseUnlocks = map[string]bool{}
		}
		manager.databaseUnlocks[record.UnlockID] = true
		manager.mutex.Unlock()
	}
	if len(missing) > 0 {
		manager.mutex.Lock()
		manager.unlockCopyPending = len(manager.missingUnlockCopiesLocked()) > 0
		manager.mutex.Unlock()
		manager.logger.Info("license_unlock_copies_saved", "count", len(missing))
	}
}
