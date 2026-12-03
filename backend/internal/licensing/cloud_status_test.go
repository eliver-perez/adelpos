package licensing_test

import (
	"testing"
	"time"

	"local/ad-el-pos/server/internal/licensing"
	"local/ad-el-pos/server/internal/licensing/licensingtest"
)

// Etapa L2, Fase E: «Reportes en línea» (la función cloud, contrato §4.1) en el estado del gestor, con licencias de prueba
// firmadas como las del servidor de licencias y el reloj simulado. Status.Cloud es lo único que decide si la función
// está activa; su condición firmada solo se informa si es válida (L2-D7).

func TestStatusCloud(t *testing.T) {
	start := time.Date(2026, 11, 23, 18, 0, 0, 0, time.UTC)
	day := 24 * time.Hour
	addon := func(until time.Time, graceDays int) *licensingtest.Cloud {
		return &licensingtest.Cloud{Source: licensing.FeatureSourceAddon, Until: until, GraceDays: graceDays}
	}
	withCloud := func(claims licensingtest.Claims, cloud *licensingtest.Cloud) licensingtest.Claims {
		claims.Cloud = cloud
		return claims
	}
	legacy := func(claims licensingtest.Claims) licensingtest.Claims {
		claims.SchemaVersion = "1.0"
		return claims
	}
	subscription := licensingtest.Subscription(start.Add(30*day), 2, 2, 1)
	perpetual := licensingtest.Perpetual(2, 2, 1)
	for _, test := range []struct {
		name    string
		claims  licensingtest.Claims
		advance time.Duration
		active  bool
		reason  string
		// source vacío: sin condición informada (Term nil).
		source string
		until  time.Time
		grace  int64
	}{
		{name: "por plan", claims: withCloud(subscription, &licensingtest.Cloud{Source: licensing.FeatureSourcePlan, Until: start.Add(30 * day), GraceDays: 5}),
			active: true, reason: licensing.FeatureActive, source: licensing.FeatureSourcePlan, until: start.Add(30 * day), grace: 5},
		{name: "por plan, con la licencia en tolerancia", claims: withCloud(subscription, &licensingtest.Cloud{Source: licensing.FeatureSourcePlan, Until: start.Add(30 * day), GraceDays: 5}),
			advance: 32 * day, active: true, reason: licensing.FeatureGrace, source: licensing.FeatureSourcePlan, until: start.Add(30 * day), grace: 5},
		{name: "agregado vigente", claims: withCloud(perpetual, addon(start.Add(10*day), 5)),
			active: true, reason: licensing.FeatureActive, source: licensing.FeatureSourceAddon, until: start.Add(10 * day), grace: 5},
		{name: "agregado en su tolerancia", claims: withCloud(perpetual, addon(start.Add(10*day), 5)),
			advance: 12 * day, active: true, reason: licensing.FeatureGrace, source: licensing.FeatureSourceAddon, until: start.Add(10 * day), grace: 5},
		{name: "agregado vencido (until + tolerancia es exclusivo)", claims: withCloud(perpetual, addon(start.Add(10*day), 5)),
			advance: 15 * day, reason: licensing.FeatureExpired, source: licensing.FeatureSourceAddon, until: start.Add(10 * day), grace: 5},
		// La función tiene su propia tolerancia, pero una licencia vencida la apaga aunque no haya llegado (condición 2).
		{name: "licencia vencida", claims: withCloud(licensingtest.Subscription(start.Add(day), 2, 2, 1), addon(start.Add(day), 30)),
			advance: 7 * day, reason: licensing.FeatureLicenseExpired, source: licensing.FeatureSourceAddon, until: start.Add(day), grace: 30},
		{name: "licencia revocada", claims: withCloud(licensingtest.Revoked(licensing.ReasonRevoked), addon(start.Add(10*day), 5)),
			reason: licensing.FeatureLicenseRevoked, source: licensing.FeatureSourceAddon, until: start.Add(10 * day), grace: 5},
		{name: "licencia cerrada al liberarla", claims: withCloud(licensingtest.Revoked(licensing.ReasonDeactivated), addon(start.Add(10*day), 5)),
			reason: licensing.FeatureLicenseRevoked, source: licensing.FeatureSourceAddon, until: start.Add(10 * day), grace: 5},
		{name: "licencia cerrada al transferirla", claims: withCloud(licensingtest.Revoked(licensing.ReasonTransferred), addon(start.Add(10*day), 5)),
			reason: licensing.FeatureLicenseRevoked, source: licensing.FeatureSourceAddon, until: start.Add(10 * day), grace: 5},
		{name: "condición mal formada: source vacía", claims: withCloud(perpetual, &licensingtest.Cloud{Until: start.Add(10 * day), GraceDays: 5}),
			reason: licensing.FeatureMalformedTerms},
		{name: "condición mal formada: tolerancia fuera de rango", claims: withCloud(perpetual, addon(start.Add(10*day), 31)),
			reason: licensing.FeatureMalformedTerms},
		// Una source que AD-EL POS no conoce no apaga la función (§4.1, C1 del Anexo C).
		{name: "source desconocida", claims: withCloud(perpetual, &licensingtest.Cloud{Source: "promocion", Until: start.Add(10 * day), GraceDays: 5}),
			active: true, reason: licensing.FeatureActive, source: "promocion", until: start.Add(10 * day), grace: 5},
		{name: "licencia 1.1 sin la función", claims: perpetual, reason: licensing.FeatureNotInFeatures},
		{name: "licencia 1.0 sin funciones", claims: legacy(perpetual), reason: licensing.FeatureNotInFeatures},
		// Una licencia 1.0 nunca tiene condiciones: features.cloud sola no activa nada (§4, compatibilidad).
		{name: "licencia 1.0 con features.cloud", claims: legacy(withCloud(perpetual, addon(start.Add(10*day), 5))),
			reason: licensing.FeatureWithoutTerms},
	} {
		t.Run(test.name, func(t *testing.T) {
			clock := licensingtest.NewClock(start)
			licenses := licensingtest.New(t, clock)
			manager := licenses.Start()
			licenses.Accept(manager, test.claims)
			clock.Advance(test.advance)
			cloud := manager.Status().Cloud
			if cloud.Active != test.active || cloud.Reason != test.reason {
				t.Fatalf("activa %v por %q; se esperaba %v por %q", cloud.Active, cloud.Reason, test.active, test.reason)
			}
			if test.source == "" {
				if cloud.Term != nil {
					t.Fatalf("una función sin condición válida no informa su condición: %+v", *cloud.Term)
				}
				return
			}
			if cloud.Term == nil || cloud.Term.Source != test.source || !cloud.Term.Until.Equal(test.until) ||
				cloud.Term.GraceDays != test.grace {
				t.Fatalf("condición firmada: %+v", cloud.Term)
			}
		})
	}
}

// Sin licencia válida la función está inactiva; atrasar el reloj no la prolonga (ahora efectivo de la §5.6), y una
// revisión nueva la cambia en el momento.
func TestStatusCloudFollowsTheEffectiveNowAndNewRevisions(t *testing.T) {
	start := time.Date(2026, 11, 23, 18, 0, 0, 0, time.UTC)
	clock := licensingtest.NewClock(start)
	licenses := licensingtest.New(t, clock)
	manager := licenses.Start()
	if cloud := manager.Status().Cloud; cloud != (licensing.FeatureStatus{}) {
		t.Fatalf("sin licencia: %+v", cloud)
	}

	// Sin la función, y en una revisión nueva con el agregado por un día.
	licenses.Accept(manager, licensingtest.Perpetual(2, 2, 1))
	if cloud := manager.Status().Cloud; cloud.Active || cloud.Reason != licensing.FeatureNotInFeatures {
		t.Fatalf("sin la función: %+v", cloud)
	}
	claims := licensingtest.Perpetual(2, 2, 1)
	claims.Cloud = &licensingtest.Cloud{Source: licensing.FeatureSourceAddon, Until: start.Add(24 * time.Hour), GraceDays: 0}
	licenses.Accept(manager, claims)
	if cloud := manager.Status().Cloud; !cloud.Active || cloud.Reason != licensing.FeatureActive {
		t.Fatalf("con el agregado: %+v", cloud)
	}

	// Pasó el until con el sistema funcionando; después se atrasa el reloj: la función sigue vencida.
	clock.Advance(25 * time.Hour)
	manager.ObserveTime(clock.Now(), licensing.TimeFromClock)
	clock.Set(start)
	if status := manager.Status(); status.Cloud.Active || status.Cloud.Reason != licensing.FeatureExpired ||
		!status.EffectiveNow.Equal(start.Add(25*time.Hour)) {
		t.Fatalf("con el reloj atrasado: %+v (ahora efectivo %s)", status.Cloud, status.EffectiveNow)
	}

	// Una instalación copiada ignora la licencia: la función también.
	licenses.SetMachine(licensingtest.OtherMachineID)
	if cloud := licenses.Start().Status().Cloud; cloud != (licensing.FeatureStatus{}) {
		t.Fatalf("instalación copiada: %+v", cloud)
	}
}
