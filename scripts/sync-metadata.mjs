import { readdir, readFile, unlink, writeFile } from 'node:fs/promises';
import { fileURLToPath } from 'node:url';
import path from 'node:path';
import { createRequire } from 'node:module';

const require = createRequire(new URL('../desktop/package.json', import.meta.url));
const prettier = require('prettier');

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const read = (name) => readFile(path.join(root, name), 'utf8');
const product = JSON.parse(await read('config/product.json'));
const check = process.argv.includes('--check');
const json = (value) => `${JSON.stringify(value, null, 2)}\n`;
async function output(name, value) {
  // Los archivos generados respetan el mismo formato que el código mantenido a mano.
  if (name.endsWith('.json') || name.endsWith('.html')) {
    const filepath = path.join(root, name);
    const options = await prettier.resolveConfig(filepath);
    value = await prettier.format(value, { ...options, filepath });
  }
  if (check) {
    if ((await read(name)) !== value)
      throw new Error(`Metadatos desactualizados: ${name}. Ejecuta ./scripts/dev.sh sync`);
  } else await writeFile(path.join(root, name), value);
}
for (const name of ['backend/internal/product/metadata.json', 'desktop/src/generated/product.json'])
  await output(name, json(product));
// Etapa L1 (licencias): las llaves públicas de confianza de cada entorno (config/licencias/llaves-<entorno>.json)
// se embeben en el servidor Go con go:embed, que no puede leer fuera de backend/. config/licencias/ es la
// fuente; backend/internal/licensing/ guarda la copia. Procedimiento: docs/licencias/ROTAR_LLAVES.md.
// (Etapa L2, Fase R: la llave pública del desbloqueo de soporte de la L1 se retiró; el desbloqueo de la hora es el
// archivo .unlock del panel, firmado con estas mismas llaves.)
const keyFiles = (await readdir(path.join(root, 'config/licencias')))
  .filter((name) => /^llaves-[a-z]+\.json$/.test(name))
  .sort();
for (const name of keyFiles) {
  const keys = JSON.parse(await read(`config/licencias/${name}`));
  await output(`backend/internal/licensing/${name}`, json(keys));
}
// Revisión R1 (R1-4): una copia sin su fuente (por ejemplo, una llaves-production.json huérfana, que haría compilar
// la versión de producción) hace fallar sync-check; sync la borra.
const keyCopies = (await readdir(path.join(root, 'backend/internal/licensing'))).filter((name) =>
  /^llaves-[a-z]+\.json$/.test(name),
);
for (const name of keyCopies) {
  if (keyFiles.includes(name)) continue;
  if (check)
    throw new Error(
      `Llaves sin fuente: backend/internal/licensing/${name} no está en config/licencias. Ejecuta ./scripts/dev.sh sync`,
    );
  await unlink(path.join(root, 'backend/internal/licensing', name));
}
// Etapa N1 (ADEL POS Cloud): los tipos de registro del contrato de la nube (record-types.json) se embeben en el
// servidor Go con go:embed, que no puede leer fuera de backend/. contracts/nube/v1/schemas/ es la fuente (una copia
// exacta de la nube, contracts/nube/ORIGEN.md); backend/internal/cloudsync/contract/ guarda la copia **byte por byte**:
// sin Prettier ni ningún otro cambio (una prueba de Go la compara con la fuente).
const cloudTypesSource = 'contracts/nube/v1/schemas/record-types.json';
const cloudTypesCopy = 'backend/internal/cloudsync/contract/record-types.json';
const cloudTypes = await readFile(path.join(root, cloudTypesSource));
if (check) {
  let current = null;
  try {
    current = await readFile(path.join(root, cloudTypesCopy));
  } catch {
    current = null;
  }
  if (current === null || !current.equals(cloudTypes)) {
    throw new Error(`Metadatos desactualizados: ${cloudTypesCopy}. Ejecuta ./scripts/dev.sh sync`);
  }
} else {
  await writeFile(path.join(root, cloudTypesCopy), cloudTypes);
}
await output(
  'desktop/src/generated/connection.json',
  json(JSON.parse(await read('config/terminal.development.json'))),
);
const tauri = JSON.parse(await read('desktop/src-tauri/tauri.conf.json'));
tauri.productName = product.name;
tauri.version = product.version;
tauri.identifier = product.bundle_id;
tauri.app.windows[0].title = product.name;
await output('desktop/src-tauri/tauri.conf.json', json(tauri));
const pkg = JSON.parse(await read('desktop/package.json'));
pkg.name = `${product.technical_id}-desktop`;
pkg.version = product.version;
await output('desktop/package.json', json(pkg));
const cargo = (await read('desktop/src-tauri/Cargo.toml'))
  .replace(/^name = ".*"/m, `name = "${product.technical_id}-desktop"`)
  .replace(/^version = ".*"/m, `version = "${product.version}"`);
await output('desktop/src-tauri/Cargo.toml', cargo);
await output(
  'desktop/index.html',
  (await read('desktop/index.html')).replace(
    /<title>.*<\/title>/,
    `<title>${product.name}</title>`,
  ),
);
console.log(check ? 'Metadatos coherentes.' : 'Metadatos sincronizados desde config/product.json.');
