package api

import (
 "bytes"
 "encoding/json"
 "image"
 "image/png"
 "net/http/httptest"
 "strings"
 "testing"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/auth"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/media"
)
func TestPNGAPI(t *testing.T){
 s,err:=media.NewStore(t.TempDir(),media.MaxPNGBytes,testProbe{});if err!=nil{t.Fatal(err)}
 write,read:=strings.Repeat("a",64),strings.Repeat("b",64)
 policy,err:=auth.NewPolicy(write,read);if err!=nil{t.Fatal(err)}
 h:=WithAuth(New(s),policy)
 var data bytes.Buffer
 if err=png.Encode(&data,image.NewNRGBA(image.Rect(0,0,16,16)));err!=nil{t.Fatal(err)}
 for _,tc:=range []struct{token,query string;body []byte;status int}{
  {"","",data.Bytes(),401},{read,"",data.Bytes(),403},{write,"?url=x",data.Bytes(),400},
  {write,"",[]byte("bad"),422},{write,"",data.Bytes(),201},
 }{
  r:=httptest.NewRequest("POST","/v1/media/png"+tc.query,bytes.NewReader(tc.body))
  if tc.token!=""{r.Header.Set("Authorization","Bearer "+tc.token)}
  w:=httptest.NewRecorder();h.ServeHTTP(w,r)
  if w.Code!=tc.status{t.Fatal(tc.status,w.Code,w.Body.String())}
  if tc.status==201{
   var a media.Asset
   if err=json.Unmarshal(w.Body.Bytes(),&a);err!=nil||a.Kind!=media.PNGKind{t.Fatal(a,err)}
   r=httptest.NewRequest("GET","/v1/media/"+a.ID,nil);r.Header.Set("Authorization","Bearer "+read)
   w=httptest.NewRecorder();h.ServeHTTP(w,r)
   if w.Code!=200{t.Fatal(w.Code)}
  }
 }
}
