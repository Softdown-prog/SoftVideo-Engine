package main

import (
 "log"
 "net/http"
 "time"

 "github.com/Softdown-prog/SoftVideo-Engine/internal/api"
)

func main() {
 s:=&http.Server{Addr:"127.0.0.1:8080",Handler:api.New(),ReadHeaderTimeout:5*time.Second,ReadTimeout:10*time.Second,WriteTimeout:10*time.Second,IdleTimeout:30*time.Second}
 log.Printf("SoftVideo Engine listening on %s",s.Addr)
 log.Fatal(s.ListenAndServe())
}
