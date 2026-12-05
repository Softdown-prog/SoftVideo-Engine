package mcp

import (
 "bytes"
 "context"
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "strings"
 "testing"
)

func TestLifecycle(t *testing.T){
 calls:=0
 backend:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  calls++
  if r.Method!="GET"||r.URL.Path!="/health"{t.Errorf("unexpected request %s %s",r.Method,r.URL.Path)}
  _,_=w.Write([]byte(`{"status":"ok"}`))
 }));defer backend.Close()
 c:=NewClient();c.base=backend.URL
 input:=strings.Join([]string{
  `{"jsonrpc":"2.0","id":0,"method":"tools/list"}`,
  `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"test","version":"1"}}}`,
  `{"jsonrpc":"2.0","method":"notifications/initialized"}`,
  `{"jsonrpc":"2.0","id":"list","method":"tools/list"}`,
  `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"health","arguments":{}}}`,
  `{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"get_media","arguments":{"id":"../../etc/passwd"}}}`,
  `{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"health","arguments":{"url":"https://example.com"}}}`,
  `{"jsonrpc":"2.0","id":6,"method":"tools/call","params":{"name":"shell","arguments":{}}}`,
  `not-json`,
 },"\n")
 var out bytes.Buffer
 if err:=Serve(context.Background(),strings.NewReader(input),&out,c);err!=nil{t.Fatal(err)}
 lines:=strings.Split(strings.TrimSpace(out.String()),"\n")
 if len(lines)!=8||calls!=1{t.Fatalf("responses=%d calls=%d %s",len(lines),calls,out.String())}
 for _,line:=range lines{if !json.Valid([]byte(line)){t.Fatal(line)}}
 for _,i:=range []int{0,6,7}{if !strings.Contains(lines[i],`"error":`){t.Fatal(lines[i])}}
 if !strings.Contains(lines[1],ProtocolVersion)||!strings.Contains(lines[2],`"captions"`)||!strings.Contains(lines[2],`"inputSchema"`){t.Fatal(out.String())}
 if !strings.Contains(lines[3],`status`)||!strings.Contains(lines[4],`"isError":true`)||!strings.Contains(lines[5],`"isError":true`){t.Fatal(out.String())}
}

func TestTypedProjectCalls(t *testing.T){
 calls:=0
 server:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  calls++
  if r.Method!="POST"||r.URL.Path!="/v1/jobs"{t.Errorf("unexpected route")}
  var p map[string]any
  if json.NewDecoder(r.Body).Decode(&p)!=nil||p["version"]!=float64(1){t.Error("bad project")}
  w.WriteHeader(202);_,_=w.Write([]byte(`{"id":"job","status":"queued"}`))
 }));defer server.Close()
 c:=NewClient();c.base=server.URL
 valid:=json.RawMessage(`{"project":{"version":1,"width":90,"height":160,"fps":30,"clips":[{"media_id":"x","start_ms":0,"duration_ms":1000}]}}`)
 if r:=c.call(context.Background(),"submit_render",valid);r.IsError{t.Fatal(r)}
 for _,raw:=range []string{`{}`,`{"project":{"command":"ffmpeg"}}`,`{"project":{"version":1,"width":91,"height":160,"fps":30,"clips":[{"media_id":"x","duration_ms":1000}]}}`}{
  if r:=c.call(context.Background(),"submit_render",json.RawMessage(raw));!r.IsError{t.Fatal("invalid request accepted")}
 }
 if calls!=1{t.Fatal(calls)}
}

func TestNoRedirect(t *testing.T){
 target:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){t.Error("followed redirect")}));defer target.Close()
 source:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){http.Redirect(w,r,target.URL,302)}));defer source.Close()
 c:=NewClient();c.base=source.URL
 if r:=c.call(context.Background(),"health",nil);!r.IsError{t.Fatal("redirect accepted")}
}
