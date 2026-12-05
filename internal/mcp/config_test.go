package mcp

import (
 "context"
 "net/http"
 "net/http/httptest"
 "strings"
 "testing"
)

func TestConfiguredClient(t *testing.T){
 token:=strings.Repeat("a",64)
 for _,tc:=range []struct{base,token string;valid bool}{
  {"","",true},{apiBase,token,true},{"https://video.example.com",token,true},{"https://video.example.com/","",false},
  {"http://video.example.com",token,false},{"http://127.0.0.1:9999",token,false},{"https://user@video.example.com",token,false},
  {"https://video.example.com/path",token,false},{"https://video.example.com?x=1",token,false},{"https://video.example.com#",token,false},{"https://video.example.com","short",false},
 }{if _,err:=NewConfiguredClient(tc.base,tc.token);(err==nil)!=tc.valid{t.Errorf("unexpected result for %s",tc.base)}}
}

func TestAuthenticatedTLSClient(t *testing.T){
 token:=strings.Repeat("a",64)
 s:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if r.Header.Get("Authorization")!="Bearer "+token||r.URL.Path!="/health"{t.Error("missing bearer or wrong route")}
  _,_=w.Write([]byte(`{"status":"ok"}`))
 }));defer s.Close()
 c,err:=NewConfiguredClient(s.URL,token);if err!=nil{t.Fatal(err)}
 // The default client must reject the untrusted test certificate.
 if r:=c.call(context.Background(),"health",nil);!r.IsError{t.Fatal("untrusted certificate accepted")}
 // Trust the fixture certificate only in this test.
 c.http.Transport=s.Client().Transport
 if r:=c.call(context.Background(),"health",nil);r.IsError{t.Fatal(r)}
}
