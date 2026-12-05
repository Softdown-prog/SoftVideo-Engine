package api

import (
 "bytes"
 "context"
 "encoding/json"
 "image/jpeg"
 "net/http/httptest"
 "os/exec"
 "testing"
 "time"

 "github.com/Softdown-prog/SoftVideo-Engine/internal/jobs"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/review"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)

type previewRenderer struct{}
func(previewRenderer)Render(ctx context.Context,_ timeline.Project,out string)error{
 return exec.CommandContext(ctx,"ffmpeg","-v","error","-f","lavfi","-i","color=blue:s=90x160:r=30:d=1","-c:v","libx264","-threads","1",out).Run()
}

func TestReviewAPI(t *testing.T){
 q,err:=jobs.New(t.TempDir(),previewRenderer{});if err!=nil{t.Fatal(err)};defer q.Close()
 h:=NewWithJobs(nil,q)
 request:=func(path string)*httptest.ResponseRecorder{w:=httptest.NewRecorder();h.ServeHTTP(w,httptest.NewRequest("GET",path,nil));return w}
 j,err:=q.Submit(timeline.Project{Version:1,Width:90,Height:160,FPS:30,Clips:[]timeline.Clip{{MediaID:"x",DurationMS:1000}}});if err!=nil{t.Fatal(err)}
 deadline:=time.Now().Add(5*time.Second)
 for time.Now().Before(deadline){j,err=q.Get(j.ID);if err!=nil{t.Fatal(err)};if j.Status==jobs.Succeeded{break};time.Sleep(10*time.Millisecond)}
 if j.Status!=jobs.Succeeded{t.Fatal(j.Status)}
 quality:="/v1/jobs/"+j.ID+"/quality"
 qw:=request(quality)
 var report review.QualityReport
 if qw.Code!=200||json.Unmarshal(qw.Body.Bytes(),&report)!=nil||report.HasAudio||report.ScannedMS!=1000{t.Fatal(qw.Code,qw.Body.String())}
 if qw=request(quality+"?path=other");qw.Code!=400{t.Fatal(qw.Code)}
 if qw=request("/v1/jobs/unknown/quality");qw.Code!=404{t.Fatal(qw.Code)}
 sheet:="/v1/jobs/"+j.ID+"/sheet"
 sw:=request(sheet+"?at_ms=100,500&max_edge=128&columns=2")
 if sw.Code!=200||sw.Header().Get("Content-Type")!="image/jpeg"||sw.Header().Get("X-Frame-Timestamps-MS")!="100,500"{t.Fatal(sw.Code,sw.Body.String())}
 sc,err:=jpeg.DecodeConfig(bytes.NewReader(sw.Body.Bytes()));if err!=nil||sc.Width!=256||sc.Height!=128{t.Fatal(sc,err)}
 for _,tc:=range []struct{query string;code int}{{"",400},{"?at_ms=500,100",400},{"?at_ms=100,500&columns=4",400},{"?at_ms=100,500&max_edge=321",400},{"?at_ms=100,2000",422}}{if sw=request(sheet+tc.query);sw.Code!=tc.code{t.Errorf("sheet %s: got %d want %d",tc.query,sw.Code,tc.code)}}
 if sw=request("/v1/jobs/unknown/sheet?at_ms=0,100");sw.Code!=404{t.Fatal(sw.Code)}
 preview:="/v1/jobs/"+j.ID+"/preview"
 pw:=request(preview+"?at_ms=0&duration_ms=500&max_edge=160")
 if pw.Code!=200||pw.Header().Get("Content-Type")!="video/mp4"||pw.Body.Len()<12||string(pw.Body.Bytes()[4:8])!="ftyp"{t.Fatal("invalid preview",pw.Code)}
 for _,tc:=range []struct{query string;code int}{{"",400},{"?at_ms=0&duration_ms=30001",400},{"?at_ms=0&duration_ms=500&max_edge=129",400},{"?at_ms=2000&duration_ms=500",422},{"?at_ms=0&duration_ms=500&path=/etc/passwd",400}}{if pw=request(preview+tc.query);pw.Code!=tc.code{t.Errorf("preview %s: got %d want %d",tc.query,pw.Code,tc.code)}}
 if pw=request("/v1/jobs/unknown/preview?at_ms=0&duration_ms=500");pw.Code!=404{t.Fatal(pw.Code)}
 path:="/v1/jobs/"+j.ID+"/frame"
 w:=request(path+"?at_ms=500&max_edge=160")
 if w.Code!=200||w.Header().Get("Content-Type")!="image/jpeg"{t.Fatal(w.Code,w.Body.String())}
 cfg,err:=jpeg.DecodeConfig(bytes.NewReader(w.Body.Bytes()));if err!=nil||cfg.Width!=90||cfg.Height!=160{t.Fatal(cfg,err)}
 for _,tc:=range []struct{path string;code int}{
  {path,400},{path+"?at_ms=-1",400},{path+"?at_ms=0&max_edge=999",400},{path+"?at_ms=0&at_ms=1",400},{path+"?at_ms=0&file=/etc/passwd",400},{path+"?at_ms=2000",422},{"/v1/jobs/unknown/frame?at_ms=0",404},
 }{if w=request(tc.path);w.Code!=tc.code{t.Errorf("%s: got %d want %d",tc.path,w.Code,tc.code)}}
}
