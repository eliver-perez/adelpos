import { useState } from 'react';
import { Notice, PageTitle } from '../../components/Forms';
import { IconLabel } from '../../components/Icon';
import { useLiveResource } from '../../hooks/useLiveResource';
import { useResource } from '../../hooks/useResource';
import {
  cloudAutoLinkCapability,
  cloudClosedRemotely,
  cloudRefreshInterval,
  cloudTexts,
} from '../../services/cloud';
import type { CloudStatus } from '../../services/cloud';
import { cloudText, licenseCloudCapability } from '../../services/license';
import type { LicenseCloud, LicenseStatus } from '../../services/license';
import { serverHas } from '../../services/serverCapabilities';
import { CloudAutoLink } from './CloudAutoLink';
import { CloudLinkForm } from './CloudLinkForm';
import { CloudStatusPanel } from './CloudStatusPanel';

// Configuración › Reportes en línea (etapa N2, Fase A; §1 de la especificación, guía de integración §1, N2-D1 a N2-D9).
// Solo con «Administrar Reportes en línea» y un servidor que anuncia cloud-link-v1 (navigation/sections.ts); Go vuelve a
// exigir el permiso en cada ruta.
//
// - Sin vincular: el aviso, «Entendido», la dirección y la clave (CloudLinkForm).
// - Vinculada: el estado, los avisos, «Desconectar» y «Soporte técnico» (CloudStatusPanel). Si la nube cerró la
//   vinculación, también el formulario para conectar de nuevo con una clave nueva.
// - El estado se vuelve a leer cada 30 s mientras la pantalla está abierta y con «Actualizar» (N2-D6). Después de
//   vincular, desconectar o empezar de nuevo el envío se muestra enseguida el estado que respondió Go, hasta que llega la
//   consulta siguiente.
// - Etapa N3: con un servidor que anuncia cloud-auto-link-v1, sin vincular va primero la conexión automática
//   (CloudAutoLink), con la clave como alternativa donde Go la ofrece. La relectura de 30 s nunca consulta a la nube
//   por la conexión automática: CloudAutoLink consulta solo al montarse y con «Volver a revisar».

export function CloudPage({
  timezone,
  canManageLicense = false,
}: {
  timezone: string;
  // «Administrar la licencia»: «Buscar actualización» en la conexión automática (N3-D19).
  canManageLicense?: boolean;
}) {
  const live = useLiveResource<CloudStatus>('cloud_status', { interval: cloudRefreshInterval });
  const automatic = serverHas(cloudAutoLinkCapability);
  const showLicense = serverHas(licenseCloudCapability);
  const license = useResource<LicenseStatus>('license_status', { enabled: showLicense });
  const [refreshing, setRefreshing] = useState(false);
  // El estado que respondió una operación, mientras la consulta que le sigue no llega.
  const [answered, setAnswered] = useState<{
    status: CloudStatus;
    base: CloudStatus | null;
  } | null>(null);
  const status = answered && answered.base === live.data ? answered.status : live.data;

  async function refresh() {
    if (refreshing) return;
    setRefreshing(true);
    try {
      await Promise.all([live.reload(), showLicense ? license.reload() : undefined]);
    } finally {
      setRefreshing(false);
    }
  }

  async function changed(next?: CloudStatus) {
    if (next) {
      setAnswered({ status: next, base: live.data });
    }
    await live.reload();
  }

  return (
    <>
      <PageTitle title={cloudTexts.title} description={cloudTexts.description}>
        <div className="button-row">
          <button
            type="button"
            className="secondary-button"
            disabled={refreshing}
            onClick={() => void refresh()}
          >
            <IconLabel icon="refresh">
              {refreshing ? cloudTexts.refreshing : cloudTexts.refresh}
            </IconLabel>
          </button>
        </div>
      </PageTitle>
      {showLicense && license.data?.license && (
        <CloudLicenseLine cloud={license.data.license.cloud} timezone={timezone} />
      )}
      <Notice>{live.error}</Notice>
      {!status && !live.error && <p className="muted text-sm">{cloudTexts.loading}</p>}
      {status && !status.available && (
        <section className="surface panel">
          <p>{cloudTexts.unavailable}</p>
        </section>
      )}
      {status?.available && status.linked && (
        <CloudStatusPanel
          status={status}
          timezone={timezone}
          automatic={automatic}
          onChanged={changed}
        />
      )}
      {status?.available &&
        (!status.linked || cloudClosedRemotely(status)) &&
        (automatic ? (
          <CloudAutoLink
            status={status}
            relink={status.linked}
            timezone={timezone}
            canManageLicense={canManageLicense}
            onChanged={changed}
            onLicenseChanged={() => void license.reload()}
          />
        ) : (
          <CloudLinkForm status={status} relink={status.linked} onLinked={changed} />
        ))}
    </>
  );
}

// CloudLicenseLine es lo que dice la licencia debajo del nombre (§1.1; el texto de la L2, L2-D3). Con «No incluido» se
// puede conectar igual (contrato 5.4) y se explica cuándo empiezan a subir los datos.
function CloudLicenseLine({
  cloud,
  timezone,
}: {
  cloud: LicenseCloud | undefined;
  timezone: string;
}) {
  return (
    <div className="cloud-license-line" data-testid="cloud-license-line">
      <p>
        <span className="muted">{cloudTexts.licenseLabel}</span>{' '}
        <strong>{cloudText(cloud, timezone)}</strong>
      </p>
      {!cloud?.active && <p className="muted text-sm">{cloudTexts.notIncludedExplanation}</p>}
    </div>
  );
}
