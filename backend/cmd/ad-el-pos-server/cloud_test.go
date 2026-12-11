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
