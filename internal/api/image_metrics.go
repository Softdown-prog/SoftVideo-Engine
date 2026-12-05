package api

import (
 "errors"
 "net/http"
 "net/url"
 "strconv"
 "strings"

 "github.com/Softdown-prog/SoftVideo-Engine/internal/jobs"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/review"
)

func metricTimes(raw string)([]int64,error){
 if len(raw)>128{return nil,review.ErrInvalid}
 q,err:=url.ParseQuery(raw)
 if err!=nil||len(q)!=1||len(q["at_ms"])!=1{return nil,review.ErrInvalid}
 parts:=strings.Split(q.Get("at_ms"),",")
 if len(parts)>review.MaxMetricSamples{return nil,review.ErrInvalid}
 times:=make([]int64,len(parts))
 for i,p:=range parts{
  n,err:=strconv.ParseInt(p,10,64)
  if err!=nil{return nil,review.ErrInvalid};times[i]=n
 }
 if !review.ValidMetricTimes(times){return nil,review.ErrInvalid}
 return times,nil
}

func registerImageMetrics(mux *http.ServeMux,q *jobs.Queue,e *review.Extractor){
 mux.HandleFunc("GET /v1/jobs/{id}/image-metrics",func(w http.ResponseWriter,r *http.Request){
  times,err:=metricTimes(r.URL.RawQuery)
  if err!=nil{reply(w,400,map[string]string{"error":"invalid image metrics timestamps"});return}
  f,err:=q.Output(r.PathValue("id"));if err!=nil{jobError(w,err);return};defer f.Close()
  report,err:=e.ImageMetrics(r.Context(),f.Name(),times)
  if err!=nil{
   status:=500
   switch{case errors.Is(err,review.ErrBusy):status=429;case errors.Is(err,review.ErrInvalid):status=400;case errors.Is(err,review.ErrNoFrame):status=422}
   reply(w,status,map[string]string{"error":http.StatusText(status)});return
  }
  w.Header().Set("Cache-Control","no-store")
  reply(w,200,report)
 })
}
