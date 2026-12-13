import { api } from './api';
import { licenseDate } from './license';
import { countLabel } from './plural';

// «Reportes en línea» (ADEL POS Cloud) en el escritorio (etapa N2, Fase A; §1 de la especificación, guía de integración
// §1 y decisiones N2-D1 a N2-D9). Go hace todo el envío y calcula lo que se muestra (el estado, el avance del historial,
// el texto de la hora); el escritorio solo elige el texto y formatea las fechas como Configuración › Licencia.
//
// Este archivo es **el único lugar de los textos de la pantalla** (N2-D7): ninguno provisional, ningún identificador
// interno, nada en inglés, y «época», «lote», «flujo» y «cuarentena» nunca se muestran (§1.4): se dicen con palabras del
// dueño («empezar de nuevo el envío», «envíos», «registros que la nube no pudo leer»). Los rechazos de Go y de la nube
// se muestran con su `message`, que ya viene en español (services/api.ts lo pone en el APIError).

// Capacidad del servidor 0.20.0 (rutas cloud/*). Sin ella la pantalla no existe.
export const cloudLinkCapability = 'cloud-link-v1';

// Capacidad del servidor 0.22.0 (etapa N3, N3-D10): la conexión automática (cloud/auto-check y cloud/auto-link, y
// cloud/unlink con «elsewhere»). Sin ella la pantalla sin vincular es la de la N2: solo la clave.
export const cloudAutoLinkCapability = 'cloud-auto-link-v1';

// «Administrar Reportes en línea» (N1, rol Administrador de fábrica). Go lo vuelve a exigir en las cuatro rutas.
export const cloudManagePermission = 'cloud.manage';

// La pantalla consulta el estado cada 30 s mientras está abierta (N2-D6): Go reutiliza 30 s su consulta a la nube
// (N1-Y-D1) y lo local siempre es del momento.
export const cloudRefreshInterval = 30_000;

// --- El aviso antes de conectar (§3.1 de la especificación de la N3; guía 1.4 y 1 bis.4) ---------------------------
//
// El texto es el de la especificación, tal cual. Go audita la versión con la aceptación (N2-D2): **cambiar una sola
// letra del texto obliga a subir la versión** (cloud.test.ts fija cada versión con su texto exacto, con y sin destino).
//
// Versión 2 (N3-D11): con destino, en los tres botones de la conexión automática, la primera frase nombra la cuenta y
// la sucursal y va en negritas; con la clave el destino no se conoce antes de vincular, así que esa frase se omite y el
// resto queda igual (decisión P1 del coordinador: literal), con su principio en negritas como en la versión 1.

export const cloudNoticeVersion = '2';

// La primera frase con destino, en partes: el nombre va además en cursivas.
export function cloudNoticeTargetParts(name: string) {
  return { before: 'Vas a conectar esta computadora a ', name, after: '.' };
}

export function cloudNoticeTargetLead(name: string) {
  const parts = cloudNoticeTargetParts(name);
  return parts.before + parts.name + parts.after;
}

// Sin destino, lo que va en negritas.
export const cloudNoticeLead = 'Al conectarla, sus datos se guardan en ADEL POS Cloud';

export const cloudNoticeRest =
  ' para que puedas consultar tus reportes desde cualquier lugar: ventas, cobros, cortes de caja, cancelaciones,' +
  ' inventario, el catálogo de productos, los nombres de tus usuarios, el historial importado del sistema anterior, y' +
  ' las cuentas con el nombre, el teléfono y las notas del cliente cuando se capturan, además de las indicaciones de' +
  ' preparación de los productos. Solo tú y los usuarios que des de alta en ADEL POS Cloud pueden verlos. Puedes' +
  ' desconectar la sucursal cuando quieras; los datos que ya subieron se conservan en la nube.';

// El aviso sin destino (la clave).
export const cloudNoticeText = cloudNoticeLead + cloudNoticeRest;

// El aviso con destino (los tres botones de la conexión automática).
export function cloudNoticeTargetText(name: string) {
  return `${cloudNoticeTargetLead(name)} ${cloudNoticeText}`;
}

// --- La clave de conexión (contrato 5.1; guía 1.1) -----------------------------------------------------------------

export const linkCodePrefix = 'CLD';

// Base32 de Crockford: los dígitos y las mayúsculas sin I, L, O ni U.
const linkCodeAlphabet = '0123456789ABCDEFGHJKMNPQRSTVWXYZ';

// Los caracteres que siguen al prefijo (12 × 5 = 60 bits), en tres grupos de 4.
const linkCodeBodyLength = 12;
const linkCodeLength = linkCodePrefix.length + linkCodeBodyLength;

// Lo que se quita al normalizar (contrato 5.1, paso 2; los mismos que Go, también el retorno de carro).
const linkCodeSeparators = new Set([' ', '\t', '\n', '\r', '-']);

function asciiUpper(char: string) {
  return char >= 'a' && char <= 'z' ? char.toUpperCase() : char;
}

// correctedBodyChar es el paso 4 del contrato: en los caracteres que siguen al prefijo, «O» es «0» e «I» y «L» son «1».
function correctedBodyChar(char: string) {
  if (char === 'O') return '0';
  if (char === 'I' || char === 'L') return '1';
  return char;
}

// compactLinkCode son los pasos 1 y 2: mayúsculas (solo a–z) y sin espacios, tabuladores, saltos de línea ni guiones.
function compactLinkCode(input: string) {
  let text = '';
  for (const char of input) {
    if (!linkCodeSeparators.has(char)) {
      text += asciiUpper(char);
    }
  }
  return text;
}

// normalizeLinkCode es el puerto de contract.NormalizeLinkCode (Go): la forma normalizada, «CLD» y 12 caracteres sin
// guiones (15 en total), o null si la clave no es válida. Se prueba con link_code_normalization de los vectores del
// contrato (cloud.test.ts). Un carácter que no es ASCII nunca es válido, como en Go (que cuenta bytes).
export function normalizeLinkCode(input: string): string | null {
  const text = compactLinkCode(input);
  const chars = [...text];
  if (chars.length !== linkCodeLength || !text.startsWith(linkCodePrefix)) {
    return null;
  }
  let body = '';
  for (const char of chars.slice(linkCodePrefix.length)) {
    const corrected = correctedBodyChar(char);
    if (!linkCodeAlphabet.includes(corrected)) {
      return null;
    }
    body += corrected;
  }
  return linkCodePrefix + body;
}

// formatLinkCode ordena lo que se escribe en el campo: mayúsculas, sin espacios, con «O», «I» y «L» corregidas después
// del prefijo y con los guiones en su lugar («CLD-7K9M-2XQ4-HT6B»). Nunca cambia si la clave es válida ni su forma
// normalizada: normalizeLinkCode(formatLinkCode(x)) === normalizeLinkCode(x).
export function formatLinkCode(input: string) {
  // Un tope generoso: lo que pase de él ya no es una clave y se sigue diciendo que sobran caracteres.
  const chars = [...compactLinkCode(input)].slice(0, linkCodeLength + 5);
  const corrected = chars.map((char, index) =>
    index >= linkCodePrefix.length ? correctedBodyChar(char) : char,
  );
  const groups = [corrected.slice(0, linkCodePrefix.length).join('')];
  for (let start = linkCodePrefix.length; start < corrected.length; start += 4) {
    groups.push(corrected.slice(start, start + 4).join(''));
  }
  // Lo que sobra después del último grupo de 4 va pegado a él.
  if (groups.length > 4) {
    groups.splice(3, groups.length - 3, groups.slice(3).join(''));
  }
  return groups.filter((group) => group !== '').join('-');
}

// linkCodeProblem dice qué le falta a la clave mientras se escribe, sin llamar a la nube; null exactamente cuando
// normalizeLinkCode la acepta.
export function linkCodeProblem(input: string): string | null {
  if (normalizeLinkCode(input) !== null) {
    return null;
  }
  const chars = [...compactLinkCode(input)];
  if (chars.length === 0) {
    return 'Escribe la clave de conexión: CLD y 12 letras y números.';
  }
  const prefix = chars.slice(0, linkCodePrefix.length).join('');
  if (!linkCodePrefix.startsWith(prefix)) {
    return 'La clave empieza con CLD.';
  }
  const invalid = chars
    .slice(linkCodePrefix.length)
    .map(correctedBodyChar)
    .filter((char) => !linkCodeAlphabet.includes(char));
  if (invalid.length > 0) {
    const unique = [...new Set(invalid)].map((char) => (/\s/.test(char) ? 'espacios' : char));
    return `La clave no usa ${[...new Set(unique)].join(', ')}: revisa ese carácter.`;
  }
  if (chars.length < linkCodeLength) {
    const missing = linkCodeLength - chars.length;
    return `${missing === 1 ? 'Falta' : 'Faltan'} ${countLabel(missing, 'carácter', 'caracteres')}.`;
  }
  return 'La clave tiene caracteres de más: son CLD y 12 letras y números.';
}

// --- El estado (GET cloud/status, sección 1.1 de la Fase 0 y N2-D3) ---------------------------------------------

export type CloudState =
  'unavailable' | 'not_linked' | 'stopped' | 'identity' | 'paused' | 'sending' | 'up_to_date';

export interface CloudLink {
  link_id: string;
  branch_name: string;
  account_name: string;
  linked_at: string;
}

// El objeto «cloud» de la nube (contrato 15.3): en esta pantalla manda lo que dice la nube (guía 1.3).
export interface CloudFunction {
  active: boolean;
  reason: string;
  license_id?: string;
  license_revision?: number | null;
  until: string | null;
  grace_ends_at: string | null;
  evaluated_at?: string;
}

export interface CloudProblem {
  code: string;
  message: string;
  at: string | null;
}

export interface CloudCheckpoint {
  result: 'match' | 'mismatch';
  at: string;
  id: string;
}

export interface CloudStatus {
  available: boolean;
  state: CloudState;
  linked: boolean;
  cloud_url: string | null;
  // La dirección de la compilación: la de desarrollo en las versiones de desarrollo, null en la de producción.
  default_address: string | null;
  link: CloudLink | null;
  last_accepted_at: string | null;
  last_contact_at: string | null;
  history: {
    started: boolean;
    sent_records: number;
    total_records: number;
    complete: boolean;
    // Entero de 0 a 100, calculado por Go (99 como máximo mientras la carga inicial no se cierra).
    percent: number;
  };
  pending_batches: { live: number; history: number };
  pause: { reason: string; until: string } | null;
  stopped: { scope: string; code: string; message: string } | null;
  last_error: CloudProblem | null;
  identity: { reason: string; message: string } | null;
  clock: { warning: boolean; message: string | null };
  cloud: CloudFunction | null;
  quarantined_records: number;
  delayed: boolean;
  delayed_since: string | null;
  license: { delivered: boolean; rejected_reason: string | null };
  remote: { link?: CloudLink; cloud?: CloudFunction } | null;
  remote_error: CloudProblem | null;
  remote_checked_at: string | null;
  // El último corte de control comparado (N2-D3); null si todavía no hay ninguno.
  checkpoint?: CloudCheckpoint | null;
}

// cloudLinkName es «Cuenta — Sucursal», con los nombres más recientes (los de la consulta a la nube, si la hubo).
export function cloudLinkName(status: CloudStatus) {
  const link = status.remote?.link ?? status.link;
  if (!link) return '';
  return `${link.account_name} — ${link.branch_name}`;
}

// Sin respuesta de la nube por la red: sin conexión, plazo agotado o TLS (N2-D7).
const offlineCodes = new Set(['network', 'timeout', 'tls']);

export function cloudOffline(status: CloudStatus) {
  return (
    offlineCodes.has(status.pause?.reason ?? '') ||
    offlineCodes.has(status.remote_error?.code ?? '')
  );
}

// La nube cerró la vinculación (se desconectó desde ADEL POS Cloud): se puede volver a conectar con una clave nueva.
export function cloudClosedRemotely(status: CloudStatus) {
  const code = status.stopped?.code;
  return code === 'installation_unlinked' || code === 'installation_not_linked';
}

// --- Textos de la pantalla (N2-D7) --------------------------------------------------------------------------------

export const cloudTexts = {
  title: 'Reportes en línea',
  description: 'Consulta los reportes de esta sucursal desde cualquier lugar con ADEL POS Cloud.',
  refresh: 'Actualizar',
  refreshing: 'Actualizando…',
  loading: 'Consultando el estado de Reportes en línea…',
  unavailable: 'Reportes en línea no está disponible en esta versión.',
  // La línea de la licencia (L2-D3) y su explicación con «No incluido» (§1.1; contrato 5.4).
  licenseLabel: 'En tu licencia:',
  notIncludedExplanation:
    'Puedes conectar la sucursal desde ahora: los datos esperan en esta computadora y empiezan a subir solos cuando tu licencia incluya Reportes en línea.',
  // Sin vincular (§1.2).
  linkTitle: 'Conectar esta sucursal',
  relinkTitle: 'Conectar de nuevo',
  relinkHint: 'Para volver a conectar esta sucursal necesitas una clave de conexión nueva.',
  noticeLabel: 'Aviso',
  noticeAccept: 'Entendido',
  noticeRequired: 'Marca «Entendido» para poder conectar.',
  addressLabel: 'Dirección de ADEL POS Cloud',
  addressHint: 'Ya viene escrita: cámbiala solo si soporte te lo pide.',
  addressEmptyHint: 'Escribe la dirección que te dio soporte.',
  addressMissing: 'Escribe la dirección de ADEL POS Cloud.',
  keyLabel: 'Clave de conexión',
  keyHint:
    'La clave que te dan en ADEL POS Cloud: CLD y 12 letras y números. Dura 24 horas y sirve una sola vez.',
  keyOk: 'La clave tiene el formato correcto.',
  connect: 'Conectar',
  connecting: 'Conectando…',
  linkFailed: 'No se pudo conectar la sucursal.',
  // Vinculada (§1.3).
  connectedTo: 'Conectado a',
  wasConnectedTo: 'Estaba conectado a',
  statusTitle: 'Estado de la conexión',
  functionLabel: 'Función en la nube',
  functionInactiveExplanation:
    'Los datos esperan en esta computadora y empiezan a subir solos cuando la función esté activa.',
  lastSyncLabel: 'Última sincronización',
  lastSyncNever: 'Todavía ninguna',
  historyLabel: 'Historial',
  historyComplete: 'Historial completo',
  historyPreparing: 'Preparando el historial para subirlo',
  historyProgressLabel: 'Avance del historial',
  pendingLabel: 'Pendientes por enviar',
  upToDate: 'Al día: todo lo registrado ya está en ADEL POS Cloud.',
  sending: 'Enviando los datos a ADEL POS Cloud.',
  offline: 'No hay conexión con ADEL POS Cloud. Los datos esperan y se enviarán solos.',
  paused: 'ADEL POS Cloud no recibe datos en este momento. Los datos esperan y se enviarán solos.',
  stoppedSummary: 'El envío está detenido.',
  noticesTitle: 'Avisos de la conexión',
  stoppedTitle: 'El envío está detenido',
  clockWarning:
    'La fecha u hora de esta computadora está mal. Corrígela para que tus reportes en línea sean correctos.',
  unreadableDetail:
    'No es un error tuyo y no se perdió nada: los datos siguen guardados en esta computadora.',
  checkpointTitle: 'Un corte de control no cuadró',
  delayedTitle: 'El envío va retrasado',
  tellSupport: 'Avisa a soporte.',
  // Desconectar (§1.3 y N2-D9).
  unlink: 'Desconectar',
  unlinkTitle: 'Desconectar esta sucursal',
  unlinkConfirm:
    'Dejarás de enviar datos. Los que ya subieron se quedan en la nube. Para volver a conectar necesitarás una clave nueva.',
  // Con la conexión automática (etapa N3) ya no siempre hace falta una clave: el aviso, sí (guía 1 bis.6).
  unlinkConfirmAutomatic:
    'Dejarás de enviar datos. Los que ya subieron se quedan en la nube. Para volver a conectar tendrás que aceptar otra vez el aviso.',
  keepLinked: 'Seguir conectado',
  unlinked:
    'Sucursal desconectada de ADEL POS Cloud. Los datos que ya subieron se quedan en la nube.',
  unlinkedAlready: 'Sucursal desconectada. ADEL POS Cloud ya la tenía desconectada.',
  unlinkFailed: 'No se pudo desconectar la sucursal.',
  forceTitle: 'ADEL POS Cloud no respondió',
  forceExplanation:
    'Puedes desconectar solo en esta computadora: deja de enviar datos ahora, pero en ADEL POS Cloud la sucursal seguirá apareciendo conectada. Para volver a conectar necesitarás una clave nueva.',
  forceExplanationAutomatic:
    'Puedes desconectar solo en esta computadora: deja de enviar datos ahora, pero en ADEL POS Cloud la sucursal seguirá apareciendo conectada. Para volver a conectar tendrás que aceptar otra vez el aviso.',
  forceConfirm: 'Desconectar solo en esta computadora',
  forced:
    'Sucursal desconectada solo en esta computadora. En ADEL POS Cloud seguirá apareciendo conectada.',
  // Soporte técnico: empezar de nuevo el envío (§1.3; la ruta de soporte de la N1).
  supportTitle: 'Soporte técnico',
  supportSummary: 'Solo si soporte te lo pide',
  supportIntro: 'Usa estas opciones solo si soporte te lo pide.',
  addressInUse: 'Dirección de ADEL POS Cloud',
  restartExplanation:
    'Vuelve a enviar a ADEL POS Cloud todos los datos de esta sucursal, desde el principio. Solo se usa si soporte lo pide.',
  restart: 'Empezar de nuevo el envío',
  restartConfirm:
    'Solo hazlo si soporte te lo pidió. Todos los datos de esta sucursal se vuelven a enviar a ADEL POS Cloud desde el principio, sin duplicarse; puede tardar un rato.',
  restartCancel: 'No hacer nada',
  restarted:
    'Se empezó de nuevo el envío: los datos de esta sucursal se vuelven a enviar a ADEL POS Cloud.',
  restartFailed: 'No se pudo empezar de nuevo el envío.',
} as const;

export function cloudLinkedText(name: string) {
  return name
    ? `Sucursal conectada a ADEL POS Cloud: ${name}.`
    : 'Sucursal conectada a ADEL POS Cloud.';
}

export function historyText(history: CloudStatus['history']) {
  if (history.complete) return cloudTexts.historyComplete;
  if (!history.started) return cloudTexts.historyPreparing;
  return `Subiendo historial: ${history.percent} %`;
}

// Los pendientes se dicen como envíos (N2-D7): los lotes armados que esperan su respuesta.
export function pendingCount(status: CloudStatus) {
  return status.pending_batches.live + status.pending_batches.history;
}

export function pendingText(count: number) {
  return countLabel(count, 'envío', 'envíos');
}

export function lastSyncText(status: CloudStatus, timezone: string) {
  return status.last_accepted_at
    ? licenseDate(status.last_accepted_at, timezone)
    : cloudTexts.lastSyncNever;
}

// cloudFunctionText es la función en la nube, activa o no y hasta cuándo, por su motivo (contrato 15.3; N2-D7).
export function cloudFunctionText(cloud: CloudFunction | null, timezone: string) {
  if (!cloud) return 'Sin respuesta de ADEL POS Cloud todavía';
  const date = (value: string | null) => (value ? licenseDate(value, timezone) : '');
  switch (cloud.reason) {
    case 'active':
      return cloud.until ? `Activa hasta el ${date(cloud.until)}` : 'Activa';
    case 'grace':
      return cloud.grace_ends_at
        ? `Activa en su tolerancia, hasta el ${date(cloud.grace_ends_at)}`
        : 'Activa en su tolerancia';
    case 'expired':
      return cloud.grace_ends_at
        ? `No activa: venció el ${date(cloud.grace_ends_at)}`
        : 'No activa: ya venció';
    case 'license_expired':
      return 'No activa: la licencia venció';
    case 'license_revoked':
      return 'No activa: la licencia ya no está vigente';
    case 'not_in_features':
      return 'No activa: la licencia no incluye Reportes en línea';
    case 'without_terms':
      return 'No activa: la licencia no dice hasta cuándo incluye Reportes en línea';
    case 'malformed_terms':
      return 'No activa: la vigencia de Reportes en línea en la licencia no es válida';
    case 'license_missing':
      return 'No activa: ADEL POS Cloud espera la licencia de esta computadora, que se le envía sola';
  }
  return cloud.active ? 'Activa' : 'No activa';
}

export type CloudTone = 'good' | 'info' | 'warning' | 'danger';

// cloudSummary es la línea del estado debajo de «Conectado a …».
export function cloudSummary(status: CloudStatus): { tone: CloudTone; text: string } {
  if (status.state === 'stopped' || status.state === 'identity') {
    return { tone: 'danger', text: cloudTexts.stoppedSummary };
  }
  if (cloudOffline(status)) {
    return { tone: 'warning', text: cloudTexts.offline };
  }
  if (status.state === 'paused') {
    // El texto de la nube (cloud_inactive, account_suspended, rate_limited…), que ya viene en español; si no, el propio.
    const reason = status.pause?.reason;
    const message =
      status.last_error && status.last_error.code === reason ? status.last_error.message : '';
    return { tone: 'warning', text: message || cloudTexts.paused };
  }
  if (status.state === 'sending') {
    return { tone: 'info', text: cloudTexts.sending };
  }
  return { tone: 'good', text: cloudTexts.upToDate };
}

export type CloudNoticeKind =
  'stopped' | 'identity' | 'clock' | 'unreadable' | 'checkpoint' | 'delayed';

export interface CloudNotice {
  kind: CloudNoticeKind;
  tone: 'danger' | 'warning';
  title: string;
  description?: string;
  // «Avisa a soporte.» al final.
  support?: boolean;
}

// cloudNotices son los avisos de la §1.3 y de N2-D8, en este orden: el envío detenido (también por la identidad), la
// hora, los registros que la nube no pudo leer, el corte de control que no cuadró y el envío retrasado.
export function cloudNotices(status: CloudStatus, timezone: string): CloudNotice[] {
  const notices: CloudNotice[] = [];
  if (status.stopped) {
    notices.push({
      kind: 'stopped',
      tone: 'danger',
      title: cloudTexts.stoppedTitle,
      description: status.stopped.message,
    });
  }
  if (status.identity) {
    notices.push({
      kind: 'identity',
      tone: 'danger',
      title: cloudTexts.stoppedTitle,
      description: status.identity.message,
    });
  }
  if (status.clock.warning) {
    notices.push({
      kind: 'clock',
      tone: 'warning',
      title: status.clock.message || cloudTexts.clockWarning,
    });
  }
  if (status.quarantined_records > 0) {
    notices.push({
      kind: 'unreadable',
      tone: 'warning',
      title: `ADEL POS Cloud no pudo leer ${countLabel(status.quarantined_records, 'registro', 'registros')} de esta sucursal`,
      description: cloudTexts.unreadableDetail,
      support: true,
    });
  }
  if (status.checkpoint?.result === 'mismatch') {
    notices.push({
      kind: 'checkpoint',
      tone: 'warning',
      title: cloudTexts.checkpointTitle,
      description: `Los totales que tiene ADEL POS Cloud no coinciden con los de esta computadora (revisado el ${licenseDate(status.checkpoint.at, timezone)}).`,
      support: true,
    });
  }
  if (status.delayed) {
    const since = status.delayed_since
      ? ` desde el ${licenseDate(status.delayed_since, timezone)}`
      : '';
    notices.push({
      kind: 'delayed',
      tone: 'warning',
      title: cloudTexts.delayedTitle,
      description: `Hay una operación sin terminar en esta computadora${since}: lo que registró se enviará cuando termine. Si sigue así, avisa a soporte.`,
    });
  }
  return notices;
}

// --- Operaciones (las cuatro rutas cloud/* de la N1; Rust las conoce por su nombre, N2-D5) ------------------------

export function readCloudStatus() {
  return api<CloudStatus>('cloud_status');
}

// linkCloud vincula con la clave normalizada y el aviso aceptado con su versión (N2-D2). Responde el estado local.
export function linkCloud(address: string, linkCode: string) {
  return api<CloudStatus>('cloud_link', {
    body: {
      address,
      link_code: linkCode,
      notice_accepted: true,
      notice_version: cloudNoticeVersion,
    },
  });
}

export interface CloudUnlinkResult {
  cloud_unlinked: boolean;
  already_unlinked: boolean;
  status: CloudStatus;
}

// Rechazos de desconectar en los que se ofrece desconectar solo en esta computadora (N2-D9): la nube no respondió.
export const unlinkForceCodes = ['CLOUD_UNREACHABLE', 'CLOUD_UNAVAILABLE', 'CLOUD_BUSY'];

export function unlinkCloud(force = false) {
  return api<CloudUnlinkResult>('cloud_unlink', {
    body: force ? { confirmed: true, force: true } : { confirmed: true },
  });
}

export function unlinkedText(result: CloudUnlinkResult) {
  if (result.cloud_unlinked) return cloudTexts.unlinked;
  if (result.already_unlinked) return cloudTexts.unlinkedAlready;
  return cloudTexts.forced;
}

export function startCloudOver() {
  return api<{ released: { scope: string; code: string }[]; status: CloudStatus }>(
    'cloud_new_epoch',
    { body: { confirmed: true } },
  );
}

// --- La conexión automática (etapa N3; §3.2 de la especificación, guía 1 bis y la forma de la Fase 0, §4) ----------
//
// Go consulta a la nube y calcula el estado (`state`), si se ofrece la clave (`link_code`) y qué puede vincular el botón
// (`intent`); la pantalla solo elige los textos y los botones de cada estado. La consulta se pide solo al abrir la
// pantalla sin vincular y con «Volver a revisar» (y otra vez si Go responde CLOUD_AUTO_TARGET_CHANGED), nunca en la
// relectura de 30 s (§2.1 y N3-D20).
//
// Etapa N3.1 (contrato 1.1.1; docs/etapas/ETAPA_N3_1_NUBE_BRANCH_ID.md §2): el destino se identifica por el `branch_id`
// de la consulta. Los tres botones mandan el de la consulta que se muestra, y Go lo manda a la nube como
// `expected_branch_id`; con el mismo `branch_id` y otro nombre se conecta con el nombre nuevo. Si la sucursal de la
// licencia cambió, Go responde CLOUD_AUTO_TARGET_CHANGED con `reason: 'branch_mismatch'`: la pantalla vuelve a consultar,
// muestra el destino nuevo con su aviso y no conecta hasta que la persona vuelva a presionar el botón.

export type CloudAutoState =
  | 'ready'
  | 'ready_replacing'
  | 'already_linked'
  | 'replacement_available'
  | 'replacement_rejected'
  | 'replacement_expired'
  | 'replacement_pending'
  | 'branch_not_ready'
  | 'account_suspended'
  | 'auto_link_disabled'
  | 'cloud_inactive'
  | 'linked_elsewhere'
  | 'license_invalid'
  | 'rejected_other'
  | 'unsupported'
  | 'failed'
  | 'not_applicable';

export type CloudAutoIntent = 'connect' | 'recover' | 'replace';

// El destino: la cuenta y la sucursal a las que quedaría conectada (`link` de la consulta de la nube). `branch_id` es el
// identificador de la sucursal (contrato 1.1.1); no viene con una nube 1.1.0.
export interface CloudAutoTarget {
  branch_id?: string;
  account_name: string;
  branch_name: string;
  replaces_installation?: boolean;
}

// La solicitud de cambio de computadora (`replacement` de la consulta, tal cual).
export interface CloudAutoReplacement {
  status: string;
  requested_at: string | null;
  decided_at: string | null;
}

export interface CloudAutoError {
  code: string;
  message: string;
  cloud_code?: string;
  retry_after_seconds?: number;
}

// La respuesta 200 de POST cloud/auto-check (forma de la Fase 0, §4).
export interface CloudAutoCheck {
  // Un estado que este escritorio no conoce (un servidor posterior) se trata como «otro rechazo».
  state: CloudAutoState | (string & {});
  message: string;
  target: CloudAutoTarget | null;
  replacement?: CloudAutoReplacement | null;
  elsewhere: { account_name: string; branch_name: string } | null;
  // Con license_invalid, el motivo de la nube: se registra en Go y no se muestra (está en inglés).
  license_reason: string | null;
  cloud: CloudFunction | null;
  error: CloudAutoError | null;
  link_code: boolean;
  intent: CloudAutoIntent | null;
  server_id: string;
  address: string;
  checked_at: string;
  recheck_after: string;
  recheck_wait_seconds: number;
  fresh: boolean;
}

// GET cloud/auto-check: lo guardado, sin llamar a la nube.
export interface CloudAutoStatus {
  available: boolean;
  server_id: string | null;
  default_address: string | null;
  linked: boolean;
  // El aviso de la pantalla principal (§3.3, N3-D9): solo si la consulta de fondo dijo `ready` para la licencia vigente.
  notice: { license_id: string; license_revision: number; checked_at: string } | null;
  check: CloudAutoCheck | null;
}

export function cloudTargetName(target: { account_name: string; branch_name: string }) {
  return `${target.account_name} — ${target.branch_name}`;
}

// Hora corta en la zona del establecimiento (cuándo se puede volver a revisar).
// endSentence cierra con punto una frase que termina con una fecha u hora: en es-MX, «a.m.» y «p.m.» ya traen el suyo
// y no se repite («… a las 11:42 p.m.», nunca «p.m..»; defecto D-1 de la Fase D).
export function endSentence(text: string) {
  return text.endsWith('.') ? text : `${text}.`;
}

export function cloudTime(value: string | number, timezone: string) {
  const date = new Date(value);
  try {
    return new Intl.DateTimeFormat('es-MX', {
      timeStyle: 'short',
      timeZone: timezone || undefined,
    }).format(date);
  } catch {
    return new Intl.DateTimeFormat('es-MX', { timeStyle: 'short' }).format(date);
  }
}

export const cloudAutoTexts = {
  title: 'Conexión automática',
  checking: 'Revisando con ADEL POS Cloud si esta sucursal puede conectarse sola…',
  failedFallback: 'No se pudo consultar ADEL POS Cloud.',
  // Los tres botones que vinculan (guía 1 bis.4). Mientras vinculan, «Conectando…».
  connect: 'Aceptar y conectar',
  recover: 'Recuperar la conexión',
  replace: 'Pedir el cambio',
  connecting: 'Conectando…',
  recheck: 'Volver a revisar',
  rechecking: 'Revisando…',
  useKey: 'Usar una clave de conexión',
  refreshLicense: 'Buscar actualización',
  refreshingLicense: 'Buscando…',
  licenseRefreshed: 'Licencia consultada: tiene la información más reciente.',
  licenseRefreshFailed: 'No se pudo buscar la actualización de la licencia.',
  licenseRefreshNoPermission:
    'Pide a quien administra la licencia que busque su actualización en Configuración › Licencia.',
  replacementExpired: 'La aprobación del cambio venció sin usarse.',
  serverIdLabel: 'Código de esta computadora',
  serverIdHint:
    'Así aparece esta computadora en el panel del administrador de ADEL POS Cloud, para que apruebe el cambio de esta y no de otra.',
  // Después de una acción, lo que se mostraba ya no es lo último de la nube: «Volver a revisar» consulta enseguida.
  afterRequested:
    'Ya pediste el cambio. Presiona «Volver a revisar» para ver si el administrador lo aprobó.',
  afterRejected: 'Presiona «Volver a revisar» para ver lo que dice ahora ADEL POS Cloud.',
  afterRefreshed:
    'Presiona «Volver a revisar» para consultar otra vez con la licencia actualizada.',
  afterUnlinked:
    'Esta computadora ya no está conectada a la otra sucursal. Presiona «Volver a revisar» para conectarla aquí.',
  // Etapa N3.1: después de branch_mismatch, la consulta nueva ya está a la vista; hay que aceptar otra vez.
  branchChanged:
    'La sucursal cambió desde que revisaste. Revisa a dónde se conectará esta computadora antes de aceptar.',
  // «Desconectar» con installation_linked_elsewhere (N3-D13): solo en la nube; aquí no había nada conectado.
  unlinkElsewhereTitle: 'Desconectar esta computadora',
  unlinkedElsewhere: 'Esta computadora se desconectó de la otra sucursal en ADEL POS Cloud.',
  unlinkedElsewhereAlready: 'ADEL POS Cloud ya tenía desconectada esta computadora.',
  // El aviso de la pantalla principal (§3.3 y N3-D9).
  homeNoticeLabel: 'Aviso de Reportes en línea',
  homeNoticeTitle: 'Tu sucursal ya puede conectarse a Reportes en línea',
  homeNoticeDescription:
    'Abre Reportes en línea para ver a qué cuenta y sucursal se conectaría. No se conecta hasta que aceptes el aviso.',
  homeNoticeOpen: 'Abrir Reportes en línea',
  homeNoticeClose: 'Cerrar',
} as const;

export function cloudAutoActionLabel(intent: CloudAutoIntent) {
  if (intent === 'recover') return cloudAutoTexts.recover;
  if (intent === 'replace') return cloudAutoTexts.replace;
  return cloudAutoTexts.connect;
}

// N3-D23: el botón es la aceptación; si su nombre no dice «Aceptar», una línea debajo del aviso lo dice.
export function cloudAutoAcceptLine(intent: CloudAutoIntent) {
  return intent === 'connect'
    ? null
    : `Al presionar «${cloudAutoActionLabel(intent)}» aceptas este aviso.`;
}

export function cloudRecheckAtText(value: string | number, timezone: string) {
  return endSentence(`Podrás volver a revisar a las ${cloudTime(value, timezone)}`);
}

export function cloudBusyUntilText(value: number, timezone: string) {
  return endSentence(
    `ADEL POS Cloud pidió esperar: podrás intentarlo de nuevo a las ${cloudTime(value, timezone)}`,
  );
}

export function cloudUnlinkElsewhereConfirm(name: string) {
  return name
    ? `Esta computadora dejará de estar conectada a ${name} en ADEL POS Cloud. Los datos que ya subieron se quedan en la nube.`
    : 'Esta computadora dejará de estar conectada a la otra sucursal en ADEL POS Cloud. Los datos que ya subieron se quedan en la nube.';
}

// Un renglón de texto, con el destino en negritas si lo nombra.
export interface CloudPhrase {
  text: string;
  name?: string;
  tail?: string;
}

// Cómo dejar que la clave se use (guía 1 bis.3): a la vista si el estado no tiene botones propios, detrás de «Usar
// una clave de conexión» si los tiene, o nada si Go dice que la clave lleva al mismo rechazo (`link_code: false`).
export type CloudKeyPath = 'direct' | 'alternative' | 'none';

export interface CloudAutoView {
  // Si el estado tiene algo propio que mostrar (con unsupported y not_applicable, solo la clave, como la N2).
  own: boolean;
  lines: CloudPhrase[];
  // El aviso con destino, con el botón que vincula.
  action: { intent: CloudAutoIntent; label: string; name: string } | null;
  // El código de esta computadora (solo con la solicitud pendiente: §3.2 y §3.4).
  serverID: string | null;
  recheck: boolean;
  refresh: boolean;
  unlinkElsewhere: boolean;
  key: CloudKeyPath;
}

// Con estos errores de la consulta se puede volver a revisar (red, 5xx o rate_limited); con los del programa, no.
const recheckableErrors = new Set(['CLOUD_UNREACHABLE', 'CLOUD_UNAVAILABLE', 'CLOUD_BUSY']);

function dateOrEmpty(value: string | null | undefined, timezone: string) {
  return value ? licenseDate(value, timezone) : '';
}

// cloudAutoView es lo que muestra la pantalla con cada estado (la tabla de la Fase 0, §4).
export function cloudAutoView(check: CloudAutoCheck, timezone: string): CloudAutoView {
  const name = check.target ? cloudTargetName(check.target) : '';
  const message: CloudPhrase[] = check.message ? [{ text: check.message }] : [];
  const replacementTarget: CloudPhrase[] = name
    ? [
        {
          text: 'Si el administrador lo aprueba, esta computadora reemplazará a la que está conectada a ',
          name,
          tail: '.',
        },
      ]
    : [];
  let lines: CloudPhrase[] = [];
  let recheck = false;
  let refresh = false;
  let unlinkElsewhere = false;
  let serverID: string | null = null;
  let own = true;
  switch (check.state) {
    case 'ready':
      lines = [
        { text: 'Tu sucursal está lista para conectarse a Reportes en línea: ', name, tail: '.' },
      ];
      break;
    case 'ready_replacing':
      lines = [
        {
          text: 'El administrador aprobó conectar esta computadora a ',
          name,
          tail: ' en lugar de la que estaba conectada. Esa computadora dejará de enviar datos.',
        },
      ];
      break;
    case 'already_linked':
      lines = [{ text: 'Esta computadora ya está conectada a ', name, tail: ' en la nube.' }];
      break;
    case 'replacement_available':
      lines = [...message, ...replacementTarget];
      break;
    case 'replacement_rejected': {
      const decided = dateOrEmpty(check.replacement?.decided_at, timezone);
      lines = [
        ...message,
        {
          text: decided
            ? endSentence(`El administrador rechazó el cambio el ${decided}`)
            : 'El administrador rechazó el cambio.',
        },
        ...replacementTarget,
      ];
      break;
    }
    case 'replacement_expired':
      lines = [...message, { text: cloudAutoTexts.replacementExpired }, ...replacementTarget];
      break;
    case 'replacement_pending': {
      const requested = dateOrEmpty(check.replacement?.requested_at, timezone);
      lines = [
        ...message,
        {
          text: requested
            ? endSentence(`Pediste el cambio el ${requested}`)
            : 'Ya pediste el cambio.',
        },
      ];
      serverID = check.server_id || null;
      recheck = true;
      break;
    }
    case 'branch_not_ready':
      lines = message;
      recheck = true;
      break;
    case 'cloud_inactive':
      lines = message;
      refresh = true;
      recheck = true;
      break;
    case 'license_invalid':
      lines = message;
      refresh = true;
      break;
    case 'linked_elsewhere':
      lines = [
        ...message,
        ...(check.elsewhere
          ? [
              {
                text: 'Esta computadora está conectada a ',
                name: cloudTargetName(check.elsewhere),
                tail: '.',
              },
            ]
          : []),
      ];
      unlinkElsewhere = true;
      break;
    case 'failed':
      lines = [{ text: check.error?.message || check.message || cloudAutoTexts.failedFallback }];
      recheck = recheckableErrors.has(check.error?.code ?? '');
      break;
    case 'unsupported':
    case 'not_applicable':
      own = false;
      break;
    default:
      // account_suspended, auto_link_disabled, rejected_other y un estado que este escritorio no conoce: el texto
      // de la nube (sin él no hay nada propio que decir).
      lines = message;
      own = lines.length > 0;
  }
  const action =
    check.intent && name
      ? { intent: check.intent, label: cloudAutoActionLabel(check.intent), name }
      : null;
  const ownButtons = action !== null || recheck || refresh || unlinkElsewhere;
  let key: CloudKeyPath = 'none';
  if (check.link_code) {
    key = ownButtons && own ? 'alternative' : 'direct';
  }
  return { own, lines, action, serverID, recheck, refresh, unlinkElsewhere, key };
}

// --- El aviso de la pantalla principal (§3.3, N3-D9) -----------------------------------------------------------------

// Se vuelve a leer cada 60 s mientras se ve la pantalla de inicio: es local (GET cloud/auto-check no llama a la nube).
export const cloudHomeNoticeInterval = 60_000;

// El cierre se recuerda en esta computadora por usuario y por revisión de la licencia: vuelve con la siguiente.
export function cloudHomeNoticeKey(
  userID: string,
  notice: { license_id: string; license_revision: number },
) {
  return `adel-cloud-auto-notice:${userID}:${notice.license_id}:${notice.license_revision}`;
}

export function cloudHomeNoticeClosed(key: string) {
  try {
    return window.localStorage.getItem(key) === '1';
  } catch {
    return false;
  }
}

export function rememberCloudHomeNoticeClosed(key: string) {
  try {
    window.localStorage.setItem(key, '1');
  } catch {
    // Sin almacén, el aviso vuelve a aparecer: no se pierde nada.
  }
}

// --- Operaciones de la conexión automática (N3-D4, N3-D10) ----------------------------------------------------------

export function readCloudAutoStatus() {
  return api<CloudAutoStatus>('cloud_auto_status');
}

// checkCloudAuto es la consulta: Go la hace una a la vez y reutiliza la respuesta (N3-D6).
export function checkCloudAuto(address: string) {
  return api<CloudAutoCheck>('cloud_auto_check', { body: { address } });
}

// autoLinkCloud es cualquiera de los tres botones: siempre con el aviso aceptado y su versión, la intención y el destino
// que vio la persona (N3-D5, N3-D23), con el `branch_id` de esa consulta (etapa N3.1; sin él solo si la nube no lo dio).
// Responde el estado local, como linkCloud.
export function autoLinkCloud(address: string, intent: CloudAutoIntent, target: CloudAutoTarget) {
  return api<CloudStatus>('cloud_auto_link', {
    body: {
      address,
      intent,
      notice_accepted: true,
      notice_version: cloudNoticeVersion,
      target: {
        ...(target.branch_id ? { branch_id: target.branch_id } : {}),
        account_name: target.account_name,
        branch_name: target.branch_name,
      },
    },
  });
}

// unlinkCloudElsewhere es «Desconectar» con installation_linked_elsewhere (N3-D13): la vinculación de esta computadora
// con otra sucursal se cierra en la nube, sin tocar nada aquí.
export function unlinkCloudElsewhere(address: string) {
  return api<CloudUnlinkResult>('cloud_unlink', {
    body: { confirmed: true, elsewhere: true, address },
  });
}
