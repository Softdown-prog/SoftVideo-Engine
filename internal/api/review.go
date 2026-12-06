package api

import (
 "errors"
 "net/http"
 "strconv"

 "github.com/Softdown-prog/SoftVideo-Engine/internal/jobs"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/review"
)

func registerReview(mux *http.ServeMux,q *jobs.Queue){
 extractor:=review.New()
 registerQuality(mux,q,extractor)
 registerImageMetrics(mux,q,extractor)
 registerComparison(mux,q,extractor)
 registerSheet(mux,q,extractor)
 registerPreview(mux,q,extractor)
 mux.HandleFunc("GET /v1/jobs/{id}/frame",func(w http.ResponseWriter,r *http.Request){
  values:=r.URL.Query()
  for key,v:=range values{if (key!="at_ms"&&key!="max_edge")||len(v)!=1{reply(w,400,map[string]string{"error":"invalid preview query"});return}}
  at,err:=strconv.ParseInt(values.Get("at_ms"),10,64)
  if err!=nil||at<0||at>3600000{reply(w,400,map[string]string{"error":"invalid at_ms"});return}
  edge:=480
  if values.Has("max_edge"){edge,err=strconv.Atoi(values.Get("max_edge"));if err!=nil||edge<64||edge>640{reply(w,400,map[string]string{"error":"invalid max_edge"});return}}
  f,err:=q.Output(r.PathValue("id"));if err!=nil{jobError(w,err);return};defer f.Close()
  data,err:=extractor.Frame(r.Context(),f.Name(),at,edge)
  if err!=nil{
   status:=500
   switch{case errors.Is(err,review.ErrBusy):status=429;case errors.Is(err,review.ErrInvalid):status=400;case errors.Is(err,review.ErrNoFrame):status=422}
   reply(w,status,map[string]string{"error":http.StatusText(status)});return
  }
  w.Header().Set("Content-Type","image/jpeg")
  w.Header().Set("Cache-Control","no-store")
  w.Header().Set("X-Content-Type-Options","nosniff")
  w.WriteHeader(200)
  _,_=w.Write(data)
 })
}
