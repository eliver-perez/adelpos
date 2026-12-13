package main

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
	"time"
)

// Etapa N1, Fase F: ADEL_TEST_CLOUD_INTERVAL solo acepta una duración de 1 s a 5 min; lo demás se ignora y se avisa.
func TestCloudTestInterval(t *testing.T) {
	cases := []struct {
		text     string
		interval time.Duration
		ok       bool
	}{
		{"", 0, false},
		{"5s", 5 * time.Second, true},
		{"1s", time.Second, true},
		{"5m", 5 * time.Minute, true},
		{"500ms", 0, false},
		{"6m", 0, false},
		{"-5s", 0, false},
		{"cinco", 0, false},
	}
	for _, item := range cases {
		var output bytes.Buffer
		logger := slog.New(slog.NewJSONHandler(&output, nil))
		interval, ok := cloudTestInterval(logger, item.text)
		if interval != item.interval || ok != item.ok {
			t.Errorf("%q: %v %v, se esperaba %v %v", item.text, interval, ok, item.interval, item.ok)
		}
		ignored := strings.Contains(output.String(), "cloud_test_interval_ignored")
		if item.text != "" && ignored == item.ok {
			t.Errorf("%q: la bitácora no dice si se usó: %s", item.text, output.String())
		}
	}
}

// Etapa N2 (N2-D4): ADEL_CLOUD_ALLOW_REMOTE solo permite una dirección que no es de loopback con test_mode y el valor
// exacto «1», y entonces lo dice la bitácora; sin test_mode no hace nada.
func TestCloudRemoteAllowed(t *testing.T) {
	cases := []struct {
		testMode bool
		value    string
		allowed  bool
	}{
		{true, "1", true},
		{true, "", false},
		{true, "0", false},
		{true, "true", false},
		{true, " 1", false},
		{false, "1", false},
		{false, "", false},
	}
	for _, item := range cases {
		var output bytes.Buffer
		logger := slog.New(slog.NewJSONHandler(&output, nil))
		allowed := cloudRemoteAllowed(logger, item.testMode, item.value)
		logged := strings.Contains(output.String(), "cloud_remote_allowed_in_test_mode")
		if allowed != item.allowed || logged != item.allowed {
			t.Errorf("test_mode %v, %q: permitido %v, en la bitácora %v", item.testMode, item.value, allowed, logged)
		}
	}
}

// Etapa N3 (N3-D14): ADEL_TEST_CLOUD_ADDRESS solo actúa con test_mode y solo con una dirección de loopback; con otra se
// ignora y se avisa; sin test_mode no hace nada ni se registra.
func TestCloudTestAddress(t *testing.T) {
	cases := []struct {
		testMode bool
		value    string
		address  string
		ok       bool
		ignored  bool
	}{
		{true, "http://127.0.0.1:8720", "http://127.0.0.1:8720", true, false},
		{true, " http://localhost:8720/api/v1 ", "http://localhost:8720/api/v1", true, false},
		{true, "https://[::1]:8720", "https://[::1]:8720", true, false},
		{true, "", "", false, false},
		{true, "https://cloud.sicrat.com", "", false, true},
		{true, "https://192.0.2.10", "", false, true},
		{true, "https://127.0.0.1.nip.io", "", false, true},
		{true, "ftp://127.0.0.1", "", false, true},
		{true, "http://0.0.0.0:8720", "", false, true},
		{false, "http://127.0.0.1:8720", "", false, false},
		{false, "https://cloud.sicrat.com", "", false, false},
	}
	for _, item := range cases {
		var output bytes.Buffer
		logger := slog.New(slog.NewJSONHandler(&output, nil))
		address, ok := cloudTestAddress(logger, item.testMode, item.value)
		if address != item.address || ok != item.ok {
			t.Errorf("test_mode %v, %q: %q %v, se esperaba %q %v", item.testMode, item.value, address, ok, item.address, item.ok)
		}
		if strings.Contains(output.String(), "cloud_test_address_ignored") != item.ignored ||
			strings.Contains(output.String(), "cloud_test_address_enabled") != item.ok {
			t.Errorf("test_mode %v, %q: la bitácora no dice si se usó: %s", item.testMode, item.value, output.String())
		}
	}
}

// Etapa N3 (N3-D14): ADEL_TEST_CLOUD_AUTO_REUSE solo con test_mode y de 1 s a 2 min.
func TestCloudTestAutoReuse(t *testing.T) {
	cases := []struct {
		testMode bool
		text     string
		reuse    time.Duration
		ok       bool
	}{
		{true, "", 0, false},
		{true, "5s", 5 * time.Second, true},
		{true, "1s", time.Second, true},
		{true, "2m", 2 * time.Minute, true},
		{true, "500ms", 0, false},
		{true, "3m", 0, false},
		{true, "-5s", 0, false},
		{true, "cinco", 0, false},
		{false, "5s", 0, false},
	}
	for _, item := range cases {
		var output bytes.Buffer
		logger := slog.New(slog.NewJSONHandler(&output, nil))
		reuse, ok := cloudTestAutoReuse(logger, item.testMode, item.text)
		if reuse != item.reuse || ok != item.ok {
			t.Errorf("test_mode %v, %q: %v %v, se esperaba %v %v", item.testMode, item.text, reuse, ok, item.reuse, item.ok)
		}
		ignored := strings.Contains(output.String(), "cloud_test_auto_reuse_ignored")
		if item.testMode && item.text != "" && ignored == item.ok {
			t.Errorf("%q: la bitácora no dice si se usó: %s", item.text, output.String())
		}
		if !item.testMode && output.Len() != 0 {
			t.Errorf("sin test_mode no se registra nada: %s", output.String())
		}
	}
}
