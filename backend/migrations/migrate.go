package migrations

import (
 "context"
 _ "embed"
 "github.com/jackc/pgx/v5/pgxpool"
)

//go:embed 001_identity.sql
var initial string

func Apply(ctx context.Context, db *pgxpool.Pool) error {
 tx, err := db.Begin(ctx); if err != nil { return err }; defer tx.Rollback(ctx)
 if _, err = tx.Exec(ctx, "SELECT pg_advisory_xact_lock(410083701)"); err != nil { return err }
 if _, err = tx.Exec(ctx, "CREATE TABLE IF NOT EXISTS schema_migrations (version integer PRIMARY KEY, applied_at timestamptz NOT NULL DEFAULT now())"); err != nil { return err }
 var exists bool
 if err = tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version=1)").Scan(&exists); err != nil { return err }
 if !exists {
  if _, err = tx.Exec(ctx, initial); err != nil { return err }
  if _, err = tx.Exec(ctx, "INSERT INTO schema_migrations(version) VALUES (1)"); err != nil { return err }
 }
 return tx.Commit(ctx)
}
