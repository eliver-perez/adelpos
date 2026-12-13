import { useId, useState } from 'react';
import { IconLabel } from '../../components/Icon';
import {
  cloudLinkedText,
  cloudLinkName,
  cloudNoticeLead,
  cloudNoticeRest,
  cloudTexts,
  formatLinkCode,
  linkCloud,
  linkCodeProblem,
  normalizeLinkCode,
} from '../../services/cloud';
import type { CloudStatus } from '../../services/cloud';
import { notifyError, notifySuccess } from '../../services/notify';

// Conectar la sucursal (§1.2 de la especificación; guía de integración 1.1, 1.2 y 1.4):
//
// - el aviso de qué datos se guardan en la nube, antes de todo, con la casilla «Entendido» que habilita «Conectar»
//   (Go recibe la aceptación con la versión del texto y la audita, N2-D2);
// - la dirección, prellenada con la de la compilación (vacía en la de producción);
// - la clave de conexión, normalizada al escribirla; si no tiene la forma correcta se dice sin llamar a la nube;
// - los rechazos con el texto de Go o de la nube (por ejemplo, «Esta dirección es de otro entorno»), en la pila de
//   avisos. La clave escrita se conserva para corregir la dirección y volver a intentar.
//
// Etapa N3: el aviso es la versión 2 sin destino (con la clave, la cuenta y la sucursal no se conocen antes de vincular:
// la primera frase se omite, P1), con la casilla «Entendido» de siempre. Con la conexión automática, este formulario es
// la alternativa «Usar una clave de conexión» (CloudAutoLink).

export function CloudLinkForm({
  status,
  relink,
  onLinked,
}: {
  status: CloudStatus;
  // La nube cerró la vinculación: se conecta de nuevo con una clave nueva.
  relink: boolean;
  onLinked: (status: CloudStatus) => Promise<void>;
}) {
  const id = useId();
  const [accepted, setAccepted] = useState(false);
  const [address, setAddress] = useState(() => status.default_address ?? '');
  const [addressTouched, setAddressTouched] = useState(false);
  const [code, setCode] = useState('');
  const [codeTouched, setCodeTouched] = useState(false);
  const [busy, setBusy] = useState(false);
  const problem = linkCodeProblem(code);
  const addressMissing = address.trim() === '';
  const ready = accepted && problem === null && !addressMissing && !busy;

  async function connect() {
    setCodeTouched(true);
    setAddressTouched(true);
    const normalized = normalizeLinkCode(code);
    if (!accepted || normalized === null || addressMissing || busy) return;
    setBusy(true);
    try {
      const linked = await linkCloud(address.trim(), normalized);
      setCode('');
      notifySuccess(cloudLinkedText(cloudLinkName(linked)));
      await onLinked(linked);
    } catch (error) {
      notifyError(error, cloudTexts.linkFailed);
    } finally {
      setBusy(false);
    }
  }

  let addressHint: string = cloudTexts.addressEmptyHint;
  if (addressMissing && addressTouched) {
    addressHint = cloudTexts.addressMissing;
  } else if (status.default_address) {
    addressHint = cloudTexts.addressHint;
  }

  return (
    <section className="surface panel form-stack cloud-link" aria-labelledby={`${id}-title`}>
      <h2 id={`${id}-title`}>{relink ? cloudTexts.relinkTitle : cloudTexts.linkTitle}</h2>
      {relink && <p className="muted text-sm">{cloudTexts.relinkHint}</p>}
      <form
        className="form-stack"
        aria-busy={busy || undefined}
        onSubmit={(event) => {
          event.preventDefault();
          void connect();
        }}
      >
        <fieldset className="form-stack" disabled={busy}>
          <div
            id={`${id}-notice`}
            className="cloud-privacy"
            role="note"
            aria-label={cloudTexts.noticeLabel}
          >
            <p>
              <strong>{cloudNoticeLead}</strong>
              {cloudNoticeRest}
            </p>
          </div>
          <label className="checkbox-label cloud-accept">
            <input
              type="checkbox"
              checked={accepted}
              aria-describedby={`${id}-notice`}
              onChange={(event) => setAccepted(event.target.checked)}
            />
            <span>{cloudTexts.noticeAccept}</span>
          </label>
          <div className="field">
            <label htmlFor={`${id}-address`}>{cloudTexts.addressLabel}</label>
            <input
              id={`${id}-address`}
              className="cloud-address-input"
              value={address}
              inputMode="url"
              autoComplete="off"
              autoCapitalize="none"
              spellCheck={false}
              aria-describedby={`${id}-address-hint`}
              aria-invalid={addressMissing && addressTouched ? true : undefined}
              onChange={(event) => {
                setAddress(event.target.value);
                setAddressTouched(true);
              }}
            />
            <small
              id={`${id}-address-hint`}
              className={addressMissing && addressTouched ? 'field-problem' : 'muted'}
            >
              {addressHint}
            </small>
          </div>
          <div className="field">
            <label htmlFor={`${id}-code`}>{cloudTexts.keyLabel}</label>
            <input
              id={`${id}-code`}
              name="link_code"
              data-testid="cloud-link-code"
              className="license-key-input"
              value={code}
              autoComplete="off"
              autoCapitalize="characters"
              spellCheck={false}
              aria-describedby={`${id}-code-hint`}
              aria-invalid={codeTouched && problem !== null ? true : undefined}
              onChange={(event) => {
                setCode(formatLinkCode(event.target.value));
                setCodeTouched(true);
              }}
            />
            <small
              id={`${id}-code-hint`}
              className={codeTouched && problem ? 'field-problem' : 'muted'}
              aria-live="polite"
            >
              {codeTouched && problem ? problem : problem ? cloudTexts.keyHint : cloudTexts.keyOk}
            </small>
          </div>
        </fieldset>
        {!accepted && <p className="muted text-sm">{cloudTexts.noticeRequired}</p>}
        <div className="button-row">
          <button type="submit" className="primary-button" disabled={!ready}>
            <IconLabel icon="cloud">{busy ? cloudTexts.connecting : cloudTexts.connect}</IconLabel>
          </button>
        </div>
      </form>
    </section>
  );
}
