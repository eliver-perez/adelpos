package cloudsync

// La dirección de la nube también fuera de la base (guía 1.2; respuesta a la candidata 1, §3.12.6). Sirve para un caso:
// restaurar un respaldo **anterior a la vinculación**. La base restaurada no sabe que estaba vinculada, pero el par (que
// vive en identity/ y no viaja en el respaldo) sigue vinculado en la nube. Con la dirección a la mano, el trabajo de
// envío llama a GET /status: si responde 200, recupera la vinculación sin pedir otra clave y sigue como en cualquier
// restauración (una época nueva y la carga inicial completa).
//
// Es un archivo pequeño junto a la configuración (cloud-link.json, en la carpeta de datos del servicio; .local en
// desarrollo), con permisos 0600: la dirección, el link_id y el server_id del par que se vinculó (con otra identidad no
// sirve). No guarda la clave de conexión, la licencia ni ningún secreto.

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

// LinkFileName es el nombre del archivo, junto a la configuración.
const LinkFileName = "cloud-link.json"

// linkRecord es el contenido del archivo.
type linkRecord struct {
	CloudURL string `json:"cloud_url"`
	LinkID   string `json:"link_id"`
	ServerID string `json:"server_id"`
}

// maxLinkFileSize limita lo que se lee del archivo.
const maxLinkFileSize = 4 << 10

// readLinkFile lee el archivo; falso si no existe. Un archivo dañado se trata como inexistente (y se reescribe al
// vincular o se borra al desconectar).
func readLinkFile(path string) (linkRecord, bool) {
	if path == "" {
		return linkRecord{}, false
	}
	info, err := os.Stat(path)
	if err != nil || info.Size() > maxLinkFileSize {
		return linkRecord{}, false
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return linkRecord{}, false
	}
	var record linkRecord
	if err := json.Unmarshal(raw, &record); err != nil || record.CloudURL == "" || record.ServerID == "" {
		return linkRecord{}, false
	}
	return record, true
}

// writeLinkFile guarda el archivo de forma atómica (un temporal en la misma carpeta y rename), con permisos 0600.
func writeLinkFile(path string, record linkRecord) error {
	if path == "" {
		return nil
	}
	raw, err := json.MarshalIndent(record, "", "  ")
	if err != nil {
		return err
	}
	temporary, err := os.CreateTemp(filepath.Dir(path), ".cloud-link-*.tmp")
	if err != nil {
		return err
	}
	name := temporary.Name()
	cleanup := func() {
		_ = os.Remove(name)
	}
	if err := temporary.Chmod(0600); err != nil {
		temporary.Close()
		cleanup()
		return err
	}
	if _, err := temporary.Write(append(raw, '\n')); err != nil {
		temporary.Close()
		cleanup()
		return err
	}
	if err := temporary.Sync(); err != nil {
		temporary.Close()
		cleanup()
		return err
	}
	if err := temporary.Close(); err != nil {
		cleanup()
		return err
	}
	if err := os.Rename(name, path); err != nil {
		cleanup()
		return err
	}
	return nil
}

// removeLinkFile borra el archivo (desconectar, o la nube dice que el par ya no está vinculado).
func removeLinkFile(path string) error {
	if path == "" {
		return nil
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}
