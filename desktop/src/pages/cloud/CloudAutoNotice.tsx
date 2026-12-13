import { useState } from 'react';
import { IconLabel } from '../../components/Icon';
import { useLiveResource } from '../../hooks/useLiveResource';
import {
  cloudAutoTexts,
  cloudHomeNoticeClosed,
  cloudHomeNoticeInterval,
  cloudHomeNoticeKey,
  rememberCloudHomeNoticeClosed,
} from '../../services/cloud';
import type { CloudAutoStatus } from '../../services/cloud';

// El aviso de la pantalla principal (etapa N3; §3.3 de la especificación, N3-D9): «Tu sucursal ya puede conectarse a
// Reportes en línea». Go decide si hay aviso (`notice` de GET cloud/auto-check: la consulta de fondo dijo `ready` para la
// licencia vigente y la instalación sigue sin vincular); la lectura es local y nunca llama a la nube. Abre la pantalla
// (no vincula) y se puede cerrar: no vuelve hasta la siguiente revisión de la licencia, en esta computadora y para este
// usuario (localStorage; sin almacén, vuelve a aparecer).
//
// Quien lo monta decide que el usuario puede abrir Reportes en línea («Administrar Reportes en línea» y la capacidad
// cloud-link-v1) y que el servidor anuncia cloud-auto-link-v1; Go vuelve a exigir el permiso.

export function CloudAutoNotice({ userID, onOpen }: { userID: string; onOpen: () => void }) {
  const auto = useLiveResource<CloudAutoStatus>('cloud_auto_status', {
    interval: cloudHomeNoticeInterval,
  });
  const [closed, setClosed] = useState<string[]>([]);
  const notice = auto.data?.notice;
  if (!notice || auto.data?.linked) {
    return null;
  }
  const key = cloudHomeNoticeKey(userID, notice);
  if (closed.includes(key) || cloudHomeNoticeClosed(key)) {
    return null;
  }
  function close() {
    rememberCloudHomeNoticeClosed(key);
    setClosed((current) => [...current, key]);
  }
  return (
    <div className="license-notices">
      <div
        className="license-notice license-notice-info"
        role="status"
        aria-label={cloudAutoTexts.homeNoticeLabel}
      >
        <div>
          <strong>{cloudAutoTexts.homeNoticeTitle}</strong>
          <p>{cloudAutoTexts.homeNoticeDescription}</p>
        </div>
        <div className="button-row">
          <button type="button" className="secondary-button" onClick={onOpen}>
            <IconLabel icon="cloud">{cloudAutoTexts.homeNoticeOpen}</IconLabel>
          </button>
          <button type="button" className="secondary-button" onClick={close}>
            {cloudAutoTexts.homeNoticeClose}
          </button>
        </div>
      </div>
    </div>
  );
}
