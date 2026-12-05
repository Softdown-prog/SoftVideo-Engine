package api

import (
 "context"
 "encoding/json"
 "net/http/httptest"
 "strings"
 "testing"

 "github.com/Softdown-prog/SoftVideo-Engine/internal/media"
)

type testProbe struct{}
func (testProbe) Probe(context.Context,string)(json.RawMessage,error) {return json.RawMessage(`{"streams":[{"codec_type":"video"}]}`),nil}

func TestMediaAPI(t *testing.T) {
 s,err:=media.NewStore(t.TempDir(),5,testProbe{});if err!=nil {t.Fatal(err)}
 h:=New(s)
 w:=httptest.NewRecorder();h.ServeHTTP(w,httptest.NewRequest("POST","/v1/media",strings.NewReader("12345")))
 if w.Code!=201 {t.Fatal(w.Code,w.Body.String())}
 var a media.Asset
 if err=json.Unmarshal(w.Body.Bytes(),&a);err!=nil {t.Fatal(err)}
 w=httptest.NewRecorder();h.ServeHTTP(w,httptest.NewRequest("GET","/v1/media/"+a.ID,nil))
 if w.Code!=200 {t.Fatal(w.Code)}
 w=httptest.NewRecorder();h.ServeHTTP(w,httptest.NewRequest("POST","/v1/media",strings.NewReader("123456")))
 if w.Code!=413 {t.Fatal(w.Code)}
 w=httptest.NewRecorder();h.ServeHTTP(w,httptest.NewRequest("GET","/v1/media/unknown",nil))
 if w.Code!=404 {t.Fatal(w.Code)}
}
