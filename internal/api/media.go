package api

import (
 "errors"
 "net/http"

 "github.com/Softdown-prog/SoftVideo-Engine/internal/media"
)

func registerMedia(mux *http.ServeMux,s *media.Store) {
 registerPNG(mux,s)
 mux.HandleFunc("POST /v1/media",func(w http.ResponseWriter,r *http.Request){
  a,err:=s.Import(r.Context(),r.Body)
  if err!=nil {
   status:=500
   switch {case errors.Is(err,media.ErrTooLarge):status=413;case errors.Is(err,media.ErrInvalid):status=422;case errors.Is(err,media.ErrBusy):status=429}
   reply(w,status,map[string]string{"error":http.StatusText(status)});return
  }
  reply(w,201,a)
 })
 mux.HandleFunc("GET /v1/media/{id}",func(w http.ResponseWriter,r *http.Request){
  a,err:=s.Get(r.PathValue("id"))
  if err!=nil {status:=500;if errors.Is(err,media.ErrNotFound){status=404};reply(w,status,map[string]string{"error":http.StatusText(status)});return}
  reply(w,200,a)
 })
}
