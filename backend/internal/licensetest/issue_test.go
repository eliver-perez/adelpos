//go:build !adelpos_production

package licensetest

import (
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"local/ad-el-pos/server/internal/licensing"
)

// Issue firma el contenido 1.1 del contrato v1.1.1 (siempre con «feature_terms») y, si se pide, la función «cloud»
// con los valores que firmaría el servidor de licencias (§11.5); también la 1.0, sin «feature_terms».
func TestIssueContractV11(t *testing.T) {
	fixtures := loadVectors(t)
	installation := fixtures.Installations["installation-fixture-a"]
	issued := time.Date(2026, 12, 2, 18, 0, 0, 0, time.UTC)
	expires := time.Date(2027, 1, 2, 18, 0, 0, 0, time.UTC)
	five, thirtyOne := 5, 31
	issue := func(options IssueOptions) (*licensing.License, map[string]json.RawMessage) {
		t.Helper()
		options.ServerID, options.PublicKey, options.IssuedAt = installation.ServerID, installation.PublicKey, issued
		jws, err := fixtures.Issue(options)
		if err != nil {
			t.Fatalf("%+v: %v", options, err)
		}
		raw, err := base64.RawURLEncoding.DecodeString(strings.Split(jws, ".")[1])
		if err != nil {
			t.Fatal(err)
		}
		var content map[string]json.RawMessage
		if err := json.Unmarshal(raw, &content); err != nil {
			t.Fatal(err)
		}
		return verifyFor(t, fixtures, installation, jws), content
	}
	cloudAt := func(license *licensing.License, now time.Time) licensing.FeatureResult {
		return licensing.EvaluateFeature(license, licensing.FeatureCloud, now)
	}

	// Sin la función: 1.1 con «features» y «feature_terms» vacíos.
	license, content := issue(IssueOptions{})
	if license.SchemaVersion != "1.1" || string(content["feature_terms"]) != "{}" || string(content["features"]) != "{}" {
		t.Fatalf("sin la función: %s %s %s", license.SchemaVersion, content["features"], content["feature_terms"])
	}

	cases := []struct {
		name    string
		options IssueOptions
		source  string
		until   time.Time
		grace   int64
		reason  string
	}{
		{"suscripción por plan", IssueOptions{Type: TypeSubscription, ExpiresAt: expires, Cloud: &CloudOptions{Source: "plan"}}, "plan", expires, 5, licensing.FeatureActive},
		{"prueba por plan", IssueOptions{Type: TypeTrial, PlanID: "basico", ExpiresAt: expires, Cloud: &CloudOptions{Source: "plan"}}, "plan", expires, 0, licensing.FeatureActive},
		{"agregado en suscripción", IssueOptions{Type: TypeSubscription, ExpiresAt: expires, Cloud: &CloudOptions{Source: "addon"}}, "addon", expires, 5, licensing.FeatureActive},
		{"agregado en perpetua", IssueOptions{Cloud: &CloudOptions{Source: "addon"}}, "addon", issued.AddDate(0, 1, 0), 5, licensing.FeatureActive},
		{"agregado con until y tolerancia", IssueOptions{Cloud: &CloudOptions{Source: "addon", Until: issued.Add(time.Hour), GraceDays: &five}}, "addon", issued.Add(time.Hour), 5, licensing.FeatureActive},
		{"origen desconocido", IssueOptions{Cloud: &CloudOptions{Source: "promocion"}}, "promocion", issued.AddDate(0, 1, 0), 5, licensing.FeatureActive},
	}
	for _, item := range cases {
		license, _ := issue(item.options)
		term := license.FeatureTerms[licensing.FeatureCloud]
		result := cloudAt(license, issued)
		if !license.Features[licensing.FeatureCloud] || !term.WellFormed || term.Source != item.source || !term.Until.Equal(item.until) ||
			term.GraceDays != item.grace || result.Reason != item.reason {
			t.Fatalf("%s: %+v %+v", item.name, term, result)
		}
	}

	// Condiciones mal formadas: la licencia se acepta y la función queda inactiva.
	for name, options := range map[string]IssueOptions{
		"origen vacío":              {Cloud: &CloudOptions{Source: ""}},
		"tolerancia fuera de rango": {Cloud: &CloudOptions{Source: "addon", GraceDays: &thirtyOne}},
	} {
		license, _ := issue(options)
		if result := cloudAt(license, issued); result.Active || result.Reason != licensing.FeatureMalformedTerms {
			t.Fatalf("%s: %+v", name, result)
		}
	}

	// 1.0: sin «feature_terms», aunque tenga «cloud» (un cliente 1.1 la trata como inactiva).
	license, content = issue(IssueOptions{SchemaVersion: "1.0", Cloud: &CloudOptions{Source: "plan"}})
	if _, present := content["feature_terms"]; present || license.SchemaVersion != "1.0" || !license.Features[licensing.FeatureCloud] {
		t.Fatalf("1.0 con cloud: %+v", content)
	}
	if result := cloudAt(license, issued); result.Active || result.Reason != licensing.FeatureWithoutTerms {
		t.Fatalf("1.0 con cloud: %+v", result)
	}
	if _, err := fixtures.Issue(IssueOptions{ServerID: installation.ServerID, PublicKey: installation.PublicKey, SchemaVersion: "1.2"}); err == nil {
		t.Fatal("se firmó una versión desconocida")
	}
}
