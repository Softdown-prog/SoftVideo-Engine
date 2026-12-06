package api

import (
 "encoding/json"
 "net/http/httptest"
 "testing"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)
func TestCapabilities(t *testing.T){
 h:=New()
 for _,path:=range []string{"/v1/capabilities","/v1/presets/export"}{
  w:=httptest.NewRecorder();h.ServeHTTP(w,httptest.NewRequest("GET",path,nil))
  if w.Code!=200{t.Fatal(w.Code)}
  var v struct{Version int `json:"version"`;Rendering bool `json:"rendering_enabled"`;Media bool `json:"media_enabled"`;Example timeline.Project `json:"example_project"`;Presets []timeline.ExportPreset `json:"presets"`}
  if err:=json.Unmarshal(w.Body.Bytes(),&v);err!=nil||v.Version!=1||v.Rendering||v.Media{t.Fatal(v,err)}
  if path=="/v1/capabilities"{if err:=timeline.Validate(v.Example);err!=nil{t.Fatal(err)}}else if len(v.Presets)!=6{t.Fatal(v.Presets)}
  w=httptest.NewRecorder();h.ServeHTTP(w,httptest.NewRequest("GET",path+"?url=x",nil));if w.Code!=400{t.Fatal(w.Code)}
 }
}
