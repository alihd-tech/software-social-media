package main

import (
 "context"
 "log"
 "time"
 "github.com/jackc/pgx/v5/pgxpool"
 "github.com/alihd-tech/software-social-media/backend/internal/platform"
 "github.com/alihd-tech/software-social-media/backend/migrations"
)

func main() {
 ctx,cancel:=context.WithTimeout(context.Background(),time.Minute); defer cancel()
 db,err:=pgxpool.New(ctx,platform.DatabaseURL()); if err!=nil {log.Fatal(err)}; defer db.Close()
 if err=migrations.Apply(ctx,db); err!=nil {log.Fatal(err)}
 log.Print("Migrations applied")
}
