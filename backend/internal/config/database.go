package config

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"net/url"

	_ "github.com/microsoft/go-mssqldb"
)

// OpenDB loads DB settings from environment variables and opens a verified pool.
func OpenDB() (*sql.DB, error) {
	cfg, err := Load()
	if err != nil {
		return nil, err
	}
	return OpenDBWithConfig(cfg.DB)
}

// OpenDBWithConfig opens and verifies a SQL Server / Azure SQL connection pool.
func OpenDBWithConfig(cfg DBConfig) (*sql.DB, error) {
	if cfg.Server == "" || cfg.Database == "" || cfg.User == "" || cfg.Password == "" {
		return nil, fmt.Errorf("missing database configuration (require DB_SERVER, DB_NAME, DB_USER, DB_PASSWORD)")
	}

	port := cfg.Port
	if port == "" {
		port = "1433"
	}
	encrypt := cfg.Encrypt
	if encrypt == "" {
		encrypt = "true"
	}
	trustCert := cfg.TrustServerCertificate
	if trustCert == "" {
		trustCert = "false"
	}

	u := &url.URL{
		Scheme: "sqlserver",
		User:   url.UserPassword(cfg.User, cfg.Password),
		Host:   net.JoinHostPort(cfg.Server, port),
	}

	q := url.Values{}
	q.Set("database", cfg.Database)
	q.Set("encrypt", encrypt)
	q.Set("TrustServerCertificate", trustCert)
	u.RawQuery = q.Encode()

	db, err := sql.Open("sqlserver", u.String())
	if err != nil {
		return nil, fmt.Errorf("opening database: %w", err)
	}

	if cfg.MaxOpenConns > 0 {
		db.SetMaxOpenConns(cfg.MaxOpenConns)
	}
	if cfg.MaxIdleConns > 0 {
		db.SetMaxIdleConns(cfg.MaxIdleConns)
	}
	if cfg.ConnMaxLifetime > 0 {
		db.SetConnMaxLifetime(cfg.ConnMaxLifetime)
	}

	pingTimeout := cfg.PingTimeout
	if pingTimeout <= 0 {
		pingTimeout = 60 * 1e9
	}

	ctx, cancel := context.WithTimeout(context.Background(), pingTimeout)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("database ping failed: %w", err)
	}

	return db, nil
}
