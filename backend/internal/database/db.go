package database

import (
	"context"
	"crypto/x509"
	"database/sql"
	"fmt"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
)

type DB struct {
	*sql.DB
}

// Connect establishes connection to PostgreSQL with pool settings
func Connect(databaseURL string, migrate bool) (*DB, error) {
	production := os.Getenv("ENVIRONMENT") == "production" && !migrate
	if production {
		dsn, err := url.Parse(databaseURL)
		if err != nil || (dsn.Scheme != "postgresql" && dsn.Scheme != "postgres") || dsn.Query().Get("sslmode") != "verify-full" {
			return nil, fmt.Errorf("PostgreSQL em produção exige sslmode=verify-full")
		}
	}
	cfg, err := pgx.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("configuração do PostgreSQL inválida")
	}
	if pem := os.Getenv("SUPABASE_DB_CA"); production && pem != "" {
		roots := x509.NewCertPool()
		if cfg.TLSConfig == nil || cfg.TLSConfig.InsecureSkipVerify || !roots.AppendCertsFromPEM([]byte(pem)) {
			return nil, fmt.Errorf("certificado raiz do PostgreSQL inválido")
		}
		cfg.TLSConfig.RootCAs = roots
		for _, fallback := range cfg.Fallbacks {
			if fallback.TLSConfig == nil || fallback.TLSConfig.InsecureSkipVerify {
				return nil, fmt.Errorf("fallback do PostgreSQL exige verificação TLS")
			}
			fallback.TLSConfig.RootCAs = roots
		}
	}
	db := stdlib.OpenDB(*cfg)

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	if !migrate {
		db.SetMaxOpenConns(3)
		db.SetMaxIdleConns(1)
	}
	db.SetConnMaxLifetime(5 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("erro ao conectar com banco de dados: %w", err)
	}

	log.Println("[Database] Conexão com PostgreSQL estabelecida com sucesso.")
	return &DB{db}, nil
}

// RunMigrations executes all .up.sql files located in migrationsDir in order
func (db *DB) RunMigrations(migrationsDir string) error {
	log.Printf("[Database] Executando migrações a partir de %s...", migrationsDir)

	files, err := os.ReadDir(migrationsDir)
	if err != nil {
		// Fallback check if running from inside cmd or root
		altDir := filepath.Join("..", "..", "migrations")
		var errAlt error
		files, errAlt = os.ReadDir(altDir)
		if errAlt == nil {
			migrationsDir = altDir
		} else {
			return fmt.Errorf("não foi possível ler diretório de migrações: %w", err)
		}
	}

	var migrationFiles []string
	for _, f := range files {
		if !f.IsDir() && strings.HasSuffix(f.Name(), ".up.sql") {
			migrationFiles = append(migrationFiles, filepath.Join(migrationsDir, f.Name()))
		}
	}

	sort.Strings(migrationFiles)

	// Serialize migration runners and record each migration atomically.
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(731825417)`); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `CREATE SCHEMA IF NOT EXISTS agenda_internal; REVOKE ALL ON SCHEMA agenda_internal FROM PUBLIC; CREATE TABLE IF NOT EXISTS agenda_internal.schema_migrations (name text PRIMARY KEY, applied_at timestamptz NOT NULL DEFAULT now())`); err != nil {
		return err
	}
	for _, mFile := range migrationFiles {
		name := filepath.Base(mFile)
		var applied bool
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM agenda_internal.schema_migrations WHERE name=$1)`, name).Scan(&applied); err != nil {
			return err
		}
		if applied {
			continue
		}
		content, err := os.ReadFile(mFile)
		if err != nil {
			return fmt.Errorf("leitura de migration %s: %w", name, err)
		}
		if _, err = tx.ExecContext(ctx, string(content)); err != nil {
			return fmt.Errorf("migration %s: %w", name, err)
		}
		if _, err = tx.ExecContext(ctx, `INSERT INTO agenda_internal.schema_migrations(name) VALUES ($1)`, name); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}

	log.Println("[Database] Todas as migrações aplicadas com sucesso.")
	return nil
}
