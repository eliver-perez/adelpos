# AD-EL POS — ETAPA N3.1: IDENTIFICADOR DE LA SUCURSAL (CONTRATO 1.1.1)

Se ejecuta **en la Mac**, sobre `main`.

- **Parte de:** servidor 0.22.0 (esquema 35, con la N3). Confirma los valores reales en `config/product.json`.
- **Al terminar:** servidor **0.22.1** con su `.pkg`. Android no cambia.

**Contenido:** etapa corta. AD-EL POS adopta el contrato **1.1.1**, que agrega el identificador de la sucursal a la conexión automática. Así el destino se confirma por `branch_id` y no por el nombre, como pidió la N3.

**El contrato manda:** `contracts/v1/CAMBIOS.md` §10; el contrato §5 bis.3, 5 bis.5, 5 bis.6, 5 bis.7, 7.2 y 17.5; la guía §1 bis.2 a 1 bis.5 y 16.5.

---

## 0. FORMA DE TRABAJO

- Rama **`etapa-n3-1`** desde `main`. Las especificaciones en `docs/etapas/` son de solo lectura.
- **Un agente, sin subagentes ni emuladores.**
- **Revisor independiente** solo para la regla de §2: nunca se vincula a una sucursal distinta de la que la persona aceptó.
- **La regresión,** una sola vez, al final, fuera de la franja de 00:00 a 05:00. Con las suites de `cloudsync`, `licensing`, la pantalla y la nube local; la completa solo si se tocó código compartido.
- **Autonomía:** `CLAUDE.md` §0. Las pruebas automáticas no llaman a servidores reales. La nube local, en sus propios puertos (no el 55710 del propietario).
- **Paradas:** la prueba real de §3, si el propietario la quiere, e instalar el `.pkg`.

### Verificación

1. **Clona la nube** fuera de AD-EL POS, en la etiqueta **`v1.1.1`**:
   - commit `be5509b94830fe3e7134178f4a92ca1e2641e2e6`;
   - SHA-256 de `contracts/v1/CONTRATO_NUBE_ADEL_POS.md`: `431519116899bde24acb97e002a16d277e62d30d7360e3d2396428be44588efb`.
   - Si no coinciden, para y avisa.
2. Corre `cd contracts/v1/reference && go test ./...`.
3. Revisa el cambio exacto: `git diff v1.1.0 v1.1.1 -- contracts/v1/`. Solo debe agregar `branch_id`, `expected_branch_id` y `branch_mismatch`. Los mensajes firmados y `auto_link_proofs` no cambian.
4. Comprueba que la etiqueta **`v1.1.0` sigue apuntando** a `01a39b761fea6fea00285164991a99ab4fc1b784`, la que usó la N3.

---

## 1. CONTRATO Y CLIENTE

- **Copia** `contracts/v1/` de `v1.1.1` **sin cambios** sobre `contracts/nube/v1/`, y la guía sobre `docs/nube/INTEGRACION.md`. Actualiza `ORIGEN.md`, `ContractVersion` y la copia de `record-types.json`.
- **Todos los vectores** de la 1.1.1.
- **El cliente:**
  - lee `link.branch_id` en la consulta y en la respuesta 200 de la vinculación automática;
  - manda `expected_branch_id` (UUID en minúsculas) en `POST /api/v1/links/auto`;
  - entiende `409 branch_mismatch`.

---

## 2. LA REGLA

Lo que pide la nube, en todos los caminos:

1. **Guarda el `link.branch_id`** de la consulta cuyo destino se muestra.
2. **Lo manda como `expected_branch_id`** en los tres botones: «Aceptar y conectar», «Recuperar la conexión» y «Pedir el cambio». Ninguno vincula sin él.
3. **El destino se confirma por `branch_id`, no por el nombre.**
   - Con el mismo `branch_id` y otro nombre, se muestra el nombre nuevo y se sigue.
   - Quita la comparación por nombre de la N3.
4. **Con `branch_mismatch`:** se vuelve a consultar, se muestra el destino nuevo con su aviso, y no se vincula hasta que la persona acepte otra vez.
5. **La auditoría** de la vinculación guarda el `branch_id` aceptado.
6. **Contra una nube 1.1.0** (sin `branch_id` en la consulta): se cae a la regla de la N3 por nombre, para no romper la compatibilidad (contrato §17.5). Pruébalo.

---

## 3. PRUEBAS

- **Go:**
  - `expected_branch_id` en los tres botones;
  - `branch_mismatch` no vincula y obliga a aceptar de nuevo;
  - mismo `branch_id` con otro nombre;
  - una nube 1.1.0 sin `branch_id`.
- **Vitest:** el destino nuevo después de `branch_mismatch` y el nombre nuevo con el mismo `branch_id`.
- **Playwright** (Chromium y WebKit), contra la nube local:
  - renombrar la sucursal entre la consulta y el botón: se conecta y muestra el nombre nuevo;
  - cambiar la sucursal de la licencia entre la consulta y el botón: `branch_mismatch`, el destino nuevo y otra aceptación.
- **Prueba real, opcional:** solo si el propietario la pide. Una conexión automática contra `cloud.sicrat.com` con la sucursal «Pruebas», como en la N3. Requiere que el propietario active `cloud` en la licencia. Si no la pide, basta la nube local.

---

## 4. ENTREGA

- Actualiza `docs/nube/ENVIO.md`, `docs/REPORTES_EN_LINEA.md` si cambia algo para el dueño, y `CLAUDE.md`.
- **Versión** 0.22.1 y su **`.pkg`**. El propietario todavía no instaló el 0.22.0: instalará directamente este. Comprueba que no lleva llaves privadas, códigos ni archivos de prueba.
- Fusiona en `main` y haz push.
- **Entrega breve:**
  - qué cambió;
  - el resultado de la revisión y de las pruebas;
  - si `v1.1.0` sigue en su commit.
