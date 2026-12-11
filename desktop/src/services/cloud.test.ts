import { readFileSync } from 'node:fs';
import { describe, expect, it, vi } from 'vitest';
import {
  cloudFunctionText,
  cloudNoticeLead,
  cloudNoticeRest,
  cloudNoticeText,
  cloudNoticeVersion,
  cloudTexts,
  formatLinkCode,
  historyText,
  linkCodeProblem,
  normalizeLinkCode,
} from './cloud';
import { licenseDate } from './license';

vi.mock('@tauri-apps/api/core', () => ({ invoke: vi.fn(), isTauri: () => true }));

// Etapa N2 (Fase A): lo que la pantalla «Reportes en línea» decide sin la nube: la clave de conexión (contrato 5.1, con
// los vectores del contrato), el aviso con su versión (N2-D2) y los textos de la función en la nube (N2-D7).

interface LinkCodeVector {
  name: string;
  input: string;
  valid: boolean;
  normalized: string | null;
  display: string | null;
}

// Los vectores de la normalización de la clave, de la copia exacta del contrato (contracts/nube/v1).
function linkCodeVectors(): LinkCodeVector[] {
  const text = readFileSync(
    new URL('../../../contracts/nube/v1/fixtures/vectors.json', import.meta.url),
    'utf8',
  );
  return (JSON.parse(text) as { link_code_normalization: LinkCodeVector[] })
    .link_code_normalization;
}

describe('la clave de conexión (contrato 5.1)', () => {
  it('normaliza exactamente como los vectores del contrato', () => {
    const vectors = linkCodeVectors();
    expect(vectors.length).toBeGreaterThanOrEqual(17);
    expect(vectors.some((vector) => vector.valid)).toBe(true);
    expect(vectors.some((vector) => !vector.valid)).toBe(true);
    for (const vector of vectors) {
      expect(normalizeLinkCode(vector.input), vector.name).toBe(vector.normalized);
    }
  });

  it('al escribirla la muestra como la nube (CLD-XXXX-XXXX-XXXX) sin cambiar si es válida', () => {
    for (const vector of linkCodeVectors()) {
      const formatted = formatLinkCode(vector.input);
      expect(normalizeLinkCode(formatted), vector.name).toBe(vector.normalized);
      expect(linkCodeProblem(formatted) === null, vector.name).toBe(vector.valid);
      expect(linkCodeProblem(vector.input) === null, vector.name).toBe(vector.valid);
      if (vector.valid) {
        expect(formatted, vector.name).toBe(vector.display);
      }
    }
  });

  it('la tabla del contrato: minúsculas, espacios y O, I y L corregidas solo después del prefijo', () => {
    expect(normalizeLinkCode('CLD-7K9M-2XQ4-HT6B')).toBe('CLD7K9M2XQ4HT6B');
    expect(normalizeLinkCode('cld 7k9m 2xq4 ht6b')).toBe('CLD7K9M2XQ4HT6B');
    expect(normalizeLinkCode('CLD-O1IL-0000-0000')).toBe('CLD011100000000');
    expect(normalizeLinkCode('CLD-7K9M-2XQ4-HT6U')).toBeNull();
    expect(normalizeLinkCode('C1D-7K9M-2XQ4-HT6B')).toBeNull();
    expect(formatLinkCode('cld o1il 0000 0000')).toBe('CLD-0111-0000-0000');
    // Lo que se escribe a medias se ordena igual.
    expect(formatLinkCode('c')).toBe('C');
    expect(formatLinkCode('cld')).toBe('CLD');
    expect(formatLinkCode('cld-')).toBe('CLD');
    expect(formatLinkCode('cld7')).toBe('CLD-7');
    expect(formatLinkCode('cld7k9m2')).toBe('CLD-7K9M-2');
    // Lo que sobra queda pegado al último grupo, para decir que sobra.
    expect(formatLinkCode('CLD7K9M2XQ4HT6BBB')).toBe('CLD-7K9M-2XQ4-HT6BBB');
    // Solo se pasan a mayúsculas las letras a–z: «ñ» no es «Ñ» ni es válida.
    expect(formatLinkCode('cld-7k9m-2xq4-ht6ñ')).toBe('CLD-7K9M-2XQ4-HT6ñ');
  });

  it('dice qué le falta sin llamar a la nube', () => {
    expect(linkCodeProblem('')).toBe('Escribe la clave de conexión: CLD y 12 letras y números.');
    expect(linkCodeProblem('CLD-7K9M')).toBe('Faltan 8 caracteres.');
    expect(linkCodeProblem('CLD-7K9M-2XQ4-HT6')).toBe('Falta 1 carácter.');
    expect(linkCodeProblem('CLD-7K9M-2XQ4-HT6BB')).toBe(
      'La clave tiene caracteres de más: son CLD y 12 letras y números.',
    );
    expect(linkCodeProblem('C1D-7K9M-2XQ4-HT6B')).toBe('La clave empieza con CLD.');
    expect(linkCodeProblem('X')).toBe('La clave empieza con CLD.');
    expect(linkCodeProblem('CLD-7K9M-2XQU-HT6B')).toBe('La clave no usa U: revisa ese carácter.');
    expect(linkCodeProblem('CLD-7K9M_2XQ4-HT6B')).toBe('La clave no usa _: revisa ese carácter.');
    expect(linkCodeProblem('CLD-7K9M-2XQ4-HT6B')).toBeNull();
    expect(linkCodeProblem('cld 7k9m 2xq4 ht6b')).toBeNull();
  });
});

// --- El aviso -------------------------------------------------------------------------------------------------------

// Cada versión publicada del aviso con su texto exacto. Go audita la versión con la aceptación (N2-D2), así que un
// texto nuevo lleva una versión nueva: se agrega aquí su par y la versión anterior se queda como estaba.
const publishedNotices: Record<string, string> = {
  '1':
    'Al conectar esta sucursal, sus datos se guardan en ADEL POS Cloud para que puedas consultar tus reportes desde ' +
    'cualquier lugar: ventas, cobros, cortes de caja, cancelaciones, inventario, y las cuentas con el nombre, el ' +
    'teléfono y las notas del cliente cuando se capturan, además de las indicaciones de preparación de los productos. ' +
    'Solo tú y los usuarios que des de alta en ADEL POS Cloud pueden verlos. Puedes desconectar la sucursal cuando ' +
    'quieras; los datos que ya subieron se conservan en la nube.',
};

// El aviso de la especificación de la N2 (§1.2), sin las marcas de Markdown.
function specificationNotice() {
  const text = readFileSync(
    new URL('../../../docs/etapas/ETAPA_N2_NUBE_PANTALLA.md', import.meta.url),
    'utf8',
  );
  const section = text.slice(text.indexOf('### 1.2 Sin vincular'), text.indexOf('### 1.3'));
  const quote = section
    .split('\n')
    .filter((line) => line.startsWith('> '))
    .map((line) => line.slice(2))
    .join(' ');
  return quote.replace(/\*\*/g, '').trim();
}

describe('el aviso antes de conectar (§1.2, N2-D2)', () => {
  it('el texto mostrado es el publicado con su versión: cambiarlo obliga a subir la versión', () => {
    expect(cloudNoticeVersion).toMatch(/^[A-Za-z0-9._-]{1,32}$/);
    expect(publishedNotices[cloudNoticeVersion]).toBe(cloudNoticeText);
    expect(cloudNoticeLead + cloudNoticeRest).toBe(cloudNoticeText);
  });

  it('la versión 1 es el texto de la especificación, tal cual (P1)', () => {
    expect(specificationNotice()).toBe(publishedNotices['1']);
  });
});

// --- Textos ---------------------------------------------------------------------------------------------------------

const timezone = 'America/Monterrey';

describe('textos de la pantalla (N2-D7)', () => {
  it('la función en la nube, por su motivo y con las fechas de la pantalla «Licencia»', () => {
    const until = '2026-12-16T06:30:00Z';
    const graceEnds = '2026-12-21T06:30:00Z';
    const cloud = (reason: string, active: boolean) => ({
      active,
      reason,
      until,
      grace_ends_at: graceEnds,
    });
    expect(cloudFunctionText(cloud('active', true), timezone)).toBe(
      `Activa hasta el ${licenseDate(until, timezone)}`,
    );
    expect(cloudFunctionText(cloud('active', true), timezone)).toMatch(
      /^Activa hasta el 16 de diciembre de 2026/,
    );
    expect(cloudFunctionText({ ...cloud('active', true), until: null }, timezone)).toBe('Activa');
    expect(cloudFunctionText(cloud('grace', true), timezone)).toBe(
      `Activa en su tolerancia, hasta el ${licenseDate(graceEnds, timezone)}`,
    );
    expect(cloudFunctionText(cloud('expired', false), timezone)).toBe(
      `No activa: venció el ${licenseDate(graceEnds, timezone)}`,
    );
    expect(cloudFunctionText(cloud('not_in_features', false), timezone)).toBe(
      'No activa: la licencia no incluye Reportes en línea',
    );
    for (const reason of [
      'license_expired',
      'license_revoked',
      'without_terms',
      'malformed_terms',
      'license_missing',
    ]) {
      expect(cloudFunctionText(cloud(reason, false), timezone)).toMatch(/^No activa: /);
    }
    // Un motivo que este escritorio no conoce (una versión 1.x posterior de la nube): solo activa o no.
    expect(cloudFunctionText(cloud('otro_motivo', true), timezone)).toBe('Activa');
    expect(cloudFunctionText(cloud('otro_motivo', false), timezone)).toBe('No activa');
    expect(cloudFunctionText(null, timezone)).toBe('Sin respuesta de ADEL POS Cloud todavía');
  });

  it('el avance del historial: «Subiendo historial: N %» y «Historial completo»', () => {
    const history = { started: true, sent_records: 45, total_records: 100, complete: false };
    expect(historyText({ ...history, percent: 45 })).toBe('Subiendo historial: 45 %');
    expect(historyText({ ...history, complete: true, percent: 100 })).toBe('Historial completo');
    expect(historyText({ ...history, started: false, percent: 0 })).toBe(
      'Preparando el historial para subirlo',
    );
  });

  it('ningún texto fijo dice «época», «lote», «flujo» ni «cuarentena», ni está en inglés', () => {
    const forbidden =
      /\b(épocas?|lotes?|flujos?|cuarentenas?|epoch|batch(es)?|stream|quarantine|link_code|cloud_|sequence)\b/i;
    for (const [key, value] of Object.entries(cloudTexts)) {
      expect(value, key).not.toMatch(forbidden);
    }
    expect(cloudNoticeText).not.toMatch(forbidden);
  });
});
