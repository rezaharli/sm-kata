package config

import (
	"os"
	"strings"
	"testing"
)

func TestValidateRequiredEnvMissing(t *testing.T) {
	required := []string{"APP_PORT", "APP_DB_PATH"}

	t.Setenv("APP_PORT", "8080")
	_ = os.Unsetenv("APP_DB_PATH")

	err := ValidateRequiredEnv(required)
	if err == nil {
		t.Fatalf("expected error, got nil")
	}

	if !strings.Contains(err.Error(), "APP_DB_PATH") {
		t.Fatalf("expected error to mention APP_DB_PATH, got %q", err.Error())
	}
}
