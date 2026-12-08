package records

// Cuándo toca cada corte de control (contrato §12.3, guía §11). Hay tres:
//
//   - el diario: en el primer ciclo de envío después de la hora de inicio del día del restaurante
//     (inventory_settings.operating_day_cutoff, en la zona establishment.timezone) más un retraso fijo por instalación
//     de 0 a 119 minutos, calculado con su server_id. Así cada restaurante manda su corte siempre a la misma hora, y
//     los de todos quedan repartidos en dos horas;
//   - el de la carga inicial, al terminar la carga de cada época (lo decide el motor, con sus dos condiciones);
//   - el de arranque, si el último corte tiene más de 24 horas (la computadora estaba apagada a la hora del diario).
//
// Mientras la carga inicial no termina no se calcula ningún corte: eso también lo decide el motor.

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"time"

	"github.com/jackc/pgx/v5"
	"local/ad-el-pos/server/internal/businessday"
)

// dailyOffsetSpread es el ancho de la ventana en que se reparten los cortes diarios: 120 minutos.
const dailyOffsetSpread = 120

// startupCheckpointAge es la edad del último corte a partir de la cual se manda el de arranque.
const startupCheckpointAge = 24 * time.Hour

// DailyOffset es el retraso fijo del corte diario de una instalación, de 0 a 119 minutos: los primeros 4 bytes del
// SHA-256 del server_id, como entero sin signo (big endian), módulo 120. Es la fórmula de la guía §11 y del simulador
// de la nube (tools/pos-simulator, dailyCheckpointDelay). La nube no la comprueba.
func DailyOffset(serverID string) time.Duration {
	sum := sha256.Sum256([]byte(serverID))
	minutes := binary.BigEndian.Uint32(sum[:4]) % dailyOffsetSpread
	return time.Duration(minutes) * time.Minute
}

// DailyCheckpointDue dice si toca el corte diario: si el último corte (lastAt; cero si nunca hubo) es anterior al
// momento del corte diario más reciente que ya pasó (dailyMoment). La hora de inicio del día y la zona se leen en la
// instantánea de tx, con businessday.Load, la misma definición del día que usan reportes, inventario y respaldos.
//
// Un corte de otra clase (el de la carga inicial o el de arranque) tomado después de ese momento cuenta como el de ese
// día: así sale uno al día y no dos seguidos.
func DailyCheckpointDue(ctx context.Context, tx pgx.Tx, serverID string, lastAt, now time.Time) (bool, error) {
	config, err := businessday.Load(ctx, tx)
	if err != nil {
		return false, err
	}
	return dailyDue(config, serverID, lastAt, now), nil
}

// dailyDue es la regla de DailyCheckpointDue con la configuración ya leída.
func dailyDue(config businessday.Config, serverID string, lastAt, now time.Time) bool {
	if lastAt.IsZero() {
		return true
	}
	return lastAt.Before(dailyMoment(config, serverID, now))
}

// dailyMoment es el momento del corte diario más reciente que ya llegó: el inicio del día comercial de now más el
// retraso fijo de la instalación, o el del día comercial anterior si el de hoy todavía no llega (por ejemplo a las
// 05:30 con inicio a las 05:00 y 107 minutos de retraso). El inicio del día respeta los cambios de horario
// (businessday.CutoffInstant) y el retraso se suma como duración.
func dailyMoment(config businessday.Config, serverID string, now time.Time) time.Time {
	offset := DailyOffset(serverID)
	day := config.DayOf(now).Date
	moment := config.Start(day).Add(offset)
	if moment.After(now) {
		moment = config.Start(day.AddDate(0, 0, -1)).Add(offset)
	}
	return moment
}

// StartupCheckpointDue dice si toca el corte de arranque: al arrancar, si el último corte tiene más de 24 horas (o si
// nunca hubo uno).
func StartupCheckpointDue(lastAt, now time.Time) bool {
	if lastAt.IsZero() {
		return true
	}
	return now.Sub(lastAt) > startupCheckpointAge
}
