package main

import (
	"log/slog"
	"path/filepath"

	"github.com/jackc/pgx/v5/pgxpool"
	"local/ad-el-pos/server/internal/cloudsync"
	"local/ad-el-pos/server/internal/licensing"
	"local/ad-el-pos/server/internal/product"
)

// Etapa N1, Fase E: el envío a ADEL POS Cloud del servidor principal (internal/cloudsync), en serve y en el host de
// macOS y de Windows (los tres pasan por serveHTTP). Solo el servidor principal envía: las terminales no tienen base ni
// llave.
//
//   - Su propio pool de dos conexiones (cloudsync.OpenPool), como el gestor de la licencia (L2-D18): el envío nunca le
//     quita una conexión a una venta.
//   - La dirección de la vinculación también fuera de la base, junto a la configuración (cloud-link.json en la carpeta de
//     datos del servicio; .local en desarrollo), para recuperarla después de restaurar un respaldo anterior a ella.
//   - En test_mode solo habla con loopback (client.Options.TestMode): ninguna prueba llega a cloud.sicrat.com.
//
// El motor (internal/cloudsync/engine, Fase C) todavía no está conectado: sin él, el trabajo termina enseguida y las rutas
// cloud/* responden CLOUD_NOT_AVAILABLE. Al fusionar las fases C y D, aquí va Engine con el motor real sobre cloudPool
// (por la interfaz engineapi.Engine).

// newCloudSync prepara el envío con el pool propio, el gestor de la licencia y el archivo de la vinculación.
func newCloudSync(logger *slog.Logger, cloudPool *pgxpool.Pool, manager *licensing.Manager, identityDir string, testMode bool) *cloudsync.Service {
	return cloudsync.New(cloudsync.Options{
		Pool:       cloudPool,
		Engine:     nil,
		License:    manager,
		LinkFile:   filepath.Join(filepath.Dir(identityDir), cloudsync.LinkFileName),
		AppVersion: product.Read().Version,
		TestMode:   testMode,
		Logger:     logger,
	})
}
