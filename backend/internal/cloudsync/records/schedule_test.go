package records

import (
	"testing"
	"time"

	"local/ad-el-pos/server/internal/businessday"
)

// El retraso fijo con los ejemplos del simulador de la nube (tools/pos-simulator/sim/epoch_test.go,
// TestDailyCheckpointClock): los primeros 4 bytes del SHA-256 del server_id, módulo 120.
func TestDailyOffsetMatchesTheCloudSimulator(t *testing.T) {
	for serverID, minutes := range map[string]int{
		"6f1c1e0a-3b5d-4c7e-9a2f-0d4b8e6c1a35": 14,
		"3e6ee9fa-e996-47f9-8059-5e9ccf483e54": 107,
		"c41d8e5a-7b2f-4093-a6d1-e8f7b0c9a2d4": 7,
	} {
		if offset := DailyOffset(serverID); offset != time.Duration(minutes)*time.Minute {
			t.Errorf("el retraso de %s debía ser de %d minutos y es de %s", serverID, minutes, offset)
		}
	}
	// Siempre de 0 a 119 minutos y en minutos exactos.
	for index := 0; index < 2000; index++ {
		offset := DailyOffset(newTestID(index))
		if offset < 0 || offset >= 120*time.Minute || offset%time.Minute != 0 {
			t.Fatalf("retraso fuera de la ventana: %s", offset)
		}
	}
}

func newTestID(index int) string {
	return time.Unix(int64(index), 0).UTC().Format(time.RFC3339Nano)
}

func config(t *testing.T, zone string, hour, minute int) businessday.Config {
	t.Helper()
	location, err := time.LoadLocation(zone)
	if err != nil {
		t.Fatal(err)
	}
	return businessday.Config{Timezone: zone, Location: location, Hour: hour, Minute: minute}
}

func local(t *testing.T, cfg businessday.Config, text string) time.Time {
	t.Helper()
	instant, err := time.ParseInLocation("2006-01-02 15:04:05", text, cfg.Location)
	if err != nil {
		t.Fatal(err)
	}
	return instant
}

// El corte diario sale en el primer ciclo después de la hora de inicio del día más el retraso, en la zona del
// restaurante, una vez al día.
func TestDailyCheckpointDue(t *testing.T) {
	const server = "3e6ee9fa-e996-47f9-8059-5e9ccf483e54" // 107 minutos: con inicio a las 05:00, a las 06:47.
	monterrey := config(t, "America/Monterrey", 5, 0)
	cases := []struct {
		name   string
		cfg    businessday.Config
		last   string
		now    string
		due    bool
		moment string
	}{
		{"nunca hubo corte", monterrey, "", "2026-12-07 03:00:00", true, "2026-12-06 06:47:00"},
		{"un minuto antes de la hora", monterrey, "2026-12-06 06:50:00", "2026-12-07 06:46:59", false, "2026-12-06 06:47:00"},
		{"a la hora exacta", monterrey, "2026-12-06 06:50:00", "2026-12-07 06:47:00", true, "2026-12-07 06:47:00"},
		{"ya salió hoy", monterrey, "2026-12-07 06:47:30", "2026-12-07 22:00:00", false, "2026-12-07 06:47:00"},
		{"después de medianoche sigue siendo el día comercial", monterrey, "2026-12-07 06:48:00", "2026-12-08 01:30:00",
			false, "2026-12-07 06:47:00"},
		{"ayer no salió: sale en cuanto se puede", monterrey, "2026-12-06 06:00:00", "2026-12-07 05:30:00", true,
			"2026-12-06 06:47:00"},
		{"un corte de arranque después de la hora cuenta como el del día", monterrey, "2026-12-07 08:00:00",
			"2026-12-07 23:00:00", false, "2026-12-07 06:47:00"},
		// Con inicio a las 23:30, el corte sale a la 01:17 del día siguiente del calendario.
		{"inicio a las 23:30, antes de la hora", config(t, "America/Monterrey", 23, 30), "2026-12-06 01:20:00",
			"2026-12-07 01:00:00", false, "2026-12-06 01:17:00"},
		{"inicio a las 23:30, a la hora", config(t, "America/Monterrey", 23, 30), "2026-12-06 01:20:00",
			"2026-12-07 01:17:00", true, "2026-12-07 01:17:00"},
		// Con cambio de horario (Tijuana adelanta el 8 de marzo de 2026 a las 02:00): el inicio a las 02:30 no existe ese
		// día y el día empieza a las 03:00 (businessday.CutoffInstant); el corte sale 107 minutos después.
		{"adelanto de horario", config(t, "America/Tijuana", 2, 30), "2026-03-07 04:20:00", "2026-03-08 04:46:00", false,
			"2026-03-07 04:17:00"},
		{"adelanto de horario, a la hora", config(t, "America/Tijuana", 2, 30), "2026-03-07 04:20:00",
			"2026-03-08 04:47:00", true, "2026-03-08 04:47:00"},
	}
	for _, item := range cases {
		var last time.Time
		if item.last != "" {
			last = local(t, item.cfg, item.last)
		}
		now := local(t, item.cfg, item.now)
		if due := dailyDue(item.cfg, server, last, now); due != item.due {
			t.Errorf("%s: debía dar %v", item.name, item.due)
		}
		if moment := dailyMoment(item.cfg, server, now); !moment.Equal(local(t, item.cfg, item.moment)) {
			t.Errorf("%s: el momento del corte es %s, se esperaba %s", item.name, moment.In(item.cfg.Location), item.moment)
		}
	}
}

// El de arranque: si el último corte tiene más de 24 horas, o nunca hubo uno.
func TestStartupCheckpointDue(t *testing.T) {
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	cases := map[time.Duration]bool{
		0:                               false,
		23 * time.Hour:                  false,
		24 * time.Hour:                  false,
		24*time.Hour + time.Second:      true,
		72 * time.Hour:                  true,
		-time.Hour:                      false,
		24*time.Hour + time.Microsecond: true,
	}
	for age, due := range cases {
		if got := StartupCheckpointDue(now.Add(-age), now); got != due {
			t.Errorf("último corte hace %s: debía dar %v", age, due)
		}
	}
	if !StartupCheckpointDue(time.Time{}, now) {
		t.Error("sin ningún corte, el de arranque toca")
	}
}
