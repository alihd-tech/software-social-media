package main

import (
 "context"
 "errors"
 "log"
 "net/http"
 "os"
 "os/signal"
 "syscall"
 "time"
 "github.com/jackc/pgx/v5/pgxpool"
 "github.com/alihd-tech/software-social-media/backend/internal/platform"
 "github.com/alihd-tech/software-social-media/backend/internal/identity"
 "github.com/alihd-tech/software-social-media/backend/internal/software"
 "github.com/alihd-tech/software-social-media/backend/internal/social"
)
func main() {
 ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM); defer stop()
 db,err:=pgxpool.New(ctx,platform.DatabaseURL()); if err!=nil {log.Fatal(err)}; defer db.Close()
 mux:=http.NewServeMux()
 mux.HandleFunc("GET /healthz",func(w http.ResponseWriter,r *http.Request){w.Write([]byte("ok"))})
 mux.HandleFunc("GET /readyz",func(w http.ResponseWriter,r *http.Request){c,cancel:=context.WithTimeout(r.Context(),2*time.Second);defer cancel();if err:=db.Ping(c);err!=nil{http.Error(w,"not ready",503);return};var ready bool;if err:=db.QueryRow(c,"SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version=6)").Scan(&ready);err!=nil||!ready{http.Error(w,"not ready",503);return};w.Write([]byte("ready"))})
 identity.New(db).Register(mux)
 software.New(db).Register(mux)
 socialAPI:=social.New(db)
 socialAPI.Register(mux)
 socialAPI.RegisterDiscovery(mux)
 socialAPI.RegisterLifecycle(mux)
 socialAPI.RegisterCommunity(mux)
 socialAPI.RegisterMessaging(mux)
 socialAPI.RegisterReputation(mux)
 socialAPI.RegisterManagedReputation(mux)
 origins:=platform.Origins()
 handler:=http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  w.Header().Set("X-Content-Type-Options","nosniff")
  w.Header().Set("Cache-Control","no-store")
  if origin:=r.Header.Get("Origin");origin!="" {
   w.Header().Add("Vary","Origin")
   if !origins[origin] {http.Error(w,"origin not allowed",403);return}
   w.Header().Set("Access-Control-Allow-Origin",origin)
   w.Header().Set("Access-Control-Allow-Headers","Authorization, Content-Type")
   w.Header().Set("Access-Control-Allow-Methods","GET, POST, PATCH, PUT, DELETE, OPTIONS")
   if r.Method=="OPTIONS" {w.WriteHeader(204);return}
  }
  mux.ServeHTTP(w,r)
 })
 srv:=&http.Server{Addr:platform.Env("HTTP_ADDR",":8080"),Handler:handler,ReadHeaderTimeout:5*time.Second,ReadTimeout:15*time.Second,WriteTimeout:20*time.Second,IdleTimeout:60*time.Second}
 go func(){<-ctx.Done();c,cancel:=context.WithTimeout(context.Background(),10*time.Second);defer cancel();_ = srv.Shutdown(c)}()
 log.Print("API listening on ",srv.Addr)
 if err=srv.ListenAndServe();err!=nil&&!errors.Is(err,http.ErrServerClosed){log.Fatal(err)}
}
