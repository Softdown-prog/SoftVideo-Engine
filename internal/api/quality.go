package api

import (
 "errors"
 "net/http"

 "github.com/Softdown-prog/SoftVideo-Engine/internal/jobs"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/review"
)

func registerQuality(mux *http.ServeMux,q *jobs.Queue,extractor *review.Extractor){
 mux.HandleFunc("GET /v1/jobs/{id}/quality",func(w http.ResponseWriter,r *http.Request){
  if r.URL.RawQuery!=""{reply(w,400,map[string]string{"error":"quality does not accept query parameters"});return}
  f,err:=q.Output(r.PathValue("id"));if err!=nil{jobError(w,err);return};defer f.Close()
  report,err:=extractor.Quality(r.Context(),f.Name())
  if err!=nil{status:=500;if errors.Is(err,review.ErrBusy){status=429};reply(w,status,map[string]string{"error":http.StatusText(status)});return}
  w.Header().Set("Cache-Control","no-store")
  reply(w,200,report)
 })
}
