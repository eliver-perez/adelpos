//go:build !adelpos_production

package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"local/ad-el-pos/server/internal/licensetest"
	"local/ad-el-pos/server/internal/licensing"
	"local/ad-el-pos/server/internal/localsetup"
)

// testInstallation es una carpeta identity con su gestor de licencias, como la de un Go temporal.
type testInstallation struct {
	directory string
	manager   *licensing.Manager
	verifier  licensing.Verifier
}

func newTestInstallation(t *testing.T) testInstallation {
	t.Helper()
	identityDir := filepath.Join(t.TempDir(), localsetup.IdentityFolder)
	identity, err := localsetup.EnsureIdentity(identityDir)
	if err != nil {
		t.Fatal(err)
	}
	key, err := localsetup.EnsureLicenseKey(identityDir, func() (string, error) {
		return licensing.MachineFingerprint("ffffffff-1111-2222-3333-444444444444"), nil
	})
	if err != nil {
		t.Fatal(err)
	}
	fixtures, err := licensetest.LoadFixtures(vectorsFile)
	if err != nil {
		t.Fatal(err)
	}
	trust := fixtures.Trust()
	installation := licensing.Installation{ServerID: identity.ServerID, PublicKey: key.PublicKey}
	manager := licensing.NewManager(licensing.Options{
		Directory:    filepath.Join(identityDir, localsetup.LicenseStateFolder),
		Installation: &installation,
		PrivateKey:   key.PrivateKey,
		Trust:        &trust,
		MachineID: func() (string, error) {
			return "FFFFFFFF-1111-2222-3333-444444444444", nil
		},
	})
	if err := manager.Load(context.Background()); err != nil {
		t.Fatal(err)
	}
	return testInstallation{
		directory: identityDir,
		manager:   manager,
		verifier:  licensing.Verifier{Environment: "test", Keys: trust.Keys, Installation: installation},
	}
}

// issueAndImport firma un .lic con license-test issue y lo importa en el gestor; devuelve la licencia verificada.
func (installation testInstallation) issueAndImport(t *testing.T, arguments ...string) *licensing.License {
	t.Helper()
	var output bytes.Buffer
	if code := run(context.Background(), append([]string{"issue", "--identity", installation.directory}, arguments...), &output, nil); code != 0 {
		t.Fatalf("%v: %s", arguments, output.String())
	}
	jws := lastLine(t, &output).Output
	if _, err := installation.manager.ImportLicense(jws); err != nil {
		t.Fatalf("%v: %v", arguments, err)
	}
	license, err := installation.verifier.Verify(jws, nil)
	if err != nil {
		t.Fatal(err)
	}
	return license
}

// issue firma licencias 1.1 con la función «cloud» (por plan, por agregado con su until y su tolerancia, o sin ella) y
// 1.0, y el gestor las acepta.
func TestLicenseTestIssueCloud(t *testing.T) {
	t.Setenv("ADEL_TEST_MODE", "1")
	t.Setenv("ADEL_TEST_LICENSE_TRUST", vectorsFile)
	installation := newTestInstallation(t)
	licenseID := licensetest.NewUUID()
	now := time.Now()
	cloud := func(license *licensing.License) licensing.FeatureResult {
		return licensing.EvaluateFeature(license, licensing.FeatureCloud, now)
	}

	without := installation.issueAndImport(t, "--license-id", licenseID, "--revision", "1")
	if without.SchemaVersion != "1.1" || cloud(without).Reason != licensing.FeatureNotInFeatures {
		t.Fatalf("sin la función: %s %+v", without.SchemaVersion, cloud(without))
	}
	byPlan := installation.issueAndImport(t, "--license-id", licenseID, "--revision", "2", "--type", "subscription", "--expires-at", "10d", "--cloud", "plan")
	if term := byPlan.FeatureTerms[licensing.FeatureCloud]; !cloud(byPlan).Active || term.Source != "plan" || !term.Until.Equal(*byPlan.ExpiresAt) || term.GraceDays != 5 {
		t.Fatalf("por plan: %+v %+v", term, cloud(byPlan))
	}
	addon := installation.issueAndImport(t, "--license-id", licenseID, "--revision", "3", "--cloud", "addon", "--cloud-until", "-2d", "--cloud-grace-days", "5")
	if result := cloud(addon); !result.Active || result.Reason != licensing.FeatureGrace || addon.FeatureTerms[licensing.FeatureCloud].Source != "addon" {
		t.Fatalf("agregado en su tolerancia: %+v", result)
	}
	expired := installation.issueAndImport(t, "--license-id", licenseID, "--revision", "4", "--cloud", "addon", "--cloud-until", "-6d")
	if result := cloud(expired); result.Active || result.Reason != licensing.FeatureExpired {
		t.Fatalf("agregado vencido: %+v", result)
	}
	legacy := installation.issueAndImport(t, "--license-id", licenseID, "--revision", "5", "--schema-version", "1.0", "--cloud", "plan")
	if legacy.SchemaVersion != "1.0" || cloud(legacy).Reason != licensing.FeatureWithoutTerms {
		t.Fatalf("1.0 con cloud: %s %+v", legacy.SchemaVersion, cloud(legacy))
	}

	var output bytes.Buffer
	if code := run(context.Background(), []string{"issue", "--identity", installation.directory, "--cloud-until", "10d"}, &output, nil); code != 2 {
		t.Fatalf("--cloud-until sin --cloud: %d %s", code, output.String())
	}
}

// unlock firma un .unlock para la instalación de una carpeta identity, con su licencia aceptada más reciente, y
// fabrica los casos de rechazo; la línea JSON dice qué respondería la verificación del contrato.
func TestLicenseTestUnlock(t *testing.T) {
	t.Setenv("ADEL_TEST_MODE", "1")
	t.Setenv("ADEL_TEST_LICENSE_TRUST", vectorsFile)
	installation := newTestInstallation(t)

	// Sin licencia aceptada no hay desbloqueo.
	var output bytes.Buffer
	if code := run(context.Background(), []string{"unlock", "--identity", installation.directory}, &output, nil); code != 1 {
		t.Fatalf("sin licencia: %d %s", code, output.String())
	}

	license := installation.issueAndImport(t, "--type", "subscription", "--expires-at", "10d")
	file := filepath.Join(t.TempDir(), "desbloqueo.unlock")
	output.Reset()
	if code := run(context.Background(), []string{"unlock", "--identity", installation.directory, "--output", file}, &output, nil); code != 0 {
		t.Fatal(output.String())
	}
	line := lastLine(t, &output)
	if line.Event != "unlock" || line.Output != file || line.Expected != "accepted" || line.LicenseID != license.LicenseID || line.UnlockID == "" {
		t.Fatalf("línea JSON: %+v", line)
	}
	content, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	unlock, err := installation.verifier.VerifyUnlock(string(content), license, nil, time.Now())
	if err != nil || unlock.UnlockID != line.UnlockID || unlock.ActivationID != license.ActivationID || unlock.IssuedAt.Format(time.RFC3339Nano) != line.IssuedAt {
		t.Fatalf("el desbloqueo no verifica: %+v %v", unlock, err)
	}

	// Cada caso de rechazo, con su motivo, y la verificación lo confirma.
	for kase, reason := range map[string]string{
		licensetest.UnlockOtherInstallation: licensing.ErrOtherInstallation,
		licensetest.UnlockOtherActivation:   licensing.ErrOtherActivation,
		licensetest.UnlockExpired:           licensing.ErrUnlockExpired,
		licensetest.UnlockUntrustedKey:      licensing.ErrUnknownKid,
		licensetest.UnlockAltered:           licensing.ErrInvalidSignature,
		licensetest.UnlockInvalidContent:    licensing.ErrInvalidContent,
	} {
		output.Reset()
		if code := run(context.Background(), []string{"unlock", "--identity", installation.directory, "--case", kase}, &output, nil); code != 0 {
			t.Fatalf("%s: %s", kase, output.String())
		}
		line := lastLine(t, &output)
		_, err := installation.verifier.VerifyUnlock(line.Output, license, nil, time.Now())
		if line.Expected != reason || codeOf(err) != reason {
			t.Fatalf("%s: la línea dice %s y la verificación %s (se esperaba %s)", kase, line.Expected, codeOf(err), reason)
		}
	}

	// Con los datos dados en lugar de la carpeta, un unlock_id propio y una hora de emisión en el futuro.
	output.Reset()
	arguments := []string{
		"unlock", "--server-id", installation.verifier.Installation.ServerID, "--public-key", installation.verifier.Installation.PublicKey,
		"--license-id", license.LicenseID, "--activation-id", license.ActivationID, "--unlock-id", "77777777-7777-4777-8777-7777777777bb",
		"--issued-at", "2h",
	}
	if code := run(context.Background(), arguments, &output, nil); code != 0 {
		t.Fatal(output.String())
	}
	if line := lastLine(t, &output); line.UnlockID != "77777777-7777-4777-8777-7777777777bb" || line.Expected != licensing.ErrUnlockNotYetValid {
		t.Fatalf("datos dados: %+v", line)
	}
	output.Reset()
	if code := run(context.Background(), []string{"unlock", "--identity", installation.directory, "--case", "otro"}, &output, nil); code != 1 {
		t.Fatalf("caso desconocido: %d %s", code, output.String())
	}
}

// codeOf es el motivo de una verificación rechazada, o «accepted».
func codeOf(err error) string {
	if err == nil {
		return "accepted"
	}
	if rejected, ok := err.(*licensing.VerifyError); ok {
		return rejected.Code
	}
	return err.Error()
}
