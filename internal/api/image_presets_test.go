package api

import (
 "encoding/json"
 "net/http/httptest"
 "strings"
 "testing"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/auth"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)

func TestImagePresetCatalog(t *testing.T){
 write,read:=strings.Repeat("a",64),strings.Repeat("b",64)
 p,err:=auth.NewPolicy(write,read);if err!=nil{t.Fatal(err)}
 h:=WithAuth(New(),p)
 for _,tc:=range []struct{method,path,token string;status int}{
  {"GET","/v1/presets/image","",401},
  {"GET","/v1/presets/image",read,200},
  {"GET","/v1/presets/image",write,200},
  {"GET","/v1/presets/image?foo=bar",read,400},
  {"POST","/v1/presets/image",read,403},
  {"POST","/v1/presets/image",write,405},
 }{
  r:=httptest.NewRequest(tc.method,tc.path,nil)
  if tc.token!=""{r.Header.Set("Authorization","Bearer "+tc.token)}
  w:=httptest.NewRecorder();h.ServeHTTP(w,r)
  if w.Code!=tc.status{t.Fatal(tc,w.Code)}
  if tc.status==200{
   var catalog struct{Version int `json:"version"`;Presets []timeline.ImagePreset `json:"presets"`}
   if err=json.Unmarshal(w.Body.Bytes(),&catalog);err!=nil||catalog.Version!=1||len(catalog.Presets)!=5{t.Fatal(catalog,err)}
  }
 }
}
