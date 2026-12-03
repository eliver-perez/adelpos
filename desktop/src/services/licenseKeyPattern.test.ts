import { readFileSync } from 'node:fs';
import { describe, expect, it } from 'vitest';
import { formatLicenseKey, licenseKeyPatternSource, licenseKeyProblem } from './license';

// Etapa L2, Fase D (contrato §8.3 y C8; decisión D-13): el código comercial se valida al escribirlo exactamente con el
// esquema de `license_key` de contracts/licencias/v1/openapi.yaml (su `pattern` y su maxLength de 256). Solo espacios
// ASCII en los extremos y solo letras ASCII: «ſ» no es «S», y un tabulador o un espacio de no separación no son
// espacios del código.

// El `pattern` del contrato v1.1.1 (contracts/v1/openapi.yaml de la etiqueta v1.1.1, esquema ActivationRequest).
const contractPatternV111 =
  '^ *(?:[2-9A-HJKMNP-Za-hjkmnp-z]{3}-[2-9A-HJKMNP-Za-hjkmnp-z]{4}-[2-9A-HJKMNP-Za-hjkmnp-z]{4}-[2-9A-HJKMNP-Za-hjkmnp-z]{4}|[2-9A-HJKMNP-Za-hjkmnp-z]{15}) *$';

// contractFile lee la versión de la API de licencias copiada en el repositorio y el `pattern` de `license_key`, si
// lo tiene (la copia de la v1.0 no lo tenía; la Fase A de la L2 trae la v1.1.1).
function contractFile() {
  const text = readFileSync(
    new URL('../../../contracts/licencias/v1/openapi.yaml', import.meta.url),
    'utf8',
  );
  const version = /^info:\n(?: {2}.*\n)*? {2}version: '([^']+)'/m.exec(text)?.[1] ?? '';
  const property = /^ {8}license_key:\n((?: {10}.*\n| *\n)+)/m.exec(text)?.[1] ?? '';
  const pattern = /^ {10}pattern: '([^']*)'$/m.exec(property)?.[1] ?? null;
  return { version, pattern };
}

// Casos de borde del formato: válidos e inválidos, con lo que el contrato acepta y lo que no.
const samples = [
  'K7M-9R3X-6TVP-8CHD',
  'k7m-9r3x-6tvp-8chd',
  'K7M9R3X6TVP8CHD',
  ' k7m9r3x6tvp8chd ',
  '   K7M-9R3X-6TVP-8CHD',
  'K7M-9R3X-6TVP-8CHD   ',
  'UUU-UUUU-UUUU-UUUU',
  ' '.repeat(238) + 'K7M-9R3X-6TVP-8CHD',
  ' '.repeat(239) + 'K7M-9R3X-6TVP-8CHD',
  '',
  ' ',
  'K7M-9R3X-6TVP',
  'K7M-9R3X-6TVP-8CHDX',
  'K7M9-R3X6-TVP8-CHD',
  'K7M--9R3X6TVP8CHD',
  'K7M-9R3X6TVP8CHD',
  'K7M 9R3X 6TVP 8CHD',
  'K7M-9R3X-6TVP-8CH0',
  'K7M-9R3X-6TVP-8CH1',
  'K7M-9R3X-6TVP-8CHI',
  'K7M-9R3X-6TVP-8CHL',
  'K7M-9R3X-6TVP-8CHO',
  'ſ7M-9R3X-6TVP-8CHD',
  'K7M-9R3X-6TVP-8CHD\t',
  '\tK7M-9R3X-6TVP-8CHD',
  'K7M-9R3X-6TVP-8CHD ',
  '　K7M-9R3X-6TVP-8CHD',
  'K7M-9R3X-6TVP-8CHD\n',
  'K7M-9R3X-6TVP-8CHD\u0000',
  'Ｋ7M-9R3X-6TVP-8CHD',
  'K7M–9R3X–6TVP–8CHD',
];

describe('formato del código comercial (contrato §8.3, D-13)', () => {
  it('es el mismo pattern del contrato', () => {
    expect(licenseKeyPatternSource).toBe(contractPatternV111);
    const { version, pattern } = contractFile();
    if (pattern === null) {
      // Solo la copia de la API v1.0 (antes de la Fase A de la L2) no traía el formato.
      expect(version).toBe('1.0');
    } else {
      expect(pattern).toBe(licenseKeyPatternSource);
    }
  });

  it('acepta exactamente lo que acepta el pattern', () => {
    const contract = new RegExp(contractPatternV111);
    for (const sample of samples) {
      const accepted = licenseKeyProblem(sample) === null;
      // El esquema del contrato: el pattern y maxLength 256.
      expect(accepted, JSON.stringify(sample)).toBe(contract.test(sample) && sample.length <= 256);
    }
    expect(licenseKeyProblem(' k7m9r3x6tvp8chd ')).toBeNull();
    expect(licenseKeyProblem('UUU-UUUU-UUUU-UUUU')).toBeNull();
  });

  it('explica cada problema sin aceptarlo', () => {
    expect(licenseKeyProblem('ſ7M-9R3X-6TVP-8CHD')).toBe(
      'El código no usa ſ: revisa ese carácter (los códigos no llevan 0, 1, I, L ni O).',
    );
    expect(licenseKeyProblem('K7M-9R3X-6TVP-8CHD ')).toBe(
      'El código tiene un espacio que no va: son 15 letras y números en grupos de 3, 4, 4 y 4.',
    );
    expect(licenseKeyProblem('K7M 9R3X 6TVP 8CHD')).toBe(
      'El código tiene un espacio que no va: son 15 letras y números en grupos de 3, 4, 4 y 4.',
    );
    expect(licenseKeyProblem('K7M9-R3X6-TVP8-CHD')).toBe(
      'Los guiones van entre los grupos de 3, 4, 4 y 4, o se escribe sin guiones.',
    );
    expect(licenseKeyProblem('   ')).toBe(
      'Escribe el código de la licencia: 15 letras y números en grupos de 3, 4, 4 y 4.',
    );
  });

  it('al escribirlo solo pasa a mayúsculas las letras ASCII y lo envía normalizado', () => {
    expect(formatLicenseKey(' k7m 9r3x-6tvp 8chd ')).toBe('K7M-9R3X-6TVP-8CHD');
    expect(formatLicenseKey('ſ7m9r3x6tvp8chd')).toBe('ſ7M-9R3X-6TVP-8CHD');
    expect(licenseKeyProblem(formatLicenseKey('ſ7m9r3x6tvp8chd'))).toContain('no usa ſ');
    for (const sample of samples) {
      const formatted = formatLicenseKey(sample);
      if (licenseKeyProblem(formatted) === null) {
        expect(formatted, JSON.stringify(sample)).toMatch(
          /^[2-9A-HJKMNP-Z]{3}(-[2-9A-HJKMNP-Z]{4}){3}$/,
        );
      }
    }
  });
});
