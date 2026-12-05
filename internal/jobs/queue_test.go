package jobs

import (
 "context"
 "errors"
 "os"
 "testing"
 "time"

 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)

type rendererFunc func(context.Context,timeline.Project,string)error
func(f rendererFunc)Render(c context.Context,p timeline.Project,o string)error{return f(c,p,o)}
func project()timeline.Project{return timeline.Project{Version:1,Width:90,Height:160,FPS:30,Clips:[]timeline.Clip{{MediaID:"x",DurationMS:1000}}}}
func waitStatus(t *testing.T,q *Queue,id string,want Status){
 t.Helper()
 deadline:=time.Now().Add(5*time.Second)
 for time.Now().Before(deadline){j,e:=q.Get(id);if e!=nil{t.Fatal(e)};if j.Status==want{return};time.Sleep(10*time.Millisecond)}
 j,_:=q.Get(id);t.Fatalf("want %s, got %s",want,j.Status)
}

func TestQueueSerialCancelAndPersistence(t *testing.T){
 root:=t.TempDir()
 started:=make(chan string,4)
 release:=make(chan struct{},1)
 renderer:=rendererFunc(func(ctx context.Context,p timeline.Project,out string)error{
  started<-out
  select{case <-ctx.Done():return ctx.Err();case <-release:return os.WriteFile(out,[]byte("test"),0600)}
 })
 q,e:=New(root,renderer);if e!=nil{t.Fatal(e)}
 defer q.Close()
 a,e:=q.Submit(project());if e!=nil{t.Fatal(e)}
 waitStatus(t,q,a.ID,Running)
 b,e:=q.Submit(project());if e!=nil{t.Fatal(e)}
 c,e:=q.Submit(project());if e!=nil{t.Fatal(e)}
 waitStatus(t,q,b.ID,Queued)
 if _,e=q.Cancel(c.ID);e!=nil{t.Fatal(e)}
 if _,e=q.Cancel(a.ID);e!=nil{t.Fatal(e)}
 waitStatus(t,q,b.ID,Running)
 release<-struct{}{}
 waitStatus(t,q,b.ID,Succeeded)
 waitStatus(t,q,a.ID,Cancelled)
 if _,e=q.Output(a.ID);!errors.Is(e,ErrConflict){t.Fatal(e)}
 f,e:=q.Output(b.ID);if e!=nil{t.Fatal(e)};f.Close()
 q.Close()
 restored,e:=New(root,renderer);if e!=nil{t.Fatal(e)};defer restored.Close()
 waitStatus(t,restored,b.ID,Succeeded);waitStatus(t,restored,c.ID,Cancelled)
 if _,e=restored.Get("../secret");!errors.Is(e,ErrNotFound){t.Fatal(e)}
}

func TestRestartInterrupted(t *testing.T){
 root:=t.TempDir()
 q:=&Queue{root:root}
 j:=Job{ID:"0123456789abcdef0123456789abcdef",Status:Running,Project:project()}
 if e:=q.save(j);e!=nil{t.Fatal(e)}
 restored,e:=New(root,rendererFunc(func(context.Context,timeline.Project,string)error{return errors.New("unexpected render")}));if e!=nil{t.Fatal(e)}
 defer restored.Close()
 waitStatus(t,restored,j.ID,Failed)
}

func TestQueueCapacity(t *testing.T){
 q,e:=New(t.TempDir(),rendererFunc(func(ctx context.Context,_ timeline.Project,_ string)error{<-ctx.Done();return ctx.Err()}));if e!=nil{t.Fatal(e)}
 defer q.Close()
 for i:=0;i<16;i++{if _,e=q.Submit(project());e!=nil{t.Fatal(e)}}
 if _,e=q.Submit(project());!errors.Is(e,ErrFull){t.Fatal(e)}
 if _,e=q.Submit(timeline.Project{});!errors.Is(e,ErrInvalid){t.Fatal(e)}
}
