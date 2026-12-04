// migrate-local only targets the isolated ERP PostgreSQL instance on loopback.
package main

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"time"

	_ "github.com/lib/pq"
	"example.com/jkerp/erp/backend/db"
)

func main() {
	name := flag.String("database", "erp_dev", "erp_dev or erp_test only")
	flag.Parse()
	if err := migrate(*name); err != nil {
		log.Fatal(err)
	}
}

func migrate(name string) error {
	dsn, err := db.LocalConnectionString(name)
	if err != nil {
		return err
	}
	database, err := sql.Open("postgres", dsn)
	if err != nil {
		return err
	}
	defer database.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	conn, err := database.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	if _, err := conn.ExecContext(ctx, `SELECT pg_advisory_lock(82469712)`); err != nil {
		return err
	}
	defer func() { _, _ = conn.ExecContext(context.Background(), `SELECT pg_advisory_unlock(82469712)`) }()
	if _, err := conn.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS public.erp_schema_migrations (name text PRIMARY KEY, checksum text NOT NULL, applied_at timestamptz NOT NULL DEFAULT now())`); err != nil {
		return err
	}
	files, err := filepath.Glob("db/migrations/*.up.sql")
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return fmt.Errorf("no migrations found; run from be-hris")
	}
	sort.Strings(files)
	for _, file := range files {
		contents, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		filename := filepath.Base(file)
		checksum := fmt.Sprintf("%x", sha256.Sum256(contents))
		var existing string
		err = conn.QueryRowContext(ctx, `SELECT checksum FROM public.erp_schema_migrations WHERE name=$1`, filename).Scan(&existing)
		if err == nil {
			if existing != checksum {
				return fmt.Errorf("migration changed after being applied: %s", filename)
			}
			continue
		}
		if err != sql.ErrNoRows {
			return err
		}
		tx, err := conn.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, string(contents)); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("%s: %w", filename, err)
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO public.erp_schema_migrations(name, checksum) VALUES ($1,$2)`, filename, checksum); err != nil {
			_ = tx.Rollback()
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
		log.Printf("applied %s on %s at 127.0.0.1:55432", filename, name)
	}
	log.Printf("local migrations ready: %s", name)
	return nil
}
