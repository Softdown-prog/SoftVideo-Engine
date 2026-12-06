package api

import (
 "encoding/json"
 "io"
 "net/http"

 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/media"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/jobs"
)

func New(stores ...*media.Store) http.Handler {
 var store *media.Store
 if len(stores)>0 {store=stores[0]}
 return NewWithJobs(store,nil)
}

func NewWithJobs(store *media.Store,q *jobs.Queue) http.Handler {
 mux:=http.NewServeMux()
 mux.HandleFunc("GET /health",func(w http.ResponseWriter,r *http.Request){reply(w,200,map[string]any{"status":"ok","rendering":q!=nil})})
 mux.HandleFunc("POST /v1/projects/validate",validate)
 registerImagePresets(mux)
 registerTransitionPresets(mux)
 registerLayoutTemplates(mux)
 registerSubtitles(mux)
 registerCapabilities(mux,store!=nil,q!=nil)
 if store!=nil {registerMedia(mux,store)}
 if q!=nil {registerJobs(mux,q);registerReview(mux,q)}
 return mux
}

func reply(w http.ResponseWriter,status int,body any) {
 w.Header().Set("Content-Type","application/json")
 w.WriteHeader(status)
 _=json.NewEncoder(w).Encode(body)
}

func validate(w http.ResponseWriter,r *http.Request) {
 r.Body=http.MaxBytesReader(w,r.Body,1<<20)
 d:=json.NewDecoder(r.Body)
 d.DisallowUnknownFields()
 var p timeline.Project
 if err:=d.Decode(&p);err!=nil {reply(w,400,map[string]string{"error":"invalid project JSON"});return}
 if err:=d.Decode(new(any));err!=io.EOF {reply(w,400,map[string]string{"error":"expected one JSON object"});return}
 if err:=timeline.Validate(p);err!=nil {reply(w,422,map[string]string{"error":err.Error()});return}
 reply(w,200,map[string]bool{"valid":true})
}
