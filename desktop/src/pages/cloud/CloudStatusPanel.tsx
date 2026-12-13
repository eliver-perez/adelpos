import { useState } from 'react';
import { Accordion } from '../../components/Accordion';
import { useConfirmDialog } from '../../components/ConfirmDialog';
import { IconLabel } from '../../components/Icon';
import { APIError } from '../../services/api';
import {
  cloudClosedRemotely,
  cloudFunctionText,
  cloudLinkName,
  cloudNotices,
  cloudSummary,
  cloudTexts,
  historyText,
  lastSyncText,
  pendingCount,
  pendingText,
  startCloudOver,
  unlinkCloud,
  unlinkedText,
  unlinkForceCodes,
} from '../../services/cloud';
import type { CloudNotice, CloudStatus } from '../../services/cloud';
import { notifyError, notifySuccess } from '../../services/notify';

// La sucursal vinculada (§1.3 de la especificación; guía de integración 1.3): «Conectado a Cuenta — Sucursal», la
// función en la nube por su motivo, la última sincronización, el avance del historial, los pendientes como envíos, el
// texto de «sin conexión», los avisos (N2-D8), «Desconectar» con su confirmación (y, si la nube no responde, solo en
// esta computadora: N2-D9) y «Empezar de nuevo el envío» escondido en «Soporte técnico». Go calcula todo; aquí solo se
// eligen los textos (services/cloud.ts).

export function CloudStatusPanel({
  status,
  timezone,
  automatic = false,
  onChanged,
}: {
  status: CloudStatus;
  timezone: string;
  // Etapa N3: con la conexión automática, para volver a conectar no siempre hace falta una clave (guía 1 bis.6).
  automatic?: boolean;
  // Vuelve a leer el estado; con el estado que respondió la operación, lo muestra mientras tanto.
  onChanged: (status?: CloudStatus) => Promise<void>;
}) {
  const [busy, setBusy] = useState(false);
  const { confirm, dialog } = useConfirmDialog();
  const summary = cloudSummary(status);
  const notices = cloudNotices(status, timezone);
  const closed = cloudClosedRemotely(status);
  const pending = pendingCount(status);
  const history = status.history;

  async function unlink() {
    if (busy) return;
    const confirmed = await confirm({
      title: cloudTexts.unlinkTitle,
      message: (
        <p>{automatic ? cloudTexts.unlinkConfirmAutomatic : cloudTexts.unlinkConfirm}</p>
      ),
      confirmLabel: cloudTexts.unlink,
      cancelLabel: cloudTexts.keepLinked,
      tone: 'danger',
    });
    if (!confirmed) return;
    setBusy(true);
    let unanswered: APIError | null = null;
    try {
      const result = await unlinkCloud();
      notifySuccess(unlinkedText(result));
      await onChanged(result.status);
    } catch (error) {
      if (error instanceof APIError && unlinkForceCodes.includes(error.code)) {
        unanswered = error;
      } else {
        notifyError(error, cloudTexts.unlinkFailed);
        await onChanged();
      }
    } finally {
      setBusy(false);
    }
    if (unanswered) {
      await unlinkHere(unanswered);
    }
  }

  // N2-D9: la nube no respondió; se puede desconectar solo en esta computadora, con una segunda confirmación.
  async function unlinkHere(problem: APIError) {
    const confirmed = await confirm({
      title: cloudTexts.forceTitle,
      message: (
        <>
          <p>{problem.message}</p>
          <p>
            {automatic ? cloudTexts.forceExplanationAutomatic : cloudTexts.forceExplanation}
          </p>
        </>
      ),
      confirmLabel: cloudTexts.forceConfirm,
      cancelLabel: cloudTexts.keepLinked,
      tone: 'danger',
    });
    if (!confirmed) return;
    setBusy(true);
    try {
      const result = await unlinkCloud(true);
      notifySuccess(unlinkedText(result));
      await onChanged(result.status);
    } catch (error) {
      notifyError(error, cloudTexts.unlinkFailed);
    } finally {
      setBusy(false);
    }
  }

  async function startOver() {
    if (busy) return;
    const confirmed = await confirm({
      title: cloudTexts.restart,
      message: <p>{cloudTexts.restartConfirm}</p>,
      confirmLabel: cloudTexts.restart,
      cancelLabel: cloudTexts.restartCancel,
      tone: 'danger',
    });
    if (!confirmed) return;
    setBusy(true);
    try {
      const result = await startCloudOver();
      notifySuccess(cloudTexts.restarted);
      await onChanged(result.status);
    } catch (error) {
      notifyError(error, cloudTexts.restartFailed);
    } finally {
      setBusy(false);
    }
  }

  return (
    <>
      <section className="surface panel form-stack" aria-labelledby="cloud-status-title">
        <h2 id="cloud-status-title">{cloudTexts.statusTitle}</h2>
        <p className="cloud-connected" data-testid="cloud-connected">
          {closed ? cloudTexts.wasConnectedTo : cloudTexts.connectedTo}{' '}
          <strong>{cloudLinkName(status)}</strong>
        </p>
        <p
          className={`cloud-summary cloud-summary-${summary.tone}`}
          data-testid="cloud-summary"
          role="status"
        >
          {summary.text}
        </p>
        <dl className="license-facts">
          <div>
            <dt>{cloudTexts.functionLabel}</dt>
            <dd data-testid="cloud-function">{cloudFunctionText(status.cloud, timezone)}</dd>
          </div>
          <div>
            <dt>{cloudTexts.lastSyncLabel}</dt>
            <dd data-testid="cloud-last-sync">{lastSyncText(status, timezone)}</dd>
          </div>
          <div>
            <dt>{cloudTexts.historyLabel}</dt>
            <dd data-testid="cloud-history">{historyText(history)}</dd>
          </div>
          {pending > 0 && (
            <div>
              <dt>{cloudTexts.pendingLabel}</dt>
              <dd data-testid="cloud-pending">{pendingText(pending)}</dd>
            </div>
          )}
        </dl>
        {history.started && !history.complete && (
          <div
            className="cloud-progress"
            role="progressbar"
            aria-label={cloudTexts.historyProgressLabel}
            aria-valuemin={0}
            aria-valuemax={100}
            aria-valuenow={history.percent}
          >
            <span style={{ width: `${Math.min(100, Math.max(0, history.percent))}%` }} />
          </div>
        )}
        {status.cloud && !status.cloud.active && (
          <p className="muted text-sm">{cloudTexts.functionInactiveExplanation}</p>
        )}
        <div className="button-row">
          <button
            type="button"
            className="danger-button"
            disabled={busy}
            onClick={() => void unlink()}
          >
            {cloudTexts.unlink}
          </button>
        </div>
      </section>
      {notices.length > 0 && <CloudNotices notices={notices} />}
      <Accordion
        title={cloudTexts.supportTitle}
        summary={cloudTexts.supportSummary}
        className="cloud-support"
      >
        <div className="form-stack">
          <p className="muted text-sm">{cloudTexts.supportIntro}</p>
          {status.cloud_url && (
            <dl className="license-facts">
              <div>
                <dt>{cloudTexts.addressInUse}</dt>
                <dd className="font-mono">{status.cloud_url}</dd>
              </div>
            </dl>
          )}
          <p className="text-sm">{cloudTexts.restartExplanation}</p>
          <div className="button-row">
            <button
              type="button"
              className="danger-button"
              disabled={busy}
              onClick={() => void startOver()}
            >
              <IconLabel icon="refresh">{cloudTexts.restart}</IconLabel>
            </button>
          </div>
        </div>
      </Accordion>
      {dialog}
    </>
  );
}

function CloudNotices({ notices }: { notices: CloudNotice[] }) {
  return (
    <section className="surface panel form-stack" aria-labelledby="cloud-notices-title">
      <h2 id="cloud-notices-title">{cloudTexts.noticesTitle}</h2>
      <ul className="cloud-notices">
        {notices.map((notice) => (
          <li
            key={notice.kind}
            className={`cloud-notice cloud-notice-${notice.tone}`}
            data-kind={notice.kind}
          >
            <strong>{notice.title}</strong>
            {notice.description && <p>{notice.description}</p>}
            {notice.support && <p className="cloud-notice-support">{cloudTexts.tellSupport}</p>}
          </li>
        ))}
      </ul>
    </section>
  );
}
