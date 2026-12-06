package api

import (
 "errors"
 "net/http"
 "net/url"
 "regexp"
 "strconv"

 "github.com/Softdown-prog/SoftVideo-Engine/internal/jobs"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/review"
)

var comparisonID=regexp.MustCompile("^[a-f0-9]{32}$")

func comparisonQuery(raw string)(string,[]int64,int,error){
 invalid:=func()(string,[]int64,int,error){return "",nil,0,review.ErrInvalid}
 if len(raw)>256{return invalid()}
 q,err:=url.ParseQuery(raw);if err!=nil{return invalid()}
 for k,v:=range q{if (k!="other_id"&&k!="at_ms"&&k!="max_edge")||len(v)!=1{return invalid()}}
 other:=q.Get("other_id")
 if !comparisonID.MatchString(other){return invalid()}
 times,err:=metricTimes(url.Values{"at_ms":{q.Get("at_ms")}}.Encode())
 if err!=nil||!review.ValidComparisonTimes(times){return invalid()}
 edge:=320
 if q.Has("max_edge"){edge,err=strconv.Atoi(q.Get("max_edge"));if err!=nil||edge<64||edge>320{return invalid()}}
 return other,times,edge,nil
}

func registerComparison(mux *http.ServeMux,q *jobs.Queue,e *review.Extractor){
 mux.HandleFunc("GET /v1/jobs/{id}/compare",func(w http.ResponseWriter,r *http.Request){
  id:=r.PathValue("id")
  other,times,edge,err:=comparisonQuery(r.URL.RawQuery)
  if err!=nil||!comparisonID.MatchString(id)||id==other{reply(w,400,map[string]string{"error":"invalid comparison arguments"});return}
  a,err:=q.Get(id);if err!=nil{jobError(w,err);return}
  b,err:=q.Get(other);if err!=nil{jobError(w,err);return}
  first,err:=q.Output(id);if err!=nil{jobError(w,err);return};defer first.Close()
  second,err:=q.Output(other);if err!=nil{jobError(w,err);return};defer second.Close()
  if a.Project.Width!=b.Project.Width||a.Project.Height!=b.Project.Height||a.Project.FPS!=b.Project.FPS||a.Project.OutputDurationMS()!=b.Project.OutputDurationMS(){
   reply(w,422,map[string]string{"error":"renders must have equal dimensions, FPS and nominal duration"});return
  }
  for _,at:=range times{if at>=a.Project.OutputDurationMS(){reply(w,422,map[string]string{"error":"comparison time exceeds timeline"});return}}
  data,err:=e.Compare(r.Context(),first.Name(),second.Name(),times,edge)
  if err!=nil{
   status:=500
   switch{case errors.Is(err,review.ErrBusy):status=429;case errors.Is(err,review.ErrInvalid),errors.Is(err,review.ErrNoFrame):status=422}
   reply(w,status,map[string]string{"error":http.StatusText(status)});return
  }
  w.Header().Set("Content-Type","image/jpeg")
  w.Header().Set("Cache-Control","no-store")
  w.Header().Set("X-Content-Type-Options","nosniff")
  w.WriteHeader(200);_,_=w.Write(data)
 })
}
