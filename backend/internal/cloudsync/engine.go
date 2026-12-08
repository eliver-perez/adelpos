package cloudsync

// La interfaz del motor (internal/cloudsync/engineapi): el trabajo de envío y las rutas la usan por ella, para no depender
// del paquete del motor (Fase C) y probarse con un motor simulado (internal/cloudsync/cloudsynctest).

import "local/ad-el-pos/server/internal/cloudsync/engineapi"

// Engine es el motor (engineapi.Engine).
type Engine = engineapi.Engine

// EngineState es el estado del motor (engineapi.State).
type EngineState = engineapi.State

// LinkInfo es la vinculación que devolvió la nube (engineapi.LinkInfo).
type LinkInfo = engineapi.LinkInfo

// Batch es un lote de la cola (engineapi.Batch).
type Batch = engineapi.Batch
