package api
import (
 "context"
 "encoding/json"
 "net/http/httptest"
 "os"
 "strings"
 "testing"
 "time"

 "github.com/Softdown-prog/SoftVideo-Engine/internal/jobs"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)
type jobRenderer struct{}
func(jobRenderer)Render(_ context.Context,_ timeline.Project,out string)error{return os.WriteFile(out,[]byte("test-video"),0600)}
func TestJobsAPI(t *testing.T){
 q,e:=jobs.New(t.TempDir(),jobRenderer{});if e!=nil{t.Fatal(e)};defer q.Close()
 h:=NewWithJobs(nil,q)
 request:=func(method,path,body string)*httptest.ResponseRecorder{w:=httptest.NewRecorder();h.ServeHTTP(w,httptest.NewRequest(method,path,strings.NewReader(body)));return w}
 if w:=request("POST","/v1/jobs","{}");w.Code!=422{t.Fatal(w.Code)}
 if w:=request("POST","/v1/jobs",`{"command":"ffmpeg"}`);w.Code!=400{t.Fatal(w.Code)}
 w:=request("POST","/v1/jobs",`{"version":1,"width":90,"height":160,"fps":30,"clips":[{"media_id":"x","start_ms":0,"duration_ms":1000}]}`)
 if w.Code!=202{t.Fatal(w.Code,w.Body.String())}
 var j jobs.Job;if e=json.Unmarshal(w.Body.Bytes(),&j);e!=nil{t.Fatal(e)}
 path:="/v1/jobs/"+j.ID
 deadline:=time.Now().Add(5*time.Second)
 for time.Now().Before(deadline){w=request("GET",path,"");if w.Code!=200{t.Fatal(w.Code)};if e=json.Unmarshal(w.Body.Bytes(),&j);e!=nil{t.Fatal(e)};if j.Status==jobs.Succeeded{break};time.Sleep(10*time.Millisecond)}
 if j.Status!=jobs.Succeeded{t.Fatal(j.Status)}
 if w=request("GET",path+"/output","");w.Code!=200||w.Body.String()!="test-video"{t.Fatal(w.Code,w.Body.String())}
 if w=request("POST",path+"/cancel","");w.Code!=409{t.Fatal(w.Code)}
 if w=request("GET","/v1/jobs/unknown","");w.Code!=404{t.Fatal(w.Code)}
}
