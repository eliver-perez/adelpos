//go:build !adelpos_production

package client

// Compilación de desarrollo (sin la etiqueta adelpos_production, la misma regla que licensing/trust_development.go): la
// nube del entorno «test». Es la que generan hoy el .pkg de macOS y el instalador de Windows.

// DefaultAddress es la dirección de ADEL POS Cloud por omisión en esta compilación (sin /api/v1: NormalizeBaseURL lo
// agrega). Hoy cloud.sicrat.com es el entorno «test» (contrato 3.2).
const DefaultAddress = "https://cloud.sicrat.com"

// plainLoopbackAllowed permite http solo en una dirección de loopback: la nube local de pruebas (contrato 2.1).
const plainLoopbackAllowed = true
