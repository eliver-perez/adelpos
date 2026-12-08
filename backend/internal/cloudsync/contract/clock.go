package contract

// La hora (contrato, sección 14). La hora del punto de venta va dentro de lo que firma; la nube la compara con la
// suya y responde el objeto «clock». Es solo un aviso: nunca rechaza nada, y AD-EL POS no usa la hora de la nube para
// su licencia ni para nada más (guía, sección 2).

import "time"

// DefaultClockWarningSeconds es el umbral por omisión del aviso: 24 horas. La nube lo puede configurar; el punto de
// venta sigue el «warning» que le responde.
const DefaultClockWarningSeconds = 86400

// ClockWarningMessage es lo que muestra el punto de venta cuando la nube responde «warning: true» (sección 14).
const ClockWarningMessage = "La fecha u hora de esta computadora está mal. Corrígela para que tus reportes en línea sean correctos."

// Clock es el objeto «clock» de las respuestas de vincular, estado, licencia y lotes.
type Clock struct {
	// POSTime es la hora que firmó el punto de venta, y ServerTime la de la nube al recibir la petición.
	POSTime    string `json:"pos_time"`
	ServerTime string `json:"server_time"`
	// SkewSeconds es la hora del punto de venta menos la de la nube, en segundos enteros (positiva si el punto de
	// venta va adelantado).
	SkewSeconds int64 `json:"skew_seconds"`
	// Warning es verdadero si el valor absoluto de SkewSeconds pasa del umbral.
	Warning bool `json:"warning"`
}

// ClockSkew calcula la diferencia de hora como la nube: la hora del punto de venta menos la de la nube, en segundos
// enteros con la fracción descartada (hacia cero), y el aviso solo si su valor absoluto es **mayor** que el umbral
// (con exactamente el umbral todavía no hay aviso).
func ClockSkew(posTime time.Time, serverTime time.Time, thresholdSeconds int64) (skewSeconds int64, warning bool) {
	skewSeconds = int64(posTime.Sub(serverTime) / time.Second)
	absolute := skewSeconds
	if absolute < 0 {
		absolute = -absolute
	}
	return skewSeconds, absolute > thresholdSeconds
}
