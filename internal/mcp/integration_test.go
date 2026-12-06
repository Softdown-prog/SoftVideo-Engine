package mcp

import (
 "bytes"
 "context"
 "encoding/base64"
 "encoding/json"
 "image/jpeg"
 "io"
 "net/http"
 "net/http/httptest"
 "os"
 "os/exec"
 "path/filepath"
 "strings"
 "testing"
 "time"

 "github.com/Softdown-prog/SoftVideo-Engine/internal/api"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/auth"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/jobs"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/media"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/render"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/review"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)

func TestIntegratedMCP(t *testing.T){
 ctx,cancel:=context.WithTimeout(context.Background(),45*time.Second);defer cancel()
 dir:=t.TempDir()
 source:=filepath.Join(dir,"source.mp4")
 if b,err:=exec.CommandContext(ctx,"ffmpeg","-v","error","-f","lavfi","-i","color=blue:s=160x90:r=30:d=2","-f","lavfi","-i","sine=frequency=440:sample_rate=48000:duration=2","-c:v","libx264","-threads","1","-c:a","aac","-shortest",source).CombinedOutput();err!=nil{t.Fatalf("fixture: %v %s",err,b)}
 store,err:=media.NewStore(filepath.Join(dir,"media"),10<<20,media.FFprobe{});if err!=nil{t.Fatal(err)}
 queue,err:=jobs.New(filepath.Join(dir,"jobs"),render.Engine{Sources:store});if err!=nil{t.Fatal(err)};defer queue.Close()
 writeToken,readToken:=strings.Repeat("a",64),strings.Repeat("b",64)
 policy,err:=auth.NewPolicy(writeToken,readToken);if err!=nil{t.Fatal(err)}
 server:=httptest.NewTLSServer(api.WithAuth(api.NewWithJobs(store,queue),policy));defer server.Close()
 httpClient:=server.Client()
 request:=func(method,path,token string,body io.Reader,want int)[]byte{
  t.Helper()
  req,err:=http.NewRequestWithContext(ctx,method,server.URL+path,body);if err!=nil{t.Fatal(err)}
  if token!=""{req.Header.Set("Authorization","Bearer "+token)}
  res,err:=httpClient.Do(req);if err!=nil{t.Fatal(err)};defer res.Body.Close()
  b,err:=io.ReadAll(io.LimitReader(res.Body,(10<<20)+1));if err!=nil||len(b)>10<<20{t.Fatal("invalid response",err)}
  if res.StatusCode!=want{t.Fatalf("%s %s: got %d want %d",method,path,res.StatusCode,want)}
  return b
 }
 request("GET","/health","",nil,401)
 f,err:=os.Open(source);if err!=nil{t.Fatal(err)};defer f.Close()
 request("POST","/v1/media",readToken,nil,403)
 var asset media.Asset
 if err=json.Unmarshal(request("POST","/v1/media",writeToken,f,201),&asset);err!=nil||!validID.MatchString(asset.ID){t.Fatal("invalid imported asset",err)}
 client,err:=NewConfiguredClient(server.URL,writeToken);if err!=nil{t.Fatal(err)}
 // Trust the TLS fixture certificate only; production keeps default trust.
 client.http.Transport=httpClient.Transport
 input,inWriter:=io.Pipe()
 output,outWriter:=io.Pipe()
 done:=make(chan error,1)
 go func(){err:=Serve(ctx,input,outWriter,client);_ = outWriter.CloseWithError(err);done<-err}()
 defer func(){
  _=inWriter.Close();_=output.Close();cancel()
  select{case err:=<-done:if err!=nil&&ctx.Err()==nil{t.Error(err)};case <-time.After(2*time.Second):t.Error("MCP did not terminate")}
 }()
 // Close pipes on the test deadline to unblock both sides of stdio.
 go func(){<-ctx.Done();_=inWriter.CloseWithError(ctx.Err());_=output.CloseWithError(ctx.Err())}()
 enc,dec:=json.NewEncoder(inWriter),json.NewDecoder(output)
 nextID:=0
 rpc:=func(method string,params any)json.RawMessage{
  t.Helper();nextID++
  if err:=enc.Encode(map[string]any{"jsonrpc":"2.0","id":nextID,"method":method,"params":params});err!=nil{t.Fatal(err)}
  var response struct{ID int `json:"id"`;Result json.RawMessage `json:"result"`;Error *rpcError `json:"error"`}
  if err:=dec.Decode(&response);err!=nil{t.Fatal(err)}
  if response.ID!=nextID||response.Error!=nil{t.Fatalf("RPC %s failed: %+v",method,response.Error)}
  return response.Result
 }
 init:=rpc("initialize",map[string]any{"protocolVersion":ProtocolVersion,"capabilities":map[string]any{},"clientInfo":map[string]string{"name":"integration","version":"1"}})
 if !bytes.Contains(init,[]byte(ProtocolVersion)){t.Fatal("protocol mismatch")}
 if err=enc.Encode(map[string]string{"jsonrpc":"2.0","method":"notifications/initialized"});err!=nil{t.Fatal(err)}
 var listed struct{Tools []Tool `json:"tools"`}
 if err=json.Unmarshal(rpc("tools/list",map[string]any{}),&listed);err!=nil||len(listed.Tools)!=17{t.Fatal("unexpected tool registry",err)}
 call:=func(name string,args any)ToolResult{
  t.Helper()
  var r ToolResult
  if err:=json.Unmarshal(rpc("tools/call",map[string]any{"name":name,"arguments":args}),&r);err!=nil||r.IsError||len(r.Content)==0{t.Fatalf("tool %s failed: %+v %v",name,r,err)}
  return r
 }
 call("health",map[string]any{})
 var caps struct{Rendering bool `json:"rendering_enabled"`;Media bool `json:"media_enabled"`;Example timeline.Project `json:"example_project"`}
 if err=json.Unmarshal([]byte(call("get_capabilities",map[string]any{}).Content[0].Text),&caps);err!=nil||!caps.Rendering||!caps.Media{t.Fatal(caps,err)}
 if err:=timeline.Validate(caps.Example);err!=nil{t.Fatal(err)}
 var exports struct{Presets []timeline.ExportPreset `json:"presets"`}
 if err=json.Unmarshal([]byte(call("get_export_presets",map[string]any{}).Content[0].Text),&exports);err!=nil||len(exports.Presets)!=6{t.Fatal(exports,err)}
 var parsed struct{Captions []timeline.TimedCaption `json:"captions"`}
 if err=json.Unmarshal([]byte(call("parse_subtitles",map[string]string{"format":"vtt","text":"WEBVTT\n\n00:00.000 --> 00:01.000\nRPG"}).Content[0].Text),&parsed);err!=nil||len(parsed.Captions)!=1{t.Fatal(parsed,err)}
 var layouts struct{Version int `json:"version"`;Templates []timeline.LayoutTemplate `json:"templates"`}
 if err=json.Unmarshal([]byte(call("get_layout_templates",map[string]any{}).Content[0].Text),&layouts);err!=nil||layouts.Version!=1||len(layouts.Templates)!=3{t.Fatal(layouts,err)}
 if err:=timeline.Validate(layouts.Templates[0].Settings.Apply(timeline.Project{Version:1,Clips:[]timeline.Clip{{MediaID:asset.ID,DurationMS:1000}}}));err!=nil{t.Fatal(err)}
 var transitions struct{Version int `json:"version"`;Presets []timeline.TransitionPreset `json:"presets"`}
 if err=json.Unmarshal([]byte(call("get_transition_presets",map[string]any{}).Content[0].Text),&transitions);err!=nil||transitions.Version!=1||len(transitions.Presets)!=3{t.Fatal(transitions,err)}
 var catalog struct{Version int `json:"version"`;Presets []timeline.ImagePreset `json:"presets"`}
 if err=json.Unmarshal([]byte(call("get_image_presets",map[string]any{}).Content[0].Text),&catalog);err!=nil||catalog.Version!=1||len(catalog.Presets)!=5{t.Fatal(catalog,err)}
 var imported media.Asset
 if err=json.Unmarshal([]byte(call("get_media",map[string]string{"id":asset.ID}).Content[0].Text),&imported);err!=nil||imported.ID!=asset.ID{t.Fatal("media mismatch",err)}
 p:=timeline.Project{Version:1,Width:90,Height:160,FPS:30,AudioMode:"original",Clips:[]timeline.Clip{{MediaID:asset.ID,DurationMS:1000,Caption:"TERRANIA",CaptionSize:12}}}
 p.Clips[0]=catalog.Presets[2].Settings.Apply(p.Clips[0])
 call("validate_project",projectArgs{Project:p})
 var j jobs.Job
 if err=json.Unmarshal([]byte(call("submit_render",projectArgs{Project:p}).Content[0].Text),&j);err!=nil||!validID.MatchString(j.ID){t.Fatal("invalid job",err)}
 id:=j.ID
 deadline:=time.Now().Add(15*time.Second)
 for time.Now().Before(deadline){
  if err=json.Unmarshal([]byte(call("get_render",idArgs{ID:id}).Content[0].Text),&j);err!=nil{t.Fatal(err)}
  if j.Status==jobs.Succeeded{break}
  if j.Status==jobs.Failed||j.Status==jobs.Cancelled{t.Fatalf("render failed: %+v",j)}
  time.Sleep(20*time.Millisecond)
 }
 if j.Status!=jobs.Succeeded{t.Fatal("render did not complete")}
 for _,tc:=range []struct{name string;args any;w,h int}{
  {"get_frame",map[string]any{"id":id,"at_ms":500,"max_edge":160},90,160},
  {"get_sheet",map[string]any{"id":id,"at_ms":[]int{0,500},"max_edge":160,"columns":2},320,160},
 }{
  r:=call(tc.name,tc.args)
  if len(r.Content)!=2||r.Content[1].Type!="image"||r.Content[1].MimeType!="image/jpeg"{t.Fatal("missing image")}
  b,err:=base64.StdEncoding.DecodeString(r.Content[1].Data);if err!=nil{t.Fatal(err)}
  img,err:=jpeg.Decode(bytes.NewReader(b));if err!=nil||img.Bounds().Dx()!=tc.w||img.Bounds().Dy()!=tc.h{t.Fatal("invalid review dimensions",err)}
 }
 var quality review.QualityReport
 if err=json.Unmarshal([]byte(call("get_quality",idArgs{ID:id}).Content[0].Text),&quality);err!=nil||!quality.HasAudio||quality.ScannedMS<900||quality.ScannedMS>1100{t.Fatal(quality,err)}
 var metrics review.ImageMetricsReport
 if err=json.Unmarshal([]byte(call("get_image_metrics",map[string]any{"id":id,"at_ms":[]int{0,500}}).Content[0].Text),&metrics);err!=nil||metrics.Version!=1||len(metrics.Samples)!=2||metrics.Samples[1].AtMS!=500{t.Fatal(metrics,err)}
 p.Clips[0].Brightness=10
 var second jobs.Job
 if err=json.Unmarshal([]byte(call("submit_render",projectArgs{Project:p}).Content[0].Text),&second);err!=nil{t.Fatal(err)}
 secondID:=second.ID
 deadline=time.Now().Add(15*time.Second)
 for time.Now().Before(deadline){
  if err=json.Unmarshal([]byte(call("get_render",idArgs{ID:secondID}).Content[0].Text),&second);err!=nil{t.Fatal(err)}
  if second.Status==jobs.Succeeded{break}
  if second.Status==jobs.Failed||second.Status==jobs.Cancelled{t.Fatal(second)}
  time.Sleep(20*time.Millisecond)
 }
 if second.Status!=jobs.Succeeded{t.Fatal("second render did not complete")}
 comp:=call("compare_renders",map[string]any{"id":id,"other_id":secondID,"at_ms":[]int{0,500},"max_edge":160})
 if len(comp.Content)!=2||comp.Content[1].Type!="image"{t.Fatal("missing comparison image")}
 cmpBytes,err:=base64.StdEncoding.DecodeString(comp.Content[1].Data);if err!=nil{t.Fatal(err)}
 cmpImg,err:=jpeg.Decode(bytes.NewReader(cmpBytes));if err!=nil||cmpImg.Bounds().Dx()!=320||cmpImg.Bounds().Dy()!=320{t.Fatal("invalid comparison",err)}
 readonly,err:=NewConfiguredClient(server.URL,readToken);if err!=nil{t.Fatal(err)}
 readonly.http.Transport=httpClient.Transport
 if r:=readonly.call(ctx,"get_capabilities",nil);r.IsError{t.Fatal(r)}
 if r:=readonly.call(ctx,"get_export_presets",nil);r.IsError{t.Fatal(r)}
 cmpArgs,_:=json.Marshal(map[string]any{"id":id,"other_id":secondID,"at_ms":[]int{0}})
 if r:=readonly.call(ctx,"compare_renders",cmpArgs);r.IsError{t.Fatal(r)}
 request("GET","/v1/capabilities","",nil,401)
 request("GET","/v1/jobs/"+id+"/compare?other_id="+secondID+"&at_ms=0","",nil,401)
 if r:=readonly.call(ctx,"get_layout_templates",nil);r.IsError{t.Fatal("read token cannot read layouts")}
 if r:=readonly.call(ctx,"get_layout_templates",json.RawMessage(`{"unknown":1}`));!r.IsError{t.Fatal("unexpected layout arguments")}
 request("GET","/v1/presets/layout?foo=1",readToken,nil,400)
 request("GET","/v1/presets/layout","",nil,401)
 if r:=readonly.call(ctx,"get_transition_presets",nil);r.IsError{t.Fatal("read token cannot read transition presets")}
 if r:=readonly.call(ctx,"get_transition_presets",json.RawMessage(`{"unknown":1}`));!r.IsError{t.Fatal("unexpected preset arguments")}
 request("GET","/v1/presets/transition?foo=1",readToken,nil,400)
 request("GET","/v1/presets/transition","",nil,401)
 if r:=readonly.call(ctx,"get_image_metrics",json.RawMessage(`{"id":"`+id+`","at_ms":[0]}`));r.IsError{t.Fatal("read token cannot read metrics")}
 if r:=readonly.call(ctx,"get_image_metrics",json.RawMessage(`{"id":"`+id+`","at_ms":[null]}`));!r.IsError{t.Fatal("null timestamp accepted")}
 request("GET","/v1/jobs/"+id+"/image-metrics?at_ms=0,0",readToken,nil,400)
 if r:=readonly.call(ctx,"get_image_presets",nil);r.IsError{t.Fatal("read token cannot read catalog")}
 if r:=readonly.call(ctx,"get_image_presets",json.RawMessage(`{"url":"https://example.com"}`));!r.IsError{t.Fatal("unexpected catalog arguments accepted")}
 if r:=readonly.call(ctx,"get_render",json.RawMessage(`{"id":"`+id+`"}`));r.IsError{t.Fatal("read token cannot read")}
 args,err:=json.Marshal(projectArgs{Project:p});if err!=nil{t.Fatal(err)}
 if r:=readonly.call(ctx,"submit_render",args);!r.IsError{t.Fatal("read token submitted render")}
 path:="/v1/jobs/"+id
 request("POST",path+"/cancel",readToken,nil,403)
 b:=request("GET",path+"/output",readToken,nil,200)
 if len(b)<12||string(b[4:8])!="ftyp"{t.Fatal("invalid output")}
 resultPath:=filepath.Join(dir,"result.mp4")
 if err=os.WriteFile(resultPath,b,0600);err!=nil{t.Fatal(err)}
 raw,err:=(media.FFprobe{}).Probe(ctx,resultPath);if err!=nil{t.Fatal(err)}
 var probe struct{Streams []struct{Type string `json:"codec_type"`;Codec string `json:"codec_name"`;Width int `json:"width"`;Height int `json:"height"`} `json:"streams"`}
 if err=json.Unmarshal(raw,&probe);err!=nil{t.Fatal(err)}
 video,audio:=false,false
 for _,s:=range probe.Streams{if s.Type=="video"{video=s.Codec=="h264"&&s.Width==90&&s.Height==160};if s.Type=="audio"{audio=s.Codec=="aac"}}
 if !video||!audio{t.Fatal("unexpected final streams")}
 preview:=request("GET",path+"/preview?at_ms=0&duration_ms=500&max_edge=160",readToken,nil,200)
 if len(preview)<12||string(preview[4:8])!="ftyp"{t.Fatal("invalid preview")}
}
