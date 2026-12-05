package api

import (
 "errors"
 "net/http"
 "strconv"
 "strings"

 "github.com/Softdown-prog/SoftVideo-Engine/internal/jobs"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/review"
)

func registerSheet(mux *http.ServeMux,q *jobs.Queue,extractor *review.Extractor){
 mux.HandleFunc("GET /v1/jobs/{id}/sheet",func(w http.ResponseWriter,r *http.Request){
  values:=r.URL.Query()
  bad:=func(){reply(w,400,map[string]string{"error":"invalid sheet parameters"})}
  for key,v:=range values{if (key!="at_ms"&&key!="max_edge"&&key!="columns")||len(v)!=1{bad();return}}
  raw:=values.Get("at_ms")
  if len(raw)>120{bad();return}
  parts:=strings.Split(raw,",")
  if len(parts)<2||len(parts)>12{bad();return}
  times:=make([]int64,len(parts))
  for i,part:=range parts{
   n,err:=strconv.ParseInt(part,10,64)
   if err!=nil||n<0||n>3600000||(i>0&&n<=times[i-1]){bad();return}
   times[i]=n
  }
  edge,columns:=240,min(3,len(times))
  var err error
  if values.Has("max_edge"){edge,err=strconv.Atoi(values.Get("max_edge"));if err!=nil||edge<64||edge>320{bad();return}}
  if values.Has("columns"){columns,err=strconv.Atoi(values.Get("columns"));if err!=nil||columns<1||columns>4||columns>len(times){bad();return}}
  f,err:=q.Output(r.PathValue("id"));if err!=nil{jobError(w,err);return};defer f.Close()
  data,err:=extractor.Sheet(r.Context(),f.Name(),times,edge,columns)
  if err!=nil{
   status:=500
   switch{case errors.Is(err,review.ErrBusy):status=429;case errors.Is(err,review.ErrInvalid):status=400;case errors.Is(err,review.ErrNoFrame):status=422}
   reply(w,status,map[string]string{"error":http.StatusText(status)});return
  }
  w.Header().Set("Content-Type","image/jpeg")
  w.Header().Set("Cache-Control","no-store")
  w.Header().Set("X-Content-Type-Options","nosniff")
  w.Header().Set("X-Frame-Timestamps-MS",raw)
  w.Header().Set("X-Sheet-Columns",strconv.Itoa(columns))
  w.WriteHeader(200)
  _,_=w.Write(data)
 })
}
