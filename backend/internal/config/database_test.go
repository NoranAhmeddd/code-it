package config

import "testing"

func TestOpenDBRequiresEnvVars(t *testing.T) {
	t.Setenv("DB_SERVER", "")
	t.Setenv("DB_NAME", "")
	t.Setenv("DB_USER", "")
	t.Setenv("DB_PASSWORD", "")

	db, err := OpenDB()
	if err == nil {
		if db != nil {
			db.Close()
		}
		t.Fatal("expected error when database environment variables are missing")
	}
}

func TestLoadDefaults(t *testing.T) {
	t.Setenv("DB_SERVER", "example.database.windows.net")
	t.Setenv("DB_NAME", "codearena")
	t.Setenv("DB_USER", "tester")
	t.Setenv("DB_PASSWORD", "secret")
	t.Setenv("PORT", "")
	t.Setenv("DB_PORT", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Server.Port != "8080" {
		t.Fatalf("expected default port 8080, got %s", cfg.Server.Port)
	}
	if cfg.DB.Port != "1433" || cfg.DB.Encrypt != "true" || cfg.DB.TrustServerCertificate != "false" {
		t.Fatalf("unexpected DB defaults: %+v", cfg.DB)
	}
}
