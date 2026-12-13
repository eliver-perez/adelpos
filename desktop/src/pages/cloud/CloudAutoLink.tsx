import { useEffect, useId, useRef, useState } from 'react';
import { useConfirmDialog } from '../../components/ConfirmDialog';
import { Notice } from '../../components/Forms';
import { IconLabel } from '../../components/Icon';
import { APIError } from '../../services/api';
import {
  autoLinkCloud,
  checkCloudAuto,
  cloudAutoAcceptLine,
  cloudAutoTexts,
  cloudAutoView,
  cloudBusyUntilText,
  cloudLinkedText,
  cloudLinkName,
  cloudNoticeTargetParts,
  cloudNoticeText,
  cloudRecheckAtText,
  cloudTargetName,
  cloudTexts,
  cloudUnlinkElsewhereConfirm,
  readCloudAutoStatus,
  unlinkCloudElsewhere,
} from '../../services/cloud';
import type { CloudAutoCheck, CloudAutoStatus, CloudStatus } from '../../services/cloud';
import { refreshLicense } from '../../services/licenseOperations';
import { notifyError, notifyInfo, notifySuccess, notifyWarning } from '../../services/notify';
import { CloudLinkForm } from './CloudLinkForm';

// La conexión automática (etapa N3; §3.2 de la especificación, guía 1 bis y la forma de la Fase 0, §4). Sin vincular
// (o con la vinculación cerrada por la nube) y con un servidor que anuncia cloud-auto-link-v1:
//
// - al abrir, lo guardado (GET cloud/auto-check) y, si hay dirección y la instalación sigue sin vincular, **una**
//   consulta (POST cloud/auto-check). Otra solo con «Volver a revisar» o si Go responde CLOUD_AUTO_TARGET_CHANGED;
//   nunca en la relectura de 30 s de la pantalla (este componente no se vuelve a montar con ella: N3-D20);
// - cada estado con su texto, el destino, el aviso versión 2 con destino y su botón, que es la aceptación (N3-D23);
// - «Volver a revisar» apagado mientras Go reutiliza la respuesta (`recheck_wait_seconds`) o dure un `Retry-After`;
// - «Pedir el cambio» apagado después del 409 hasta la siguiente consulta (N3-D18);
// - «Buscar actualización» de la licencia solo con «Administrar la licencia» (N3-D19);
// - con installation_linked_elsewhere, «Desconectar» la otra vinculación en la nube (N3-D13);
// - la clave como alternativa donde Go la ofrece (`link_code`), con el aviso sin destino (CloudLinkForm).
// - etapa N3.1: el botón manda el `branch_id` de la consulta que se muestra; con CLOUD_AUTO_TARGET_CHANGED por
//   `branch_mismatch` (la sucursal de la licencia cambió), vuelve a consultar, muestra el destino nuevo con su aviso y
//   una línea que lo dice; nunca vuelve a conectar sola: la persona presiona el botón otra vez.

// Lo que pasó después de la consulta que se muestra: ya no es lo último de la nube y «Volver a revisar» consulta
// enseguida (Go olvida lo guardado después de una respuesta de la nube, de desconectar o de aceptar otra licencia).
type AfterAction = 'requested' | 'rejected' | 'refreshed' | 'unlinked';

const afterTexts: Record<AfterAction, string> = {
  requested: cloudAutoTexts.afterRequested,
  rejected: cloudAutoTexts.afterRejected,
  refreshed: cloudAutoTexts.afterRefreshed,
  unlinked: cloudAutoTexts.afterUnlinked,
};

function problemText(error: unknown) {
  return error instanceof Error && error.message ? error.message : cloudAutoTexts.failedFallback;
}

// Los segundos que pide esperar un CLOUD_BUSY (details.retry_after_seconds; 60 si no vienen, como Go).
function retryAfterSeconds(error: APIError) {
  const value = (error.details as { retry_after_seconds?: unknown } | undefined)
    ?.retry_after_seconds;
  return typeof value === 'number' && value > 0 ? value : 60;
}

function cloudCode(error: APIError) {
  const value = (error.details as { cloud_code?: unknown } | undefined)?.cloud_code;
  return typeof value === 'string' ? value : '';
}

function changeReason(error: APIError) {
  const value = (error.details as { reason?: unknown } | undefined)?.reason;
  return typeof value === 'string' ? value : '';
}

export function CloudAutoLink({
  status,
  relink,
  timezone,
  canManageLicense,
  onChanged,
  onLicenseChanged,
}: {
  status: CloudStatus;
  // La nube cerró la vinculación: la clave conecta de nuevo (CloudLinkForm).
  relink: boolean;
  timezone: string;
  // «Administrar la licencia»: «Buscar actualización» (N3-D19).
  canManageLicense: boolean;
  // Vuelve a leer el estado; con el estado que respondió la vinculación, lo muestra mientras tanto.
  onChanged: (status?: CloudStatus) => Promise<void>;
  // Después de buscar la actualización de la licencia, para la línea «En tu licencia».
  onLicenseChanged?: () => void;
}) {
  const id = useId();
  const [auto, setAuto] = useState<CloudAutoStatus | null>(null);
  const [opening, setOpening] = useState(true);
  const [checking, setChecking] = useState(false);
  const [check, setCheck] = useState<CloudAutoCheck | null>(null);
  // Un rechazo de Go a lo guardado o a la consulta (no un estado de la nube): solo la clave, con su texto.
  const [problem, setProblem] = useState('');
  // Sin consulta posible (sin dirección): solo la clave, como la N2.
  const [keyOnly, setKeyOnly] = useState(false);
  const [busy, setBusy] = useState<'link' | 'refresh' | 'unlink' | null>(null);
  const [after, setAfter] = useState<AfterAction | null>(null);
  const [waitUntil, setWaitUntil] = useState(0);
  const [blockedUntil, setBlockedUntil] = useState(0);
  const [now, setNow] = useState(() => Date.now());
  const [showKey, setShowKey] = useState(false);
  // Etapa N3.1: la consulta a la vista es la de después de un branch_mismatch (el destino cambió).
  const [branchChanged, setBranchChanged] = useState(false);
  const mounted = useRef(true);
  const address = useRef('');
  const { confirm, dialog } = useConfirmDialog();

  // consult es la consulta (POST cloud/auto-check). Go la reutiliza: abrir la pantalla otra vez no llama a la nube.
  async function consult(alive: () => boolean = () => mounted.current) {
    setChecking(true);
    try {
      const next = await checkCloudAuto(address.current);
      if (!alive()) return;
      const at = Date.now();
      // Lo que falta de la espera, calculado por Go al responder (la reutilización o el Retry-After, también el de una
      // consulta guardada de otra terminal). Nunca el Retry-After completo de error.retry_after_seconds: con la consulta
      // guardada apagaría el botón más de lo que dice «Podrás volver a revisar a las …» (revisión R-9).
      const wait = next.recheck_wait_seconds;
      const seconds = typeof wait === 'number' && Number.isFinite(wait) && wait > 0 ? wait : 0;
      setCheck(next);
      setProblem('');
      setAfter(null);
      setBranchChanged(false);
      setNow(at);
      setWaitUntil(at + seconds * 1000);
      if (!next.link_code) setShowKey(false);
    } catch (error) {
      if (!alive()) return;
      if (error instanceof APIError && error.code === 'CLOUD_ALREADY_LINKED') {
        // Se vinculó por otro camino mientras tanto: la pantalla pasa al estado vinculado.
        await onChanged();
        return;
      }
      setCheck(null);
      setProblem(problemText(error));
    } finally {
      if (alive()) setChecking(false);
    }
  }

  // Al abrir: una vez por montaje (nunca con la relectura del estado, que no vuelve a montar este componente).
  useEffect(() => {
    let active = true;
    mounted.current = true;
    const alive = () => active;
    void (async () => {
      try {
        const next = await readCloudAutoStatus();
        if (!active) return;
        setAuto(next);
        if (next.linked) {
          // Go ya la tiene vinculada: la pantalla pasa al estado vinculado (mientras, solo la clave, nunca «Revisando…»).
          setKeyOnly(true);
          await onChanged();
          return;
        }
        if (!next.available || !next.default_address) {
          // Sin dirección no se consulta (§2.1): la clave, donde se escribe la dirección.
          setKeyOnly(true);
          return;
        }
        address.current = next.default_address;
        await consult(alive);
      } catch (error) {
        if (active) setProblem(problemText(error));
      } finally {
        if (active) setOpening(false);
      }
    })();
    return () => {
      active = false;
      mounted.current = false;
    };
    // Solo al montar: la consulta nunca depende del estado que se relee cada 30 s.
  }, []);

  // Despierta cuando termina la espera de «Volver a revisar» o la de un CLOUD_BUSY.
  useEffect(() => {
    const deadline = [waitUntil, blockedUntil]
      .filter((value) => value > now)
      .sort((a, b) => a - b)[0];
    if (deadline === undefined) return;
    const timer = window.setTimeout(() => setNow(Date.now()), deadline - now);
    return () => window.clearTimeout(timer);
  }, [waitUntil, blockedUntil, now]);

  function stale(next: AfterAction) {
    setAfter(next);
    setWaitUntil(0);
  }

  async function link() {
    if (!check?.intent || !check.target || busy || checking) return;
    setBusy('link');
    setBranchChanged(false);
    try {
      const linked = await autoLinkCloud(
        check.address || address.current,
        check.intent,
        check.target,
      );
      notifySuccess(cloudLinkedText(cloudLinkName(linked)));
      await onChanged(linked);
    } catch (error) {
      await linkFailed(error);
    } finally {
      if (mounted.current) setBusy(null);
    }
  }

  async function linkFailed(error: unknown) {
    if (!(error instanceof APIError)) {
      notifyError(error, cloudTexts.linkFailed);
      return;
    }
    switch (error.code) {
      case 'CLOUD_AUTO_TARGET_CHANGED':
        // Lo que dice la nube cambió desde la consulta que vio la persona: se vuelve a consultar. Con branch_mismatch
        // (etapa N3.1), la sucursal de la licencia es otra: la consulta nueva muestra el destino nuevo con su aviso y la
        // línea que lo dice; no se conecta hasta que la persona presione el botón otra vez.
        notifyWarning(error.message);
        await consult();
        if (mounted.current && changeReason(error) === 'branch_mismatch') setBranchChanged(true);
        return;
      case 'CLOUD_ALREADY_LINKED':
        notifyError(error, cloudTexts.linkFailed);
        await onChanged();
        return;
      case 'CLOUD_BUSY': {
        const at = Date.now();
        setNow(at);
        setBlockedUntil(at + retryAfterSeconds(error) * 1000);
        notifyError(error, cloudTexts.linkFailed);
        return;
      }
      case 'CLOUD_REJECTED':
        if (cloudCode(error) === 'replacement_pending_approval') {
          // La nube guardó la solicitud y avisó al administrador (guía 1 bis.5).
          notifyInfo(error.message, { persistent: true });
          stale('requested');
          return;
        }
        notifyError(error, cloudTexts.linkFailed);
        stale('rejected');
        return;
      case 'CLOUD_LOCAL_SAVE_FAILED':
        // La nube respondió (Go olvidó la consulta), pero no se pudo guardar aquí: la siguiente consulta lo dirá.
        notifyError(error, cloudTexts.linkFailed);
        stale('rejected');
        return;
      default:
        notifyError(error, cloudTexts.linkFailed);
    }
  }

  async function refresh() {
    if (busy) return;
    setBusy('refresh');
    try {
      await refreshLicense();
      notifySuccess(cloudAutoTexts.licenseRefreshed);
      stale('refreshed');
      onLicenseChanged?.();
    } catch (error) {
      notifyError(error, cloudAutoTexts.licenseRefreshFailed);
    } finally {
      if (mounted.current) setBusy(null);
    }
  }

  async function unlinkElsewhere() {
    if (!check || busy || checking) return;
    const name = check.elsewhere ? cloudTargetName(check.elsewhere) : '';
    const confirmed = await confirm({
      title: cloudAutoTexts.unlinkElsewhereTitle,
      message: <p>{cloudUnlinkElsewhereConfirm(name)}</p>,
      confirmLabel: cloudTexts.unlink,
      cancelLabel: cloudTexts.keepLinked,
      tone: 'danger',
    });
    if (!confirmed) return;
    setBusy('unlink');
    try {
      const result = await unlinkCloudElsewhere(check.address || address.current);
      notifySuccess(
        result.cloud_unlinked
          ? cloudAutoTexts.unlinkedElsewhere
          : cloudAutoTexts.unlinkedElsewhereAlready,
      );
      stale('unlinked');
    } catch (error) {
      if (error instanceof APIError && error.code === 'CLOUD_AUTO_TARGET_CHANGED') {
        notifyWarning(error.message);
        await consult();
      } else {
        notifyError(error, cloudTexts.unlinkFailed);
      }
    } finally {
      if (mounted.current) setBusy(null);
    }
  }

  const keyForm = <CloudLinkForm status={status} relink={relink} onLinked={onChanged} />;
  const keyFormID = `${id}-key`;

  // Sin consulta posible o con un rechazo de Go: la clave, como la N2.
  if (!opening && !checking && (keyOnly || problem) && !check) {
    return (
      <>
        <Notice>{problem}</Notice>
        {keyForm}
      </>
    );
  }

  const view = check ? cloudAutoView(check, timezone) : null;

  // Revisando por primera vez: el texto y, mientras tanto, la clave detrás de su botón.
  if (!view) {
    return (
      <>
        <section
          className="surface panel form-stack cloud-auto"
          aria-labelledby={`${id}-title`}
          aria-busy="true"
        >
          <h2 id={`${id}-title`}>{cloudAutoTexts.title}</h2>
          <p className="muted" role="status">
            {cloudAutoTexts.checking}
          </p>
          {auto?.default_address && (
            <div className="button-row">
              <KeyToggle open={showKey} controls={keyFormID} onToggle={setShowKey} />
            </div>
          )}
        </section>
        {showKey && <div id={keyFormID}>{keyForm}</div>}
      </>
    );
  }

  // unsupported y not_applicable: nada propio, la clave como la N2.
  if (!view.own) {
    return view.key === 'none' ? null : keyForm;
  }

  const blocked = now < blockedUntil;
  const waiting = now < waitUntil;
  const locked = busy !== null || checking || blocked;
  const recheck = view.recheck || after !== null;
  const acceptLine = view.action ? cloudAutoAcceptLine(view.action.intent) : null;
  const target = view.action ? cloudNoticeTargetParts(view.action.name) : null;
  let hint = '';
  if (blocked) {
    hint = cloudBusyUntilText(blockedUntil, timezone);
  } else if (after) {
    hint = afterTexts[after];
  } else if (recheck && waiting && check) {
    hint = cloudRecheckAtText(check.recheck_after || waitUntil, timezone);
  }

  return (
    <>
      <section
        className="surface panel form-stack cloud-auto"
        aria-labelledby={`${id}-title`}
        aria-busy={checking || busy !== null || undefined}
        data-state={check?.state}
      >
        <h2 id={`${id}-title`}>{cloudAutoTexts.title}</h2>
        {branchChanged && view.action && <Notice>{cloudAutoTexts.branchChanged}</Notice>}
        <div className="cloud-auto-lines" data-testid="cloud-auto-lines">
          {view.lines.map((line, index) => (
            <p key={index}>
              {line.text}
              {line.name && <strong>{line.name}</strong>}
              {line.tail}
            </p>
          ))}
        </div>
        {target && (
          <div
            id={`${id}-notice`}
            className="cloud-privacy"
            role="note"
            aria-label={cloudTexts.noticeLabel}
          >
            <p>
              <strong>
                {target.before}
                <em>{target.name}</em>
                {target.after}
              </strong>{' '}
              {cloudNoticeText}
            </p>
          </div>
        )}
        {acceptLine && <p className="muted text-sm">{acceptLine}</p>}
        {view.serverID && (
          <div className="form-stack">
            <dl className="license-facts cloud-auto-server">
              <div>
                <dt>{cloudAutoTexts.serverIdLabel}</dt>
                <dd className="font-mono" data-testid="cloud-auto-server-id">
                  {view.serverID}
                </dd>
              </div>
            </dl>
            <p className="muted text-sm">{cloudAutoTexts.serverIdHint}</p>
          </div>
        )}
        <div className="button-row">
          {view.action && (
            <button
              type="button"
              className="primary-button"
              disabled={locked || after !== null}
              aria-describedby={target ? `${id}-notice` : undefined}
              onClick={() => void link()}
            >
              <IconLabel icon="cloud">
                {busy === 'link' ? cloudAutoTexts.connecting : view.action.label}
              </IconLabel>
            </button>
          )}
          {view.unlinkElsewhere && (
            <button
              type="button"
              className="danger-button"
              disabled={locked || after !== null}
              onClick={() => void unlinkElsewhere()}
            >
              {cloudTexts.unlink}
            </button>
          )}
          {view.refresh && canManageLicense && (
            <button
              type="button"
              className="secondary-button"
              disabled={busy !== null || checking}
              onClick={() => void refresh()}
            >
              <IconLabel icon="key">
                {busy === 'refresh'
                  ? cloudAutoTexts.refreshingLicense
                  : cloudAutoTexts.refreshLicense}
              </IconLabel>
            </button>
          )}
          {recheck && (
            <button
              type="button"
              className="secondary-button"
              disabled={locked || (waiting && after === null)}
              onClick={() => void consult()}
            >
              <IconLabel icon="refresh">
                {checking ? cloudAutoTexts.rechecking : cloudAutoTexts.recheck}
              </IconLabel>
            </button>
          )}
          {view.key === 'alternative' && (
            <KeyToggle open={showKey} controls={keyFormID} onToggle={setShowKey} />
          )}
        </div>
        {view.refresh && !canManageLicense && (
          <p className="muted text-sm">{cloudAutoTexts.licenseRefreshNoPermission}</p>
        )}
        {hint && (
          <p className="muted text-sm" data-testid="cloud-auto-hint">
            {hint}
          </p>
        )}
      </section>
      {dialog}
      {(view.key === 'direct' || (view.key === 'alternative' && showKey)) && (
        <div id={keyFormID}>{keyForm}</div>
      )}
    </>
  );
}

// «Usar una clave de conexión» (guía 1 bis.3): muestra u oculta el camino de la clave.
function KeyToggle({
  open,
  controls,
  onToggle,
}: {
  open: boolean;
  controls: string;
  onToggle: (open: boolean) => void;
}) {
  return (
    <button
      type="button"
      className="secondary-button"
      aria-expanded={open}
      aria-controls={controls}
      onClick={() => onToggle(!open)}
    >
      <IconLabel icon="key">{cloudAutoTexts.useKey}</IconLabel>
    </button>
  );
}
