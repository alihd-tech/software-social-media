package migrations

import (
 "context"
 _ "embed"
 "github.com/jackc/pgx/v5/pgxpool"
)

//go:embed 001_identity.sql
var initial string
//go:embed 002_software.sql
var software string
//go:embed 003_social.sql
var social string
//go:embed 004_lifecycle.sql
var lifecycle string
//go:embed 005_communities.sql
var communities string
//go:embed 006_reputation.sql
var reputation string
//go:embed 007_operations.sql
var operations string
const LatestVersion=7

func Apply(ctx context.Context, db *pgxpool.Pool) error {
 tx, err := db.Begin(ctx); if err != nil { return err }; defer tx.Rollback(ctx)
 if _, err = tx.Exec(ctx, "SELECT pg_advisory_xact_lock(410083701)"); err != nil { return err }
 if _, err = tx.Exec(ctx, "CREATE TABLE IF NOT EXISTS schema_migrations (version integer PRIMARY KEY, applied_at timestamptz NOT NULL DEFAULT now())"); err != nil { return err }
 for index, migration := range []string{initial,software,social,lifecycle,communities,reputation,operations} {
  version:=index+1
  var exists bool
  if err = tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version=$1)",version).Scan(&exists); err != nil { return err }
  if exists {continue}
  if _, err = tx.Exec(ctx, migration); err != nil { return err }
  if _, err = tx.Exec(ctx, "INSERT INTO schema_migrations(version) VALUES ($1)",version); err != nil { return err }
 }
 return tx.Commit(ctx)
}
