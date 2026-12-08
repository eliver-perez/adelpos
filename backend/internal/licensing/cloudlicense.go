package licensing

// Etapa N1 (Fase E): lo que el envío a ADEL POS Cloud necesita de la licencia (contrato de la nube, secciones 5.2 y
// 15.2; guía de integración, secciones 1.2 y 10; cambio C15).
//
//   - CloudLicense es **la licencia vigente del gestor**, tal como la entregó el servidor de licencias: la que va en
//     «license_jws» al vincular y en PUT /license. Nunca se lee de vigente.lic: desde la L2 lo que confirma la licencia
//     vigente es estado.json, y vigente.lic es una copia para soporte (store.go).
//   - OnLicenseAccepted avisa de cada revisión nueva que acepta el gestor (en línea o con un archivo .lic: las dos pasan
//     por Accept). El aviso **solo anota** que hay que entregarla: la entrega la hace el trabajo de envío en su propio
//     ciclo, nunca dentro de la aceptación, para que una nube lenta o caída nunca retrase la licencia del restaurante.

import "sync"

// CloudLicense es la licencia vigente para la nube.
type CloudLicense struct {
	// JWS es la licencia firmada tal como la entregó el servidor de licencias.
	JWS string
	// LicenseID y Revision la identifican; SHA256 es el de JWS, en hexadecimal (el mismo de la revisión aceptada).
	LicenseID string
	Revision  int64
	SHA256    string
	// Environment es su campo «environment» (test o production): el entorno que firma la instalación ante la nube
	// (contrato de la nube, sección 3.2).
	Environment string
}

// acceptedListeners son los avisos de OnLicenseAccepted. Viven aparte del gestor para no tocar su mutex al registrarlos.
type acceptedListeners struct {
	mutex     sync.Mutex
	listeners []func()
}

// CloudLicense devuelve la licencia vigente del gestor, con falso si no hay una válida en uso: sin licencia, con la
// instalación copiada, sin la huella comprobada o sin identidad (las mismas condiciones con que el estado la ignora).
func (manager *Manager) CloudLicense() (CloudLicense, bool) {
	manager.mutex.Lock()
	defer manager.mutex.Unlock()
	license := manager.license
	if license == nil || manager.copied || manager.machineUnverified || manager.options.Installation == nil {
		return CloudLicense{}, false
	}
	if manager.state.License == "" {
		return CloudLicense{}, false
	}
	return CloudLicense{
		JWS:         manager.state.License,
		LicenseID:   license.LicenseID,
		Revision:    license.LicenseRevision,
		SHA256:      license.SHA256,
		Environment: license.Environment,
	}, true
}

// OnLicenseAccepted registra un aviso que se llama cada vez que el gestor acepta una licencia nueva (otra revisión, u
// otra licencia). Se llama dentro de Accept, con el mutex del gestor tomado: el aviso **no debe bloquear ni llamar al
// gestor** (por ejemplo, un envío sin espera a un canal con espacio para uno). Una licencia rechazada, o la misma licencia
// otra vez, no avisa.
func (manager *Manager) OnLicenseAccepted(notify func()) {
	if notify == nil {
		return
	}
	manager.accepted.mutex.Lock()
	defer manager.accepted.mutex.Unlock()
	manager.accepted.listeners = append(manager.accepted.listeners, notify)
}

// announceAccepted llama a los avisos de OnLicenseAccepted (Accept, con el mutex tomado).
func (manager *Manager) announceAccepted() {
	manager.accepted.mutex.Lock()
	listeners := append([]func(){}, manager.accepted.listeners...)
	manager.accepted.mutex.Unlock()
	for _, notify := range listeners {
		notify()
	}
}
