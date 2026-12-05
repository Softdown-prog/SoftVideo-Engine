package api

import (
 "net/http"
 "net/http/httptest"
 "strings"
 "testing"

 "github.com/Softdown-prog/SoftVideo-Engine/internal/auth"
)

func TestAuthorization(t *testing.T){
 write,read:=strings.Repeat("a",64),strings.Repeat("b",64)
 p,err:=auth.NewPolicy(write,read);if err!=nil{t.Fatal(err)}
 h:=WithAuth(New(),p)
 project:=`{"version":1,"width":90,"height":160,"fps":30,"clips":[{"media_id":"x","start_ms":0,"duration_ms":1000}]}`
 for _,tc:=range []struct{method,path,token,origin string;code int}{
  {"GET","/health","","",401},{"GET","/health",strings.Repeat("c",64),"",401},
  {"GET","/health",write,"",200},{"GET","/health",read,"",200},
  {"POST","/v1/projects/validate",read,"",403},{"POST","/v1/projects/validate",write,"",200},
  {"GET","/health",write,"https://example.com",403},{"GET","/missing","","",401},
 }{
  r:=httptest.NewRequest(tc.method,tc.path,strings.NewReader(project))
  if tc.token!=""{r.Header.Set("Authorization","Bearer "+tc.token)}
  if tc.origin!=""{r.Header.Set("Origin",tc.origin)}
  w:=httptest.NewRecorder();h.ServeHTTP(w,r)
  if w.Code!=tc.code{t.Fatalf("%s %s: %d want %d",tc.method,tc.path,w.Code,tc.code)}
  if strings.Contains(w.Body.String(),write)||strings.Contains(w.Body.String(),read){t.Fatal("credential leaked")}
 }
 r:=httptest.NewRequest("GET","/health",nil)
 r.Header.Add("Authorization","Bearer "+write);r.Header.Add("Authorization","Bearer "+read)
 w:=httptest.NewRecorder();h.ServeHTTP(w,r);if w.Code!=401{t.Fatal(w.Code)}
 local:=WithAuth(New(),auth.Policy{})
 w=httptest.NewRecorder();local.ServeHTTP(w,httptest.NewRequest(http.MethodGet,"/health",nil));if w.Code!=200{t.Fatal(w.Code)}
 r=httptest.NewRequest("GET","/health",nil);r.Header.Set("Origin","null")
 w=httptest.NewRecorder();local.ServeHTTP(w,r);if w.Code!=403{t.Fatal(w.Code)}
}

func TestTokenConfiguration(t *testing.T){
 valid:=strings.Repeat("a",64)
 for _,tc:=range [][2]string{{"",valid},{"short",""},{valid,valid},{strings.ToUpper(valid),""},{valid,"bad"}}{
  if _,err:=auth.NewPolicy(tc[0],tc[1]);err==nil{t.Fatal("invalid configuration accepted")}
 }
}
