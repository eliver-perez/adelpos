package client

// Las respuestas 200 de la nube (contrato, secciones 4, 5.6, 5 bis.6, 6.4, 8.7, 13, 14 y 15). Los campos que el punto
// de venta no conoce se ignoran (sección 2.1): así una versión 1.x posterior puede agregar campos sin romper nada.

import (
	"encoding/json"

	"local/ad-el-pos/server/internal/cloudsync/contract"
)

// Health es la respuesta de GET /api/health: si la nube está viva y de qué entorno es (sección 6.4).
type Health struct {
	Status      string `json:"status"`
	Environment string `json:"environment"`
}

// challenge es la respuesta de POST /challenges (sección 4).
type challenge struct {
	ChallengeID string `json:"challenge_id"`
	Nonce       string `json:"nonce"`
	ExpiresAt   string `json:"expires_at"`
	ServerTime  string `json:"server_time"`
}

// Link es la vinculación (sección 5.6).
type Link struct {
	LinkID      string `json:"link_id"`
	BranchName  string `json:"branch_name"`
	AccountName string `json:"account_name"`
	LinkedAt    string `json:"linked_at"`
}

// Cloud es el objeto «cloud»: si la función está activa para la sucursal (sección 15.3). Un «reason» desconocido se
// trata según «active» (sección 17.1).
type Cloud struct {
	Active          bool    `json:"active"`
	Reason          string  `json:"reason"`
	LicenseID       string  `json:"license_id"`
	LicenseRevision *int64  `json:"license_revision"`
	Until           *string `json:"until"`
	GraceEndsAt     *string `json:"grace_ends_at"`
	EvaluatedAt     string  `json:"evaluated_at"`
}

// Stream es el estado de un flujo en la época vigente (sección 13). Complete, SentRecords y TotalRecords solo vienen en
// «history».
type Stream struct {
	LastSequence int64   `json:"last_sequence"`
	LastBatchAt  *string `json:"last_batch_at"`
	Complete     bool    `json:"complete"`
	SentRecords  int64   `json:"sent_records"`
	TotalRecords int64   `json:"total_records"`
}

// Data es el objeto «data»: lo que la nube ha recibido de la vinculación (sección 13).
type Data struct {
	Epoch   *string `json:"epoch"`
	Streams struct {
		Live    Stream `json:"live"`
		History Stream `json:"history"`
	} `json:"streams"`
	LegacyBatchesComplete []string `json:"legacy_batches_complete"`
	QuarantinedRecords    int64    `json:"quarantined_records"`
	MissingAfterRestore   int64    `json:"missing_after_restore"`
}

// Resultados de la consulta de la conexión automática (sección 5 bis.6).
const (
	AutoLinkReady         = "ready"
	AutoLinkAlreadyLinked = "already_linked"
	AutoLinkRejected      = "rejected"
)

// Estados de una solicitud de reemplazo en la consulta (sección 5 bis.6, «replacement.status»).
const (
	ReplacementPending  = "pending"
	ReplacementRejected = "rejected"
	ReplacementExpired  = "expired"
)

// AutoLinkTarget es el objeto «link» de la consulta: la sucursal a la que quedaría (o ya está) vinculada la instalación
// (sección 5 bis.6). Viene con «ready», con «already_linked» y con «rejected» por «replacement_pending_approval»; en ese
// último caso ReplacesInstallation es true. Con «ready», es true solo con un reemplazo aprobado para este par.
type AutoLinkTarget struct {
	// BranchID es el identificador de la sucursal (versión 1.1.1, sección 5 bis.6; etapa N3.1): el destino se confirma
	// por él y no por el nombre, y se manda como expected_branch_id al vincular. Una nube 1.1.0 no lo trae (vacío).
	BranchID             string `json:"branch_id"`
	AccountName          string `json:"account_name"`
	BranchName           string `json:"branch_name"`
	ReplacesInstallation bool   `json:"replaces_installation"`
}

// AutoLinkReplacement es el objeto «replacement» de la consulta con «replacement_pending_approval»: la última solicitud
// de reemplazo de este par en esa sucursal (sección 5 bis.6; desde la versión 1.1.0). La que ya sirvió para vincular
// no cuenta: entonces la nube manda null.
type AutoLinkReplacement struct {
	// Status es ReplacementPending, ReplacementRejected o ReplacementExpired.
	Status string `json:"status"`
	// RequestedAt es cuándo la pidió (la vinculación que guardó la solicitud).
	RequestedAt string `json:"requested_at"`
	// DecidedAt es cuándo la aprobó o la rechazó el propietario; null con «pending».
	DecidedAt *string `json:"decided_at"`
}

// AutoLinkError es el objeto «error» de la consulta con «rejected»: el mismo que respondería la vinculación (sección
// 7.1), salvo el «message» de «replacement_pending_approval», que en la consulta es otro (sección 5 bis.6).
type AutoLinkError struct {
	Code      string                     `json:"code"`
	Message   string                     `json:"message"`
	Retryable bool                       `json:"retryable"`
	Details   map[string]json.RawMessage `json:"details"`
}

// DetailString es details.<name> como texto (falso si no viene o no es texto).
func (autoError *AutoLinkError) DetailString(name string) (string, bool) {
	raw, found := autoError.Details[name]
	if !found {
		return "", false
	}
	var value string
	if err := json.Unmarshal(raw, &value); err != nil {
		return "", false
	}
	return value, true
}

// AutoLinkCheckResponse es la respuesta 200 de POST /links/auto/check (sección 5 bis.6): qué pasaría al vincular. La
// consulta no escribe nada en la nube; solo consume su desafío.
type AutoLinkCheckResponse struct {
	// Result es AutoLinkReady, AutoLinkAlreadyLinked o AutoLinkRejected.
	Result string `json:"result"`
	// Link es la sucursal (ver AutoLinkTarget), o nil.
	Link *AutoLinkTarget `json:"link"`
	// Error es el rechazo con AutoLinkRejected, o nil.
	Error *AutoLinkError `json:"error"`
	// Cloud es el estado de la función cloud con la licencia presentada, o nil si la licencia no es válida para el par.
	Cloud *Cloud `json:"cloud"`
	// Replacement solo viene con «replacement_pending_approval» (nil también si nunca la pidió).
	Replacement *AutoLinkReplacement `json:"replacement"`
	// ServerTime es la hora de la nube.
	ServerTime string `json:"server_time"`
}

// valid dice si la respuesta tiene lo que el contrato garantiza y lo que el punto de venta necesita para decidir: un
// «result» conocido; con «ready» y «already_linked», «link» con sus dos nombres; con «rejected», «error.code»; y con
// «replacement_pending_approval», también «link» con sus dos nombres (el destino que se muestra antes de pedir el
// cambio). Si «link» trae branch_id (versión 1.1.1), debe ser un UUID en minúsculas: es lo que se manda como
// expected_branch_id, y uno mal formado nunca se manda. Sin él (una nube 1.1.0) se tolera, como lo demás (sección 17.1).
func (response *AutoLinkCheckResponse) valid() bool {
	hasTarget := response.Link != nil && response.Link.AccountName != "" && response.Link.BranchName != "" &&
		(response.Link.BranchID == "" || contract.IsUUID(response.Link.BranchID))
	switch response.Result {
	case AutoLinkReady, AutoLinkAlreadyLinked:
		return hasTarget
	case AutoLinkRejected:
		if response.Error == nil || response.Error.Code == "" {
			return false
		}
		return response.Error.Code != CodeReplacementPendingApproval || hasTarget
	}
	return false
}

// LinkResponse es la respuesta de POST /links (sección 5.6). La de POST /links/auto es AutoLinkResponse: la misma, con
// branch_id en «link» desde la versión 1.1.1.
type LinkResponse struct {
	Link       Link           `json:"link"`
	Cloud      Cloud          `json:"cloud"`
	Data       Data           `json:"data"`
	Clock      contract.Clock `json:"clock"`
	ServerTime string         `json:"server_time"`
}

// AutoLinkInfo es el objeto «link» de la respuesta 200 de POST /links/auto (sección 5 bis.7): el de Link y, desde la
// versión 1.1.1, el identificador de la sucursal a la que quedó vinculada (vacío con una nube 1.1.0).
type AutoLinkInfo struct {
	Link
	BranchID string `json:"branch_id"`
}

// AutoLinkResponse es la respuesta 200 de POST /links/auto: la de POST /links con branch_id en «link» (versión 1.1.1;
// etapa N3.1).
type AutoLinkResponse struct {
	Link       AutoLinkInfo   `json:"link"`
	Cloud      Cloud          `json:"cloud"`
	Data       Data           `json:"data"`
	Clock      contract.Clock `json:"clock"`
	ServerTime string         `json:"server_time"`
}

// LinkResponse la devuelve en la forma de la de POST /links, sin branch_id: después de vincular se hace lo mismo con la
// clave o sin ella (sección 5.7).
func (response *AutoLinkResponse) LinkResponse() *LinkResponse {
	return &LinkResponse{Link: response.Link.Link, Cloud: response.Cloud, Data: response.Data, Clock: response.Clock,
		ServerTime: response.ServerTime}
}

// StatusResponse es la respuesta de GET /status (sección 13).
type StatusResponse struct {
	Link          Link           `json:"link"`
	Cloud         Cloud          `json:"cloud"`
	Data          Data           `json:"data"`
	LastContactAt *string        `json:"last_contact_at"`
	Clock         contract.Clock `json:"clock"`
	ServerTime    string         `json:"server_time"`
}

// LicenseResponse es la respuesta de PUT /license (sección 15.2).
type LicenseResponse struct {
	License struct {
		LicenseID       string `json:"license_id"`
		LicenseRevision int64  `json:"license_revision"`
		Changed         bool   `json:"changed"`
	} `json:"license"`
	Cloud      Cloud          `json:"cloud"`
	Clock      contract.Clock `json:"clock"`
	ServerTime string         `json:"server_time"`
}

// Checkpoint es el resultado de un corte de control del lote (sección 12.4): match, mismatch o not_compared.
type Checkpoint struct {
	ID     string `json:"id"`
	Result string `json:"result"`
}

// BatchResponse es la respuesta de POST /batches (sección 8.7).
type BatchResponse struct {
	Stream           string `json:"stream"`
	AcceptedSequence int64  `json:"accepted_sequence"`
	Duplicate        bool   `json:"duplicate"`
	Records          struct {
		Applied                int64 `json:"applied"`
		Unchanged              int64 `json:"unchanged"`
		Quarantined            int64 `json:"quarantined"`
		ExcludedColumnsDropped int64 `json:"excluded_columns_dropped"`
	} `json:"records"`
	Checkpoints []Checkpoint   `json:"checkpoints"`
	Cloud       Cloud          `json:"cloud"`
	Data        Data           `json:"data"`
	Clock       contract.Clock `json:"clock"`
	ServerTime  string         `json:"server_time"`
}

// UnlinkResponse es la respuesta de POST /unlink (sección 6.4).
type UnlinkResponse struct {
	Unlinked   bool   `json:"unlinked"`
	UnlinkedAt string `json:"unlinked_at"`
	ServerTime string `json:"server_time"`
}
