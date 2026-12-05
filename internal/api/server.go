package api

import (
 "encoding/json"
 "io"
 "net/http"

 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/media"
)

func New(stores ...*media.Store) http.Handler {
 mux:=http.NewServeMux()
 mux.HandleFunc("GET /health",func(w http.ResponseWriter,r *http.Request){reply(w,200,map[string]any{"status":"ok","rendering":false})})
 mux.HandleFunc("POST /v1/projects/validate",validate)
 if len(stores)>0 && stores[0]!=nil {registerMedia(mux,stores[0])}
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
