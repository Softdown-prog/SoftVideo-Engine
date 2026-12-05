package api

import (
 "errors"
 "net/http"
 "strconv"

 "github.com/Softdown-prog/SoftVideo-Engine/internal/jobs"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/review"
)

func registerPreview(mux *http.ServeMux,q *jobs.Queue,extractor *review.Extractor){
 mux.HandleFunc("GET /v1/jobs/{id}/preview",func(w http.ResponseWriter,r *http.Request){
  values:=r.URL.Query()
  bad:=func(){reply(w,400,map[string]string{"error":"invalid preview parameters"})}
  for key,v:=range values{if (key!="at_ms"&&key!="duration_ms"&&key!="max_edge")||len(v)!=1{bad();return}}
  at,err:=strconv.ParseInt(values.Get("at_ms"),10,64)
  if err!=nil||at<0||at>3600000{bad();return}
  length,err:=strconv.ParseInt(values.Get("duration_ms"),10,64)
  if err!=nil||length<250||length>30000{bad();return}
  edge:=360
  if values.Has("max_edge"){edge,err=strconv.Atoi(values.Get("max_edge"));if err!=nil||edge<128||edge>480||edge%2!=0{bad();return}}
  f,err:=q.Output(r.PathValue("id"));if err!=nil{jobError(w,err);return};defer f.Close()
  data,err:=extractor.Preview(r.Context(),f.Name(),at,length,edge)
  if err!=nil{
   status:=500
   switch{case errors.Is(err,review.ErrBusy):status=429;case errors.Is(err,review.ErrInvalid):status=400;case errors.Is(err,review.ErrNoFrame):status=422}
   reply(w,status,map[string]string{"error":http.StatusText(status)});return
  }
  w.Header().Set("Content-Type","video/mp4")
  w.Header().Set("Cache-Control","no-store")
  w.Header().Set("X-Content-Type-Options","nosniff")
  w.Header().Set("Content-Length",strconv.Itoa(len(data)))
  w.WriteHeader(200)
  _,_=w.Write(data)
 })
}
