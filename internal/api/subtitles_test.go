package api

import (
 "strings"
 "testing"
 "net/http/httptest"
)
func TestParseSubtitleAPI(t *testing.T){
 for _,tc:=range []struct{body string;status int}{
  {`{"format":"vtt","text":"WEBVTT\n\n00:00.000 --> 00:01.000\nOlá"}`,200},
  {`{"format":"vtt","text":"bad"}`,422},
  {`{"format":"vtt","text":"bad","path":"x"}`,400},
 }{
  w:=httptest.NewRecorder();New().ServeHTTP(w,httptest.NewRequest("POST","/v1/subtitles/parse",strings.NewReader(tc.body)))
  if w.Code!=tc.status{t.Fatal(w.Code,w.Body.String())}
 }
}
