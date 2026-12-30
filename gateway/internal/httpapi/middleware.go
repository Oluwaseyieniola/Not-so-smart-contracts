package httpapi

import (
 "crypto/rand"
 "encoding/hex"
 "net/http"
)

func requestID(next http.Handler) http.Handler {
 return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
  var id [16]byte
  if _, err := rand.Read(id[:]); err == nil { w.Header().Set("X-Request-ID", hex.EncodeToString(id[:])) }
  next.ServeHTTP(w, r)
 })
}
func securityHeaders(next http.Handler) http.Handler {
 return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
  w.Header().Set("X-Content-Type-Options", "nosniff")
  w.Header().Set("Cache-Control", "no-store")
  w.Header().Set("Referrer-Policy", "no-referrer")
  next.ServeHTTP(w, r)
 })
}
