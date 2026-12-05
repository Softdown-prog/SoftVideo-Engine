package api

import (
 "errors"
 "net/http"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/media"
)

func registerPNG(mux *http.ServeMux,s *media.Store){
 mux.HandleFunc("POST /v1/media/png",func(w http.ResponseWriter,r *http.Request){
  if r.URL.RawQuery!=""{reply(w,400,map[string]string{"error":"unexpected query"});return}
  a,err:=s.ImportPNG(r.Context(),r.Body)
  if err!=nil{
   status:=500
   switch{case errors.Is(err,media.ErrTooLarge):status=413;case errors.Is(err,media.ErrInvalid):status=422;case errors.Is(err,media.ErrBusy):status=429}
   reply(w,status,map[string]string{"error":http.StatusText(status)});return
  }
  reply(w,201,a)
 })
}
