package config

import (
	"testing"
	"time"
)

func setBaseEnv(t *testing.T) {
	t.Helper()
	t.Setenv("API_TOKEN", "test-token")
	t.Setenv("TIMEZONE", "Europe/Warsaw")
	t.Setenv("QUERY_TIMEOUT_SECONDS", "180")
	t.Setenv("NEXO_MSSQL_HOST", "192.168.1.190")
	t.Setenv("NEXO_MSSQL_PORT", "1433")
	t.Setenv("NEXO_MSSQL_DATABASE", "nexo")
	t.Setenv("NEXO_MSSQL_USER", "reader")
	t.Setenv("NEXO_MSSQL_PASSWORD", "secret")
	t.Setenv("NEXO_MSSQL_ENCRYPT", "disable")
	t.Setenv("NEXO_MSSQL_TRUST_SERVER_CERTIFICATE", "false")
	t.Setenv("NEXO_MSSQL_CONNECT_TIMEOUT_SECONDS", "30")
	t.Setenv("WMS_MSSQL_HOST", "192.168.1.191")
	t.Setenv("WMS_MSSQL_PORT", "1433")
	t.Setenv("WMS_MSSQL_DATABASE", "wms")
	t.Setenv("WMS_MSSQL_USER", "reader")
	t.Setenv("WMS_MSSQL_PASSWORD", "secret")
	t.Setenv("WMS_MSSQL_ENCRYPT", "disable")
	t.Setenv("WMS_MSSQL_TRUST_SERVER_CERTIFICATE", "false")
	t.Setenv("WMS_MSSQL_CONNECT_TIMEOUT_SECONDS", "30")
	t.Setenv("NEXO_WRITER_BASE_URL", "")
	t.Setenv("NEXO_WRITER_API_KEY", "")
	t.Setenv("NEXO_WRITER_TIMEOUT_SECONDS", "")
}

func TestLoadNexoWriterOptional(t *testing.T) {
	setBaseEnv(t)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("expected load without NEXO_WRITER_* to succeed: %v", err)
	}
	if cfg.NexoWriter.Enabled() {
		t.Fatalf("expected NexoWriter to be disabled when env vars are empty")
	}
	if cfg.NexoWriter.Timeout != 180*time.Second {
		t.Fatalf("expected default NexoWriter timeout 180s, got %s", cfg.NexoWriter.Timeout)
	}
}

func TestLoadNexoWriterConfigured(t *testing.T) {
	setBaseEnv(t)
	t.Setenv("NEXO_WRITER_BASE_URL", "http://192.168.1.190:5004/")
	t.Setenv("NEXO_WRITER_API_KEY", "0123456789abcdef")
	t.Setenv("NEXO_WRITER_TIMEOUT_SECONDS", "120")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("expected valid NexoWriter config to load: %v", err)
	}
	if !cfg.NexoWriter.Enabled() {
		t.Fatalf("expected NexoWriter to be enabled")
	}
	if cfg.NexoWriter.BaseURL != "http://192.168.1.190:5004" {
		t.Fatalf("expected trailing slash trimmed, got %q", cfg.NexoWriter.BaseURL)
	}
	if cfg.NexoWriter.APIKey != "0123456789abcdef" {
		t.Fatalf("unexpected api key: %q", cfg.NexoWriter.APIKey)
	}
	if cfg.NexoWriter.Timeout != 120*time.Second {
		t.Fatalf("expected timeout 120s, got %s", cfg.NexoWriter.Timeout)
	}
}

func TestLoadNexoWriterValidationErrors(t *testing.T) {
	cases := []struct {
		name    string
		baseURL string
		apiKey  string
		timeout string
	}{
		{name: "missing api key", baseURL: "http://192.168.1.190:5004"},
		{name: "missing base url", apiKey: "abcdef"},
		{name: "whitespace api key", baseURL: "http://192.168.1.190:5004", apiKey: "abc def"},
		{name: "invalid scheme", baseURL: "ftp://192.168.1.190:5004", apiKey: "abcdef"},
		{name: "missing host", baseURL: "http://", apiKey: "abcdef"},
		{name: "query string", baseURL: "http://192.168.1.190:5004?foo=bar", apiKey: "abcdef"},
		{name: "invalid timeout", baseURL: "http://192.168.1.190:5004", apiKey: "abcdef", timeout: "0"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			setBaseEnv(t)
			t.Setenv("NEXO_WRITER_BASE_URL", tc.baseURL)
			t.Setenv("NEXO_WRITER_API_KEY", tc.apiKey)
			t.Setenv("NEXO_WRITER_TIMEOUT_SECONDS", tc.timeout)

			if _, err := Load(); err == nil {
				t.Fatalf("expected error for case %q", tc.name)
			}
		})
	}
}
