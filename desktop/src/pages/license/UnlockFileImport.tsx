import { useState } from 'react';
import { IconLabel } from '../../components/Icon';
import {
  licenseUnlockCapability,
  unlockFileAppliedStillBlockedText,
  unlockFileAppliedText,
  unlockFileButtonLabel,
} from '../../services/license';
import { importUnlockFile } from '../../services/licenseOperations';
import { errorMessage, notifySuccess } from '../../services/notify';
import { serverHas } from '../../services/serverCapabilities';

// «Importar archivo de desbloqueo» (etapa L2, Fase B; contrato de licencias §9.3): en la pantalla «Sistema detenido por
// la fecha y hora de la computadora» y en Configuración › Licencia, solo en la computadora principal. Rust elige y lee el
// archivo .unlock con el diálogo nativo y lo envía a Go (license_import_unlock_file): React nunca ve la ruta ni el
// contenido. Go lo verifica, lo aplica y dice si el sistema sigue detenido; si lo rechaza, el motivo queda a la vista con
// el texto de services/license.ts (por el código LICENSE_UNLOCK_INVALID y su motivo). Sin la capacidad license-unlock-v1
// (un servidor anterior) no se muestra.
export function UnlockFileImport({
  description,
  onChanged,
}: {
  description: string;
  onChanged: () => Promise<void>;
}) {
  const [busy, setBusy] = useState(false);
  const [problem, setProblem] = useState('');
  if (!serverHas(licenseUnlockCapability)) return null;

  async function importFile() {
    if (busy) return;
    setBusy(true);
    setProblem('');
    try {
      const imported = await importUnlockFile();
      if (imported.result === 'unlocked') {
        notifySuccess(
          imported.unlock.clock.blocked ? unlockFileAppliedStillBlockedText : unlockFileAppliedText,
        );
        await onChanged();
      }
    } catch (error) {
      // El rechazo queda junto al botón (no solo en un aviso que se cierra): dice qué hacer con el archivo.
      setProblem(errorMessage(error, 'No se pudo importar el archivo de desbloqueo.'));
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="unlock-file form-stack" role="group" aria-label="Archivo de desbloqueo">
      <p>{description}</p>
      <div className="button-row">
        <button
          type="button"
          className="secondary-button"
          disabled={busy}
          onClick={() => void importFile()}
        >
          <IconLabel icon="unlock">{busy ? 'Importando…' : unlockFileButtonLabel}</IconLabel>
        </button>
      </div>
      {problem && (
        <p className="clock-mismatch" role="alert">
          {problem}
        </p>
      )}
    </div>
  );
}
