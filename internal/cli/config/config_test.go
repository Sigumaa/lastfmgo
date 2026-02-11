package config

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestLoadShouldResolveUserFromOverride(t *testing.T) {
	t.Parallel()

	dotEnvPath := writeTempDotEnv(t, "APP_NAME=lastfmgo\nAPI_KEY=file-key\nSHARED_SECRET=file-secret\nREGISTERED_TO=file-user\n")
	cfg, err := Load(dotEnvPath, "override-user", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.User != "override-user" {
		t.Fatalf("unexpected user: got=%s want=%s", cfg.User, "override-user")
	}
}

func TestLoadShouldResolveUserFromRegisteredTo(t *testing.T) {
	t.Parallel()

	dotEnvPath := writeTempDotEnv(t, "APP_NAME=lastfmgo\nAPI_KEY=file-key\nSHARED_SECRET=file-secret\nREGISTERED_TO=file-user\n")
	cfg, err := Load(dotEnvPath, "", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.User != "file-user" {
		t.Fatalf("unexpected user: got=%s want=%s", cfg.User, "file-user")
	}
}

func TestLoadShouldPreferEnvironmentVariables(t *testing.T) {
	t.Parallel()

	dotEnvPath := writeTempDotEnv(t, "APP_NAME=file-app\nAPI_KEY=file-key\nSHARED_SECRET=file-secret\nREGISTERED_TO=file-user\n")
	environ := []string{
		"API_KEY=env-key",
		"REGISTERED_TO=env-user",
	}

	cfg, err := Load(dotEnvPath, "", environ)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.APIKey != "env-key" {
		t.Fatalf("unexpected api key: got=%s want=%s", cfg.APIKey, "env-key")
	}
	if cfg.User != "env-user" {
		t.Fatalf("unexpected user: got=%s want=%s", cfg.User, "env-user")
	}
}

func TestLoadShouldReturnErrorWhenRequiredVariableIsMissing(t *testing.T) {
	t.Parallel()

	dotEnvPath := writeTempDotEnv(t, "APP_NAME=lastfmgo\nSHARED_SECRET=file-secret\nREGISTERED_TO=file-user\n")
	_, err := Load(dotEnvPath, "", nil)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("expected ErrInvalidConfig, got %v", err)
	}
}

func TestLoadShouldReturnErrorWhenDotEnvLineIsInvalid(t *testing.T) {
	t.Parallel()

	dotEnvPath := writeTempDotEnv(t, "APP_NAME=lastfmgo\nBROKEN\nAPI_KEY=file-key\nSHARED_SECRET=file-secret\nREGISTERED_TO=file-user\n")
	_, err := Load(dotEnvPath, "", nil)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("expected ErrInvalidConfig, got %v", err)
	}
}

func TestLoadShouldStripQuotedValues(t *testing.T) {
	t.Parallel()

	dotEnvPath := writeTempDotEnv(t, "APP_NAME='app'\nAPI_KEY=\"key\"\nSHARED_SECRET='secret'\nREGISTERED_TO='user'\n")
	cfg, err := Load(dotEnvPath, "", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.AppName != "app" {
		t.Fatalf("unexpected app name: %s", cfg.AppName)
	}
	if cfg.APIKey != "key" {
		t.Fatalf("unexpected api key: %s", cfg.APIKey)
	}
}

func writeTempDotEnv(t *testing.T, content string) string {
	t.Helper()

	dir := t.TempDir()
	path := filepath.Join(dir, ".env")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("failed to write temp .env: %v", err)
	}
	return path
}
