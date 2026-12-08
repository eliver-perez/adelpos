// Package contract es el contrato v1 de ADEL POS Cloud dentro del servidor de AD-EL POS (etapa N1, Fase A):
// contracts/nube/v1/CONTRATO_NUBE_ADEL_POS.md, con las decisiones de docs/nube/INTEGRACION.md.
//
// Reúne todo lo que el envío necesita del contrato y que no depende de la red:
//
//   - los tipos de registro, leídos de la copia embebida de record-types.json (recordtypes.go);
//   - el serializador único, de lista blanca (serializer.go y values.go): cada registro se arma solo con las
//     columnas de su tipo y con los formatos de la sección 2.4, leyendo la base por llave o por páginas;
//   - el sobre del lote y su codificación determinista (batch.go), comprobado con las mismas reglas que la nube;
//   - la revisión del contenido de un registro, como la hace la nube (check.go);
//   - los dos mensajes que se firman, la clave de conexión y el host (messages.go y linkcode.go);
//   - los formatos básicos (encoding.go y decimal.go) y la diferencia de hora (clock.go).
//
// La firma no está aquí: la hace licensing.(*Manager).SignCloud, para que la llave privada nunca salga del paquete
// de licencias.
//
// El código toma como modelo la referencia del contrato (contracts/nube/v1/reference), que es otro módulo de Go y no
// se importa. Si este código y el contrato difieren, manda el contrato.
package contract

// ContractVersion es la versión del contrato que implementa este paquete (contracts/nube/ORIGEN.md).
const ContractVersion = "1.0.0"

// SchemaVersion es el valor de «schema_version» en cada lote (contrato, sección 8.1).
const SchemaVersion = "1.0"
