package platform

import (
 "os"
 "strings"
)

func Env(key, fallback string) string {
 if value := os.Getenv(key); value != "" { return value }
 return fallback
}
func DatabaseURL() string {
 return Env("DATABASE_URL", "postgres://software:software_dev@localhost:5432/software?sslmode=disable")
}
func Origins() map[string]bool {
 result := map[string]bool{}
 for _, origin := range strings.Split(Env("CORS_ORIGINS", "http://localhost:8081,http://localhost:19006"), ",") {
  if origin = strings.TrimSpace(origin); origin != "" { result[origin] = true }
 }
 return result
}
