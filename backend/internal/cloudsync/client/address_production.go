//go:build adelpos_production

package client

// Compilación de producción (con la etiqueta adelpos_production, la misma regla que licensing/trust_production.go): la
// nube de producción todavía no existe, así que no hay dirección por omisión (RESPUESTAS §3.6). Nunca es la del entorno
// de pruebas: vincular pide escribir la dirección.

// DefaultAddress es vacía hasta que exista la nube de producción.
const DefaultAddress = ""

// plainLoopbackAllowed: una versión de producción solo habla https, nunca con la nube local de pruebas.
const plainLoopbackAllowed = false
