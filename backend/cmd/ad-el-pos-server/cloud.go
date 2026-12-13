package main

import (
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"local/ad-el-pos/server/internal/cloudsync"
	"local/ad-el-pos/server/internal/cloudsync/client"
	"local/ad-el-pos/server/internal/cloudsync/engine"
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
//   - En test_mode solo habla con loopback (client.Options.TestMode): ninguna prueba llega a cloud.sicrat.com. Etapa N2
//     (N2-D4): solo con test_mode, ADEL_CLOUD_ALLOW_REMOTE=1 (cloudRemoteAllowed) quita esa guarda para la prueba a mano
//     contra la nube de pruebas real desde una instancia de desarrollo, como ADEL_LICENSE_ALLOW_REMOTE (L1-D18), y lo
//     dice la bitácora (cloud_remote_allowed_in_test_mode). Sin test_mode la variable no hace nada.
//   - El motor real (internal/cloudsync/engine, Fase C) sobre el mismo pool, con los registros propios de la Fase D
//     (Records nil), por la interfaz engineapi.Engine (cloudsync.NewEngine). El motor no toma candados consultivos y usa
//     una conexión a la vez: con la del candado del ciclo, dos bastan.
//   - Etapa N1, Fase F: solo con test_mode, ADEL_TEST_CLOUD_INTERVAL (cloudTestInterval) acorta la espera entre ciclos
//     sin nada pendiente, para las pruebas contra la nube local (scripts/nube-local-e2e.py). No cambia la espera
//     creciente ni ninguna otra regla del envío.
//   - Etapa N3 (N3-D14), para las pruebas de la conexión automática contra la nube local, y solo con test_mode:
//     ADEL_TEST_CLOUD_ADDRESS (cloudTestAddress), una dirección **de loopback** que reemplaza a la de la compilación como
//     dirección por omisión (la de la consulta de fondo, default_address y una vinculación sin dirección): sin ella, en
//     test_mode la consulta de fondo nunca consulta (cloud.sicrat.com no es de loopback); y ADEL_TEST_CLOUD_AUTO_REUSE
//     (cloudTestAutoReuse), de 1 s a 2 min, lo que se reutiliza la consulta (2 min). Sin test_mode no hacen nada.

// newCloudSync prepara el envío con el pool propio, el motor real, el gestor de la licencia y el archivo de la
// vinculación.
func newCloudSync(logger *slog.Logger, cloudPool *pgxpool.Pool, manager *licensing.Manager, identityDir string, testMode bool) *cloudsync.Service {
	version := product.Read().Version
	options := cloudsync.Options{
		Pool:       cloudPool,
		Engine:     cloudsync.NewEngine(cloudPool, engine.Options{AppVersion: version, Logger: logger}),
		License:    manager,
		LinkFile:   filepath.Join(filepath.Dir(identityDir), cloudsync.LinkFileName),
		AppVersion: version,
		TestMode:   testMode,
		Logger:     logger,
	}
	if testMode {
		if interval, ok := cloudTestInterval(logger, os.Getenv("ADEL_TEST_CLOUD_INTERVAL")); ok {
			options.Interval = interval
		}
	}
	if address, ok := cloudTestAddress(logger, testMode, os.Getenv("ADEL_TEST_CLOUD_ADDRESS")); ok {
		options.AutoCheckAddress = address
	}
	if reuse, ok := cloudTestAutoReuse(logger, testMode, os.Getenv("ADEL_TEST_CLOUD_AUTO_REUSE")); ok {
		options.AutoCheckReuse = reuse
	}
	options.AllowRemote = cloudRemoteAllowed(logger, testMode, os.Getenv("ADEL_CLOUD_ALLOW_REMOTE"))
	return cloudsync.New(options)
}

// cloudRemoteAllowed lee ADEL_CLOUD_ALLOW_REMOTE: solo con test_mode y el valor exacto «1» el cliente de la nube puede
// hablar con una dirección que no es de loopback, y lo dice la bitácora. Sin test_mode no hace nada (la guarda de
// loopback solo existe en test_mode) y no se registra nada.
func cloudRemoteAllowed(logger *slog.Logger, testMode bool, value string) bool {
	if !testMode || value != "1" {
		return false
	}
	logger.Warn("cloud_remote_allowed_in_test_mode")
	return true
}

// cloudTestInterval lee ADEL_TEST_CLOUD_INTERVAL (una duración de Go, de 1 s a 5 min, como «5s»). Vacía, no cambia nada;
// inválida, se ignora y lo dice la bitácora.
func cloudTestInterval(logger *slog.Logger, text string) (time.Duration, bool) {
	if text == "" {
		return 0, false
	}
	interval, err := time.ParseDuration(text)
	if err != nil || interval < time.Second || interval > cloudsync.DefaultInterval {
		logger.Error("cloud_test_interval_ignored", "value", text)
		return 0, false
	}
	logger.Warn("cloud_test_interval_enabled", "interval", interval.String())
	return interval, true
}

// cloudTestAddress lee ADEL_TEST_CLOUD_ADDRESS (etapa N3, N3-D14): solo con test_mode y solo una dirección de loopback
// (client.LoopbackAddress, como «http://127.0.0.1:8720»), y entonces lo dice la bitácora. Sin test_mode no hace nada ni
// se registra nada; con otra dirección se ignora y lo dice la bitácora.
func cloudTestAddress(logger *slog.Logger, testMode bool, value string) (string, bool) {
	if !testMode || value == "" {
		return "", false
	}
	if !client.LoopbackAddress(value) {
		logger.Error("cloud_test_address_ignored")
		return "", false
	}
	logger.Warn("cloud_test_address_enabled", "address", strings.TrimSpace(value))
	return strings.TrimSpace(value), true
}

// cloudTestAutoReuse lee ADEL_TEST_CLOUD_AUTO_REUSE (etapa N3, N3-D14; una duración de Go, de 1 s a 2 min, como «5s»):
// solo con test_mode. Vacía, no cambia nada; inválida, se ignora y lo dice la bitácora.
func cloudTestAutoReuse(logger *slog.Logger, testMode bool, text string) (time.Duration, bool) {
	if !testMode || text == "" {
		return 0, false
	}
	reuse, err := time.ParseDuration(text)
	if err != nil || reuse < time.Second || reuse > cloudsync.AutoCheckReuse {
		logger.Error("cloud_test_auto_reuse_ignored", "value", text)
		return 0, false
	}
	logger.Warn("cloud_test_auto_reuse_enabled", "reuse", reuse.String())
	return reuse, true
}
