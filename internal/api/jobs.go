package api

import (
 "encoding/json"
 "errors"
 "io"
 "net/http"

 "github.com/Softdown-prog/SoftVideo-Engine/internal/jobs"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)

func registerJobs(mux *http.ServeMux,q *jobs.Queue){
 mux.HandleFunc("POST /v1/jobs",func(w http.ResponseWriter,r *http.Request){
  r.Body=http.MaxBytesReader(w,r.Body,1<<20)
  d:=json.NewDecoder(r.Body);d.DisallowUnknownFields()
  var p timeline.Project
  if d.Decode(&p)!=nil||d.Decode(new(any))!=io.EOF{reply(w,400,map[string]string{"error":"invalid project JSON"});return}
  j,err:=q.Submit(p);if err!=nil{jobError(w,err);return}
  w.Header().Set("Location","/v1/jobs/"+j.ID);reply(w,202,j)
 })
 mux.HandleFunc("GET /v1/jobs/{id}",func(w http.ResponseWriter,r *http.Request){
  j,err:=q.Get(r.PathValue("id"));if err!=nil{jobError(w,err);return};reply(w,200,j)
 })
 mux.HandleFunc("POST /v1/jobs/{id}/cancel",func(w http.ResponseWriter,r *http.Request){
  j,err:=q.Cancel(r.PathValue("id"));if err!=nil{jobError(w,err);return};reply(w,200,j)
 })
 mux.HandleFunc("GET /v1/jobs/{id}/output",func(w http.ResponseWriter,r *http.Request){
  f,err:=q.Output(r.PathValue("id"));if err!=nil{jobError(w,err);return};defer f.Close()
  info,err:=f.Stat();if err!=nil{jobError(w,err);return}
  w.Header().Set("Content-Type","video/mp4")
  w.Header().Set("Content-Disposition","attachment; filename=output.mp4")
  http.ServeContent(w,r,"output.mp4",info.ModTime(),f)
 })
}

func jobError(w http.ResponseWriter,err error){
 status:=500
 switch{
 case errors.Is(err,jobs.ErrNotFound):status=404
 case errors.Is(err,jobs.ErrFull):status=429
 case errors.Is(err,jobs.ErrConflict):status=409
 case errors.Is(err,jobs.ErrClosed):status=503
 case errors.Is(err,jobs.ErrInvalid):status=422
 }
 reply(w,status,map[string]string{"error":http.StatusText(status)})
}
