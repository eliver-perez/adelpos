package licensing

import (
	"testing"
	"time"
)

// Las condiciones de las funciones: una licencia 1.0 nunca tiene condiciones aunque traiga «feature_terms», y una
// condición mal formada queda en cero (nadie muestra datos de ella).
func TestFeatureTermsAsSigned(t *testing.T) {
	loaded := loadFixtures(t)
	verifier := loaded.verifier("test", "installation-fixture-a")
	legacy, err := verifier.Verify(loaded.license(t, "v1-0-with-feature-terms").JWS, nil)
	if err != nil || len(legacy.FeatureTerms) != 0 || !legacy.Features[FeatureCloud] {
		t.Fatalf("licencia 1.0 con feature_terms: %+v %v", legacy, err)
	}
	malformed, err := verifier.Verify(loaded.license(t, "malformed-terms").JWS, nil)
	if err != nil {
		t.Fatal(err)
	}
	for name, term := range malformed.FeatureTerms {
		if !term.WellFormed && term != (FeatureTerm{}) {
			t.Fatalf("la condición mal formada %s conserva datos: %+v", name, term)
		}
	}
	if term := malformed.FeatureTerms["source_otro_texto"]; !term.WellFormed || term.Source != "promocion" {
		t.Fatalf("una source desconocida está bien formada: %+v", term)
	}
	byPlan, err := verifier.Verify(loaded.license(t, "cloud-by-plan").JWS, nil)
	if err != nil {
		t.Fatal(err)
	}
	term := byPlan.FeatureTerms[FeatureCloud]
	until := time.Date(2026, 12, 16, 6, 30, 0, 0, time.UTC)
	if !term.WellFormed || term.Source != FeatureSourcePlan || !term.Until.Equal(until) || term.GraceDays != 5 ||
		!term.GraceLimit().Equal(until.Add(5*24*time.Hour)) {
		t.Fatalf("condición por plan: %+v", term)
	}
}
