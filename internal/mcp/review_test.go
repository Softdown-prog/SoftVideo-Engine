package mcp

import (
 "bytes"
 "context"
 "encoding/base64"
 "encoding/json"
 "image"
 "image/jpeg"
 "net/http"
 "net/http/httptest"
 "strings"
 "sync/atomic"
 "testing"
)

func TestReviewTools(t *testing.T){
 const id="0123456789abcdef0123456789abcdef"
 var jpegData bytes.Buffer
 if err:=jpeg.Encode(&jpegData,image.NewRGBA(image.Rect(0,0,128,72)),nil);err!=nil{t.Fatal(err)}
 var calls atomic.Int32
 backend:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  calls.Add(1)
  if r.Method!="GET"{t.Error("unexpected method")}
  switch r.URL.Path{
  case "/v1/jobs/"+id+"/frame":
   if r.URL.Query().Get("at_ms")!="0"||r.URL.Query().Get("max_edge")!="128"{t.Error("wrong frame query")}
  case "/v1/jobs/"+id+"/sheet":
   if r.URL.Query().Get("at_ms")!="0,500,1000"||r.URL.Query().Get("columns")!="2"{t.Error("wrong sheet query")}
  case "/v1/jobs/"+id+"/quality":
   w.Header().Set("Content-Type","application/json");_,_=w.Write([]byte(`{"scanned_ms":1000,"intervals":[]}`));return
  default:t.Error("unexpected route");w.WriteHeader(404);return
  }
  w.Header().Set("Content-Type","image/jpeg")
  _,_=w.Write(jpegData.Bytes())
 }));defer backend.Close()
 c:=NewClient();c.base=backend.URL
 call:=func(name,args string)ToolResult{return c.call(context.Background(),name,json.RawMessage(strings.ReplaceAll(args,"ID",id)))}
 for _,tc:=range []struct{name,args string}{
  {"get_frame",`{"id":"ID","at_ms":0,"max_edge":128}`},
  {"get_sheet",`{"id":"ID","at_ms":[0,500,1000],"columns":2}`},
 }{
  r:=call(tc.name,tc.args)
  if r.IsError||len(r.Content)!=2||r.Content[1].Type!="image"||r.Content[1].MimeType!="image/jpeg"{t.Fatal(r)}
  b,err:=base64.StdEncoding.DecodeString(r.Content[1].Data)
  if err!=nil||!bytes.Equal(b,jpegData.Bytes()){t.Fatal("incorrect JPEG")}
  encoded,err:=json.Marshal(r);if err!=nil||!strings.Contains(string(encoded),`"mimeType":"image/jpeg"`){t.Fatal(string(encoded),err)}
 }
 if r:=call("get_quality",`{"id":"ID"}`);r.IsError||len(r.Content)!=1||!strings.Contains(r.Content[0].Text,"scanned_ms"){t.Fatal(r)}
 for _,tc:=range []struct{name,args string}{
  {"get_frame",`{"id":"ID"}`},{"get_frame",`{"id":"ID","at_ms":null}`},{"get_frame",`{"id":"ID","at_ms":-1}`},{"get_frame",`{"id":"ID","at_ms":0,"max_edge":641}`},
  {"get_sheet",`{"id":"ID","at_ms":[100,0]}`},{"get_sheet",`{"id":"ID","at_ms":[0,0]}`},{"get_sheet",`{"id":"ID","at_ms":[0,500],"columns":3}`},
  {"get_quality",`{"id":"../../etc/passwd"}`},{"get_quality",`{"id":"ID","url":"https://example.com"}`},
 }{if r:=call(tc.name,tc.args);!r.IsError{t.Fatalf("invalid arguments accepted: %s %s",tc.name,tc.args)}}
 if calls.Load()!=3{t.Fatal(calls.Load())}
}

func TestReviewRejectsInvalidBackend(t *testing.T){
 const id="0123456789abcdef0123456789abcdef"
 for _,tc:=range []struct{status int;mime string;body []byte}{
  {200,"image/jpeg",[]byte("not an image")},
  {200,"image/jpeg",make([]byte,(2<<20)+1)},
  {429,"application/json",[]byte(`{"error":"busy"}`)},
 }{
  s:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){w.Header().Set("Content-Type",tc.mime);w.WriteHeader(tc.status);_,_=w.Write(tc.body)}))
  c:=NewClient();c.base=s.URL
  r:=c.call(context.Background(),"get_frame",json.RawMessage(`{"id":"`+id+`","at_ms":0}`))
  s.Close()
  if !r.IsError{t.Fatal("invalid backend accepted")}
 }
}
