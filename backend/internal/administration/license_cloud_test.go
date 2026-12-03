package administration

import (
	"encoding/json"
	"testing"
	"time"

	"local/ad-el-pos/server/internal/licensing"
	"local/ad-el-pos/server/internal/licensing/licensingtest"
)

// Etapa L2, Fase E: license.cloud de license/status («Reportes en línea») y el aviso license.changed cuando la función
// cambia, sin base de datos (la ruta real va en license_cloud_acceptance_test.go).

// cloudOfView es license.cloud tal como sale en el JSON de license/status (nil sin licencia).
func cloudOfView(t *testing.T, service *Service) map[string]any {
	t.Helper()
	encoded, err := json.Marshal(service.licenseStatusView(Principal{}, true))
	if err != nil {
		t.Fatal(err)
	}
	var decoded struct {
		License *struct {
			Cloud map[string]any `json:"cloud"`
		} `json:"license"`
	}
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.License == nil {
		return nil
	}
	return decoded.License.Cloud
}

func TestLicenseStatusViewCloud(t *testing.T) {
	start := time.Date(2026, 11, 23, 18, 0, 0, 0, time.UTC)
	clock := licensingtest.NewClock(start)
	licenses := licensingtest.New(t, clock)
	manager := licenses.Start()
	service := &Service{License: manager}
	if cloud := cloudOfView(t, service); cloud != nil {
		t.Fatalf("sin licencia no hay license.cloud: %v", cloud)
	}
	same := func(name string, got, want map[string]any) {
		t.Helper()
		gotJSON, _ := json.Marshal(got)
		wantJSON, _ := json.Marshal(want)
		if string(gotJSON) != string(wantJSON) {
			t.Fatalf("%s:\n  recibido %s\n  esperado %s", name, gotJSON, wantJSON)
		}
	}

	// Sin la función: inactiva, sin condición.
	licenses.Accept(manager, licensingtest.Perpetual(2, 2, 1))
	same("sin la función", cloudOfView(t, service), map[string]any{"active": false, "reason": "not_in_features",
		"source": nil, "until": nil, "grace_days": nil, "grace_ends_at": nil})

	// Por plan: la condición firmada y el fin de su tolerancia, en UTC.
	claims := licensingtest.Subscription(start.Add(30*24*time.Hour), 2, 2, 1)
	claims.Cloud = &licensingtest.Cloud{Source: licensing.FeatureSourcePlan, Until: start.Add(30 * 24 * time.Hour), GraceDays: 5}
	licenses.Accept(manager, claims)
	same("por plan", cloudOfView(t, service), map[string]any{"active": true, "reason": "active", "source": "plan",
		"until": "2026-12-23T18:00:00Z", "grace_days": 5, "grace_ends_at": "2026-12-28T18:00:00Z"})

	// Agregado en su tolerancia.
	claims = licensingtest.Perpetual(2, 2, 1)
	claims.Cloud = &licensingtest.Cloud{Source: licensing.FeatureSourceAddon, Until: start.Add(24 * time.Hour), GraceDays: 5}
	licenses.Accept(manager, claims)
	clock.Advance(48 * time.Hour)
	same("agregado en su tolerancia", cloudOfView(t, service), map[string]any{"active": true, "reason": "grace",
		"source": "addon", "until": "2026-11-24T18:00:00Z", "grace_days": 5, "grace_ends_at": "2026-11-29T18:00:00Z"})

	// Una condición mal formada no muestra nada de ella.
	claims.Cloud = &licensingtest.Cloud{Source: "", Until: start.Add(10 * 24 * time.Hour), GraceDays: 5}
	licenses.Accept(manager, claims)
	same("mal formada", cloudOfView(t, service), map[string]any{"active": false, "reason": "malformed_terms",
		"source": nil, "until": nil, "grace_days": nil, "grace_ends_at": nil})
}

// El vigilante avisa (license.changed) cuando la función cambia con el tiempo, sin una revisión nueva: el agregado pasa
// su until y entra en su tolerancia, y después la termina.
func TestLicenseSnapshotFollowsTheCloudFeature(t *testing.T) {
	start := time.Date(2026, 11, 23, 18, 0, 0, 0, time.UTC)
	clock := licensingtest.NewClock(start)
	licenses := licensingtest.New(t, clock)
	manager := licenses.Start()
	claims := licensingtest.Perpetual(2, 2, 1)
	claims.Cloud = &licensingtest.Cloud{Source: licensing.FeatureSourceAddon, Until: start.Add(24 * time.Hour), GraceDays: 5}
	licenses.Accept(manager, claims)
	snapshot := func() licenseSnapshot {
		return snapshotOf(manager.Status(), manager.Clock())
	}
	active := snapshot()
	if active.CloudReason != licensing.FeatureActive {
		t.Fatalf("activa: %+v", active)
	}
	clock.Advance(25 * time.Hour)
	grace := snapshot()
	if grace == active || grace.CloudReason != licensing.FeatureGrace || grace.Revision != active.Revision ||
		grace.State != active.State {
		t.Fatalf("en su tolerancia, con la misma revisión y el mismo estado, el aviso cambia: %+v → %+v", active, grace)
	}
	clock.Advance(5 * 24 * time.Hour)
	if expired := snapshot(); expired == grace || expired.CloudReason != licensing.FeatureExpired {
		t.Fatalf("vencida: %+v", expired)
	}
}
