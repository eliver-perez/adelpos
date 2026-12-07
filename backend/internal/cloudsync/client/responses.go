package client

// Las respuestas 200 de la nube (contrato, secciones 4, 5.6, 6.4, 8.7, 13, 14 y 15). Los campos que el punto de venta
// no conoce se ignoran (sección 2.1): así una versión 1.x posterior puede agregar campos sin romper nada.

import "local/ad-el-pos/server/internal/cloudsync/contract"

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

// LinkResponse es la respuesta de POST /links (sección 5.6).
type LinkResponse struct {
	Link       Link           `json:"link"`
	Cloud      Cloud          `json:"cloud"`
	Data       Data           `json:"data"`
	Clock      contract.Clock `json:"clock"`
	ServerTime string         `json:"server_time"`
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
