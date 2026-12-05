package api

import (
 "net/http/httptest"
 "strings"
 "testing"
)

func TestAPI(t *testing.T) {
 h:=New()
 valid:=`{"version":1,"width":1080,"height":1920,"fps":30,"clips":[{"media_id":"clip1","start_ms":0,"duration_ms":15000}]}`
 for _,tc:=range []struct{method,path,body string;status int}{
 {"GET","/health","",200},
 {"POST","/v1/projects/validate",valid,200},
 {"POST","/v1/projects/validate","{}",422},
 {"POST","/v1/projects/validate",valid+" {}",400},
 {"POST","/v1/projects/validate",`{"command":"ffmpeg"}`,400},
 {"POST","/v1/projects/validate",strings.Repeat(" ",1<<20)+valid,400},
 {"GET","/v1/projects/validate","",405},
 } {
  w:=httptest.NewRecorder()
  h.ServeHTTP(w,httptest.NewRequest(tc.method,tc.path,strings.NewReader(tc.body)))
  if w.Code!=tc.status {t.Errorf("%s %s: got %d want %d",tc.method,tc.path,w.Code,tc.status)}
 }
}
