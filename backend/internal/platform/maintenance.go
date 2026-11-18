package platform

import(
 "context"
 "log/slog"
 "time"
 "github.com/jackc/pgx/v5/pgxpool"
)
func Maintain(ctx context.Context,db *pgxpool.Pool){
 run:=func(){
  c,cancel:=context.WithTimeout(ctx,15*time.Second);defer cancel()
  for _,query:=range []string{
   "DELETE FROM sessions WHERE token_hash IN (SELECT token_hash FROM sessions WHERE expires_at<=now() LIMIT 10000)",
   "DELETE FROM api_rate_windows WHERE (bucket,window_start) IN (SELECT bucket,window_start FROM api_rate_windows WHERE window_start<now()-interval '2 hours' LIMIT 10000)",
  }{if _,err:=db.Exec(c,query);err!=nil{slog.Warn("maintenance query failed");return}}
 }
 run();ticker:=time.NewTicker(5*time.Minute);defer ticker.Stop()
 for{select{case <-ctx.Done():return;case <-ticker.C:run()}}
}
