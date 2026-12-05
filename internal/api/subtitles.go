package api

import (
 "encoding/json"
 "io"
 "net/http"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/subtitles"
)
func registerSubtitles(mux *http.ServeMux){
 mux.HandleFunc("POST /v1/subtitles/parse",func(w http.ResponseWriter,r *http.Request){
  r.Body=http.MaxBytesReader(w,r.Body,512<<10)
  d:=json.NewDecoder(r.Body);d.DisallowUnknownFields()
  var a struct{Format string `json:"format"`;Text string `json:"text"`}
  if d.Decode(&a)!=nil||d.Decode(new(any))!=io.EOF{reply(w,400,map[string]string{"error":"invalid subtitle request"});return}
  cues,err:=subtitles.Parse(a.Format,a.Text)
  if err!=nil{reply(w,422,map[string]string{"error":err.Error()});return}
  reply(w,200,map[string]any{"version":1,"captions":cues})
 })
}
