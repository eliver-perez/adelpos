// Package records arma los tres registros que no copian una tabla (etapa N1, Fase D; contrato de la nube §10 y §12,
// guía de integración §11 y §12): unit_cancellation (una por unidad cancelada), open_accounts (la foto de las cuentas
// abiertas) y ledger_checkpoint (el corte de control), y dice cuándo toca cada corte.
//
// Reglas del paquete:
//
//   - Solo lee, con la pgx.Tx que recibe: la transacción REPEATABLE READ READ ONLY del envío. Así cada registro se arma
//     en la misma instantánea que el resto del lote (guía 4.2, paso 3) y el corte cuenta exactamente lo enviado hasta
//     ese punto (contrato §12.3). No toma ningún candado, no escribe y no llama a la red: ninguna venta lo espera.
//   - «data» se escribe solo con (*contract.RecordType).EncodeData, la lista blanca del contrato (guía 4.3, C16): las
//     columnas exactas del tipo, en su orden y con su formato. Un campo opcional que de verdad no existe va en null,
//     nunca inventado.
//   - Los datos salen de las mismas fuentes que los reportes de AD-EL POS, para que la nube y el punto de venta digan lo
//     mismo: la receta del libro de ventas (payments/recognition.go) para el producto, la historia de las
//     cancelaciones (app.cancellation_lines, Fase B) o la receta de «Modificaciones de cantidades»
//     (reports/cancellations.go) para el evento y la mesa, payments.AccountStandingSQL para los importes de una cuenta
//     abierta y las reglas de «En curso» (reports/sales_progress.go) para «Reabierta» y «Pagada sin entregar».
//   - No importa engine ni cloudsync: el motor (Fase C) lo usa, nunca al revés.
package records
